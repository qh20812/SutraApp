package httpapi

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"sutraapp/server/internal/storage"
)

// AdminUploadHandler xử lý upload ảnh bìa qua Storage + pipeline chuẩn hoá ảnh.
type AdminUploadHandler struct {
	storage  storage.Storage
	maxBytes int64
	logger   *slog.Logger
}

func NewAdminUploadHandler(st storage.Storage, logger ...*slog.Logger) *AdminUploadHandler {
	l := slog.Default()
	if len(logger) > 0 && logger[0] != nil {
		l = logger[0]
	}
	return &AdminUploadHandler{storage: st, maxBytes: storage.MaxCoverBytes, logger: l}
}

func (h *AdminUploadHandler) RegisterRoutes(admin *gin.RouterGroup) {
	admin.POST("/uploads/anh-bia", h.UploadAnhBia)
}

func (h *AdminUploadHandler) UploadAnhBia(c *gin.Context) {
	if h.storage == nil {
		WriteError(c, http.StatusServiceUnavailable, CodeServiceUnavailable, "Tính năng lưu ảnh chưa được cấu hình.")
		return
	}
	maxBytes := h.maxBytes
	if maxBytes <= 0 {
		maxBytes = storage.MaxCoverBytes
	}
	// Giới hạn toàn bộ body multipart (dung lượng ảnh + phần overhead) để chặn sớm.
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes+1<<20)
	header, err := c.FormFile("file")
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			WriteError(c, http.StatusRequestEntityTooLarge, CodePayloadTooLarge, "Ảnh vượt quá dung lượng cho phép (tối đa 5 MB).")
			return
		}
		WriteError(c, http.StatusBadRequest, CodeValidationError, "Thiếu tệp ảnh hoặc yêu cầu không hợp lệ.")
		return
	}
	if header.Size > maxBytes {
		WriteError(c, http.StatusRequestEntityTooLarge, CodePayloadTooLarge, "Ảnh vượt quá dung lượng cho phép (tối đa 5 MB).")
		return
	}
	f, err := header.Open()
	if err != nil {
		WriteError(c, http.StatusBadRequest, CodeValidationError, "Không đọc được tệp ảnh.")
		return
	}
	defer f.Close()
	upload, err := storage.SaveCover(c.Request.Context(), h.storage, f, maxBytes)
	if err != nil {
		switch {
		case errors.Is(err, storage.ErrImageTooLarge):
			WriteError(c, http.StatusRequestEntityTooLarge, CodePayloadTooLarge, "Ảnh vượt quá dung lượng cho phép (tối đa 5 MB).")
		case errors.Is(err, storage.ErrImageTooSmall):
			WriteError(c, http.StatusBadRequest, CodeValidationError, "Ảnh quá nhỏ; kích thước tối thiểu là 64×64.")
		case errors.Is(err, storage.ErrImageCorrupt):
			WriteError(c, http.StatusBadRequest, CodeValidationError, "Ảnh bị hỏng hoặc không đọc được.")
		case errors.Is(err, storage.ErrImageUnsupported):
			WriteError(c, http.StatusUnsupportedMediaType, CodeUnsupportedMedia, "Chỉ nhận ảnh JPEG, PNG hoặc WebP.")
		default:
			if h.logger != nil {
				h.logger.Error("lỗi lưu ảnh bìa", "error", err, "requestId", GetRequestID(c))
			}
			WriteError(c, http.StatusInternalServerError, CodeInternalError, "Đã xảy ra lỗi hệ thống. Vui lòng thử lại sau.")
		}
		return
	}
	c.JSON(http.StatusCreated, gin.H{
		"url":    upload.URL,
		"width":  upload.Width,
		"height": upload.Height,
	})
}
