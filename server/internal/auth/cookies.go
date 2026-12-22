package auth

import (
	"net/http"
	"time"
)

const (
	CookieAccess     = "__Host-sutraapp-access"
	CookieRefresh    = "__Host-sutraapp-refresh"
	CookieOAuthState = "__Host-sutraapp-oauth-state"

	CookieOAuthStateTTL = 10 * time.Minute
)

func newSessionCookie(name, value string, ttl time.Duration, secure bool) *http.Cookie {
	return &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     "/",
		MaxAge:   int(ttl.Seconds()),
		Secure:   secure,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	}
}

func NewAccessCookie(token string, ttl time.Duration, secure bool) *http.Cookie {
	if ttl <= 0 {
		ttl = DefaultAccessTTL
	}
	return newSessionCookie(CookieAccess, token, ttl, secure)
}

func NewRefreshCookie(token string, ttl time.Duration, secure bool) *http.Cookie {
	if ttl <= 0 {
		ttl = 30 * 24 * time.Hour
	}
	return newSessionCookie(CookieRefresh, token, ttl, secure)
}

func NewOAuthStateCookie(value string, secure bool) *http.Cookie {
	return newSessionCookie(CookieOAuthState, value, CookieOAuthStateTTL, secure)
}

func clearSessionCookie(name string, secure bool) *http.Cookie {
	return &http.Cookie{
		Name:     name,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		Secure:   secure,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	}
}

func ClearAccessCookie(secure bool) *http.Cookie {
	return clearSessionCookie(CookieAccess, secure)
}

func ClearRefreshCookie(secure bool) *http.Cookie {
	return clearSessionCookie(CookieRefresh, secure)
}

func ClearOAuthStateCookie(secure bool) *http.Cookie {
	return clearSessionCookie(CookieOAuthState, secure)
}
