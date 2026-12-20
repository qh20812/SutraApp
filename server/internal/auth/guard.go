package auth

import (
	"net/http"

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

// RequireAuth là guard default-deny tạm thời: chỉ cho qua khi request đã có Principal hợp lệ
// (test inject qua helper; US6 sẽ thay bằng xác thực phiên thật).
func RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		p, ok := PrincipalFromGin(c)
		if !ok || !p.hopLe() {
			abortAuthError(c, http.StatusUnauthorized, "UNAUTHENTICATED", "Bạn cần đăng nhập để tiếp tục.")
			return
		}
		if p.BiKhoa {
			abortAuthError(c, http.StatusForbidden, "ACCOUNT_LOCKED", "Tài khoản của bạn đã bị tạm khoá. Vui lòng liên hệ Admin.")
			return
		}
		c.Next()
	}
}

// RequireAdmin yêu cầu đã xác thực và vai trò Admin.
func RequireAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		p, ok := PrincipalFromGin(c)
		if !ok || !p.hopLe() {
			abortAuthError(c, http.StatusUnauthorized, "UNAUTHENTICATED", "Bạn cần đăng nhập để tiếp tục.")
			return
		}
		if p.BiKhoa {
			abortAuthError(c, http.StatusForbidden, "ACCOUNT_LOCKED", "Tài khoản của bạn đã bị tạm khoá. Vui lòng liên hệ Admin.")
			return
		}
		if p.VaiTro != VaiTroAdmin {
			abortAuthError(c, http.StatusForbidden, "FORBIDDEN", "Bạn không có quyền truy cập chức năng này.")
			return
		}
		c.Next()
	}
}
