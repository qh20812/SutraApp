package auth

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func abortAuthError(c *gin.Context, status int, code, message string) {
	c.AbortWithStatusJSON(status, gin.H{
		"error": gin.H{
			"code":      code,
			"message":   message,
			"requestId": c.Writer.Header().Get("X-Request-ID"),
		},
	})
}

func authenticateRequest(c *gin.Context, svc *AuthService) (Principal, bool) {
	// Test/legacy seam: middleware đã gắn Principal (WithPrincipalMiddleware/InjectPrincipal).
	if p, ok := PrincipalFromGin(c); ok && p.hopLe() {
		if p.BiKhoa {
			abortAuthError(c, http.StatusForbidden, "ACCOUNT_LOCKED", "Tài khoản của bạn đã bị tạm khoá. Vui lòng liên hệ Admin.")
			return Principal{}, false
		}
		return p, true
	}
	if svc == nil {
		abortAuthError(c, http.StatusUnauthorized, "UNAUTHENTICATED", "Bạn cần đăng nhập để tiếp tục.")
		return Principal{}, false
	}
	raw, err := c.Cookie(CookieAccess)
	if err != nil || strings.TrimSpace(raw) == "" {
		abortAuthError(c, http.StatusUnauthorized, "UNAUTHENTICATED", "Bạn cần đăng nhập để tiếp tục.")
		return Principal{}, false
	}
	user, phien, err := svc.Authenticate(c.Request.Context(), raw)
	if err != nil {
		switch {
		case errors.Is(err, ErrAccountLocked):
			abortAuthError(c, http.StatusForbidden, "ACCOUNT_LOCKED", "Tài khoản của bạn đã bị tạm khoá. Vui lòng liên hệ Admin.")
		default:
			abortAuthError(c, http.StatusUnauthorized, "UNAUTHENTICATED", "Bạn cần đăng nhập để tiếp tục.")
		}
		return Principal{}, false
	}
	p := Principal{
		NguoiDungID: user.ID,
		PhienID:     phien.ID,
		VaiTro:      user.VaiTro,
		BiKhoa:      user.BiKhoa,
	}
	SetPrincipal(c, p)
	SetNguoiDung(c, user)
	return p, true
}

// RequireAuthWith xác thực request bằng access cookie (JWT + phiên còn hiệu lực + tài khoản
// không bị khoá). Principal gắn sẵn trong context (test seam) vẫn được chấp nhận.
func RequireAuthWith(svc *AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		if _, ok := authenticateRequest(c, svc); !ok {
			return
		}
		c.Next()
	}
}

// RequireAdminWith yêu cầu đã xác thực phiên thật và vai trò Admin hiện tại trong DB.
func RequireAdminWith(svc *AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		p, ok := authenticateRequest(c, svc)
		if !ok {
			return
		}
		if p.VaiTro != VaiTroAdmin {
			abortAuthError(c, http.StatusForbidden, "FORBIDDEN", "Bạn không có quyền truy cập chức năng này.")
			return
		}
		c.Next()
	}
}

// RequireAuth giữ tương thích cho test principal injection; route thật dùng RequireAuthWith.
func RequireAuth() gin.HandlerFunc {
	return RequireAuthWith(nil)
}

// RequireAdmin giữ tương thích cho test principal injection; route thật dùng RequireAdminWith.
func RequireAdmin() gin.HandlerFunc {
	return RequireAdminWith(nil)
}
