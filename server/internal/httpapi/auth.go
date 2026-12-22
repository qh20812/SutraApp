package httpapi

import (
	"errors"
	"log/slog"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"sutraapp/server/internal/auth"
	"sutraapp/server/internal/ratelimit"
)

const forgotPasswordMessage = "Nếu email này có tài khoản, chúng tôi đã gửi liên kết đặt lại mật khẩu."

type AuthHandler struct {
	svc         *auth.AuthService
	google      *auth.GoogleOAuth
	secure      bool
	rateEnabled bool
	logger      *slog.Logger

	registerIP    *ratelimit.Limiter
	loginIP       *ratelimit.Limiter
	loginEmail    *ratelimit.Limiter
	refreshIP     *ratelimit.Limiter
	forgotIP      *ratelimit.Limiter
	forgotEmail   *ratelimit.Limiter
	resetIP       *ratelimit.Limiter
	verifyIP      *ratelimit.Limiter
	resendIP      *ratelimit.Limiter
	resendAccount *ratelimit.Limiter
	sensitiveAcct *ratelimit.Limiter
}

func NewAuthHandler(svc *auth.AuthService, google *auth.GoogleOAuth, secure, rateEnabled bool, logger ...*slog.Logger) *AuthHandler {
	l := slog.Default()
	if len(logger) > 0 && logger[0] != nil {
		l = logger[0]
	}
	return &AuthHandler{
		svc:           svc,
		google:        google,
		secure:        secure,
		rateEnabled:   rateEnabled,
		logger:        l,
		registerIP:    ratelimit.New(5, time.Hour),
		loginIP:       ratelimit.New(10, 15*time.Minute),
		loginEmail:    ratelimit.New(5, 15*time.Minute),
		refreshIP:     ratelimit.New(60, time.Hour),
		forgotIP:      ratelimit.New(10, time.Hour),
		forgotEmail:   ratelimit.New(3, time.Hour),
		resetIP:       ratelimit.New(10, time.Hour),
		verifyIP:      ratelimit.New(10, time.Hour),
		resendIP:      ratelimit.New(10, time.Hour),
		resendAccount: ratelimit.New(5, time.Hour),
		sensitiveAcct: ratelimit.New(20, time.Hour),
	}
}

func (h *AuthHandler) RegisterRoutes(v1 *gin.RouterGroup) {
	authGroup := v1.Group("/auth")
	authGroup.POST("/register", RateLimit(h.registerIP, h.rateEnabled, nil), h.Register)
	authGroup.POST("/login", RateLimit(h.loginIP, h.rateEnabled, nil), h.Login)
	authGroup.POST("/refresh", RateLimit(h.refreshIP, h.rateEnabled, nil), h.Refresh)
	authGroup.POST("/logout", auth.RequireAuthWith(h.svc), h.Logout)
	authGroup.POST("/forgot-password", RateLimit(h.forgotIP, h.rateEnabled, nil), h.ForgotPassword)
	authGroup.POST("/reset-password", RateLimit(h.resetIP, h.rateEnabled, nil), h.ResetPassword)
	authGroup.POST("/verify-email", RateLimit(h.verifyIP, h.rateEnabled, nil), h.VerifyEmail)
	authGroup.POST("/verify-email/resend", RateLimit(h.resendIP, h.rateEnabled, nil), auth.RequireAuthWith(h.svc), h.ResendVerification)
	authGroup.GET("/google", h.GoogleStart)
	authGroup.GET("/google/callback", h.GoogleCallback)
	authGroup.GET("/me", auth.RequireAuthWith(h.svc), h.Me)

	v1.PATCH("/me/profile", auth.RequireAuthWith(h.svc), h.UpdateProfile)
	v1.POST("/me/change-password", auth.RequireAuthWith(h.svc), h.ChangePassword)
}

func (h *AuthHandler) allowKey(c *gin.Context, limiter *ratelimit.Limiter, key string) bool {
	if !h.rateEnabled || limiter == nil {
		return true
	}
	allowed, retryAfter := limiter.Allow(key)
	if allowed {
		return true
	}
	secs := int(math.Ceil(retryAfter.Seconds()))
	if secs < 1 {
		secs = 1
	}
	c.Header("Retry-After", strconv.Itoa(secs))
	WriteError(c, http.StatusTooManyRequests, CodeRateLimited, "Bạn thao tác quá nhanh. Vui lòng thử lại sau ít phút.")
	return false
}

func (h *AuthHandler) setNoStore(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
}

func (h *AuthHandler) setSessionCookies(c *gin.Context, res auth.AuthResult) {
	http.SetCookie(c.Writer, auth.NewAccessCookie(res.AccessToken, h.svc.AccessTTL(), h.secure))
	http.SetCookie(c.Writer, auth.NewRefreshCookie(res.RefreshToken, h.svc.RefreshTTL(), h.secure))
}

func (h *AuthHandler) clearSessionCookies(c *gin.Context) {
	http.SetCookie(c.Writer, auth.ClearAccessCookie(h.secure))
	http.SetCookie(c.Writer, auth.ClearRefreshCookie(h.secure))
}

func (h *AuthHandler) writeAuthError(c *gin.Context, err error) {
	var ve *auth.ValidationError
	if errors.As(err, &ve) {
		details := make([]FieldError, len(ve.Fields))
		for i, f := range ve.Fields {
			details[i] = FieldError{Field: f.Field, Code: f.Code, Message: f.Message}
		}
		WriteError(c, http.StatusBadRequest, CodeValidationError, "Dữ liệu không hợp lệ.", details)
		return
	}
	switch {
	case errors.Is(err, auth.ErrInvalidCredentials):
		WriteError(c, http.StatusUnauthorized, CodeInvalidCredentials, "Email hoặc mật khẩu không đúng.")
	case errors.Is(err, auth.ErrAccountLocked):
		WriteError(c, http.StatusForbidden, CodeAccountLocked, "Tài khoản của bạn đã bị tạm khoá. Vui lòng liên hệ Admin.")
	case errors.Is(err, auth.ErrEmailTaken):
		WriteError(c, http.StatusConflict, CodeConflict, "Email này đã được đăng ký.")
	case errors.Is(err, auth.ErrGoogleConflict):
		WriteError(c, http.StatusConflict, CodeConflict, "Email này đã được liên kết với một tài khoản Google khác.")
	case errors.Is(err, auth.ErrGoogleEmailUnverified):
		WriteError(c, http.StatusBadRequest, CodeValidationError, "Email Google chưa được xác minh.")
	case errors.Is(err, auth.ErrTokenInvalid):
		WriteError(c, http.StatusBadRequest, CodeInvalidToken, "Liên kết không hợp lệ hoặc đã hết hạn.")
	case errors.Is(err, auth.ErrRefreshInvalid):
		WriteError(c, http.StatusUnauthorized, CodeUnauthenticated, "Phiên đăng nhập đã hết hạn. Vui lòng đăng nhập lại.")
	case errors.Is(err, auth.ErrRefreshReuse):
		WriteError(c, http.StatusUnauthorized, CodeRefreshReuse, "Phát hiện phiên đăng nhập bị dùng lại. Vui lòng đăng nhập lại.")
	case errors.Is(err, auth.ErrNoPassword):
		msg := "Tài khoản đăng nhập bằng Google không có mật khẩu để đổi."
		WriteError(c, http.StatusBadRequest, CodeValidationError, msg, []FieldError{
			{Field: "currentPassword", Code: "NO_PASSWORD", Message: msg},
		})
	case errors.Is(err, auth.ErrNotFound):
		WriteError(c, http.StatusNotFound, CodeNotFound, "Không tìm thấy tài khoản.")
	default:
		h.logger.Error("lỗi xử lý xác thực", "error", err, "requestId", GetRequestID(c))
		WriteError(c, http.StatusInternalServerError, CodeInternalError, "Đã xảy ra lỗi hệ thống. Vui lòng thử lại sau.")
	}
}

func (h *AuthHandler) currentUser(c *gin.Context) (auth.NguoiDung, bool) {
	if u, ok := auth.NguoiDungFromGin(c); ok {
		return u, true
	}
	if p, ok := auth.PrincipalFromGin(c); ok && h.svc != nil {
		if u, err := h.svc.GetUser(c.Request.Context(), p.NguoiDungID); err == nil {
			return u, true
		}
	}
	WriteError(c, http.StatusUnauthorized, CodeUnauthenticated, "Bạn cần đăng nhập để tiếp tục.")
	return auth.NguoiDung{}, false
}

type registerRequest struct {
	Email      string `json:"email"`
	Password   string `json:"password"`
	TenHienThi string `json:"tenHienThi"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *AuthHandler) Register(c *gin.Context) {
	h.setNoStore(c)
	var req registerRequest
	if !bindJSON(c, &req) {
		return
	}
	res, err := h.svc.Register(c.Request.Context(), auth.RegisterInput{
		Email: req.Email, Password: req.Password, TenHienThi: req.TenHienThi,
	})
	if err != nil {
		h.writeAuthError(c, err)
		return
	}
	h.setSessionCookies(c, res)
	c.JSON(http.StatusCreated, gin.H{
		"user":    res.User.View(),
		"message": "Đăng ký thành công. Vui lòng kiểm tra email để xác minh.",
	})
}

func (h *AuthHandler) Login(c *gin.Context) {
	h.setNoStore(c)
	var req loginRequest
	if !bindJSON(c, &req) {
		return
	}
	emailKey := "email:" + strings.ToLower(strings.TrimSpace(req.Email))
	if !h.allowKey(c, h.loginEmail, emailKey) {
		return
	}
	res, err := h.svc.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		h.writeAuthError(c, err)
		return
	}
	h.setSessionCookies(c, res)
	c.JSON(http.StatusOK, gin.H{"user": res.User.View()})
}

func (h *AuthHandler) Refresh(c *gin.Context) {
	h.setNoStore(c)
	raw, err := c.Cookie(auth.CookieRefresh)
	if err != nil || strings.TrimSpace(raw) == "" {
		h.clearSessionCookies(c)
		WriteError(c, http.StatusUnauthorized, CodeUnauthenticated, "Phiên đăng nhập đã hết hạn. Vui lòng đăng nhập lại.")
		return
	}
	res, err := h.svc.Refresh(c.Request.Context(), raw)
	if err != nil {
		h.clearSessionCookies(c)
		h.writeAuthError(c, err)
		return
	}
	h.setSessionCookies(c, res)
	c.JSON(http.StatusOK, gin.H{"user": res.User.View()})
}

func (h *AuthHandler) Logout(c *gin.Context) {
	h.setNoStore(c)
	p, ok := auth.PrincipalFromGin(c)
	if !ok {
		WriteError(c, http.StatusUnauthorized, CodeUnauthenticated, "Bạn cần đăng nhập để tiếp tục.")
		return
	}
	if err := h.svc.Logout(c.Request.Context(), p.PhienID); err != nil {
		h.writeAuthError(c, err)
		return
	}
	h.clearSessionCookies(c)
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

type forgotPasswordRequest struct {
	Email string `json:"email"`
}

func (h *AuthHandler) ForgotPassword(c *gin.Context) {
	h.setNoStore(c)
	var req forgotPasswordRequest
	if !bindJSON(c, &req) {
		return
	}
	if !h.allowKey(c, h.forgotEmail, "email:"+strings.ToLower(strings.TrimSpace(req.Email))) {
		return
	}
	if err := h.svc.ForgotPassword(c.Request.Context(), req.Email); err != nil {
		h.writeAuthError(c, err)
		return
	}
	c.JSON(http.StatusAccepted, gin.H{"message": forgotPasswordMessage})
}

type tokenRequest struct {
	Token string `json:"token"`
}

func (h *AuthHandler) VerifyEmail(c *gin.Context) {
	h.setNoStore(c)
	var req tokenRequest
	if !bindJSON(c, &req) {
		return
	}
	if err := h.svc.VerifyEmail(c.Request.Context(), req.Token); err != nil {
		h.writeAuthError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

type resetPasswordRequest struct {
	Token       string `json:"token"`
	NewPassword string `json:"newPassword"`
}

func (h *AuthHandler) ResetPassword(c *gin.Context) {
	h.setNoStore(c)
	var req resetPasswordRequest
	if !bindJSON(c, &req) {
		return
	}
	if err := h.svc.ResetPassword(c.Request.Context(), req.Token, req.NewPassword); err != nil {
		h.writeAuthError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (h *AuthHandler) ResendVerification(c *gin.Context) {
	h.setNoStore(c)
	user, ok := h.currentUser(c)
	if !ok {
		return
	}
	if !h.allowKey(c, h.resendAccount, "user:"+user.ID.Hex()) {
		return
	}
	if err := h.svc.ResendVerification(c.Request.Context(), user.ID); err != nil {
		h.writeAuthError(c, err)
		return
	}
	c.JSON(http.StatusAccepted, gin.H{"status": "ok"})
}

func (h *AuthHandler) GoogleStart(c *gin.Context) {
	h.setNoStore(c)
	if h.google == nil {
		c.Redirect(http.StatusFound, "/dang-nhap?error=google_unavailable")
		return
	}
	authURL, cookieValue, err := h.google.StartAuth(c.Query("returnTo"))
	if err != nil {
		h.logger.Error("không tạo được URL Google OAuth", "error", err, "requestId", GetRequestID(c))
		c.Redirect(http.StatusFound, "/dang-nhap?error=google_unavailable")
		return
	}
	http.SetCookie(c.Writer, auth.NewOAuthStateCookie(cookieValue, h.secure))
	c.Redirect(http.StatusFound, authURL)
}

func (h *AuthHandler) googleErrorRedirect(c *gin.Context, code string) {
	http.SetCookie(c.Writer, auth.ClearOAuthStateCookie(h.secure))
	c.Redirect(http.StatusFound, "/dang-nhap?error="+code)
}

func (h *AuthHandler) GoogleCallback(c *gin.Context) {
	h.setNoStore(c)
	http.SetCookie(c.Writer, auth.ClearOAuthStateCookie(h.secure))
	if h.google == nil {
		c.Redirect(http.StatusFound, "/dang-nhap?error=google_unavailable")
		return
	}
	state := c.Query("state")
	stateCookie, _ := c.Cookie(auth.CookieOAuthState)
	if errParam := strings.TrimSpace(c.Query("error")); errParam != "" {
		if _, err := h.google.ValidateState(stateCookie, state); err != nil {
			c.Redirect(http.StatusFound, "/dang-nhap?error=google_state")
			return
		}
		if errParam == "access_denied" {
			c.Redirect(http.StatusFound, "/dang-nhap?error=google_cancelled")
			return
		}
		c.Redirect(http.StatusFound, "/dang-nhap?error=google_failed")
		return
	}
	profile, returnTo, err := h.google.HandleCallback(c.Request.Context(), c.Query("code"), state, stateCookie)
	if err != nil {
		switch {
		case errors.Is(err, auth.ErrOAuthStateInvalid):
			c.Redirect(http.StatusFound, "/dang-nhap?error=google_state")
		case errors.Is(err, auth.ErrGoogleEmailUnverified):
			c.Redirect(http.StatusFound, "/dang-nhap?error=google_unverified")
		case errors.Is(err, auth.ErrGoogleUnavailable):
			c.Redirect(http.StatusFound, "/dang-nhap?error=google_unavailable")
		default:
			h.logger.Warn("Google callback thất bại", "error", err, "requestId", GetRequestID(c))
			c.Redirect(http.StatusFound, "/dang-nhap?error=google_failed")
		}
		return
	}
	res, err := h.svc.ResolveGoogleUser(c.Request.Context(), profile)
	if err != nil {
		switch {
		case errors.Is(err, auth.ErrGoogleConflict):
			c.Redirect(http.StatusFound, "/dang-nhap?error=google_conflict")
		case errors.Is(err, auth.ErrAccountLocked):
			c.Redirect(http.StatusFound, "/dang-nhap?error=account_locked")
		case errors.Is(err, auth.ErrGoogleEmailUnverified):
			c.Redirect(http.StatusFound, "/dang-nhap?error=google_unverified")
		default:
			h.logger.Error("không đăng nhập được bằng Google", "error", err, "requestId", GetRequestID(c))
			c.Redirect(http.StatusFound, "/dang-nhap?error=google_failed")
		}
		return
	}
	h.setSessionCookies(c, res)
	if strings.TrimSpace(returnTo) == "" {
		returnTo = "/"
	}
	c.Redirect(http.StatusFound, returnTo)
}
