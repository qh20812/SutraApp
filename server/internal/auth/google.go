package auth

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

const (
	DefaultGoogleIssuer   = "https://accounts.google.com"
	DefaultGoogleAuthURL  = "https://accounts.google.com/o/oauth2/v2/auth"
	DefaultGoogleTokenURL = "https://oauth2.googleapis.com/token"
	googleIssuerAlt       = "accounts.google.com"
	googleMaxClockSkew    = 5 * time.Minute
)

type GoogleConfig struct {
	ClientID     string
	ClientSecret string
	RedirectURL  string
	Issuer       string
	AuthURL      string
	TokenURL     string
	Secret       []byte
	Now          func() time.Time
}

type GoogleOAuth struct {
	cfg      GoogleConfig
	oauth    *oauth2.Config
	mu       sync.Mutex
	verifier *oidc.IDTokenVerifier
}

type googleOAuthState struct {
	State     string `json:"s"`
	Nonce     string `json:"n"`
	Verifier  string `json:"v"`
	ReturnTo  string `json:"r"`
	ExpiresAt int64  `json:"e"`
}

func NewGoogleOAuth(cfg GoogleConfig) (*GoogleOAuth, error) {
	cfg.ClientID = strings.TrimSpace(cfg.ClientID)
	cfg.ClientSecret = strings.TrimSpace(cfg.ClientSecret)
	cfg.RedirectURL = strings.TrimSpace(cfg.RedirectURL)
	cfg.Issuer = strings.TrimSpace(cfg.Issuer)
	cfg.AuthURL = strings.TrimSpace(cfg.AuthURL)
	cfg.TokenURL = strings.TrimSpace(cfg.TokenURL)
	if cfg.ClientID == "" || cfg.ClientSecret == "" || cfg.RedirectURL == "" {
		return nil, fmt.Errorf("auth: cấu hình Google OAuth thiếu client id/secret/redirect URL")
	}
	if len(cfg.Secret) < 32 {
		return nil, fmt.Errorf("auth: secret ký cookie OAuth phải dài ít nhất 32 byte")
	}
	if cfg.Issuer == "" {
		cfg.Issuer = DefaultGoogleIssuer
	}
	if cfg.AuthURL == "" {
		cfg.AuthURL = DefaultGoogleAuthURL
	}
	if cfg.TokenURL == "" {
		cfg.TokenURL = DefaultGoogleTokenURL
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	secret := make([]byte, len(cfg.Secret))
	copy(secret, cfg.Secret)
	cfg.Secret = secret
	oauthCfg := &oauth2.Config{
		ClientID:     cfg.ClientID,
		ClientSecret: cfg.ClientSecret,
		RedirectURL:  cfg.RedirectURL,
		Scopes:       []string{"openid", "email", "profile"},
		Endpoint: oauth2.Endpoint{
			AuthURL:   cfg.AuthURL,
			TokenURL:  cfg.TokenURL,
			AuthStyle: oauth2.AuthStyleInParams,
		},
	}
	return &GoogleOAuth{cfg: cfg, oauth: oauthCfg}, nil
}

func sanitizeReturnTo(raw string) string {
	value := strings.TrimSpace(raw)
	if value == "" || !strings.HasPrefix(value, "/") || strings.HasPrefix(value, "//") || strings.Contains(value, "\\") {
		return "/"
	}
	if strings.ContainsAny(value, "\r\n\t\x00") {
		return "/"
	}
	u, err := url.Parse(value)
	if err != nil || u.Scheme != "" || u.Host != "" {
		return "/"
	}
	return value
}

func (g *GoogleOAuth) signStatePayload(payload []byte) string {
	mac := hmac.New(sha256.New, g.cfg.Secret)
	mac.Write(payload)
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

// StartAuth tạo URL uỷ quyền Google (Authorization Code + PKCE S256 + state + nonce)
// và giá trị cookie state đã ký, hết hạn sau 10 phút.
func (g *GoogleOAuth) StartAuth(returnTo string) (authURL, cookieValue string, err error) {
	if g == nil {
		return "", "", fmt.Errorf("auth: Google OAuth chưa cấu hình")
	}
	state, err := GenerateToken()
	if err != nil {
		return "", "", err
	}
	nonce, err := GenerateToken()
	if err != nil {
		return "", "", err
	}
	verifier := oauth2.GenerateVerifier()
	payload := googleOAuthState{
		State:     state,
		Nonce:     nonce,
		Verifier:  verifier,
		ReturnTo:  sanitizeReturnTo(returnTo),
		ExpiresAt: g.cfg.Now().UTC().Add(CookieOAuthStateTTL).Unix(),
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return "", "", fmt.Errorf("mã hoá state OAuth: %w", err)
	}
	encoded := base64.RawURLEncoding.EncodeToString(raw)
	cookieValue = encoded + "." + g.signStatePayload([]byte(encoded))
	authURL = g.oauth.AuthCodeURL(state,
		oauth2.S256ChallengeOption(verifier),
		oauth2.SetAuthURLParam("nonce", nonce),
	)
	return authURL, cookieValue, nil
}

func (g *GoogleOAuth) parseStateCookie(cookieValue string) (googleOAuthState, error) {
	var payload googleOAuthState
	if g == nil {
		return payload, ErrOAuthStateInvalid
	}
	parts := strings.Split(strings.TrimSpace(cookieValue), ".")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return payload, ErrOAuthStateInvalid
	}
	wantSig := g.signStatePayload([]byte(parts[0]))
	if subtle.ConstantTimeCompare([]byte(parts[1]), []byte(wantSig)) != 1 {
		return payload, ErrOAuthStateInvalid
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return payload, ErrOAuthStateInvalid
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return payload, ErrOAuthStateInvalid
	}
	if payload.State == "" || payload.Nonce == "" || payload.Verifier == "" {
		return payload, ErrOAuthStateInvalid
	}
	if g.cfg.Now().UTC().Unix() > payload.ExpiresAt {
		return payload, ErrOAuthStateInvalid
	}
	payload.ReturnTo = sanitizeReturnTo(payload.ReturnTo)
	return payload, nil
}

// ValidateState kiểm tra cookie state đã ký, chưa hết hạn và khớp state Google trả về.
func (g *GoogleOAuth) ValidateState(cookieValue, state string) (returnTo string, err error) {
	payload, err := g.parseStateCookie(cookieValue)
	if err != nil {
		return "", err
	}
	if subtle.ConstantTimeCompare([]byte(payload.State), []byte(strings.TrimSpace(state))) != 1 {
		return "", ErrOAuthStateInvalid
	}
	return payload.ReturnTo, nil
}

func (g *GoogleOAuth) getVerifier(ctx context.Context) (*oidc.IDTokenVerifier, error) {
	if g == nil {
		return nil, fmt.Errorf("%w: chưa cấu hình", ErrGoogleUnavailable)
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.verifier != nil {
		return g.verifier, nil
	}
	discoveryCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	provider, err := oidc.NewProvider(discoveryCtx, g.cfg.Issuer)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrGoogleUnavailable, err)
	}
	g.verifier = provider.Verifier(&oidc.Config{
		ClientID:             g.cfg.ClientID,
		SupportedSigningAlgs: []string{"RS256"},
		Now:                  func() time.Time { return g.cfg.Now() },
	})
	return g.verifier, nil
}

// VerifyIDToken xác minh chữ ký JWKS, iss, aud, exp, iat, nonce, azp, email_verified và sub.
func (g *GoogleOAuth) VerifyIDToken(ctx context.Context, rawIDToken, expectedNonce string) (GoogleProfile, error) {
	if g == nil {
		return GoogleProfile{}, ErrGoogleIDTokenInvalid
	}
	rawIDToken = strings.TrimSpace(rawIDToken)
	expectedNonce = strings.TrimSpace(expectedNonce)
	if rawIDToken == "" || expectedNonce == "" {
		return GoogleProfile{}, ErrGoogleIDTokenInvalid
	}
	verifier, err := g.getVerifier(ctx)
	if err != nil {
		return GoogleProfile{}, err
	}
	idToken, err := verifier.Verify(ctx, rawIDToken)
	if err != nil {
		return GoogleProfile{}, fmt.Errorf("%w: %v", ErrGoogleIDTokenInvalid, err)
	}
	issuerOK := idToken.Issuer == g.cfg.Issuer
	if g.cfg.Issuer == DefaultGoogleIssuer && idToken.Issuer == googleIssuerAlt {
		issuerOK = true
	}
	if !issuerOK {
		return GoogleProfile{}, fmt.Errorf("%w: iss không khớp", ErrGoogleIDTokenInvalid)
	}
	now := g.cfg.Now().UTC()
	if idToken.Expiry.IsZero() || !idToken.Expiry.After(now) {
		return GoogleProfile{}, fmt.Errorf("%w: token hết hạn", ErrGoogleIDTokenInvalid)
	}
	if idToken.IssuedAt.IsZero() || idToken.IssuedAt.After(now.Add(googleMaxClockSkew)) {
		return GoogleProfile{}, fmt.Errorf("%w: iat không hợp lệ", ErrGoogleIDTokenInvalid)
	}
	if subtle.ConstantTimeCompare([]byte(idToken.Nonce), []byte(expectedNonce)) != 1 {
		return GoogleProfile{}, fmt.Errorf("%w: nonce không khớp", ErrGoogleIDTokenInvalid)
	}
	sub := strings.TrimSpace(idToken.Subject)
	if sub == "" || len(sub) > 255 {
		return GoogleProfile{}, fmt.Errorf("%w: sub không hợp lệ", ErrGoogleIDTokenInvalid)
	}
	var claims struct {
		Email         string `json:"email"`
		EmailVerified bool   `json:"email_verified"`
		Name          string `json:"name"`
		Picture       string `json:"picture"`
		Azp           string `json:"azp"`
	}
	if err := idToken.Claims(&claims); err != nil {
		return GoogleProfile{}, fmt.Errorf("%w: không đọc được claims: %v", ErrGoogleIDTokenInvalid, err)
	}
	if azp := strings.TrimSpace(claims.Azp); azp != "" && azp != g.cfg.ClientID {
		return GoogleProfile{}, fmt.Errorf("%w: azp không khớp", ErrGoogleIDTokenInvalid)
	}
	email, err := normalizeEmail(claims.Email)
	if err != nil {
		return GoogleProfile{}, fmt.Errorf("%w: email không hợp lệ", ErrGoogleIDTokenInvalid)
	}
	if !claims.EmailVerified {
		return GoogleProfile{}, ErrGoogleEmailUnverified
	}
	return GoogleProfile{
		Sub:           sub,
		Email:         email,
		EmailVerified: true,
		Name:          strings.TrimSpace(claims.Name),
		Picture:       strings.TrimSpace(claims.Picture),
	}, nil
}

// HandleCallback kiểm tra state/cookie, đổi authorization code kèm PKCE verifier,
// xác minh ID token và trả profile Google cùng đường dẫn quay lại an toàn.
func (g *GoogleOAuth) HandleCallback(ctx context.Context, code, state, cookieValue string) (GoogleProfile, string, error) {
	payload, err := g.parseStateCookie(cookieValue)
	if err != nil {
		return GoogleProfile{}, "", err
	}
	if subtle.ConstantTimeCompare([]byte(payload.State), []byte(strings.TrimSpace(state))) != 1 {
		return GoogleProfile{}, "", ErrOAuthStateInvalid
	}
	code = strings.TrimSpace(code)
	if code == "" {
		return GoogleProfile{}, "", fmt.Errorf("%w: thiếu code", ErrOAuthExchangeFailed)
	}
	token, err := g.oauth.Exchange(ctx, code, oauth2.VerifierOption(payload.Verifier))
	if err != nil {
		return GoogleProfile{}, "", fmt.Errorf("%w: %v", ErrOAuthExchangeFailed, err)
	}
	rawIDToken, ok := token.Extra("id_token").(string)
	if !ok || strings.TrimSpace(rawIDToken) == "" {
		return GoogleProfile{}, "", fmt.Errorf("%w: thiếu id_token", ErrGoogleIDTokenInvalid)
	}
	profile, err := g.VerifyIDToken(ctx, rawIDToken, payload.Nonce)
	if err != nil {
		return GoogleProfile{}, "", err
	}
	return profile, sanitizeReturnTo(payload.ReturnTo), nil
}
