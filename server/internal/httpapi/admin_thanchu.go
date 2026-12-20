package httpapi

import (
	"fmt"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"

	"sutraapp/server/internal/content"
	"sutraapp/server/internal/database"
	"sutraapp/server/internal/outbox"
)

// AdminThanChuHandler xử lý API quản trị Thần chú.
type AdminThanChuHandler struct {
	svc    *content.ThanChuService
	logger *slog.Logger
}

func NewAdminThanChuHandler(db *database.DB, q *outbox.Queue, logger ...*slog.Logger) *AdminThanChuHandler {
	l := slog.Default()
	if len(logger) > 0 && logger[0] != nil {
		l = logger[0]
	}
	return &AdminThanChuHandler{svc: content.NewThanChuService(db, q), logger: l}
}

func (h *AdminThanChuHandler) RegisterRoutes(admin *gin.RouterGroup) {
	admin.GET("/than-chu", h.ListThanChu)
	admin.POST("/than-chu", h.CreateThanChu)
	admin.GET("/than-chu/:id", h.GetThanChu)
	admin.PUT("/than-chu/:id", h.UpdateThanChu)
	admin.DELETE("/than-chu/:id", h.DeleteThanChu)
}

type thanChuWriteRequest struct {
	Ten            string   `json:"ten"`
	Slug           string   `json:"slug"`
	LoaiChu        string   `json:"loaiChu"`
	LoiChu         string   `json:"loiChu"`
	YNghiaCongDung string   `json:"yNghiaCongDung"`
	CachTung       string   `json:"cachTung"`
	SoLanGoiY      int      `json:"soLanGoiY"`
	Nguon          string   `json:"nguon"`
	KinhLienQuanID *string  `json:"kinhLienQuanId"`
	TagIDs         []string `json:"tagIds"`
	AnhBia         string   `json:"anhBia"`
	TrangThai      string   `json:"trangThai"`
	ThuTu          int      `json:"thuTu"`
	PhienBan       int      `json:"phienBan"`
}

func buildThanChuInput(req thanChuWriteRequest) (content.ThanChuInput, error) {
	kinhID, err := parseOptionalObjectID(req.KinhLienQuanID, "kinhLienQuanId")
	if err != nil {
		return content.ThanChuInput{}, err
	}
	tagIDs := make([]bson.ObjectID, 0, len(req.TagIDs))
	for i, raw := range req.TagIDs {
		id, err := parseObjectIDField(raw, fmt.Sprintf("tagIds[%d]", i))
		if err != nil {
			return content.ThanChuInput{}, err
		}
		tagIDs = append(tagIDs, id)
	}
	return content.ThanChuInput{
		Ten:            req.Ten,
		Slug:           req.Slug,
		LoaiChu:        req.LoaiChu,
		LoiChu:         req.LoiChu,
		YNghiaCongDung: req.YNghiaCongDung,
		CachTung:       req.CachTung,
		SoLanGoiY:      req.SoLanGoiY,
		Nguon:          req.Nguon,
		KinhLienQuanID: kinhID,
		TagIDs:         tagIDs,
		AnhBia:         req.AnhBia,
		TrangThai:      req.TrangThai,
		ThuTu:          req.ThuTu,
		PhienBan:       req.PhienBan,
	}, nil
}

func (h *AdminThanChuHandler) ListThanChu(c *gin.Context) {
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
	items, total, err := h.svc.List(c.Request.Context(), content.ThanChuListFilter{
		Q:         c.Query("q"),
		LoaiChu:   c.Query("loaiChu"),
		Tag:       c.Query("tag"),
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

func (h *AdminThanChuHandler) CreateThanChu(c *gin.Context) {
	var req thanChuWriteRequest
	if !bindJSON(c, &req) {
		return
	}
	in, err := buildThanChuInput(req)
	if err != nil {
		writeAdminContentError(c, err, h.logger)
		return
	}
	detail, err := h.svc.Create(c.Request.Context(), in)
	if err != nil {
		writeAdminContentError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusCreated, detail)
}

func (h *AdminThanChuHandler) GetThanChu(c *gin.Context) {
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

func (h *AdminThanChuHandler) UpdateThanChu(c *gin.Context) {
	id, ok := parsePathID(c)
	if !ok {
		return
	}
	var req thanChuWriteRequest
	if !bindJSON(c, &req) {
		return
	}
	in, err := buildThanChuInput(req)
	if err != nil {
		writeAdminContentError(c, err, h.logger)
		return
	}
	detail, err := h.svc.Update(c.Request.Context(), id, in)
	if err != nil {
		writeAdminContentError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, detail)
}

func (h *AdminThanChuHandler) DeleteThanChu(c *gin.Context) {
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
