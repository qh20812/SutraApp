package config

import (
	"fmt"
	"log/slog"
	"net/mail"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// MaskedValue là giá trị thay thế cho bí mật khi log/redacted.
const MaskedValue = "***"

// Config gom toàn bộ cấu hình runtime đọc từ biến môi trường.
type Config struct {
	SiteAddress    string
	CaddyTLSIssuer string
	AllowedOrigins []string
	AppBaseURL     string
	Port           int

	MongoURI      string
	MongoDatabase string

	MeiliURL       string
	MeiliMasterKey string
	MeiliIndex     string

	JWTSecret       string
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration
	TrustedProxies  string
	CookieSecure    bool

	MailerDriver string
	SMTPHost     string
	SMTPPort     int
	SMTPUsername string
	SMTPPassword string
	SMTPFrom     string
	SMTPTLSMode  string
	SMTPTimeout  time.Duration

	GoogleClientID     string
	GoogleClientSecret string
	GoogleRedirectURL  string

	StorageDriver string
	UploadDir     string
	MaxCoverBytes int64

	SeedAdminEmail    string
	SeedAdminPassword string
	SeedSampleContent bool

	RateLimitEnabled bool
	AIProvider       string
}

// LoadFromEnv nạp cấu hình từ biến môi trường thật của tiến trình.
func LoadFromEnv() (Config, error) {
	return Load(os.Getenv)
}

// Load đọc và kiểm tra cấu hình từ hàm getenv (cho phép inject trong test).
func Load(getenv func(string) string) (Config, error) {
	get := func(key, def string) string {
		if v := getenv(key); v != "" {
			return v
		}
		return def
	}

	var cfg Config

	cfg.SiteAddress = get("SITE_ADDRESS", "localhost")
	cfg.CaddyTLSIssuer = get("CADDY_TLS_ISSUER", "internal")
	cfg.AllowedOrigins = splitList(get("ALLOWED_ORIGINS", "https://"+cfg.SiteAddress))
	cfg.AppBaseURL = strings.TrimSpace(getenv("APP_BASE_URL"))
	if cfg.AppBaseURL == "" {
		return Config{}, fmt.Errorf("thiếu biến môi trường bắt buộc APP_BASE_URL")
	}
	if err := validateHTTPURL(cfg.AppBaseURL); err != nil {
		return Config{}, fmt.Errorf("APP_BASE_URL không hợp lệ: %w", err)
	}

	var err error
	cfg.Port, err = parseInt(getenv, "PORT", 8080, 1, 65535)
	if err != nil {
		return Config{}, err
	}

	cfg.MongoURI = strings.TrimSpace(getenv("MONGO_URI"))
	if cfg.MongoURI == "" {
		return Config{}, fmt.Errorf("thiếu biến môi trường bắt buộc MONGO_URI")
	}
	if !strings.HasPrefix(cfg.MongoURI, "mongodb://") && !strings.HasPrefix(cfg.MongoURI, "mongodb+srv://") {
		return Config{}, fmt.Errorf("MONGO_URI không hợp lệ: phải bắt đầu bằng mongodb:// hoặc mongodb+srv://")
	}
	cfg.MongoDatabase = get("MONGO_DATABASE", "sutraapp")

	cfg.MeiliURL = get("MEILI_URL", "http://meilisearch:7700")
	if err := validateHTTPURL(cfg.MeiliURL); err != nil {
		return Config{}, fmt.Errorf("MEILI_URL không hợp lệ: %w", err)
	}
	cfg.MeiliMasterKey = strings.TrimSpace(getenv("MEILI_MASTER_KEY"))
	if cfg.MeiliMasterKey == "" {
		return Config{}, fmt.Errorf("thiếu biến môi trường bắt buộc MEILI_MASTER_KEY")
	}
	if len(cfg.MeiliMasterKey) < 16 {
		return Config{}, fmt.Errorf("MEILI_MASTER_KEY quá ngắn (cần ít nhất 16 ký tự)")
	}
	cfg.MeiliIndex = get("MEILI_INDEX", "sutraapp")

	cfg.JWTSecret = getenv("JWT_SECRET")
	if cfg.JWTSecret == "" {
		return Config{}, fmt.Errorf("thiếu biến môi trường bắt buộc JWT_SECRET")
	}
	if len(cfg.JWTSecret) < 32 {
		return Config{}, fmt.Errorf("JWT_SECRET quá ngắn (cần ít nhất 32 byte)")
	}
	cfg.AccessTokenTTL, err = parseDuration(getenv, "ACCESS_TOKEN_TTL", 15*time.Minute)
	if err != nil {
		return Config{}, err
	}
	cfg.RefreshTokenTTL, err = parseDuration(getenv, "REFRESH_TOKEN_TTL", 30*24*time.Hour)
	if err != nil {
		return Config{}, err
	}
	cfg.TrustedProxies = get("TRUSTED_PROXIES", "172.16.0.0/12")
	cfg.CookieSecure, err = parseBool(getenv, "COOKIE_SECURE", true)
	if err != nil {
		return Config{}, err
	}

	cfg.MailerDriver = strings.ToLower(get("MAILER_DRIVER", "smtp"))
	if cfg.MailerDriver != "smtp" {
		return Config{}, fmt.Errorf("MAILER_DRIVER không hợp lệ (chỉ hỗ trợ smtp)")
	}
	if cfg.MailerDriver == "smtp" {
		cfg.SMTPHost = strings.TrimSpace(getenv("SMTP_HOST"))
		if cfg.SMTPHost == "" {
			return Config{}, fmt.Errorf("thiếu biến môi trường bắt buộc SMTP_HOST")
		}
		cfg.SMTPPort, err = parseInt(getenv, "SMTP_PORT", 1025, 1, 65535)
		if err != nil {
			return Config{}, err
		}
		cfg.SMTPUsername = getenv("SMTP_USERNAME")
		cfg.SMTPPassword = getenv("SMTP_PASSWORD")
		cfg.SMTPFrom = strings.TrimSpace(getenv("SMTP_FROM"))
		if cfg.SMTPFrom == "" {
			return Config{}, fmt.Errorf("thiếu biến môi trường bắt buộc SMTP_FROM")
		}
		if strings.ContainsAny(cfg.SMTPFrom, "\r\n") {
			return Config{}, fmt.Errorf("SMTP_FROM không được chứa ký tự xuống dòng")
		}
		if _, err := mail.ParseAddress(cfg.SMTPFrom); err != nil {
			return Config{}, fmt.Errorf("SMTP_FROM không phải địa chỉ email hợp lệ")
		}
		cfg.SMTPTLSMode = strings.ToLower(get("SMTP_TLS_MODE", "none"))
		switch cfg.SMTPTLSMode {
		case "none", "starttls", "tls":
		default:
			return Config{}, fmt.Errorf("SMTP_TLS_MODE không hợp lệ (none|starttls|tls)")
		}
		cfg.SMTPTimeout, err = parseDuration(getenv, "SMTP_TIMEOUT", 10*time.Second)
		if err != nil {
			return Config{}, err
		}
	}

	cfg.GoogleClientID = getenv("GOOGLE_CLIENT_ID")
	cfg.GoogleClientSecret = getenv("GOOGLE_CLIENT_SECRET")
	cfg.GoogleRedirectURL = getenv("GOOGLE_REDIRECT_URL")

	cfg.StorageDriver = strings.ToLower(get("STORAGE_DRIVER", "local"))
	if cfg.StorageDriver != "local" {
		return Config{}, fmt.Errorf("STORAGE_DRIVER không hợp lệ (MVP chỉ hỗ trợ local)")
	}
	cfg.UploadDir = get("UPLOAD_DIR", "/data/uploads")
	maxCover, err := parsePositiveInt64(getenv, "MAX_COVER_BYTES", 5242880)
	if err != nil {
		return Config{}, err
	}
	cfg.MaxCoverBytes = maxCover

	cfg.SeedAdminEmail = strings.ToLower(strings.TrimSpace(getenv("SEED_ADMIN_EMAIL")))
	cfg.SeedAdminPassword = getenv("SEED_ADMIN_PASSWORD")
	cfg.SeedSampleContent, err = parseBool(getenv, "SEED_SAMPLE_CONTENT", false)
	if err != nil {
		return Config{}, err
	}
	if cfg.SeedSampleContent {
		if cfg.SeedAdminEmail == "" {
			return Config{}, fmt.Errorf("SEED_ADMIN_EMAIL bắt buộc khi SEED_SAMPLE_CONTENT=true")
		}
		if _, err := mail.ParseAddress(cfg.SeedAdminEmail); err != nil {
			return Config{}, fmt.Errorf("SEED_ADMIN_EMAIL không hợp lệ")
		}
		if cfg.SeedAdminPassword == "" {
			return Config{}, fmt.Errorf("SEED_ADMIN_PASSWORD bắt buộc khi SEED_SAMPLE_CONTENT=true")
		}
	}

	cfg.RateLimitEnabled, err = parseBool(getenv, "RATE_LIMIT_ENABLED", true)
	if err != nil {
		return Config{}, err
	}

	cfg.AIProvider = strings.ToLower(get("AI_PROVIDER", "mock"))
	if cfg.AIProvider != "mock" {
		return Config{}, fmt.Errorf("AI_PROVIDER không hợp lệ (MVP chỉ chấp nhận mock; Hỏi SutraApp thuộc giai đoạn 2)")
	}

	return cfg, nil
}

func (c Config) Redacted() map[string]string {
	return map[string]string{
		"SITE_ADDRESS":         c.SiteAddress,
		"CADDY_TLS_ISSUER":     c.CaddyTLSIssuer,
		"ALLOWED_ORIGINS":      strings.Join(c.AllowedOrigins, ","),
		"APP_BASE_URL":         c.AppBaseURL,
		"PORT":                 strconv.Itoa(c.Port),
		"MONGO_URI":            MaskedValue,
		"MONGO_DATABASE":       c.MongoDatabase,
		"MEILI_URL":            c.MeiliURL,
		"MEILI_MASTER_KEY":     MaskedValue,
		"MEILI_INDEX":          c.MeiliIndex,
		"JWT_SECRET":           MaskedValue,
		"ACCESS_TOKEN_TTL":     c.AccessTokenTTL.String(),
		"REFRESH_TOKEN_TTL":    c.RefreshTokenTTL.String(),
		"TRUSTED_PROXIES":      c.TrustedProxies,
		"COOKIE_SECURE":        strconv.FormatBool(c.CookieSecure),
		"MAILER_DRIVER":        c.MailerDriver,
		"SMTP_HOST":            c.SMTPHost,
		"SMTP_PORT":            strconv.Itoa(c.SMTPPort),
		"SMTP_USERNAME":        c.SMTPUsername,
		"SMTP_PASSWORD":        MaskedValue,
		"SMTP_FROM":            c.SMTPFrom,
		"SMTP_TLS_MODE":        c.SMTPTLSMode,
		"SMTP_TIMEOUT":         c.SMTPTimeout.String(),
		"GOOGLE_CLIENT_ID":     c.GoogleClientID,
		"GOOGLE_CLIENT_SECRET": MaskedValue,
		"GOOGLE_REDIRECT_URL":  c.GoogleRedirectURL,
		"STORAGE_DRIVER":       c.StorageDriver,
		"UPLOAD_DIR":           c.UploadDir,
		"MAX_COVER_BYTES":      strconv.FormatInt(c.MaxCoverBytes, 10),
		"SEED_ADMIN_EMAIL":     c.SeedAdminEmail,
		"SEED_ADMIN_PASSWORD":  MaskedValue,
		"SEED_SAMPLE_CONTENT":  strconv.FormatBool(c.SeedSampleContent),
		"RATE_LIMIT_ENABLED":   strconv.FormatBool(c.RateLimitEnabled),
		"AI_PROVIDER":          c.AIProvider,
	}
}

// LogValue cho phép slog log cấu hình mà không lộ bí mật.
func (c Config) LogValue() slog.Value {
	m := c.Redacted()
	attrs := make([]slog.Attr, 0, len(m))
	for k, v := range m {
		attrs = append(attrs, slog.String(k, v))
	}
	return slog.GroupValue(attrs...)
}

func splitList(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func validateHTTPURL(raw string) error {
	u, err := url.ParseRequestURI(raw)
	if err != nil {
		return fmt.Errorf("định dạng URL sai")
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("scheme phải là http hoặc https")
	}
	if u.Host == "" {
		return fmt.Errorf("thiếu host")
	}
	return nil
}

func parseInt(getenv func(string) string, key string, def, min, max int) (int, error) {
	raw := strings.TrimSpace(getenv(key))
	if raw == "" {
		return def, nil
	}
	v, err := strconv.Atoi(raw)
	if err != nil || v < min || v > max {
		return 0, fmt.Errorf("%s phải là số nguyên trong khoảng %d..%d", key, min, max)
	}
	return v, nil
}

func parsePositiveInt64(getenv func(string) string, key string, def int64) (int64, error) {
	raw := strings.TrimSpace(getenv(key))
	if raw == "" {
		return def, nil
	}
	v, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || v <= 0 {
		return 0, fmt.Errorf("%s phải là số nguyên dương", key)
	}
	return v, nil
}

func parseBool(getenv func(string) string, key string, def bool) (bool, error) {
	raw := strings.TrimSpace(getenv(key))
	if raw == "" {
		return def, nil
	}
	v, err := strconv.ParseBool(raw)
	if err != nil {
		return false, fmt.Errorf("%s phải là true hoặc false", key)
	}
	return v, nil
}

func parseDuration(getenv func(string) string, key string, def time.Duration) (time.Duration, error) {
	raw := strings.TrimSpace(getenv(key))
	if raw == "" {
		return def, nil
	}
	d, err := time.ParseDuration(raw)
	if err != nil || d <= 0 {
		return 0, fmt.Errorf("%s phải là duration dương (ví dụ 15m, 720h)", key)
	}
	return d, nil
}
