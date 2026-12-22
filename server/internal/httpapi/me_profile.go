package httpapi

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"sutraapp/server/internal/auth"
)

func (h *AuthHandler) Me(c *gin.Context) {
	h.setNoStore(c)
	user, ok := h.currentUser(c)
	if !ok {
		return
	}
	c.JSON(http.StatusOK, user.View())
}

type profileUpdateRequest struct {
	TenHienThi *string `json:"tenHienThi"`
	MuiGio     *string `json:"muiGio"`
}

func (h *AuthHandler) UpdateProfile(c *gin.Context) {
	h.setNoStore(c)
	p, ok := auth.PrincipalFromGin(c)
	if !ok {
		WriteError(c, http.StatusUnauthorized, CodeUnauthenticated, "Bạn cần đăng nhập để tiếp tục.")
		return
	}
	if !h.allowKey(c, h.sensitiveAcct, "profile:"+p.NguoiDungID.Hex()) {
		return
	}
	var req profileUpdateRequest
	if !bindJSON(c, &req) {
		return
	}
	user, err := h.svc.UpdateProfile(c.Request.Context(), p.NguoiDungID, auth.ProfileInput{
		TenHienThi: req.TenHienThi,
		MuiGio:     req.MuiGio,
	})
	if err != nil {
		h.writeAuthError(c, err)
		return
	}
	c.JSON(http.StatusOK, user.View())
}

type changePasswordRequest struct {
	CurrentPassword string `json:"currentPassword"`
	NewPassword     string `json:"newPassword"`
}

func (h *AuthHandler) ChangePassword(c *gin.Context) {
	h.setNoStore(c)
	p, ok := auth.PrincipalFromGin(c)
	if !ok {
		WriteError(c, http.StatusUnauthorized, CodeUnauthenticated, "Bạn cần đăng nhập để tiếp tục.")
		return
	}
	if !h.allowKey(c, h.sensitiveAcct, "password:"+p.NguoiDungID.Hex()) {
		return
	}
	var req changePasswordRequest
	if !bindJSON(c, &req) {
		return
	}
	if err := h.svc.ChangePassword(c.Request.Context(), p.NguoiDungID, p.PhienID, req.CurrentPassword, req.NewPassword); err != nil {
		h.writeAuthError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}
