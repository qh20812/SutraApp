package auth

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/v2/bson"

	"sutraapp/server/internal/ids"
)

const (
	DefaultJWTIssuer   = "sutraapp"
	DefaultJWTAudience = "sutraapp-web"
	DefaultAccessTTL   = 15 * time.Minute
	DefaultJWTLeeway   = 30 * time.Second
	jwtTokenType       = "at+jwt"
)

type Claims struct {
	jwt.RegisteredClaims
	Role      string `json:"role"`
	SessionID string `json:"sid"`
}

type TokenIssuerConfig struct {
	Secret   []byte
	Issuer   string
	Audience string
	TTL      time.Duration
	Leeway   time.Duration
	Now      func() time.Time
}

type TokenIssuer struct {
	secret   []byte
	issuer   string
	audience string
	ttl      time.Duration
	leeway   time.Duration
	now      func() time.Time
}

func NewTokenIssuer(cfg TokenIssuerConfig) (*TokenIssuer, error) {
	if len(cfg.Secret) < 32 {
		return nil, fmt.Errorf("auth: JWT_SECRET phải dài ít nhất 32 byte")
	}
	if cfg.Issuer == "" {
		cfg.Issuer = DefaultJWTIssuer
	}
	if cfg.Audience == "" {
		cfg.Audience = DefaultJWTAudience
	}
	if cfg.TTL <= 0 {
		cfg.TTL = DefaultAccessTTL
	}
	if cfg.Leeway < 0 {
		return nil, fmt.Errorf("auth: JWT leeway không được âm")
	}
	if cfg.Leeway == 0 {
		cfg.Leeway = DefaultJWTLeeway
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	secret := make([]byte, len(cfg.Secret))
	copy(secret, cfg.Secret)
	return &TokenIssuer{
		secret:   secret,
		issuer:   cfg.Issuer,
		audience: cfg.Audience,
		ttl:      cfg.TTL,
		leeway:   cfg.Leeway,
		now:      cfg.Now,
	}, nil
}

func (i *TokenIssuer) TTL() time.Duration { return i.ttl }

func (i *TokenIssuer) Issue(nguoiDungID, phienID bson.ObjectID, vaiTro string) (string, time.Time, error) {
	if i == nil {
		return "", time.Time{}, fmt.Errorf("auth: token issuer rỗng")
	}
	if nguoiDungID.IsZero() || phienID.IsZero() {
		return "", time.Time{}, fmt.Errorf("auth: thiếu nguoiDungId/phienId khi cấp access token")
	}
	if vaiTro != VaiTroAdmin && vaiTro != VaiTroUser {
		return "", time.Time{}, fmt.Errorf("auth: vaiTro không hợp lệ %q", vaiTro)
	}
	now := i.now().UTC()
	expires := now.Add(i.ttl)
	jti, err := ids.NewULID()
	if err != nil {
		return "", time.Time{}, fmt.Errorf("sinh jti: %w", err)
	}
	claims := Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    i.issuer,
			Subject:   nguoiDungID.Hex(),
			Audience:  jwt.ClaimStrings{i.audience},
			ExpiresAt: jwt.NewNumericDate(expires),
			IssuedAt:  jwt.NewNumericDate(now),
			ID:        jti,
		},
		Role:      vaiTro,
		SessionID: phienID.Hex(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	token.Header["typ"] = jwtTokenType
	signed, err := token.SignedString(i.secret)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("ký access token: %w", err)
	}
	return signed, expires, nil
}

func (i *TokenIssuer) Parse(raw string) (Claims, error) {
	if i == nil || raw == "" {
		return Claims{}, ErrTokenInvalid
	}
	var claims Claims
	parsed, err := jwt.ParseWithClaims(raw, &claims, func(token *jwt.Token) (any, error) {
		if token.Method == nil || token.Method.Alg() != jwt.SigningMethodHS256.Alg() {
			return nil, fmt.Errorf("%w: thuật toán không hợp lệ", ErrTokenInvalid)
		}
		if typ, _ := token.Header["typ"].(string); typ != jwtTokenType {
			return nil, fmt.Errorf("%w: typ không hợp lệ", ErrTokenInvalid)
		}
		return i.secret, nil
	},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithExpirationRequired(),
		jwt.WithIssuer(i.issuer),
		jwt.WithAudience(i.audience),
		jwt.WithIssuedAt(),
		jwt.WithLeeway(i.leeway),
		jwt.WithTimeFunc(i.now),
	)
	if err != nil || parsed == nil || !parsed.Valid {
		if err != nil {
			return Claims{}, fmt.Errorf("%w: %v", ErrTokenInvalid, err)
		}
		return Claims{}, ErrTokenInvalid
	}
	now := i.now().UTC()
	if claims.IssuedAt == nil || claims.ExpiresAt == nil {
		return Claims{}, ErrTokenInvalid
	}
	if claims.IssuedAt.Time.After(now.Add(i.leeway)) {
		return Claims{}, ErrTokenInvalid
	}
	if claims.Role != VaiTroAdmin && claims.Role != VaiTroUser {
		return Claims{}, ErrTokenInvalid
	}
	if claims.ID == "" {
		return Claims{}, ErrTokenInvalid
	}
	if _, err := bson.ObjectIDFromHex(claims.Subject); err != nil {
		return Claims{}, ErrTokenInvalid
	}
	if _, err := bson.ObjectIDFromHex(claims.SessionID); err != nil {
		return Claims{}, ErrTokenInvalid
	}
	return claims, nil
}

func IsTokenInvalid(err error) bool {
	return errors.Is(err, ErrTokenInvalid)
}
