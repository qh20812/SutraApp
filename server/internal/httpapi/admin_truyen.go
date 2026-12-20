package httpapi

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"sutraapp/server/internal/content"
	"sutraapp/server/internal/database"
	"sutraapp/server/internal/outbox"
)

// AdminTruyenHandler xử lý API quản trị Truyện và Đoạn của Truyện.
type AdminTruyenHandler struct {
	svc    *content.TruyenService
	logger *slog.Logger
}

func NewAdminTruyenHandler(db *database.DB, q *outbox.Queue, logger ...*slog.Logger) *AdminTruyenHandler {
	l := slog.Default()
	if len(logger) > 0 && logger[0] != nil {
		l = logger[0]
	}
	return &AdminTruyenHandler{svc: content.NewTruyenService(db, q), logger: l}
}

func (h *AdminTruyenHandler) RegisterRoutes(admin *gin.RouterGroup) {
	admin.GET("/truyen", h.ListTruyen)
	admin.POST("/truyen", h.CreateTruyen)
	admin.GET("/truyen/:id", h.GetTruyen)
	admin.PUT("/truyen/:id", h.UpdateTruyen)
	admin.DELETE("/truyen/:id", h.DeleteTruyen)
}

type truyenWriteRequest struct {
	Ten           string             `json:"ten"`
	Slug          string             `json:"slug"`
	NguonTrichDan string             `json:"nguonTrichDan"`
	ChuDe         []string           `json:"chuDe"`
	AnhBia        string             `json:"anhBia"`
	TrangThai     string             `json:"trangThai"`
	ThuTu         int                `json:"thuTu"`
	PhienBan      int                `json:"phienBan"`
	Doan          []doanWriteRequest `json:"doan"`
}

func buildTruyenInput(req truyenWriteRequest) content.TruyenInput {
	doans := make([]content.DoanInput, 0, len(req.Doan))
	for _, d := range req.Doan {
		doans = append(doans, content.DoanInput{ID: d.ID, NoiDung: d.NoiDung})
	}
	return content.TruyenInput{
		Ten:           req.Ten,
		Slug:          req.Slug,
		NguonTrichDan: req.NguonTrichDan,
		ChuDe:         req.ChuDe,
		AnhBia:        req.AnhBia,
		TrangThai:     req.TrangThai,
		ThuTu:         req.ThuTu,
		PhienBan:      req.PhienBan,
		Doan:          doans,
	}
}

func (h *AdminTruyenHandler) ListTruyen(c *gin.Context) {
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
	items, total, err := h.svc.List(c.Request.Context(), content.TruyenListFilter{
		Q:         c.Query("q"),
		ChuDe:     c.Query("chuDe"),
		TrangThai: c.Query("trangThai"),
		Page:      page,
		PageSize:  pageSize,
	})
	if err != nil {
		writeAdminContentError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items, "total": total, "page": page, "pageSize": pageSize})
}

func (h *AdminTruyenHandler) CreateTruyen(c *gin.Context) {
	var req truyenWriteRequest
	if !bindJSON(c, &req) {
		return
	}
	detail, err := h.svc.Create(c.Request.Context(), buildTruyenInput(req))
	if err != nil {
		writeAdminContentError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusCreated, detail)
}

func (h *AdminTruyenHandler) GetTruyen(c *gin.Context) {
	id, ok := parsePathID(c)
	if !ok {
		return
	}
	detail, err := h.svc.GetDetail(c.Request.Context(), id)
	if err != nil {
		writeAdminContentError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, detail)
}

func (h *AdminTruyenHandler) UpdateTruyen(c *gin.Context) {
	id, ok := parsePathID(c)
	if !ok {
		return
	}
	var req truyenWriteRequest
	if !bindJSON(c, &req) {
		return
	}
	detail, err := h.svc.Update(c.Request.Context(), id, buildTruyenInput(req))
	if err != nil {
		writeAdminContentError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, detail)
}

func (h *AdminTruyenHandler) DeleteTruyen(c *gin.Context) {
	id, ok := parsePathID(c)
	if !ok {
		return
	}
	if err := h.svc.Delete(c.Request.Context(), id); err != nil {
		writeAdminContentError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}
