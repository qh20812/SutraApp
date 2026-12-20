package app

import (
	"fmt"
	"log/slog"

	"github.com/gin-gonic/gin"

	"sutraapp/server/internal/auth"
	"sutraapp/server/internal/database"
	"sutraapp/server/internal/httpapi"
	"sutraapp/server/internal/outbox"
	"sutraapp/server/internal/storage"
)

// Deps là các phụ thuộc nền cho router HTTP.
type Deps struct {
	DB             *database.DB
	Queue          *outbox.Queue
	AllowedOrigins []string
	TrustedProxies string
	Logger         *slog.Logger
	Storage        storage.Storage
}

type routerConfig struct {
	principalMiddleware gin.HandlerFunc
}

type RouterOption func(*routerConfig)

// WithPrincipalMiddleware chèn middleware gắn Principal (dùng cho test hoặc thay thế khi có auth thật).
func WithPrincipalMiddleware(mw gin.HandlerFunc) RouterOption {
	return func(cfg *routerConfig) {
		cfg.principalMiddleware = mw
	}
}

// NewRouter dựng Gin engine /api/v1 với middleware bảo mật, health và các route admin Phase 3.
func NewRouter(deps Deps, opts ...RouterOption) (*gin.Engine, error) {
	if deps.DB == nil {
		return nil, fmt.Errorf("app: thiếu DB")
	}
	logger := deps.Logger
	if logger == nil {
		logger = slog.Default()
	}
	var cfg routerConfig
	for _, opt := range opts {
		opt(&cfg)
	}

	r := gin.New()
	r.Use(
		httpapi.RequestIDMiddleware(),
		httpapi.RecoveryMiddleware(logger),
		httpapi.LoggerMiddleware(logger),
		httpapi.SecurityHeaders(),
	)
	if err := httpapi.ConfigureTrustedProxies(r, deps.TrustedProxies); err != nil {
		return nil, err
	}
	allowed := deps.AllowedOrigins
	if len(allowed) == 0 {
		allowed = []string{"https://localhost"}
	}
	r.Use(httpapi.OriginCSRF(allowed))
	if cfg.principalMiddleware != nil {
		r.Use(cfg.principalMiddleware)
	}

	v1 := r.Group("/api/v1")
	httpapi.RegisterHealthRoutes(v1)

	admin := v1.Group("/admin")
	admin.Use(auth.RequireAdmin())
	httpapi.NewAdminContentHandler(deps.DB, deps.Queue, logger).RegisterRoutes(admin)
	httpapi.NewAdminTaxonomyHandler(deps.DB, deps.Queue, logger).RegisterRoutes(admin)
	httpapi.NewAdminTruyenHandler(deps.DB, deps.Queue, logger).RegisterRoutes(admin)
	httpapi.NewAdminThanChuHandler(deps.DB, deps.Queue, logger).RegisterRoutes(admin)
	httpapi.NewAdminUploadHandler(deps.Storage, logger).RegisterRoutes(admin)

	return r, nil
}
