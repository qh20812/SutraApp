package config_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"
	"time"

	"sutraapp/server/internal/config"
)

func validEnv() map[string]string {
	return map[string]string{
		"APP_BASE_URL":     "https://sutraapp.local",
		"MONGO_URI":        "mongodb://sutraapp:secret@mongodb:27017/sutraapp?replicaSet=rs0",
		"MEILI_MASTER_KEY": "meili-master-key-123456",
		"JWT_SECRET":       "jwt-secret-phai-dai-it-nhat-32-byte-abc",
		"SMTP_HOST":        "mailpit",
		"SMTP_FROM":        "SutraApp <no-reply@sutraapp.local>",
		"AI_PROVIDER":      "mock",
	}
}

func envLookup(env map[string]string) func(string) string {
	return func(key string) string { return env[key] }
}

func TestLoadDefaults(t *testing.T) {
	env := validEnv()

	cfg, err := config.Load(envLookup(env))
	if err != nil {
		t.Fatalf("Load() lỗi không mong đợi: %v", err)
	}

	if cfg.Port != 8080 {
		t.Errorf("Port = %d, muốn 8080", cfg.Port)
	}
	if cfg.MongoDatabase != "sutraapp" {
		t.Errorf("MongoDatabase = %q, muốn sutraapp", cfg.MongoDatabase)
	}
	if cfg.MeiliIndex != "sutraapp" {
		t.Errorf("MeiliIndex = %q, muốn sutraapp", cfg.MeiliIndex)
	}
	if cfg.AccessTokenTTL.String() != "15m0s" {
		t.Errorf("AccessTokenTTL = %s, muốn 15m", cfg.AccessTokenTTL)
	}
	if cfg.RefreshTokenTTL.String() != "720h0m0s" {
		t.Errorf("RefreshTokenTTL = %s, muốn 720h", cfg.RefreshTokenTTL)
	}
	if !cfg.CookieSecure {
		t.Error("CookieSecure mặc định phải true")
	}
	if !cfg.RateLimitEnabled {
		t.Error("RateLimitEnabled mặc định phải true")
	}
	if cfg.AIProvider != "mock" {
		t.Errorf("AIProvider = %q, muốn mock", cfg.AIProvider)
	}
	if cfg.UploadDir != "/data/uploads" {
		t.Errorf("UploadDir = %q, muốn /data/uploads", cfg.UploadDir)
	}
	if cfg.MaxCoverBytes != 5242880 {
		t.Errorf("MaxCoverBytes = %d, muốn 5242880", cfg.MaxCoverBytes)
	}
	if cfg.SMTPPort != 1025 || cfg.SMTPTimeout.String() != "10s" {
		t.Errorf("SMTP default = port %d timeout %s, muốn 1025/10s", cfg.SMTPPort, cfg.SMTPTimeout)
	}
	if cfg.TrustedProxies != "172.16.0.0/12" {
		t.Errorf("TrustedProxies = %q, muốn 172.16.0.0/12", cfg.TrustedProxies)
	}
	if len(cfg.AllowedOrigins) != 1 || cfg.AllowedOrigins[0] != "https://localhost" {
		t.Errorf("AllowedOrigins = %v, muốn [https://localhost]", cfg.AllowedOrigins)
	}
	if cfg.SeedSampleContent {
		t.Error("SeedSampleContent phải mặc định false")
	}
}

func TestLoadCustomValues(t *testing.T) {
	env := validEnv()
	env["PORT"] = "9090"
	env["ALLOWED_ORIGINS"] = " https://a.example , https://b.example "
	env["ACCESS_TOKEN_TTL"] = "10m"
	env["REFRESH_TOKEN_TTL"] = "24h"
	env["COOKIE_SECURE"] = "false"
	env["RATE_LIMIT_ENABLED"] = "false"
	env["SEED_SAMPLE_CONTENT"] = "true"
	env["SEED_ADMIN_EMAIL"] = "Admin@SutraApp.local"
	env["SEED_ADMIN_PASSWORD"] = "MatKhauAdmin123"
	env["MAX_COVER_BYTES"] = "1048576"
	env["TRUSTED_PROXIES"] = "10.0.0.0/8,172.16.0.0/12"
	env["SMTP_TLS_MODE"] = "starttls"
	env["SMTP_PORT"] = "587"
	env["SMTP_TIMEOUT"] = "5s"

	cfg, err := config.Load(envLookup(env))
	if err != nil {
		t.Fatalf("Load() lỗi không mong đợi: %v", err)
	}
	if cfg.Port != 9090 {
		t.Errorf("Port = %d, muốn 9090", cfg.Port)
	}
	if len(cfg.AllowedOrigins) != 2 || cfg.AllowedOrigins[0] != "https://a.example" || cfg.AllowedOrigins[1] != "https://b.example" {
		t.Errorf("AllowedOrigins = %v", cfg.AllowedOrigins)
	}
	if cfg.AccessTokenTTL.String() != "10m0s" || cfg.RefreshTokenTTL.String() != "24h0m0s" {
		t.Errorf("TTL = %s/%s", cfg.AccessTokenTTL, cfg.RefreshTokenTTL)
	}
	if cfg.CookieSecure || cfg.RateLimitEnabled {
		t.Error("CookieSecure/RateLimitEnabled phải đọc được false")
	}
	if !cfg.SeedSampleContent {
		t.Error("SeedSampleContent phải true")
	}
	if cfg.SeedAdminEmail != "admin@sutraapp.local" {
		t.Errorf("SeedAdminEmail = %q, muốn lowercase", cfg.SeedAdminEmail)
	}
	if cfg.MaxCoverBytes != 1048576 || cfg.SMTPPort != 587 || cfg.SMTPTimeout != 5*time.Second {
		t.Errorf("giá trị custom chưa đúng: max=%d smtpPort=%d smtpTimeout=%s", cfg.MaxCoverBytes, cfg.SMTPPort, cfg.SMTPTimeout)
	}
	if cfg.TrustedProxies != "10.0.0.0/8,172.16.0.0/12" {
		t.Errorf("TrustedProxies = %q", cfg.TrustedProxies)
	}
}

func TestLoadValidation(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(map[string]string)
		want   string
	}{
		{name: "thiếu APP_BASE_URL", mutate: func(e map[string]string) { delete(e, "APP_BASE_URL") }, want: "APP_BASE_URL"},
		{name: "APP_BASE_URL sai scheme", mutate: func(e map[string]string) { e["APP_BASE_URL"] = "ftp://x" }, want: "APP_BASE_URL"},
		{name: "thiếu MONGO_URI", mutate: func(e map[string]string) { delete(e, "MONGO_URI") }, want: "MONGO_URI"},
		{name: "MONGO_URI sai scheme", mutate: func(e map[string]string) { e["MONGO_URI"] = "postgres://x" }, want: "MONGO_URI"},
		{name: "thiếu MEILI_MASTER_KEY", mutate: func(e map[string]string) { delete(e, "MEILI_MASTER_KEY") }, want: "MEILI_MASTER_KEY"},
		{name: "MEILI_MASTER_KEY ngắn", mutate: func(e map[string]string) { e["MEILI_MASTER_KEY"] = "short" }, want: "MEILI_MASTER_KEY"},
		{name: "thiếu JWT_SECRET", mutate: func(e map[string]string) { delete(e, "JWT_SECRET") }, want: "JWT_SECRET"},
		{name: "JWT_SECRET ngắn", mutate: func(e map[string]string) { e["JWT_SECRET"] = "too-short" }, want: "JWT_SECRET"},
		{name: "PORT sai", mutate: func(e map[string]string) { e["PORT"] = "abc" }, want: "PORT"},
		{name: "ACCESS_TOKEN_TTL sai", mutate: func(e map[string]string) { e["ACCESS_TOKEN_TTL"] = "abc" }, want: "ACCESS_TOKEN_TTL"},
		{name: "REFRESH_TOKEN_TTL âm", mutate: func(e map[string]string) { e["REFRESH_TOKEN_TTL"] = "-1h" }, want: "REFRESH_TOKEN_TTL"},
		{name: "COOKIE_SECURE sai", mutate: func(e map[string]string) { e["COOKIE_SECURE"] = "maybe" }, want: "COOKIE_SECURE"},
		{name: "RATE_LIMIT_ENABLED sai", mutate: func(e map[string]string) { e["RATE_LIMIT_ENABLED"] = "x" }, want: "RATE_LIMIT_ENABLED"},
		{name: "MAILER_DRIVER sai", mutate: func(e map[string]string) { e["MAILER_DRIVER"] = "sendmail" }, want: "MAILER_DRIVER"},
		{name: "thiếu SMTP_HOST", mutate: func(e map[string]string) { delete(e, "SMTP_HOST") }, want: "SMTP_HOST"},
		{name: "thiếu SMTP_FROM", mutate: func(e map[string]string) { delete(e, "SMTP_FROM") }, want: "SMTP_FROM"},
		{name: "SMTP_FROM xuống dòng", mutate: func(e map[string]string) { e["SMTP_FROM"] = "a@b.c\r\nBcc: x@y.z" }, want: "SMTP_FROM"},
		{name: "SMTP_PORT sai", mutate: func(e map[string]string) { e["SMTP_PORT"] = "70000" }, want: "SMTP_PORT"},
		{name: "SMTP_TLS_MODE sai", mutate: func(e map[string]string) { e["SMTP_TLS_MODE"] = "ssl" }, want: "SMTP_TLS_MODE"},
		{name: "SMTP_TIMEOUT sai", mutate: func(e map[string]string) { e["SMTP_TIMEOUT"] = "0s" }, want: "SMTP_TIMEOUT"},
		{name: "STORAGE_DRIVER sai", mutate: func(e map[string]string) { e["STORAGE_DRIVER"] = "gcs" }, want: "STORAGE_DRIVER"},
		{name: "MAX_COVER_BYTES sai", mutate: func(e map[string]string) { e["MAX_COVER_BYTES"] = "-1" }, want: "MAX_COVER_BYTES"},
		{name: "SEED bật thiếu email", mutate: func(e map[string]string) {
			e["SEED_SAMPLE_CONTENT"] = "true"
			e["SEED_ADMIN_PASSWORD"] = "MatKhauAdmin123"
		}, want: "SEED_ADMIN_EMAIL"},
		{name: "SEED bật thiếu password", mutate: func(e map[string]string) {
			e["SEED_SAMPLE_CONTENT"] = "true"
			e["SEED_ADMIN_EMAIL"] = "admin@sutraapp.local"
		}, want: "SEED_ADMIN_PASSWORD"},
		{name: "SEED email sai", mutate: func(e map[string]string) {
			e["SEED_SAMPLE_CONTENT"] = "true"
			e["SEED_ADMIN_EMAIL"] = "not-an-email"
			e["SEED_ADMIN_PASSWORD"] = "MatKhauAdmin123"
		}, want: "SEED_ADMIN_EMAIL"},
		{name: "AI_PROVIDER thật bị từ chối", mutate: func(e map[string]string) { e["AI_PROVIDER"] = "openai" }, want: "AI_PROVIDER"},
		{name: "MEILI_URL sai", mutate: func(e map[string]string) { e["MEILI_URL"] = "not-a-url" }, want: "MEILI_URL"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := validEnv()
			tc.mutate(env)
			_, err := config.Load(envLookup(env))
			if err == nil {
				t.Fatalf("Load() phải trả lỗi cho %s", tc.name)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("lỗi = %q, phải chứa %q", err.Error(), tc.want)
			}
		})
	}
}

func TestAIProviderBoundary(t *testing.T) {
	env := validEnv()
	if _, err := config.Load(envLookup(env)); err != nil {
		t.Fatalf("AI_PROVIDER=mock hợp lệ bị từ chối: %v", err)
	}
	for _, provider := range []string{"openai", "gemini", "ollama", "anthropic"} {
		env := validEnv()
		env["AI_PROVIDER"] = provider
		_, err := config.Load(envLookup(env))
		if err == nil {
			t.Errorf("AI_PROVIDER=%q phải bị từ chối ở MVP", provider)
		} else if !strings.Contains(err.Error(), "AI_PROVIDER") {
			t.Errorf("lỗi AI_PROVIDER=%q = %v", provider, err)
		}
	}
}

func TestErrorsDoNotLeakSecretValues(t *testing.T) {
	env := validEnv()
	env["JWT_SECRET"] = "short-secret-value"
	_, err := config.Load(envLookup(env))
	if err == nil {
		t.Fatal("phải có lỗi")
	}
	if strings.Contains(err.Error(), "short-secret-value") {
		t.Fatalf("lỗi làm lộ giá trị bí mật: %v", err)
	}
}

func TestRedactedAndLogValueMaskSecrets(t *testing.T) {
	env := validEnv()
	env["SMTP_PASSWORD"] = "smtp-secret-password"
	env["GOOGLE_CLIENT_SECRET"] = "google-secret"
	env["SEED_SAMPLE_CONTENT"] = "true"
	env["SEED_ADMIN_EMAIL"] = "admin@sutraapp.local"
	env["SEED_ADMIN_PASSWORD"] = "seed-admin-secret"

	cfg, err := config.Load(envLookup(env))
	if err != nil {
		t.Fatalf("Load() lỗi: %v", err)
	}

	red := cfg.Redacted()
	secrets := []string{"MONGO_URI", "MEILI_MASTER_KEY", "JWT_SECRET", "SMTP_PASSWORD", "GOOGLE_CLIENT_SECRET", "SEED_ADMIN_PASSWORD"}
	for _, key := range secrets {
		if red[key] != config.MaskedValue {
			t.Errorf("Redacted()[%q] = %q, muốn %q", key, red[key], config.MaskedValue)
		}
	}
	for _, raw := range []string{env["JWT_SECRET"], env["MEILI_MASTER_KEY"], "smtp-secret-password", "google-secret", "seed-admin-secret"} {
		if strings.Contains(red["JWT_SECRET"], raw) {
			t.Errorf("giá trị bí mật %q bị lộ trong Redacted", raw)
		}
	}
	if red["APP_BASE_URL"] != env["APP_BASE_URL"] {
		t.Errorf("APP_BASE_URL trong Redacted = %q", red["APP_BASE_URL"])
	}

	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))
	logger.Info("cấu hình", "config", cfg)
	var line map[string]any
	if err := json.Unmarshal(buf.Bytes(), &line); err != nil {
		t.Fatalf("log không phải JSON: %v; %s", err, buf.String())
	}
	for _, secret := range []string{env["JWT_SECRET"], env["MEILI_MASTER_KEY"], "smtp-secret-password", "google-secret", "seed-admin-secret"} {
		if strings.Contains(buf.String(), secret) {
			t.Fatalf("log làm lộ bí mật %q: %s", secret, buf.String())
		}
	}
}
