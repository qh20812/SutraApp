package httpapi

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// RegisterHealthRoutes gắn /healthz và /readyz vào nhóm /api/v1.
func RegisterHealthRoutes(v1 *gin.RouterGroup) {
	v1.GET("/healthz", healthz)
	v1.GET("/readyz", readyz)
}

// NewRouter dựng Gin engine tối thiểu cho walking skeleton.
func NewRouter() *gin.Engine {
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())

	v1 := router.Group("/api/v1")
	RegisterHealthRoutes(v1)

	return router
}

func healthz(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func readyz(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}
