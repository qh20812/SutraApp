package auth_test

import (
	"errors"
	"strings"
	"testing"

	"sutraapp/server/internal/auth"
)

func TestValidatePasswordPolicy(t *testing.T) {
	valid := []string{"abcde12345", "MatKhau2026", "mậtkhẩu8a", "a1b2c3d4e5"}
	for _, pw := range valid {
		if err := auth.ValidatePassword(pw); err != nil {
			t.Errorf("ValidatePassword(%q) lỗi không mong đợi: %v", pw, err)
		}
	}

	invalid := []struct {
		name string
		pw   string
		want string
	}{
		{"rỗng", "", "không được để trống"},
		{"quá ngắn", "abc1234", "8 đến 128"},
		{"quá dài", strings.Repeat("a1", 65), "8 đến 128"},
		{"thiếu số", "abcdefgh", "chữ cái và một chữ số"},
		{"thiếu chữ", "12345678", "chữ cái và một chữ số"},
		{"phổ biến", "password1", "phổ biến"},
		{"phổ biến hoa", "Password123", "phổ biến"},
		{"phổ biến tiếng Việt", "matkhau123", "phổ biến"},
	}
	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			err := auth.ValidatePassword(tc.pw)
			if err == nil {
				t.Fatalf("ValidatePassword(%q) phải lỗi", tc.pw)
			}
			var ve *auth.ValidationError
			if !errors.As(err, &ve) || len(ve.Fields) == 0 {
				t.Fatalf("err = %T %v, muốn ValidationError có field", err, err)
			}
			if ve.Fields[0].Field != "password" || ve.Fields[0].Code == "" {
				t.Errorf("field error sai: %+v", ve.Fields[0])
			}
			if !strings.Contains(ve.Fields[0].Message, tc.want) {
				t.Errorf("message = %q, muốn chứa %q", ve.Fields[0].Message, tc.want)
			}
		})
	}

	// Giới hạn đúng biên 128 ký tự vẫn hợp lệ.
	exactMax := "a1" + strings.Repeat("x", 126)
	if err := auth.ValidatePassword(exactMax); err != nil {
		t.Errorf("mật khẩu đúng 128 ký tự bị từ chối: %v", err)
	}
}

func TestHashAndVerifyPassword(t *testing.T) {
	pw := "MatKhau2026"
	hash, err := auth.HashPassword(pw)
	if err != nil {
		t.Fatalf("HashPassword lỗi: %v", err)
	}
	if hash == pw || strings.Contains(hash, pw) {
		t.Fatalf("hash không được chứa mật khẩu thô: %q", hash)
	}
	if !strings.HasPrefix(hash, "$argon2id$v=19$m=19456,t=2,p=1$") {
		t.Fatalf("hash không đúng định dạng argon2id PHC: %q", hash)
	}
	if strings.Count(hash, "$") != 5 {
		t.Fatalf("hash PHC phải có 5 dấu $: %q", hash)
	}

	hash2, err := auth.HashPassword(pw)
	if err != nil {
		t.Fatalf("HashPassword lần 2 lỗi: %v", err)
	}
	if hash == hash2 {
		t.Fatal("hash cùng mật khẩu phải khác nhau do salt ngẫu nhiên")
	}

	ok, err := auth.VerifyPassword(hash, pw)
	if err != nil || !ok {
		t.Fatalf("VerifyPassword đúng = (%v,%v), muốn (true,nil)", ok, err)
	}
	ok, err = auth.VerifyPassword(hash, "MatKhau2027")
	if err != nil || ok {
		t.Fatalf("VerifyPassword sai = (%v,%v), muốn (false,nil)", ok, err)
	}

	for _, bad := range []string{"", "không-phải-hash", "$argon2id$v=19$m=19456,t=2,p=1$sai", "$argon2id$v=19$m=0,t=2,p=1$c2FsdA$a2V5"} {
		ok, err := auth.VerifyPassword(bad, pw)
		if ok || err == nil {
			t.Errorf("VerifyPassword(%q) = (%v,%v), muốn false + lỗi hash", bad, ok, err)
		}
		if err != nil && !errors.Is(err, auth.ErrInvalidPasswordHash) {
			t.Errorf("VerifyPassword(%q) err = %v, muốn ErrInvalidPasswordHash", bad, err)
		}
	}

	if _, err := auth.HashPassword("abc1234"); err == nil {
		t.Error("HashPassword phải từ chối mật khẩu không đạt chính sách")
	}
}
