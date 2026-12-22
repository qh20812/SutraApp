package httpapi

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"sutraapp/server/internal/database"
	"sutraapp/server/internal/users"
)

// AdminOverviewHandler xử lý API Tổng quan số liệu nội dung và Người dùng.
type AdminOverviewHandler struct {
	svc    *users.Service
	logger *slog.Logger
}

func NewAdminOverviewHandler(db *database.DB, logger ...*slog.Logger) *AdminOverviewHandler {
	l := slog.Default()
	if len(logger) > 0 && logger[0] != nil {
		l = logger[0]
	}
	return &AdminOverviewHandler{svc: users.NewService(db), logger: l}
}

func (h *AdminOverviewHandler) RegisterRoutes(admin *gin.RouterGroup) {
	admin.GET("/tong-quan", h.GetOverview)
}

func (h *AdminOverviewHandler) GetOverview(c *gin.Context) {
	ov, err := h.svc.GetOverview(c.Request.Context())
	if err != nil {
		h.logger.Error("lỗi lấy tổng quan", "error", err, "requestId", GetRequestID(c))
		WriteError(c, http.StatusInternalServerError, CodeInternalError, "Đã xảy ra lỗi hệ thống. Vui lòng thử lại sau.")
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, ov)
}
