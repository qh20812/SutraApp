package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/crypto/argon2"
)

const (
	MinPasswordLen = 8
	MaxPasswordLen = 128

	argonMemory  uint32 = 19 * 1024 // KiB (19 MiB)
	argonTime    uint32 = 2
	argonThreads uint8  = 1
	argonSaltLen        = 16
	argonKeyLen  uint32 = 32
)

var commonPasswords = map[string]struct{}{
	"12345678": {}, "123456789": {}, "1234567890": {}, "12345678910": {},
	"password": {}, "password1": {}, "password123": {}, "password1234": {},
	"qwerty123": {}, "qwertyuiop": {}, "abc12345": {}, "abc123456": {},
	"11111111": {}, "00000000": {}, "iloveyou": {}, "iloveyou1": {},
	"welcome1": {}, "admin123": {}, "admin1234": {}, "letmein1": {},
	"matkhau123": {}, "matkhau1234": {}, "vietnam123": {}, "sutraapp1": {},
	"passw0rd": {}, "p@ssw0rd": {}, "1q2w3e4r": {}, "1qaz2wsx": {},
	"qwerty12": {}, "q1w2e3r4": {}, "123123123": {}, "65432100": {},
	"changeme1": {}, "secret123": {}, "dragon123": {}, "monkey123": {},
}

func IsCommonPassword(password string) bool {
	_, ok := commonPasswords[strings.ToLower(password)]
	return ok
}

// ValidatePassword kiểm tra chính sách: 8..128 ký tự, ít nhất 1 chữ cái và 1 chữ số,
// không thuộc danh sách mật khẩu phổ biến.
func ValidatePassword(password string) error {
	n := utf8.RuneCountInString(password)
	if n == 0 {
		return validationErr("password", "REQUIRED", "Mật khẩu không được để trống.")
	}
	if n < MinPasswordLen || n > MaxPasswordLen {
		return validationErr("password", "INVALID_LENGTH", "Mật khẩu phải từ 8 đến 128 ký tự.")
	}
	hasLetter, hasDigit := false, false
	for _, r := range password {
		if unicode.IsLetter(r) {
			hasLetter = true
		}
		if unicode.IsDigit(r) {
			hasDigit = true
		}
	}
	if !hasLetter || !hasDigit {
		return validationErr("password", "WEAK_PASSWORD", "Mật khẩu phải gồm ít nhất một chữ cái và một chữ số.")
	}
	if IsCommonPassword(password) {
		return validationErr("password", "COMMON_PASSWORD", "Mật khẩu quá phổ biến, vui lòng chọn mật khẩu khác.")
	}
	return nil
}

// HashPassword băm mật khẩu bằng Argon2id (19 MiB, t=2, p=1) theo định dạng PHC.
func HashPassword(password string) (string, error) {
	if err := ValidatePassword(password); err != nil {
		return "", err
	}
	salt := make([]byte, argonSaltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("sinh salt mật khẩu: %w", err)
	}
	key := argon2.IDKey([]byte(password), salt, argonTime, argonMemory, argonThreads, argonKeyLen)
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		19, argonMemory, argonTime, argonThreads,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(key),
	), nil
}

// VerifyPassword kiểm tra mật khẩu với hash Argon2id PHC bằng so sánh constant-time.
func VerifyPassword(encodedHash, password string) (bool, error) {
	parts := strings.Split(encodedHash, "$")
	if len(parts) != 6 || parts[0] != "" || parts[1] != "argon2id" {
		return false, fmt.Errorf("%w: định dạng PHC argon2id", ErrInvalidPasswordHash)
	}
	version, err := strconv.Atoi(strings.TrimPrefix(parts[2], "v="))
	if err != nil || version != 19 {
		return false, fmt.Errorf("%w: version", ErrInvalidPasswordHash)
	}
	var memory uint32
	var iterations uint32
	var threads uint8
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &iterations, &threads); err != nil {
		return false, fmt.Errorf("%w: tham số", ErrInvalidPasswordHash)
	}
	if memory == 0 || iterations == 0 || threads == 0 {
		return false, fmt.Errorf("%w: tham số rỗng", ErrInvalidPasswordHash)
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil || len(salt) == 0 {
		return false, fmt.Errorf("%w: salt", ErrInvalidPasswordHash)
	}
	want, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil || len(want) == 0 {
		return false, fmt.Errorf("%w: key", ErrInvalidPasswordHash)
	}
	got := argon2.IDKey([]byte(password), salt, iterations, memory, threads, uint32(len(want)))
	if subtle.ConstantTimeCompare(got, want) != 1 {
		return false, nil
	}
	return true, nil
}
