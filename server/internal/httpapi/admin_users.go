package httpapi

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"sutraapp/server/internal/auth"
	"sutraapp/server/internal/content"
	"sutraapp/server/internal/database"
	"sutraapp/server/internal/users"
)

// AdminUsersHandler xử lý API quản trị Người dùng (danh sách, khoá/mở, đổi vai trò).
type AdminUsersHandler struct {
	svc    *users.Service
	logger *slog.Logger
}

func NewAdminUsersHandler(db *database.DB, logger ...*slog.Logger) *AdminUsersHandler {
	l := slog.Default()
	if len(logger) > 0 && logger[0] != nil {
		l = logger[0]
	}
	return &AdminUsersHandler{svc: users.NewService(db), logger: l}
}

func (h *AdminUsersHandler) RegisterRoutes(admin *gin.RouterGroup) {
	admin.GET("/nguoi-dung", h.List)
	admin.PATCH("/nguoi-dung/:id/khoa", h.SetLocked)
	admin.PATCH("/nguoi-dung/:id/vai-tro", h.SetRole)
}

func (h *AdminUsersHandler) List(c *gin.Context) {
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
	vaiTro := strings.TrimSpace(c.Query("vaiTro"))
	if vaiTro != "" && vaiTro != auth.VaiTroAdmin && vaiTro != auth.VaiTroUser {
		writeAdminContentError(c, &content.ValidationError{Fields: []content.FieldError{{
			Field: "vaiTro", Code: "INVALID_ENUM", Message: "vaiTro phải là admin hoặc user.",
		}}}, h.logger)
		return
	}
	var biKhoa *bool
	if raw := strings.TrimSpace(c.Query("biKhoa")); raw != "" {
		b, perr := strconv.ParseBool(raw)
		if perr != nil {
			writeAdminContentError(c, &content.ValidationError{Fields: []content.FieldError{{
				Field: "biKhoa", Code: "INVALID_TYPE", Message: "biKhoa phải là true hoặc false.",
			}}}, h.logger)
			return
		}
		biKhoa = &b
	}
	items, total, serr := h.svc.List(c.Request.Context(), users.ListFilter{
		Q: c.Query("q"), VaiTro: vaiTro, BiKhoa: biKhoa, Page: page, PageSize: pageSize,
	})
	if serr != nil {
		h.writeError(c, serr)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, gin.H{"items": items, "total": total, "page": page, "pageSize": pageSize})
}

func (h *AdminUsersHandler) SetLocked(c *gin.Context) {
	id, ok := parsePathID(c)
	if !ok {
		return
	}
	var req struct {
		BiKhoa *bool `json:"biKhoa"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		WriteError(c, http.StatusBadRequest, CodeValidationError, "Dữ liệu không hợp lệ.", []FieldError{{
			Field: "biKhoa", Code: "INVALID_TYPE", Message: "biKhoa phải là boolean.",
		}})
		return
	}
	if req.BiKhoa == nil {
		WriteError(c, http.StatusBadRequest, CodeValidationError, "Dữ liệu không hợp lệ.", []FieldError{{
			Field: "biKhoa", Code: "REQUIRED", Message: "Thiếu trường biKhoa.",
		}})
		return
	}
	user, err := h.svc.SetLocked(c.Request.Context(), id, *req.BiKhoa)
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, user)
}

func (h *AdminUsersHandler) SetRole(c *gin.Context) {
	id, ok := parsePathID(c)
	if !ok {
		return
	}
	var req struct {
		VaiTro string `json:"vaiTro"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		WriteError(c, http.StatusBadRequest, CodeValidationError, "Dữ liệu không hợp lệ.", []FieldError{{
			Field: "vaiTro", Code: "INVALID_TYPE", Message: "vaiTro phải là chuỗi.",
		}})
		return
	}
	vaiTro := strings.TrimSpace(req.VaiTro)
	if vaiTro == "" {
		WriteError(c, http.StatusBadRequest, CodeValidationError, "Dữ liệu không hợp lệ.", []FieldError{{
			Field: "vaiTro", Code: "REQUIRED", Message: "Thiếu trường vaiTro.",
		}})
		return
	}
	if vaiTro != auth.VaiTroAdmin && vaiTro != auth.VaiTroUser {
		WriteError(c, http.StatusBadRequest, CodeValidationError, "Dữ liệu không hợp lệ.", []FieldError{{
			Field: "vaiTro", Code: "INVALID_ENUM", Message: "vaiTro phải là admin hoặc user.",
		}})
		return
	}
	user, err := h.svc.SetRole(c.Request.Context(), id, vaiTro)
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, user)
}

func (h *AdminUsersHandler) writeError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, users.ErrNotFound):
		WriteError(c, http.StatusNotFound, CodeNotFound, "Không tìm thấy Người dùng.")
	case errors.Is(err, users.ErrLastAdminProtected):
		WriteError(c, http.StatusConflict, CodeLastAdminProtected, "Không thể khoá hoặc hạ quyền Admin hoạt động cuối cùng.")
	case errors.Is(err, users.ErrInvalidVaiTro):
		WriteError(c, http.StatusBadRequest, CodeValidationError, "Dữ liệu không hợp lệ.", []FieldError{{
			Field: "vaiTro", Code: "INVALID_ENUM", Message: "vaiTro phải là admin hoặc user.",
		}})
	default:
		h.logger.Error("lỗi xử lý admin người dùng", "error", err, "requestId", GetRequestID(c))
		WriteError(c, http.StatusInternalServerError, CodeInternalError, "Đã xảy ra lỗi hệ thống. Vui lòng thử lại sau.")
	}
}
