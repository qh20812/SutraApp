package auth

import (
	"context"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
)

const (
	VaiTroAdmin = "admin"
	VaiTroUser  = "user"
)

// Principal là danh tính đã xác thực được gắn vào request (tạm thời do guard placeholder
// hoặc thật từ phiên ở US6).
type Principal struct {
	NguoiDungID bson.ObjectID
	PhienID     bson.ObjectID
	VaiTro      string
	BiKhoa      bool
}

func (p Principal) hopLe() bool {
	if p.NguoiDungID.IsZero() || p.PhienID.IsZero() {
		return false
	}
	return p.VaiTro == VaiTroAdmin || p.VaiTro == VaiTroUser
}

type principalContextKey struct{}

func WithPrincipal(ctx context.Context, p Principal) context.Context {
	return context.WithValue(ctx, principalContextKey{}, p)
}

func PrincipalFromContext(ctx context.Context) (Principal, bool) {
	if ctx == nil {
		return Principal{}, false
	}
	p, ok := ctx.Value(principalContextKey{}).(Principal)
	return p, ok
}

func SetPrincipal(c *gin.Context, p Principal) {
	if c == nil || c.Request == nil {
		return
	}
	c.Request = c.Request.WithContext(WithPrincipal(c.Request.Context(), p))
}

func PrincipalFromGin(c *gin.Context) (Principal, bool) {
	if c == nil || c.Request == nil {
		return Principal{}, false
	}
	return PrincipalFromContext(c.Request.Context())
}

type userContextKey struct{}

// WithNguoiDung gắn Người dùng đã xác thực vào context request (guard thật từ cookie).
func WithNguoiDung(ctx context.Context, u NguoiDung) context.Context {
	return context.WithValue(ctx, userContextKey{}, u)
}

func NguoiDungFromContext(ctx context.Context) (NguoiDung, bool) {
	if ctx == nil {
		return NguoiDung{}, false
	}
	u, ok := ctx.Value(userContextKey{}).(NguoiDung)
	return u, ok
}

func NguoiDungFromGin(c *gin.Context) (NguoiDung, bool) {
	if c == nil || c.Request == nil {
		return NguoiDung{}, false
	}
	return NguoiDungFromContext(c.Request.Context())
}

func SetNguoiDung(c *gin.Context, u NguoiDung) {
	if c == nil || c.Request == nil {
		return
	}
	c.Request = c.Request.WithContext(WithNguoiDung(c.Request.Context(), u))
}
