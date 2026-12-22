package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"sutraapp/server/internal/database"
	"sutraapp/server/internal/importer"
	"sutraapp/server/internal/outbox"
)

// AdminImportHandler xử lý API xem trước và ghi import JSON/Markdown.
type AdminImportHandler struct {
	svc    *importer.Service
	logger *slog.Logger
}

func NewAdminImportHandler(db *database.DB, q *outbox.Queue, logger ...*slog.Logger) *AdminImportHandler {
	l := slog.Default()
	if len(logger) > 0 && logger[0] != nil {
		l = logger[0]
	}
	return &AdminImportHandler{svc: importer.NewService(db, q), logger: l}
}

// NewAdminImportHandlerWithService dựng handler với service sẵn (dùng test hook).
func NewAdminImportHandlerWithService(svc *importer.Service, logger ...*slog.Logger) *AdminImportHandler {
	l := slog.Default()
	if len(logger) > 0 && logger[0] != nil {
		l = logger[0]
	}
	return &AdminImportHandler{svc: svc, logger: l}
}

func (h *AdminImportHandler) RegisterRoutes(admin *gin.RouterGroup) {
	admin.POST("/import/preview", h.Preview)
	admin.POST("/import/commit", h.Commit)
}

func (h *AdminImportHandler) readImportRequest(c *gin.Context) ([]byte, string, bool) {
	ct := c.ContentType()
	if ct != "multipart/form-data" {
		WriteError(c, http.StatusUnsupportedMediaType, CodeUnsupportedMedia, "Yêu cầu phải dùng multipart/form-data.")
		return nil, "", false
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, importer.MaxFileBytes+2<<20)
	if err := c.Request.ParseMultipartForm(8 << 20); err != nil {
		var mbe *http.MaxBytesError
		if errors.As(err, &mbe) {
			WriteError(c, http.StatusRequestEntityTooLarge, CodePayloadTooLarge, "Tệp import vượt quá 5 MB.")
			return nil, "", false
		}
		WriteError(c, http.StatusBadRequest, CodeValidationError, "Dữ liệu multipart không hợp lệ.")
		return nil, "", false
	}
	if c.Request.MultipartForm != nil {
		defer c.Request.MultipartForm.RemoveAll()
	}
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		var mbe *http.MaxBytesError
		if errors.As(err, &mbe) {
			WriteError(c, http.StatusRequestEntityTooLarge, CodePayloadTooLarge, "Tệp import vượt quá 5 MB.")
			return nil, "", false
		}
		WriteError(c, http.StatusBadRequest, CodeValidationError, "Thiếu tệp import.", []FieldError{{
			Field: "file", Code: "REQUIRED", Message: "Thiếu tệp import.",
		}})
		return nil, "", false
	}
	defer file.Close()
	if header.Size > importer.MaxFileBytes {
		WriteError(c, http.StatusRequestEntityTooLarge, CodePayloadTooLarge, "Tệp import vượt quá 5 MB.")
		return nil, "", false
	}
	data, err := io.ReadAll(io.LimitReader(file, importer.MaxFileBytes+1))
	if err != nil {
		var mbe *http.MaxBytesError
		if errors.As(err, &mbe) {
			WriteError(c, http.StatusRequestEntityTooLarge, CodePayloadTooLarge, "Tệp import vượt quá 5 MB.")
			return nil, "", false
		}
		WriteError(c, http.StatusBadRequest, CodeValidationError, "Không đọc được tệp import.")
		return nil, "", false
	}
	if len(data) > importer.MaxFileBytes {
		WriteError(c, http.StatusRequestEntityTooLarge, CodePayloadTooLarge, "Tệp import vượt quá 5 MB.")
		return nil, "", false
	}
	return data, strings.TrimSpace(c.Request.FormValue("loaiNoiDung")), true
}

func (h *AdminImportHandler) Preview(c *gin.Context) {
	data, loai, ok := h.readImportRequest(c)
	if !ok {
		return
	}
	p, err := h.svc.Preview(c.Request.Context(), data, loai)
	if err != nil {
		h.writeInternal(c, "lỗi xem trước import", err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"preview": p})
}

func (h *AdminImportHandler) Commit(c *gin.Context) {
	data, loai, ok := h.readImportRequest(c)
	if !ok {
		return
	}
	resolutions, perr := parseResolutionsField(c.Request.FormValue("resolutions"))
	if perr != nil {
		WriteError(c, http.StatusBadRequest, CodeValidationError, "Dữ liệu resolutions không hợp lệ.", []FieldError{{
			Field: "resolutions", Code: "INVALID_JSON", Message: "resolutions phải là JSON hợp lệ.",
		}})
		return
	}
	expected, perr := parseExpectedVersionsField(c.Request.FormValue("expectedVersions"))
	if perr != nil {
		WriteError(c, http.StatusBadRequest, CodeValidationError, "Dữ liệu expectedVersions không hợp lệ.", []FieldError{{
			Field: "expectedVersions", Code: "INVALID_JSON", Message: "expectedVersions phải là JSON hợp lệ.",
		}})
		return
	}
	result, err := h.svc.Commit(c.Request.Context(), data, loai, resolutions, expected)
	if err != nil {
		h.writeImportError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

func parseResolutionsField(raw string) ([]importer.Resolution, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	switch raw[0] {
	case '[':
		var list []importer.Resolution
		if err := json.Unmarshal([]byte(raw), &list); err != nil {
			return nil, err
		}
		return list, nil
	case '{':
		var wrap struct {
			Resolutions []importer.Resolution `json:"resolutions"`
		}
		if err := json.Unmarshal([]byte(raw), &wrap); err != nil {
			return nil, err
		}
		return wrap.Resolutions, nil
	default:
		return nil, errors.New("resolutions phải là mảng hoặc đối tượng JSON")
	}
}

func parseExpectedVersionsField(raw string) ([]importer.ExpectedVersion, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	switch raw[0] {
	case '[':
		var list []importer.ExpectedVersion
		if err := json.Unmarshal([]byte(raw), &list); err != nil {
			return nil, err
		}
		return list, nil
	case '{':
		var wrap struct {
			ExpectedVersions []importer.ExpectedVersion `json:"expectedVersions"`
		}
		if err := json.Unmarshal([]byte(raw), &wrap); err != nil {
			return nil, err
		}
		return wrap.ExpectedVersions, nil
	default:
		return nil, errors.New("expectedVersions phải là mảng hoặc đối tượng JSON")
	}
}

func (h *AdminImportHandler) writeImportError(c *gin.Context, err error) {
	var ie *importer.ImportError
	if errors.As(err, &ie) {
		switch ie.Code {
		case importer.MaImportValidation:
			WriteError(c, http.StatusUnprocessableEntity, CodeImportValidation, "Tệp import còn lỗi chặn.", ie.Details)
			return
		case importer.MaImportConflict:
			WriteError(c, http.StatusConflict, CodeImportConflict, "Còn xung đột slug chưa được xử lý.", ie.Details)
			return
		case importer.MaImportStalePreview:
			WriteError(c, http.StatusConflict, CodeImportStalePreview, "Bản xem trước đã cũ, vui lòng xem trước lại.", ie.Details)
			return
		case importer.MaImportPartial:
			WriteError(c, http.StatusInternalServerError, CodeImportPartialFailed, "Ghi dữ liệu thất bại giữa chừng.", ie.Details)
			return
		}
	}
	h.writeInternal(c, "lỗi ghi import", err)
}

func (h *AdminImportHandler) writeInternal(c *gin.Context, msg string, err error) {
	if h.logger != nil {
		h.logger.Error(msg, "error", err, "requestId", GetRequestID(c))
	}
	WriteError(c, http.StatusInternalServerError, CodeInternalError, "Đã xảy ra lỗi hệ thống. Vui lòng thử lại sau.")
}
