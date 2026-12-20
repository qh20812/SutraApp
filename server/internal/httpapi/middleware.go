package httpapi

import (
	"fmt"
	"log/slog"
	"math"
	"mime"
	"net"
	"net/url"
	"regexp"
	"runtime/debug"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"sutraapp/server/internal/ids"
	"sutraapp/server/internal/ratelimit"
)

var requestIDPattern = regexp.MustCompile(`^[A-Za-z0-9._-]{1,128}$`)

// GetRequestID trả requestId đã gắn bởi RequestIDMiddleware.
func GetRequestID(c *gin.Context) string {
	if c == nil {
		return ""
	}
	if v, ok := c.Get(requestIDKey); ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

// RequestIDMiddleware dùng X-Request-ID hợp lệ nếu có, nếu không sinh req_<ULID>;
// gắn vào context và trả lại response header X-Request-ID.
func RequestIDMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		rid := strings.TrimSpace(c.GetHeader("X-Request-ID"))
		if !requestIDPattern.MatchString(rid) {
			if generated, err := ids.NewULID(); err == nil {
				rid = "req_" + generated
			} else {
				rid = "req_" + strconv.FormatInt(time.Now().UnixNano(), 36)
			}
		}
		c.Set(requestIDKey, rid)
		c.Header("X-Request-ID", rid)
		c.Next()
	}
}

// RecoveryMiddleware bắt panic, log stack nội bộ và trả 500 INTERNAL_ERROR không lộ chi tiết.
func RecoveryMiddleware(logger *slog.Logger) gin.HandlerFunc {
	if logger == nil {
		logger = slog.Default()
	}
	return func(c *gin.Context) {
		defer func() {
			if rec := recover(); rec != nil {
				logger.Error("panic trong HTTP handler",
					"panic", fmt.Sprint(rec),
					"stack", string(debug.Stack()),
					"requestId", GetRequestID(c),
					"method", c.Request.Method,
					"path", c.Request.URL.Path,
				)
				WriteError(c, 500, CodeInternalError, "Đã xảy ra lỗi hệ thống. Vui lòng thử lại sau.")
			}
		}()
		c.Next()
	}
}

// LoggerMiddleware log metadata request sau khi xử lý (không log body/cookie/bí mật).
func LoggerMiddleware(logger *slog.Logger) gin.HandlerFunc {
	if logger == nil {
		logger = slog.Default()
	}
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		logger.Info("http request",
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"status", c.Writer.Status(),
			"latencyMs", time.Since(start).Milliseconds(),
			"requestId", GetRequestID(c),
		)
	}
}

// SecurityHeaders gắn các header bảo mật cơ bản cho API (không set CSP ở API).
func SecurityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("Referrer-Policy", "strict-origin-when-cross-origin")
		c.Header("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		c.Next()
	}
}

// ConfigureTrustedProxies kiểm tra danh sách IP/CIDR và cấu hình Gin tin proxy.
func ConfigureTrustedProxies(router *gin.Engine, raw string) error {
	if router == nil {
		return fmt.Errorf("router rỗng")
	}
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return router.SetTrustedProxies(nil)
	}
	parts := strings.Split(raw, ",")
	proxies := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if strings.Contains(p, "/") {
			if _, _, err := net.ParseCIDR(p); err != nil {
				return fmt.Errorf("TRUSTED_PROXIES CIDR không hợp lệ: %q", p)
			}
		} else if net.ParseIP(p) == nil {
			return fmt.Errorf("TRUSTED_PROXIES IP không hợp lệ: %q", p)
		}
		proxies = append(proxies, p)
	}
	if len(proxies) == 0 {
		return router.SetTrustedProxies(nil)
	}
	return router.SetTrustedProxies(proxies)
}

func normalizeOrigin(raw string) string {
	return strings.TrimRight(strings.ToLower(strings.TrimSpace(raw)), "/")
}

func originFromReferer(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme == "" || u.Host == "" {
		return ""
	}
	return normalizeOrigin(u.Scheme + "://" + u.Host)
}

// OriginCSRF kiểm tra mọi request thay đổi trạng thái: Origin/Referer thuộc ALLOWED_ORIGINS
// hoặc Sec-Fetch-Site: same-origin, Content-Type JSON/multipart và X-Requested-With.
func OriginCSRF(allowedOrigins []string) gin.HandlerFunc {
	allowed := make(map[string]struct{}, len(allowedOrigins))
	for _, o := range allowedOrigins {
		if n := normalizeOrigin(o); n != "" {
			allowed[n] = struct{}{}
		}
	}
	return func(c *gin.Context) {
		switch c.Request.Method {
		case "GET", "HEAD", "OPTIONS":
			c.Next()
			return
		}

		origin := normalizeOrigin(c.GetHeader("Origin"))
		if origin != "" {
			if _, ok := allowed[origin]; !ok {
				WriteError(c, 403, CodeForbidden, "Yêu cầu không được phép từ nguồn này.")
				return
			}
		} else if ref := originFromReferer(c.GetHeader("Referer")); ref != "" {
			if _, ok := allowed[ref]; !ok {
				WriteError(c, 403, CodeForbidden, "Yêu cầu không được phép từ nguồn này.")
				return
			}
		} else if !strings.EqualFold(strings.TrimSpace(c.GetHeader("Sec-Fetch-Site")), "same-origin") {
			WriteError(c, 403, CodeForbidden, "Yêu cầu không hợp lệ hoặc bị từ chối vì lý do bảo mật.")
			return
		}

		if strings.TrimSpace(c.GetHeader("X-Requested-With")) != "sutraapp-web" {
			WriteError(c, 403, CodeForbidden, "Yêu cầu không hợp lệ hoặc bị từ chối vì lý do bảo mật.")
			return
		}
		ct := c.GetHeader("Content-Type")
		mediaType, _, err := mime.ParseMediaType(ct)
		if err != nil || (mediaType != "application/json" && mediaType != "multipart/form-data") {
			WriteError(c, 403, CodeForbidden, "Yêu cầu không hợp lệ hoặc bị từ chối vì lý do bảo mật.")
			return
		}
		c.Next()
	}
}

// RateLimit kiểm tra limiter theo key (keyFn hoặc ClientIP) và trả 429 RATE_LIMITED + Retry-After.
func RateLimit(limiter *ratelimit.Limiter, enabled bool, keyFn func(*gin.Context) string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !enabled || limiter == nil {
			c.Next()
			return
		}
		key := c.ClientIP()
		if keyFn != nil {
			if k := strings.TrimSpace(keyFn(c)); k != "" {
				key = k
			}
		}
		allowed, retryAfter := limiter.Allow(key)
		if !allowed {
			secs := int(math.Ceil(retryAfter.Seconds()))
			if secs < 1 {
				secs = 1
			}
			c.Header("Retry-After", strconv.Itoa(secs))
			WriteError(c, 429, CodeRateLimited, "Bạn thao tác quá nhanh. Vui lòng thử lại sau ít phút.")
			return
		}
		c.Next()
	}
}
