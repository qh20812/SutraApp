package httpapi

import (
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"

	"sutraapp/server/internal/auth"
	"sutraapp/server/internal/content"
	"sutraapp/server/internal/database"
)

// PublicKinhHandler phục vụ API đọc Kinh công khai (chỉ nội dung Xuất bản).
type PublicKinhHandler struct {
	svc     *content.PublicKinhService
	authSvc *auth.AuthService
	logger  *slog.Logger
}

func NewPublicKinhHandler(db *database.DB, authSvc *auth.AuthService, logger ...*slog.Logger) *PublicKinhHandler {
	l := slog.Default()
	if len(logger) > 0 && logger[0] != nil {
		l = logger[0]
	}
	return &PublicKinhHandler{svc: content.NewPublicKinhService(db), authSvc: authSvc, logger: l}
}

func (h *PublicKinhHandler) RegisterRoutes(v1 *gin.RouterGroup) {
	v1.GET("/bo", h.ListBo)
	v1.GET("/bo/:slug", h.GetBo)
	v1.GET("/kinh", h.ListKinh)
	v1.GET("/kinh/:slug", h.GetKinh)
	v1.GET("/kinh/:slug/:mucSlug", h.GetKinhMucCon)
}

func (h *PublicKinhHandler) writePublicError(c *gin.Context, err error, notFoundMsg string) {
	var ve *content.ValidationError
	if errors.As(err, &ve) {
		writeAdminContentError(c, err, h.logger)
		return
	}
	if errors.Is(err, content.ErrNotFound) {
		WriteError(c, http.StatusNotFound, CodeNotFound, notFoundMsg)
		return
	}
	h.logger.Error("lỗi API đọc công khai", "error", err, "requestId", GetRequestID(c))
	WriteError(c, http.StatusInternalServerError, CodeInternalError, "Đã xảy ra lỗi hệ thống. Vui lòng thử lại sau.")
}

func (h *PublicKinhHandler) ListBo(c *gin.Context) {
	items, err := h.svc.ListBo(c.Request.Context(), c.Query("hePhai"))
	if err != nil {
		h.writePublicError(c, err, "Không tìm thấy Bộ.")
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *PublicKinhHandler) GetBo(c *gin.Context) {
	page, err := queryInt(c, "page", 1)
	if err != nil {
		writeAdminContentError(c, err, h.logger)
		return
	}
	pageSize, err := queryInt(c, "pageSize", 20)
	if err != nil {
		writeAdminContentError(c, err, h.logger)
		return
	}
	detail, err := h.svc.BoDetail(c.Request.Context(), c.Param("slug"), content.PublicBoDetailFilter{
		Tag: c.Query("tag"), Page: page, PageSize: pageSize,
	})
	if err != nil {
		h.writePublicError(c, err, "Không tìm thấy Bộ.")
		return
	}
	c.JSON(http.StatusOK, detail)
}

func (h *PublicKinhHandler) ListKinh(c *gin.Context) {
	page, err := queryInt(c, "page", 1)
	if err != nil {
		writeAdminContentError(c, err, h.logger)
		return
	}
	pageSize, err := queryInt(c, "pageSize", 20)
	if err != nil {
		writeAdminContentError(c, err, h.logger)
		return
	}
	list, err := h.svc.ListKinh(c.Request.Context(), content.PublicKinhFilter{
		HePhai: c.Query("hePhai"), Bo: c.Query("bo"), Tag: c.Query("tag"), Page: page, PageSize: pageSize,
	})
	if err != nil {
		h.writePublicError(c, err, "Không tìm thấy Kinh.")
		return
	}
	c.JSON(http.StatusOK, list)
}

func (h *PublicKinhHandler) GetKinh(c *gin.Context) {
	h.reader(c, "")
}

func (h *PublicKinhHandler) GetKinhMucCon(c *gin.Context) {
	h.reader(c, c.Param("mucSlug"))
}

func (h *PublicKinhHandler) reader(c *gin.Context, mucSlug string) {
	var userID *bson.ObjectID
	if h.authSvc != nil {
		if raw, err := c.Cookie(auth.CookieAccess); err == nil && strings.TrimSpace(raw) != "" {
			if user, _, aerr := h.authSvc.Authenticate(c.Request.Context(), raw); aerr == nil {
				id := user.ID
				userID = &id
			}
		}
	}
	reader, redirectSlug, err := h.svc.Reader(c.Request.Context(), c.Param("slug"), mucSlug, userID)
	if err != nil {
		h.writePublicError(c, err, "Không tìm thấy Kinh hoặc nội dung chưa được xuất bản.")
		return
	}
	if redirectSlug != "" {
		loc := "/api/v1/kinh/" + url.PathEscape(redirectSlug)
		if mucSlug != "" {
			loc += "/" + url.PathEscape(mucSlug)
		}
		c.Header("Location", loc)
		WriteError(c, http.StatusMovedPermanently, "MOVED_PERMANENTLY", "Nội dung đã được chuyển sang địa chỉ mới.")
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, reader)
}
