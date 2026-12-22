package auth_test

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"sutraapp/server/internal/auth"
)

var googleTestSecret = []byte("sutraapp-google-oauth-test-secret-32bytes!")

type localOIDC struct {
	server *httptest.Server
	issuer string
	key    *rsa.PrivateKey
	kid    string

	clientID     string
	clientSecret string
	redirectURL  string
	now          *time.Time

	mu                sync.Mutex
	expectedChallenge string
	nextIDToken       string
	tokenRequests     []url.Values
	basicAuthSeen     bool
}

func newLocalOIDC(t *testing.T) *localOIDC {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("sinh RSA key lỗi: %v", err)
	}
	nowVal := time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)
	o := &localOIDC{
		key:          key,
		kid:          "test-key-1",
		clientID:     "google-client-id.apps.googleusercontent.com",
		clientSecret: "google-client-secret",
		redirectURL:  "https://app.test/api/v1/auth/google/callback",
		now:          &nowVal,
	}
	mux := http.NewServeMux()
	o.server = httptest.NewServer(mux)
	o.issuer = o.server.URL

	mux.HandleFunc("/.well-known/openid-configuration", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"issuer":                                o.issuer,
			"authorization_endpoint":                o.issuer + "/auth",
			"token_endpoint":                        o.issuer + "/token",
			"jwks_uri":                              o.issuer + "/jwks",
			"response_types_supported":              []string{"code"},
			"subject_types_supported":               []string{"public"},
			"id_token_signing_alg_values_supported": []string{"RS256"},
		})
	})
	mux.HandleFunc("/jwks", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		n := base64.RawURLEncoding.EncodeToString(o.key.N.Bytes())
		e := base64.RawURLEncoding.EncodeToString(big.NewInt(int64(o.key.E)).Bytes())
		_ = json.NewEncoder(w).Encode(map[string]any{
			"keys": []map[string]any{{
				"kty": "RSA", "use": "sig", "alg": "RS256", "kid": o.kid, "n": n, "e": e,
			}},
		})
	})
	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "bad form", http.StatusBadRequest)
			return
		}
		o.mu.Lock()
		o.tokenRequests = append(o.tokenRequests, r.PostForm)
		expected := o.expectedChallenge
		idToken := o.nextIDToken
		o.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		if r.PostForm.Get("code") != "good-code" {
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]any{"error": "invalid_grant", "error_description": "code dùng rồi"})
			return
		}
		verifier := r.PostForm.Get("code_verifier")
		sum := sha256.Sum256([]byte(verifier))
		if verifier == "" || base64.RawURLEncoding.EncodeToString(sum[:]) != expected {
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]any{"error": "invalid_grant", "error_description": "PKCE sai"})
			return
		}
		resp := map[string]any{
			"access_token": "google-access-token",
			"token_type":   "Bearer",
			"expires_in":   3600,
		}
		if idToken != "" {
			resp["id_token"] = idToken
		}
		_ = json.NewEncoder(w).Encode(resp)
	})
	t.Cleanup(o.server.Close)
	return o
}

func (o *localOIDC) newGoogle(t *testing.T) *auth.GoogleOAuth {
	t.Helper()
	g, err := auth.NewGoogleOAuth(auth.GoogleConfig{
		ClientID:     o.clientID,
		ClientSecret: o.clientSecret,
		RedirectURL:  o.redirectURL,
		Issuer:       o.issuer,
		AuthURL:      o.issuer + "/auth",
		TokenURL:     o.issuer + "/token",
		Secret:       googleTestSecret,
		Now:          func() time.Time { return *o.now },
	})
	if err != nil {
		t.Fatalf("NewGoogleOAuth lỗi: %v", err)
	}
	return g
}

func (o *localOIDC) baseClaims() jwt.MapClaims {
	now := *o.now
	return jwt.MapClaims{
		"iss":            o.issuer,
		"aud":            o.clientID,
		"azp":            o.clientID,
		"sub":            "google-sub-123",
		"exp":            now.Add(time.Hour).Unix(),
		"iat":            now.Unix(),
		"nonce":          "nonce-placeholder",
		"email":          "NguoiDung@Example.com",
		"email_verified": true,
		"name":           "Người Dùng Google",
		"picture":        "https://example.com/avatar.png",
	}
}

func (o *localOIDC) signClaims(t *testing.T, key *rsa.PrivateKey, kid string, claims jwt.MapClaims) string {
	t.Helper()
	tok := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	if kid != "" {
		tok.Header["kid"] = kid
	}
	raw, err := tok.SignedString(key)
	if err != nil {
		t.Fatalf("ký ID token test lỗi: %v", err)
	}
	return raw
}

func nonceFromAuthURL(t *testing.T, rawURL string) (nonce, state, challenge string) {
	t.Helper()
	u, err := url.Parse(rawURL)
	if err != nil {
		t.Fatalf("parse auth URL lỗi: %v", err)
	}
	q := u.Query()
	return q.Get("nonce"), q.Get("state"), q.Get("code_challenge")
}

func TestGoogleOAuthStartAuthPKCEStateNonceAndConfig(t *testing.T) {
	oidcSrv := newLocalOIDC(t)
	g := oidcSrv.newGoogle(t)

	authURL, cookieVal, err := g.StartAuth("/kinh/phap-hoa?x=1")
	if err != nil {
		t.Fatalf("StartAuth lỗi: %v", err)
	}
	u, err := url.Parse(authURL)
	if err != nil {
		t.Fatalf("parse auth URL lỗi: %v", err)
	}
	if !strings.HasPrefix(authURL, oidcSrv.issuer+"/auth?") {
		t.Errorf("auth URL không trỏ tới endpoint cấu hình: %s", authURL)
	}
	q := u.Query()
	if q.Get("response_type") != "code" || q.Get("client_id") != oidcSrv.clientID || q.Get("redirect_uri") != oidcSrv.redirectURL {
		t.Errorf("query OAuth cơ bản sai: %v", q)
	}
	scopes := strings.Fields(q.Get("scope"))
	for _, want := range []string{"openid", "email", "profile"} {
		found := false
		for _, sc := range scopes {
			if sc == want {
				found = true
			}
		}
		if !found {
			t.Errorf("scope thiếu %q: %v", want, scopes)
		}
	}
	nonce, state, challenge := nonceFromAuthURL(t, authURL)
	if len(state) < 40 || len(nonce) < 40 || state == nonce {
		t.Errorf("state/nonce phải đủ dài và khác nhau: state=%q nonce=%q", state, nonce)
	}
	if len(challenge) != 43 || q.Get("code_challenge_method") != "S256" {
		t.Errorf("PKCE challenge sai: len=%d method=%q", len(challenge), q.Get("code_challenge_method"))
	}
	if cookieVal == "" || strings.Contains(cookieVal, nonce) || strings.Contains(cookieVal, state) {
		t.Errorf("cookie state phải được ký/không lộ raw: %q", cookieVal)
	}

	// StartAuth lần hai sinh state/nonce/challenge khác.
	authURL2, cookie2, err := g.StartAuth("")
	if err != nil {
		t.Fatalf("StartAuth lần 2 lỗi: %v", err)
	}
	nonce2, state2, challenge2 := nonceFromAuthURL(t, authURL2)
	if state2 == state || nonce2 == nonce || challenge2 == challenge || cookie2 == cookieVal {
		t.Error("mỗi phiên OAuth phải sinh state/nonce/PKCE mới")
	}

	// Cấu hình thiếu/sai bị từ chối.
	badCfgs := []auth.GoogleConfig{
		{ClientSecret: "s", RedirectURL: "https://app.test/cb", Secret: googleTestSecret},
		{ClientID: "id", RedirectURL: "https://app.test/cb", Secret: googleTestSecret},
		{ClientID: "id", ClientSecret: "s", Secret: googleTestSecret},
		{ClientID: "id", ClientSecret: "s", RedirectURL: "https://app.test/cb", Secret: []byte("ngắn")},
	}
	for i, cfg := range badCfgs {
		if _, err := auth.NewGoogleOAuth(cfg); err == nil {
			t.Errorf("config thiếu #%d phải bị từ chối", i)
		}
	}
}

func TestGoogleOAuthHandleCallbackPKCEStateAndTokenExchange(t *testing.T) {
	oidcSrv := newLocalOIDC(t)
	g := oidcSrv.newGoogle(t)

	authURL, cookieVal, err := g.StartAuth("/kinh/phap-hoa?x=1")
	if err != nil {
		t.Fatalf("StartAuth lỗi: %v", err)
	}
	nonce, state, challenge := nonceFromAuthURL(t, authURL)
	claims := oidcSrv.baseClaims()
	claims["nonce"] = nonce
	idToken := oidcSrv.signClaims(t, oidcSrv.key, oidcSrv.kid, claims)
	oidcSrv.mu.Lock()
	oidcSrv.expectedChallenge = challenge
	oidcSrv.nextIDToken = idToken
	oidcSrv.mu.Unlock()

	profile, returnTo, err := g.HandleCallback(context.Background(), "good-code", state, cookieVal)
	if err != nil {
		t.Fatalf("HandleCallback lỗi: %v", err)
	}
	if returnTo != "/kinh/phap-hoa?x=1" {
		t.Errorf("returnTo = %q, muốn /kinh/phap-hoa?x=1", returnTo)
	}
	if profile.Sub != "google-sub-123" || profile.Email != "nguoidung@example.com" ||
		!profile.EmailVerified || profile.Name != "Người Dùng Google" ||
		profile.Picture != "https://example.com/avatar.png" {
		t.Errorf("profile Google sai: %+v", profile)
	}
	oidcSrv.mu.Lock()
	reqs := append([]url.Values(nil), oidcSrv.tokenRequests...)
	oidcSrv.mu.Unlock()
	if len(reqs) != 1 {
		t.Fatalf("số request token = %d, muốn 1", len(reqs))
	}
	form := reqs[0]
	if form.Get("code") != "good-code" || form.Get("grant_type") != "authorization_code" ||
		form.Get("redirect_uri") != oidcSrv.redirectURL || form.Get("client_id") != oidcSrv.clientID ||
		form.Get("client_secret") != oidcSrv.clientSecret || form.Get("code_verifier") == "" {
		t.Errorf("form token exchange sai: %v", form)
	}

	// State/sai cookie/hết hạn/tampering đều bị từ chối.
	if _, _, err := g.HandleCallback(context.Background(), "good-code", "state-sai", cookieVal); !errors.Is(err, auth.ErrOAuthStateInvalid) {
		t.Errorf("state sai err = %v, muốn ErrOAuthStateInvalid", err)
	}
	if _, _, err := g.HandleCallback(context.Background(), "good-code", state, cookieVal+"x"); !errors.Is(err, auth.ErrOAuthStateInvalid) {
		t.Errorf("cookie bị sửa err = %v, muốn ErrOAuthStateInvalid", err)
	}
	if _, _, err := g.HandleCallback(context.Background(), "good-code", state, ""); !errors.Is(err, auth.ErrOAuthStateInvalid) {
		t.Errorf("thiếu cookie err = %v, muốn ErrOAuthStateInvalid", err)
	}
	*oidcSrv.now = oidcSrv.now.Add(11 * time.Minute)
	if _, _, err := g.HandleCallback(context.Background(), "good-code", state, cookieVal); !errors.Is(err, auth.ErrOAuthStateInvalid) {
		t.Errorf("cookie quá hạn err = %v, muốn ErrOAuthStateInvalid", err)
	}
	*oidcSrv.now = oidcSrv.now.Add(-11 * time.Minute)

	// Token exchange lỗi (code đã dùng) map rõ ràng.
	if _, _, err := g.HandleCallback(context.Background(), "bad-code", state, cookieVal); err == nil {
		t.Error("code sai phải lỗi")
	} else if !errors.Is(err, auth.ErrOAuthExchangeFailed) && !errors.Is(err, auth.ErrGoogleUnavailable) {
		t.Errorf("code sai err = %v, muốn ErrOAuthExchangeFailed", err)
	}

	// Thiếu id_token trong phản hồi token endpoint.
	authURL2, cookie2, _ := g.StartAuth("")
	nonce2, state2, challenge2 := nonceFromAuthURL(t, authURL2)
	oidcSrv.mu.Lock()
	oidcSrv.expectedChallenge = challenge2
	oidcSrv.nextIDToken = ""
	oidcSrv.mu.Unlock()
	if _, _, err := g.HandleCallback(context.Background(), "good-code", state2, cookie2); !errors.Is(err, auth.ErrGoogleIDTokenInvalid) {
		t.Errorf("thiếu id_token err = %v, muốn ErrGoogleIDTokenInvalid (nonce=%q)", err, nonce2)
	}
}

func TestGoogleOAuthVerifyIDTokenValidationCases(t *testing.T) {
	oidcSrv := newLocalOIDC(t)
	g := oidcSrv.newGoogle(t)

	// Lấy nonce thật từ StartAuth.
	authURL, _, err := g.StartAuth("")
	if err != nil {
		t.Fatalf("StartAuth lỗi: %v", err)
	}
	nonce, _, _ := nonceFromAuthURL(t, authURL)

	valid := oidcSrv.signClaims(t, oidcSrv.key, oidcSrv.kid, func() jwt.MapClaims {
		c := oidcSrv.baseClaims()
		c["nonce"] = nonce
		return c
	}())
	profile, err := g.VerifyIDToken(context.Background(), valid, nonce)
	if err != nil {
		t.Fatalf("VerifyIDToken hợp lệ lỗi: %v", err)
	}
	if profile.Sub != "google-sub-123" || profile.Email != "nguoidung@example.com" || !profile.EmailVerified {
		t.Fatalf("profile từ VerifyIDToken sai: %+v", profile)
	}

	otherKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("sinh key khác lỗi: %v", err)
	}
	clone := func() jwt.MapClaims {
		c := oidcSrv.baseClaims()
		c["nonce"] = nonce
		return c
	}

	t.Run("sai chữ ký", func(t *testing.T) {
		raw := oidcSrv.signClaims(t, otherKey, oidcSrv.kid, clone())
		if _, err := g.VerifyIDToken(context.Background(), raw, nonce); err == nil {
			t.Fatal("token sai chữ ký phải lỗi")
		}
	})
	t.Run("sai kid", func(t *testing.T) {
		raw := oidcSrv.signClaims(t, oidcSrv.key, "kid-khac", clone())
		if _, err := g.VerifyIDToken(context.Background(), raw, nonce); err == nil {
			t.Fatal("token sai kid phải lỗi")
		}
	})
	cases := []struct {
		name         string
		mutate       func(jwt.MapClaims)
		wantErr      error
		justAnyError bool
	}{
		{"sai iss", func(c jwt.MapClaims) { c["iss"] = "https://accounts.google.com.evil" }, nil, true},
		{"sai aud", func(c jwt.MapClaims) { c["aud"] = "other-client" }, nil, true},
		{"hết hạn", func(c jwt.MapClaims) { c["exp"] = oidcSrv.now.Add(-time.Minute).Unix() }, nil, true},
		{"iat tương lai xa", func(c jwt.MapClaims) { c["iat"] = oidcSrv.now.Add(10 * time.Minute).Unix() }, nil, true},
		{"thiếu iat", func(c jwt.MapClaims) { delete(c, "iat") }, nil, true},
		{"nonce sai", func(c jwt.MapClaims) { c["nonce"] = "nonce-khac" }, nil, true},
		{"thiếu nonce", func(c jwt.MapClaims) { delete(c, "nonce") }, nil, true},
		{"thiếu sub", func(c jwt.MapClaims) { delete(c, "sub") }, nil, true},
		{"sub rỗng", func(c jwt.MapClaims) { c["sub"] = "   " }, nil, true},
		{"email_verified false", func(c jwt.MapClaims) { c["email_verified"] = false }, auth.ErrGoogleEmailUnverified, false},
		{"thiếu email_verified", func(c jwt.MapClaims) { delete(c, "email_verified") }, auth.ErrGoogleEmailUnverified, false},
		{"thiếu email", func(c jwt.MapClaims) { delete(c, "email") }, nil, true},
		{"email sai", func(c jwt.MapClaims) { c["email"] = "khong-phai-email" }, nil, true},
		{"azp sai", func(c jwt.MapClaims) { c["azp"] = "other-azp" }, nil, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			claims := clone()
			tc.mutate(claims)
			raw := oidcSrv.signClaims(t, oidcSrv.key, oidcSrv.kid, claims)
			_, err := g.VerifyIDToken(context.Background(), raw, nonce)
			if err == nil {
				t.Fatal("token phải bị từ chối")
			}
			if tc.wantErr != nil && !errors.Is(err, tc.wantErr) {
				t.Errorf("err = %v, muốn errors.Is(%v)", err, tc.wantErr)
			}
		})
	}

	// Expected nonce rỗng/khác cũng bị từ chối.
	if _, err := g.VerifyIDToken(context.Background(), valid, ""); err == nil {
		t.Error("expected nonce rỗng phải lỗi")
	}
	if _, err := g.VerifyIDToken(context.Background(), valid, "other"); err == nil {
		t.Error("expected nonce khác phải lỗi")
	}
	if _, err := g.VerifyIDToken(context.Background(), "không-phải-jwt", nonce); err == nil {
		t.Error("token rác phải lỗi")
	}
}
