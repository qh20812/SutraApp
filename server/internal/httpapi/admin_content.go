package httpapi

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"

	"sutraapp/server/internal/content"
	"sutraapp/server/internal/database"
	"sutraapp/server/internal/outbox"
)

// AdminContentHandler xử lý API quản trị Bộ, Nhóm kinh và Kinh.
type AdminContentHandler struct {
	boSvc   *content.BoService
	nhomSvc *content.NhomKinhService
	kinhSvc *content.KinhService
	logger  *slog.Logger
}

func NewAdminContentHandler(db *database.DB, q *outbox.Queue, logger ...*slog.Logger) *AdminContentHandler {
	l := slog.Default()
	if len(logger) > 0 && logger[0] != nil {
		l = logger[0]
	}
	return &AdminContentHandler{
		boSvc:   content.NewBoService(db),
		nhomSvc: content.NewNhomKinhService(db),
		kinhSvc: content.NewKinhService(db, q),
		logger:  l,
	}
}

// RegisterRoutes gắn các route /bo, /nhom-kinh, /kinh vào nhóm admin đã có guard.
func (h *AdminContentHandler) RegisterRoutes(admin *gin.RouterGroup) {
	admin.GET("/bo", h.ListBo)
	admin.POST("/bo", h.CreateBo)
	admin.GET("/bo/:id", h.GetBo)
	admin.PUT("/bo/:id", h.UpdateBo)
	admin.DELETE("/bo/:id", h.DeleteBo)

	admin.GET("/nhom-kinh", h.ListNhomKinh)
	admin.POST("/nhom-kinh", h.CreateNhomKinh)
	admin.PUT("/nhom-kinh/:id", h.UpdateNhomKinh)
	admin.DELETE("/nhom-kinh/:id", h.DeleteNhomKinh)

	admin.GET("/kinh", h.ListKinh)
	admin.POST("/kinh", h.CreateKinh)
	admin.GET("/kinh/:id", h.GetKinh)
	admin.PUT("/kinh/:id", h.UpdateKinh)
	admin.DELETE("/kinh/:id", h.DeleteKinh)
}

func contentErrorDetails(err error) (int, string, string, []FieldError, bool) {
	var ve *content.ValidationError
	if errors.As(err, &ve) {
		details := make([]FieldError, len(ve.Fields))
		for i, f := range ve.Fields {
			details[i] = FieldError{Field: f.Field, Code: f.Code, Message: f.Message}
		}
		return http.StatusBadRequest, CodeValidationError, "Dữ liệu không hợp lệ.", details, true
	}
	switch {
	case errors.Is(err, content.ErrSlugTaken):
		return http.StatusConflict, CodeSlugTaken, "Slug đã được sử dụng.", nil, true
	case errors.Is(err, content.ErrConflict):
		return http.StatusConflict, CodeConflict, "Dữ liệu đã bị thay đổi đồng thời. Vui lòng tải lại.", nil, true
	case errors.Is(err, content.ErrInUse):
		return http.StatusConflict, CodeInUse, "Nội dung đang được tham chiếu, không thể xoá.", nil, true
	case errors.Is(err, content.ErrContentTooLarge), errors.Is(err, content.ErrLimitExceeded):
		return http.StatusUnprocessableEntity, CodeContentLimit, "Nội dung vượt giới hạn cho phép.", nil, true
	case errors.Is(err, content.ErrNotFound):
		return http.StatusNotFound, CodeNotFound, "Không tìm thấy nội dung.", nil, true
	}
	return 0, "", "", nil, false
}

func writeAdminContentError(c *gin.Context, err error, logger *slog.Logger) {
	if logger == nil {
		logger = slog.Default()
	}
	status, code, msg, details, ok := contentErrorDetails(err)
	if !ok {
		logger.Error("lỗi xử lý admin content", "error", err, "requestId", GetRequestID(c))
		WriteError(c, http.StatusInternalServerError, CodeInternalError, "Đã xảy ra lỗi hệ thống. Vui lòng thử lại sau.")
		return
	}
	if len(details) > 0 {
		WriteError(c, status, code, msg, details)
		return
	}
	WriteError(c, status, code, msg)
}

func (h *AdminContentHandler) writeError(c *gin.Context, err error) {
	writeAdminContentError(c, err, h.logger)
}

func bindJSON(c *gin.Context, dst any) bool {
	if err := c.ShouldBindJSON(dst); err != nil {
		WriteError(c, http.StatusBadRequest, CodeValidationError, "Dữ liệu không hợp lệ.")
		return false
	}
	return true
}

func parsePathID(c *gin.Context) (bson.ObjectID, bool) {
	id, err := bson.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		WriteError(c, http.StatusBadRequest, CodeValidationError, "Dữ liệu không hợp lệ.", []FieldError{
			{Field: "id", Code: "INVALID_ID", Message: "ID không hợp lệ."},
		})
		return bson.NilObjectID, false
	}
	return id, true
}

func parseObjectIDField(raw, field string) (bson.ObjectID, error) {
	id, err := bson.ObjectIDFromHex(strings.TrimSpace(raw))
	if err != nil {
		return bson.NilObjectID, &content.ValidationError{Fields: []content.FieldError{
			{Field: field, Code: "INVALID_ID", Message: "ID không hợp lệ."},
		}}
	}
	return id, nil
}

func parseOptionalObjectID(raw *string, field string) (*bson.ObjectID, error) {
	if raw == nil || strings.TrimSpace(*raw) == "" {
		return nil, nil
	}
	id, err := parseObjectIDField(*raw, field)
	if err != nil {
		return nil, err
	}
	return &id, nil
}

// ---------- Bộ ----------

type boWriteRequest struct {
	Ten         string `json:"ten"`
	Slug        string `json:"slug"`
	HePhai      string `json:"hePhai"`
	MauTrinhBay string `json:"mauTrinhBay"`
	ThuTu       int    `json:"thuTu"`
}

func (h *AdminContentHandler) ListBo(c *gin.Context) {
	items, err := h.boSvc.List(c.Request.Context())
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *AdminContentHandler) CreateBo(c *gin.Context) {
	var req boWriteRequest
	if !bindJSON(c, &req) {
		return
	}
	bo, err := h.boSvc.Create(c.Request.Context(), content.BoInput{
		Ten: req.Ten, Slug: req.Slug, HePhai: req.HePhai, MauTrinhBay: req.MauTrinhBay, ThuTu: req.ThuTu,
	})
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, bo)
}

func (h *AdminContentHandler) GetBo(c *gin.Context) {
	id, ok := parsePathID(c)
	if !ok {
		return
	}
	bo, err := h.boSvc.Get(c.Request.Context(), id)
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, bo)
}

func (h *AdminContentHandler) UpdateBo(c *gin.Context) {
	id, ok := parsePathID(c)
	if !ok {
		return
	}
	var req boWriteRequest
	if !bindJSON(c, &req) {
		return
	}
	bo, err := h.boSvc.Update(c.Request.Context(), id, content.BoInput{
		Ten: req.Ten, Slug: req.Slug, HePhai: req.HePhai, MauTrinhBay: req.MauTrinhBay, ThuTu: req.ThuTu,
	})
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, bo)
}

func (h *AdminContentHandler) DeleteBo(c *gin.Context) {
	id, ok := parsePathID(c)
	if !ok {
		return
	}
	if err := h.boSvc.Delete(c.Request.Context(), id); err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// ---------- Nhóm kinh ----------

type nhomKinhWriteRequest struct {
	BoID  string  `json:"boId"`
	ChaID *string `json:"chaId"`
	Ten   string  `json:"ten"`
	Slug  string  `json:"slug"`
	ThuTu int     `json:"thuTu"`
}

func (h *AdminContentHandler) ListNhomKinh(c *gin.Context) {
	raw := strings.TrimSpace(c.Query("boId"))
	if raw == "" {
		WriteError(c, http.StatusBadRequest, CodeValidationError, "Dữ liệu không hợp lệ.", []FieldError{
			{Field: "boId", Code: "REQUIRED", Message: "Thiếu boId."},
		})
		return
	}
	boID, err := parseObjectIDField(raw, "boId")
	if err != nil {
		h.writeError(c, err)
		return
	}
	tree, err := h.nhomSvc.Tree(c.Request.Context(), boID)
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": tree})
}

func (h *AdminContentHandler) buildNhomInput(req nhomKinhWriteRequest) (content.NhomKinhInput, error) {
	boID, err := parseObjectIDField(req.BoID, "boId")
	if err != nil {
		return content.NhomKinhInput{}, err
	}
	chaID, err := parseOptionalObjectID(req.ChaID, "chaId")
	if err != nil {
		return content.NhomKinhInput{}, err
	}
	return content.NhomKinhInput{BoID: boID, ChaID: chaID, Ten: req.Ten, Slug: req.Slug, ThuTu: req.ThuTu}, nil
}

func (h *AdminContentHandler) CreateNhomKinh(c *gin.Context) {
	var req nhomKinhWriteRequest
	if !bindJSON(c, &req) {
		return
	}
	in, err := h.buildNhomInput(req)
	if err != nil {
		h.writeError(c, err)
		return
	}
	nk, err := h.nhomSvc.Create(c.Request.Context(), in)
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, nk)
}

func (h *AdminContentHandler) UpdateNhomKinh(c *gin.Context) {
	id, ok := parsePathID(c)
	if !ok {
		return
	}
	var req nhomKinhWriteRequest
	if !bindJSON(c, &req) {
		return
	}
	in, err := h.buildNhomInput(req)
	if err != nil {
		h.writeError(c, err)
		return
	}
	nk, err := h.nhomSvc.Update(c.Request.Context(), id, in)
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, nk)
}

func (h *AdminContentHandler) DeleteNhomKinh(c *gin.Context) {
	id, ok := parsePathID(c)
	if !ok {
		return
	}
	if err := h.nhomSvc.Delete(c.Request.Context(), id); err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// ---------- Kinh ----------

type doanWriteRequest struct {
	ID      string `json:"id"`
	NoiDung string `json:"noiDung"`
}

type mucConWriteRequest struct {
	ID        string             `json:"id"`
	Loai      string             `json:"loai"`
	Ten       string             `json:"ten"`
	NhanGhiDe string             `json:"nhanGhiDe"`
	Slug      string             `json:"slug"`
	ThuTu     int                `json:"thuTu"`
	Doan      []doanWriteRequest `json:"doan"`
}

type kinhWriteRequest struct {
	Ten        string               `json:"ten"`
	Slug       string               `json:"slug"`
	BoID       string               `json:"boId"`
	NhomKinhID *string              `json:"nhomKinhId"`
	NhanSoKinh string               `json:"nhanSoKinh"`
	AnhBia     string               `json:"anhBia"`
	TagIDs     []string             `json:"tagIds"`
	TrangThai  string               `json:"trangThai"`
	ThuTu      int                  `json:"thuTu"`
	PhienBan   int                  `json:"phienBan"`
	MucCons    []mucConWriteRequest `json:"mucCons"`
}

func (h *AdminContentHandler) buildKinhInput(req kinhWriteRequest) (content.KinhInput, error) {
	boID, err := parseObjectIDField(req.BoID, "boId")
	if err != nil {
		return content.KinhInput{}, err
	}
	nhomID, err := parseOptionalObjectID(req.NhomKinhID, "nhomKinhId")
	if err != nil {
		return content.KinhInput{}, err
	}
	tagIDs := make([]bson.ObjectID, 0, len(req.TagIDs))
	for i, raw := range req.TagIDs {
		id, err := parseObjectIDField(raw, fmt.Sprintf("tagIds[%d]", i))
		if err != nil {
			return content.KinhInput{}, err
		}
		tagIDs = append(tagIDs, id)
	}
	mucCons := make([]content.MucConInput, 0, len(req.MucCons))
	for i, mcReq := range req.MucCons {
		prefix := fmt.Sprintf("mucCons[%d]", i)
		var mcID bson.ObjectID
		if strings.TrimSpace(mcReq.ID) != "" {
			mcID, err = parseObjectIDField(mcReq.ID, prefix+".id")
			if err != nil {
				return content.KinhInput{}, err
			}
		}
		doans := make([]content.DoanInput, 0, len(mcReq.Doan))
		for j, dReq := range mcReq.Doan {
			_ = j
			doans = append(doans, content.DoanInput{ID: strings.TrimSpace(dReq.ID), NoiDung: dReq.NoiDung})
		}
		mucCons = append(mucCons, content.MucConInput{
			ID:        mcID,
			Loai:      mcReq.Loai,
			Ten:       mcReq.Ten,
			NhanGhiDe: mcReq.NhanGhiDe,
			Slug:      mcReq.Slug,
			ThuTu:     mcReq.ThuTu,
			Doan:      doans,
		})
	}
	return content.KinhInput{
		Ten:        req.Ten,
		Slug:       req.Slug,
		BoID:       boID,
		NhomKinhID: nhomID,
		NhanSoKinh: req.NhanSoKinh,
		AnhBia:     req.AnhBia,
		TagIDs:     tagIDs,
		TrangThai:  req.TrangThai,
		ThuTu:      req.ThuTu,
		PhienBan:   req.PhienBan,
		MucCons:    mucCons,
	}, nil
}

func queryInt(c *gin.Context, key string, def int) (int, error) {
	raw := strings.TrimSpace(c.Query(key))
	if raw == "" {
		return def, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 {
		return 0, &content.ValidationError{Fields: []content.FieldError{
			{Field: key, Code: "INVALID_NUMBER", Message: key + " phải là số nguyên dương."},
		}}
	}
	return n, nil
}

func (h *AdminContentHandler) ListKinh(c *gin.Context) {
	page, err := queryInt(c, "page", 1)
	if err != nil {
		h.writeError(c, err)
		return
	}
	pageSize, err := queryInt(c, "pageSize", 20)
	if err != nil {
		h.writeError(c, err)
		return
	}
	items, total, err := h.kinhSvc.List(c.Request.Context(), content.KinhListFilter{
		Q:         c.Query("q"),
		HePhai:    c.Query("hePhai"),
		Bo:        c.Query("bo"),
		TrangThai: c.Query("trangThai"),
		Tag:       c.Query("tag"),
		Page:      page,
		PageSize:  pageSize,
	})
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"items":    items,
		"total":    total,
		"page":     page,
		"pageSize": pageSize,
	})
}

func (h *AdminContentHandler) CreateKinh(c *gin.Context) {
	var req kinhWriteRequest
	if !bindJSON(c, &req) {
		return
	}
	in, err := h.buildKinhInput(req)
	if err != nil {
		h.writeError(c, err)
		return
	}
	detail, err := h.kinhSvc.Create(c.Request.Context(), in)
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, detail)
}

func (h *AdminContentHandler) GetKinh(c *gin.Context) {
	id, ok := parsePathID(c)
	if !ok {
		return
	}
	detail, err := h.kinhSvc.GetDetail(c.Request.Context(), id)
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, detail)
}

func (h *AdminContentHandler) UpdateKinh(c *gin.Context) {
	id, ok := parsePathID(c)
	if !ok {
		return
	}
	var req kinhWriteRequest
	if !bindJSON(c, &req) {
		return
	}
	in, err := h.buildKinhInput(req)
	if err != nil {
		h.writeError(c, err)
		return
	}
	detail, err := h.kinhSvc.Update(c.Request.Context(), id, in)
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, detail)
}

func (h *AdminContentHandler) DeleteKinh(c *gin.Context) {
	id, ok := parsePathID(c)
	if !ok {
		return
	}
	if err := h.kinhSvc.Delete(c.Request.Context(), id); err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}
