package app

import (
	"context"
	"fmt"
	"log/slog"
	"time"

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

	// Auth: nếu AuthService nil sẽ dựng từ AuthSecret + AccessTokenTTL (mặc định dev/test).
	AuthSecret       string
	AccessTokenTTL   time.Duration
	AuthService      *auth.AuthService
	GoogleOAuth      *auth.GoogleOAuth
	CookieSecure     *bool
	RateLimitEnabled *bool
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

	authSvc := deps.AuthService
	if authSvc == nil {
		secret := []byte(deps.AuthSecret)
		if len(secret) < 32 {
			secret = []byte("sutraapp-local-dev-jwt-secret-change-me-32")
		}
		ttl := deps.AccessTokenTTL
		if ttl <= 0 {
			ttl = auth.DefaultAccessTTL
		}
		issuer, err := auth.NewTokenIssuer(auth.TokenIssuerConfig{
			Secret:   secret,
			Issuer:   "sutraapp",
			Audience: "sutraapp-web",
			TTL:      ttl,
		})
		if err != nil {
			return nil, err
		}
		authSvc = auth.NewAuthService(deps.DB, issuer, deps.Queue)
		idxCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		err = authSvc.EnsureIndexes(idxCtx)
		cancel()
		if err != nil {
			return nil, err
		}
	}
	cookieSecure := true
	if deps.CookieSecure != nil {
		cookieSecure = *deps.CookieSecure
	}
	rateEnabled := true
	if deps.RateLimitEnabled != nil {
		rateEnabled = *deps.RateLimitEnabled
	}
	httpapi.NewAuthHandler(authSvc, deps.GoogleOAuth, cookieSecure, rateEnabled, logger).RegisterRoutes(v1)

	httpapi.RegisterHealthRoutes(v1)
	httpapi.NewPublicKinhHandler(deps.DB, authSvc, logger).RegisterRoutes(v1)
	httpapi.NewPublicTruyenThanChuHandler(deps.DB, logger).RegisterRoutes(v1)

	admin := v1.Group("/admin")
	admin.Use(auth.RequireAdminWith(authSvc))
	httpapi.NewAdminContentHandler(deps.DB, deps.Queue, logger).RegisterRoutes(admin)
	httpapi.NewAdminTaxonomyHandler(deps.DB, deps.Queue, logger).RegisterRoutes(admin)
	httpapi.NewAdminTruyenHandler(deps.DB, deps.Queue, logger).RegisterRoutes(admin)
	httpapi.NewAdminThanChuHandler(deps.DB, deps.Queue, logger).RegisterRoutes(admin)
	httpapi.NewAdminUploadHandler(deps.Storage, logger).RegisterRoutes(admin)
	httpapi.NewAdminImportHandler(deps.DB, deps.Queue, logger).RegisterRoutes(admin)
	httpapi.NewAdminUsersHandler(deps.DB, logger).RegisterRoutes(admin)
	httpapi.NewAdminOverviewHandler(deps.DB, logger).RegisterRoutes(admin)

	return r, nil
}
