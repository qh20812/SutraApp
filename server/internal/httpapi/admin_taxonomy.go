package httpapi

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"sutraapp/server/internal/content"
	"sutraapp/server/internal/database"
	"sutraapp/server/internal/outbox"
)

// AdminTaxonomyHandler xử lý API quản trị Chủ đề và Tag.
type AdminTaxonomyHandler struct {
	chuDeSvc *content.ChuDeService
	tagSvc   *content.TagService
	logger   *slog.Logger
}

func NewAdminTaxonomyHandler(db *database.DB, q *outbox.Queue, logger ...*slog.Logger) *AdminTaxonomyHandler {
	l := slog.Default()
	if len(logger) > 0 && logger[0] != nil {
		l = logger[0]
	}
	return &AdminTaxonomyHandler{
		chuDeSvc: content.NewChuDeService(db, q),
		tagSvc:   content.NewTagService(db, q),
		logger:   l,
	}
}

func (h *AdminTaxonomyHandler) RegisterRoutes(admin *gin.RouterGroup) {
	admin.GET("/chu-de", h.ListChuDe)
	admin.POST("/chu-de", h.CreateChuDe)
	admin.PUT("/chu-de/:id", h.UpdateChuDe)
	admin.DELETE("/chu-de/:id", h.DeleteChuDe)

	admin.GET("/tag", h.ListTag)
	admin.POST("/tag", h.CreateTag)
	admin.PUT("/tag/:id", h.UpdateTag)
	admin.DELETE("/tag/:id", h.DeleteTag)
}

type chuDeWriteRequest struct {
	Ten   string `json:"ten"`
	Slug  string `json:"slug"`
	ThuTu int    `json:"thuTu"`
}

type tagWriteRequest struct {
	Ten  string `json:"ten"`
	Slug string `json:"slug"`
}

func (h *AdminTaxonomyHandler) ListChuDe(c *gin.Context) {
	items, err := h.chuDeSvc.List(c.Request.Context())
	if err != nil {
		writeAdminContentError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *AdminTaxonomyHandler) CreateChuDe(c *gin.Context) {
	var req chuDeWriteRequest
	if !bindJSON(c, &req) {
		return
	}
	cd, err := h.chuDeSvc.Create(c.Request.Context(), content.ChuDeInput{Ten: req.Ten, Slug: req.Slug, ThuTu: req.ThuTu})
	if err != nil {
		writeAdminContentError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusCreated, cd)
}

func (h *AdminTaxonomyHandler) UpdateChuDe(c *gin.Context) {
	id, ok := parsePathID(c)
	if !ok {
		return
	}
	var req chuDeWriteRequest
	if !bindJSON(c, &req) {
		return
	}
	cd, err := h.chuDeSvc.Update(c.Request.Context(), id, content.ChuDeInput{Ten: req.Ten, Slug: req.Slug, ThuTu: req.ThuTu})
	if err != nil {
		writeAdminContentError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, cd)
}

func (h *AdminTaxonomyHandler) DeleteChuDe(c *gin.Context) {
	id, ok := parsePathID(c)
	if !ok {
		return
	}
	if err := h.chuDeSvc.Delete(c.Request.Context(), id); err != nil {
		writeAdminContentError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (h *AdminTaxonomyHandler) ListTag(c *gin.Context) {
	items, err := h.tagSvc.List(c.Request.Context())
	if err != nil {
		writeAdminContentError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *AdminTaxonomyHandler) CreateTag(c *gin.Context) {
	var req tagWriteRequest
	if !bindJSON(c, &req) {
		return
	}
	tag, err := h.tagSvc.Create(c.Request.Context(), content.TagInput{Ten: req.Ten, Slug: req.Slug})
	if err != nil {
		writeAdminContentError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusCreated, tag)
}

func (h *AdminTaxonomyHandler) UpdateTag(c *gin.Context) {
	id, ok := parsePathID(c)
	if !ok {
		return
	}
	var req tagWriteRequest
	if !bindJSON(c, &req) {
		return
	}
	tag, err := h.tagSvc.Update(c.Request.Context(), id, content.TagInput{Ten: req.Ten, Slug: req.Slug})
	if err != nil {
		writeAdminContentError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, tag)
}

func (h *AdminTaxonomyHandler) DeleteTag(c *gin.Context) {
	id, ok := parsePathID(c)
	if !ok {
		return
	}
	if err := h.tagSvc.Delete(c.Request.Context(), id); err != nil {
		writeAdminContentError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}
