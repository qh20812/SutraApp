package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"time"
)

const (
	TokenBytes = 32

	TokenTTLVerifyEmail   = 24 * time.Hour
	TokenTTLResetPassword = time.Hour

	LoaiTokenXacMinhEmail  = "XacMinhEmail"
	LoaiTokenDatLaiMatKhau = "DatLaiMatKhau"
)

// GenerateToken sinh token opaque 32 byte ngẫu nhiên dạng base64url không padding.
func GenerateToken() (string, error) {
	buf := make([]byte, TokenBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("sinh token ngẫu nhiên: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

// HashToken trả SHA-256 hex (64 ký tự) của token; DB chỉ lưu giá trị này.
func HashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

// GenerateTokenHash sinh cặp raw token và hash SHA-256 của nó.
func GenerateTokenHash() (string, string, error) {
	raw, err := GenerateToken()
	if err != nil {
		return "", "", err
	}
	return raw, HashToken(raw), nil
}
