package auth_test

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/v2/bson"

	"sutraapp/server/internal/auth"
)

func testSecret() []byte {
	return []byte("0123456789abcdef0123456789abcdef-sutraapp-test")
}

func TestTokenIssuerIssueAndParse(t *testing.T) {
	now := time.Date(2026, 12, 22, 10, 0, 0, 0, time.UTC)
	issuer, err := auth.NewTokenIssuer(auth.TokenIssuerConfig{
		Secret:   testSecret(),
		Issuer:   "sutraapp",
		Audience: "sutraapp-web",
		TTL:      15 * time.Minute,
		Leeway:   30 * time.Second,
		Now:      func() time.Time { return now },
	})
	if err != nil {
		t.Fatalf("NewTokenIssuer lỗi: %v", err)
	}
	userID := bson.NewObjectID()
	sessionID := bson.NewObjectID()
	raw, exp, err := issuer.Issue(userID, sessionID, auth.VaiTroAdmin)
	if err != nil {
		t.Fatalf("Issue lỗi: %v", err)
	}
	if !exp.Equal(now.Add(15 * time.Minute)) {
		t.Errorf("exp = %v, muốn %v", exp, now.Add(15*time.Minute))
	}

	// Header phải là typ at+jwt, alg HS256; payload đủ claims và không chứa PII.
	parts := strings.Split(raw, ".")
	if len(parts) != 3 {
		t.Fatalf("JWT không có 3 phần: %q", raw)
	}
	headerRaw, _ := base64.RawURLEncoding.DecodeString(parts[0])
	var header map[string]any
	if err := json.Unmarshal(headerRaw, &header); err != nil {
		t.Fatalf("decode header lỗi: %v", err)
	}
	if header["alg"] != "HS256" || header["typ"] != "at+jwt" {
		t.Errorf("header = %v, muốn alg HS256 typ at+jwt", header)
	}
	payloadRaw, _ := base64.RawURLEncoding.DecodeString(parts[1])
	var payload map[string]any
	if err := json.Unmarshal(payloadRaw, &payload); err != nil {
		t.Fatalf("decode payload lỗi: %v", err)
	}
	for _, key := range []string{"sub", "role", "sid", "iat", "exp", "jti", "iss", "aud"} {
		if _, ok := payload[key]; !ok {
			t.Errorf("payload thiếu claim %q: %v", key, payload)
		}
	}
	if payload["sub"] != userID.Hex() || payload["sid"] != sessionID.Hex() || payload["role"] != auth.VaiTroAdmin {
		t.Errorf("claims sai: %v", payload)
	}
	if _, ok := payload["email"]; ok {
		t.Error("access token không được chứa email/PII")
	}

	claims, err := issuer.Parse(raw)
	if err != nil {
		t.Fatalf("Parse token hợp lệ lỗi: %v", err)
	}
	if claims.Subject != userID.Hex() || claims.SessionID != sessionID.Hex() || claims.Role != auth.VaiTroAdmin {
		t.Errorf("claims parse sai: %+v", claims)
	}
	if claims.Issuer != "sutraapp" || len(claims.Audience) != 1 || claims.Audience[0] != "sutraapp-web" || claims.ID == "" {
		t.Errorf("iss/aud/jti sai: %+v", claims.RegisteredClaims)
	}
	if claims.IssuedAt == nil || !claims.IssuedAt.Time.Equal(now) || claims.ExpiresAt == nil || !claims.ExpiresAt.Time.Equal(exp) {
		t.Errorf("iat/exp sai: %+v", claims.RegisteredClaims)
	}

	// Hết hạn quá leeway 30s bị từ chối; trong leeway vẫn chấp nhận.
	now = exp.Add(20 * time.Second)
	if _, err := issuer.Parse(raw); err != nil {
		t.Errorf("token trong leeway 30s bị từ chối: %v", err)
	}
	now = exp.Add(31 * time.Second)
	if _, err := issuer.Parse(raw); !errors.Is(err, auth.ErrTokenInvalid) {
		t.Errorf("token hết hạn err = %v, muốn ErrTokenInvalid", err)
	}
}

func TestTokenIssuerRejectsInvalidTokensAndConfig(t *testing.T) {
	now := time.Date(2026, 12, 22, 10, 0, 0, 0, time.UTC)
	baseCfg := auth.TokenIssuerConfig{
		Secret:   testSecret(),
		Issuer:   "sutraapp",
		Audience: "sutraapp-web",
		TTL:      15 * time.Minute,
		Leeway:   30 * time.Second,
		Now:      func() time.Time { return now },
	}
	issuer, err := auth.NewTokenIssuer(baseCfg)
	if err != nil {
		t.Fatalf("NewTokenIssuer lỗi: %v", err)
	}
	userID := bson.NewObjectID()
	sessionID := bson.NewObjectID()

	if _, err := auth.NewTokenIssuer(auth.TokenIssuerConfig{Secret: []byte("quá-ngắn"), Issuer: "x", Audience: "y"}); err == nil {
		t.Error("secret < 32 byte phải bị từ chối")
	}
	if _, err := auth.NewTokenIssuer(auth.TokenIssuerConfig{}); err == nil {
		t.Error("thiếu secret phải bị từ chối")
	}
	if _, _, err := issuer.Issue(bson.NilObjectID, sessionID, auth.VaiTroUser); err == nil {
		t.Error("Issue với userID rỗng phải lỗi")
	}
	if _, _, err := issuer.Issue(userID, sessionID, "superadmin"); err == nil {
		t.Error("Issue với role sai phải lỗi")
	}

	// Tạo token tay với các biến thể sai bằng cùng secret.
	sign := func(claims jwt.MapClaims, method jwt.SigningMethod, headerTyp string) string {
		tok := jwt.NewWithClaims(method, claims)
		if headerTyp != "" {
			tok.Header["typ"] = headerTyp
		}
		key := any(testSecret())
		if method == jwt.SigningMethodNone {
			key = jwt.UnsafeAllowNoneSignatureType
		}
		raw, err := tok.SignedString(key)
		if err != nil {
			t.Fatalf("ký token test lỗi: %v", err)
		}
		return raw
	}
	validClaims := func() jwt.MapClaims {
		return jwt.MapClaims{
			"sub":  userID.Hex(),
			"sid":  sessionID.Hex(),
			"role": auth.VaiTroUser,
			"jti":  "jti-1",
			"iat":  now.Unix(),
			"exp":  now.Add(15 * time.Minute).Unix(),
			"iss":  "sutraapp",
			"aud":  "sutraapp-web",
		}
	}
	if raw, err := issuer.Parse(sign(validClaims(), jwt.SigningMethodHS256, "at+jwt")); err != nil {
		t.Fatalf("token test hợp lệ bị từ chối: %v", err)
	} else if raw.Role != auth.VaiTroUser {
		t.Errorf("role = %q", raw.Role)
	}

	cases := []struct {
		name string
		raw  string
	}{
		{"rác", "không-phải-jwt"},
		{"alg none", sign(validClaims(), jwt.SigningMethodNone, "at+jwt")},
		{"alg HS512", sign(validClaims(), jwt.SigningMethodHS512, "at+jwt")},
		{"thiếu typ", sign(validClaims(), jwt.SigningMethodHS256, "")},
		{"typ sai", sign(validClaims(), jwt.SigningMethodHS256, "JWT")},
		{"sai iss", func() string {
			c := validClaims()
			c["iss"] = "evil"
			return sign(c, jwt.SigningMethodHS256, "at+jwt")
		}()},
		{"sai aud", func() string {
			c := validClaims()
			c["aud"] = "other-app"
			return sign(c, jwt.SigningMethodHS256, "at+jwt")
		}()},
		{"thiếu exp", func() string {
			c := validClaims()
			delete(c, "exp")
			return sign(c, jwt.SigningMethodHS256, "at+jwt")
		}()},
		{"thiếu iat", func() string {
			c := validClaims()
			delete(c, "iat")
			return sign(c, jwt.SigningMethodHS256, "at+jwt")
		}()},
		{"iat tương lai xa", func() string {
			c := validClaims()
			c["iat"] = now.Add(10 * time.Minute).Unix()
			return sign(c, jwt.SigningMethodHS256, "at+jwt")
		}()},
		{"thiếu sub", func() string {
			c := validClaims()
			delete(c, "sub")
			return sign(c, jwt.SigningMethodHS256, "at+jwt")
		}()},
		{"sub không phải ObjectID", func() string {
			c := validClaims()
			c["sub"] = "abc"
			return sign(c, jwt.SigningMethodHS256, "at+jwt")
		}()},
		{"thiếu sid", func() string {
			c := validClaims()
			delete(c, "sid")
			return sign(c, jwt.SigningMethodHS256, "at+jwt")
		}()},
		{"role sai", func() string {
			c := validClaims()
			c["role"] = "root"
			return sign(c, jwt.SigningMethodHS256, "at+jwt")
		}()},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := issuer.Parse(tc.raw); !errors.Is(err, auth.ErrTokenInvalid) {
				t.Fatalf("Parse(%s) err = %v, muốn ErrTokenInvalid", tc.name, err)
			}
		})
	}

	// Token ký bằng secret khác bị từ chối.
	otherTok := jwt.NewWithClaims(jwt.SigningMethodHS256, validClaims())
	otherTok.Header["typ"] = "at+jwt"
	otherRaw, _ := otherTok.SignedString([]byte("fedcba9876543210fedcba9876543210-other"))
	if _, err := issuer.Parse(otherRaw); !errors.Is(err, auth.ErrTokenInvalid) {
		t.Errorf("token sai chữ ký err = %v, muốn ErrTokenInvalid", err)
	}
}
