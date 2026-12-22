package httpapi

import (
	"errors"
	"log/slog"
	"net/http"
	"net/url"

	"github.com/gin-gonic/gin"

	"sutraapp/server/internal/content"
	"sutraapp/server/internal/database"
)

// PublicTruyenThanChuHandler phục vụ API chi tiết Truyện và Thần chú công khai.
type PublicTruyenThanChuHandler struct {
	truyen  *content.PublicTruyenService
	thanChu *content.PublicThanChuService
	logger  *slog.Logger
}

func NewPublicTruyenThanChuHandler(db *database.DB, logger ...*slog.Logger) *PublicTruyenThanChuHandler {
	l := slog.Default()
	if len(logger) > 0 && logger[0] != nil {
		l = logger[0]
	}
	return &PublicTruyenThanChuHandler{
		truyen:  content.NewPublicTruyenService(db),
		thanChu: content.NewPublicThanChuService(db),
		logger:  l,
	}
}

func (h *PublicTruyenThanChuHandler) RegisterRoutes(v1 *gin.RouterGroup) {
	v1.GET("/truyen/:slug", h.GetTruyen)
	v1.GET("/than-chu/:slug", h.GetThanChu)
}

func (h *PublicTruyenThanChuHandler) writePublicError(c *gin.Context, err error, notFoundMsg string) {
	var ve *content.ValidationError
	if errors.As(err, &ve) {
		writeAdminContentError(c, err, h.logger)
		return
	}
	if errors.Is(err, content.ErrNotFound) {
		WriteError(c, http.StatusNotFound, CodeNotFound, notFoundMsg)
		return
	}
	h.logger.Error("lỗi API đọc Truyện/Thần chú công khai", "error", err, "requestId", GetRequestID(c))
	WriteError(c, http.StatusInternalServerError, CodeInternalError, "Đã xảy ra lỗi hệ thống. Vui lòng thử lại sau.")
}

func writeMovedPermanently(c *gin.Context, location string) {
	c.Header("Location", location)
	WriteError(c, http.StatusMovedPermanently, "MOVED_PERMANENTLY", "Nội dung đã được chuyển sang địa chỉ mới.")
}

func (h *PublicTruyenThanChuHandler) GetTruyen(c *gin.Context) {
	detail, redirectSlug, err := h.truyen.Detail(c.Request.Context(), c.Param("slug"))
	if err != nil {
		h.writePublicError(c, err, "Không tìm thấy Truyện hoặc nội dung chưa được xuất bản.")
		return
	}
	if redirectSlug != "" {
		writeMovedPermanently(c, "/api/v1/truyen/"+url.PathEscape(redirectSlug))
		return
	}
	c.JSON(http.StatusOK, detail)
}

func (h *PublicTruyenThanChuHandler) GetThanChu(c *gin.Context) {
	detail, redirectSlug, err := h.thanChu.Detail(c.Request.Context(), c.Param("slug"))
	if err != nil {
		h.writePublicError(c, err, "Không tìm thấy Thần chú hoặc nội dung chưa được xuất bản.")
		return
	}
	if redirectSlug != "" {
		writeMovedPermanently(c, "/api/v1/than-chu/"+url.PathEscape(redirectSlug))
		return
	}
	c.JSON(http.StatusOK, detail)
}
