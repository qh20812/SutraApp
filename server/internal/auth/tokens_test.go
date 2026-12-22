package auth_test

import (
	"regexp"
	"testing"
	"time"

	"sutraapp/server/internal/auth"
)

func TestGenerateTokenAndHash(t *testing.T) {
	raw, err := auth.GenerateToken()
	if err != nil {
		t.Fatalf("GenerateToken lỗi: %v", err)
	}
	// 32 byte base64url không padding = 43 ký tự.
	if len(raw) != 43 {
		t.Fatalf("độ dài token = %d, muốn 43: %q", len(raw), raw)
	}
	if !regexp.MustCompile(`^[A-Za-z0-9_-]{43}$`).MatchString(raw) {
		t.Fatalf("token không phải base64url an toàn: %q", raw)
	}
	raw2, err := auth.GenerateToken()
	if err != nil {
		t.Fatalf("GenerateToken lần 2 lỗi: %v", err)
	}
	if raw == raw2 {
		t.Fatal("hai token ngẫu nhiên không được trùng nhau")
	}

	// SHA-256 hex kiểm bằng vector độc lập (SHA-256("abc")).
	if got := auth.HashToken("abc"); got != "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad" {
		t.Fatalf("HashToken(abc) = %q, sai SHA-256 hex", got)
	}
	hash := auth.HashToken(raw)
	if len(hash) != 64 || hash == raw {
		t.Fatalf("HashToken(raw) = %q", hash)
	}
	if auth.HashToken(raw) != hash {
		t.Fatal("HashToken phải deterministic")
	}

	raw3, hash3, err := auth.GenerateTokenHash()
	if err != nil {
		t.Fatalf("GenerateTokenHash lỗi: %v", err)
	}
	if len(raw3) != 43 || hash3 != auth.HashToken(raw3) {
		t.Fatalf("GenerateTokenHash sai: raw=%q hash=%q", raw3, hash3)
	}

	if auth.TokenTTLVerifyEmail != 24*time.Hour {
		t.Errorf("TokenTTLVerifyEmail = %v, muốn 24h", auth.TokenTTLVerifyEmail)
	}
	if auth.TokenTTLResetPassword != time.Hour {
		t.Errorf("TokenTTLResetPassword = %v, muốn 1h", auth.TokenTTLResetPassword)
	}
	if auth.LoaiTokenXacMinhEmail != "XacMinhEmail" || auth.LoaiTokenDatLaiMatKhau != "DatLaiMatKhau" {
		t.Errorf("hằng loại token sai: %q, %q", auth.LoaiTokenXacMinhEmail, auth.LoaiTokenDatLaiMatKhau)
	}
}
