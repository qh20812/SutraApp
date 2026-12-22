package auth_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"sutraapp/server/internal/auth"
)

func TestCookieBuildersAttributes(t *testing.T) {
	if auth.CookieAccess != "__Host-sutraapp-access" || auth.CookieRefresh != "__Host-sutraapp-refresh" || auth.CookieOAuthState != "__Host-sutraapp-oauth-state" {
		t.Fatalf("tên cookie sai: %q %q %q", auth.CookieAccess, auth.CookieRefresh, auth.CookieOAuthState)
	}
	if auth.CookieOAuthStateTTL != 10*time.Minute {
		t.Errorf("CookieOAuthStateTTL = %v, muốn 10m", auth.CookieOAuthStateTTL)
	}

	access := auth.NewAccessCookie("access-token", 15*time.Minute, true)
	assertSessionCookie(t, "access", access, auth.CookieAccess, "access-token", 900)
	refresh := auth.NewRefreshCookie("refresh-token", 30*24*time.Hour, true)
	assertSessionCookie(t, "refresh", refresh, auth.CookieRefresh, "refresh-token", 30*24*3600)
	oauth := auth.NewOAuthStateCookie("state-value", true)
	assertSessionCookie(t, "oauth", oauth, auth.CookieOAuthState, "state-value", 600)

	// Secure false chỉ dùng khi cấu hình dev tắt COOKIE_SECURE; vẫn giữ đủ thuộc tính khác.
	insecure := auth.NewAccessCookie("tok", 15*time.Minute, false)
	if insecure.Secure {
		t.Error("Secure false phải tôn trọng tham số secure=false")
	}
	if !insecure.HttpOnly || insecure.SameSite != http.SameSiteLaxMode || insecure.Path != "/" {
		t.Errorf("cookie insecure mất thuộc tính: %+v", insecure)
	}

	for _, tc := range []struct {
		name string
		c    *http.Cookie
		want string
	}{
		{"access", auth.ClearAccessCookie(true), auth.CookieAccess},
		{"refresh", auth.ClearRefreshCookie(true), auth.CookieRefresh},
		{"oauth", auth.ClearOAuthStateCookie(true), auth.CookieOAuthState},
	} {
		if tc.c.Name != tc.want || tc.c.Value != "" {
			t.Errorf("clear %s: name=%q value=%q", tc.name, tc.c.Name, tc.c.Value)
		}
		if tc.c.MaxAge >= 0 {
			t.Errorf("clear %s phải MaxAge âm (Set-Cookie Max-Age=0), được %d", tc.name, tc.c.MaxAge)
		}
		if !tc.c.HttpOnly || !tc.c.Secure || tc.c.Path != "/" || tc.c.Domain != "" || tc.c.SameSite != http.SameSiteLaxMode {
			t.Errorf("clear %s mất thuộc tính: %+v", tc.name, tc.c)
		}
		if !strings.Contains(tc.c.String(), "Max-Age=0") {
			t.Errorf("clear %s String() không có Max-Age=0: %s", tc.name, tc.c.String())
		}
	}
}

func assertSessionCookie(t *testing.T, label string, c *http.Cookie, name, value string, maxAge int) {
	t.Helper()
	if c == nil {
		t.Fatalf("cookie %s nil", label)
	}
	if c.Name != name || c.Value != value {
		t.Errorf("%s name/value = %q/%q, muốn %q/%q", label, c.Name, c.Value, name, value)
	}
	if c.Path != "/" || c.Domain != "" {
		t.Errorf("%s Path/Domain = %q/%q, muốn / và rỗng", label, c.Path, c.Domain)
	}
	if !c.Secure || !c.HttpOnly {
		t.Errorf("%s phải Secure+HttpOnly: %+v", label, c)
	}
	if c.SameSite != http.SameSiteLaxMode {
		t.Errorf("%s SameSite = %v, muốn Lax", label, c.SameSite)
	}
	if c.MaxAge != maxAge {
		t.Errorf("%s MaxAge = %d, muốn %d", label, c.MaxAge, maxAge)
	}
}
