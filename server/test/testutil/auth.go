package testutil

import (
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"

	"sutraapp/server/internal/auth"
)

// InjectPrincipal gắn Principal giả lập vào request context cho handler test (chỉ dùng test).
func InjectPrincipal(p auth.Principal) gin.HandlerFunc {
	return func(c *gin.Context) {
		auth.SetPrincipal(c, p)
		c.Next()
	}
}

func adminPrincipal() auth.Principal {
	return auth.Principal{
		NguoiDungID: bson.NewObjectID(),
		PhienID:     bson.NewObjectID(),
		VaiTro:      auth.VaiTroAdmin,
	}
}

// AdminPrincipal trả principal Admin giả lập.
func AdminPrincipal() auth.Principal { return adminPrincipal() }

// UserPrincipal trả principal Người dùng thường giả lập.
func UserPrincipal() auth.Principal {
	return auth.Principal{
		NguoiDungID: bson.NewObjectID(),
		PhienID:     bson.NewObjectID(),
		VaiTro:      auth.VaiTroUser,
	}
}
