package auth

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestCookieConfigAndRead(t *testing.T) {
	if err := (CookieConfig{Name: "wasteland_session"}).Validate(); err != nil {
		t.Fatalf("Validate(valid) unexpected error: %v", err)
	}
	for _, bad := range []string{"", "bad name", "a;b", "a=b"} {
		if err := (CookieConfig{Name: bad}).Validate(); err == nil {
			t.Fatalf("Validate(%q) expected error, got nil", bad)
		}
	}

	if got := ReadSessionCookie(nil, "wasteland_session"); got != "" {
		t.Fatalf("ReadSessionCookie(nil) = %q, want empty", got)
	}
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	if got := ReadSessionCookie(req, ""); got != "" {
		t.Fatalf("ReadSessionCookie(empty name) = %q, want empty", got)
	}
	if got := ReadSessionCookie(req, "wasteland_session"); got != "" {
		t.Fatalf("ReadSessionCookie(missing) = %q, want empty", got)
	}
	req.AddCookie(&http.Cookie{Name: "wasteland_session", Value: "sid_read_ok"})
	if got := ReadSessionCookie(req, "wasteland_session"); got != "sid_read_ok" {
		t.Fatalf("ReadSessionCookie(present) = %q, want %q", got, "sid_read_ok")
	}
}

func TestCookieHelpers(t *testing.T) {
	rec := httptest.NewRecorder()
	SetSessionCookie(rec, CookieConfig{Name: "wasteland_session", Secure: true}, "sid_opaque_123", 7*24*time.Hour)

	setHeader := rec.Header().Get("Set-Cookie")
	for _, want := range []string{
		"wasteland_session=sid_opaque_123",
		"Path=/",
		"Max-Age=604800",
		"HttpOnly",
		"Secure",
		"SameSite=Lax",
	} {
		if !strings.Contains(setHeader, want) {
			t.Fatalf("Set-Cookie = %q, missing %q", setHeader, want)
		}
	}

	clearRec := httptest.NewRecorder()
	ClearSessionCookie(clearRec, CookieConfig{Name: "wasteland_session", Secure: false})

	clearHeader := clearRec.Header().Get("Set-Cookie")
	for _, want := range []string{
		"wasteland_session=",
		"Path=/",
		"Max-Age=0",
		"HttpOnly",
		"SameSite=Lax",
	} {
		if !strings.Contains(clearHeader, want) {
			t.Fatalf("Clear Set-Cookie = %q, missing %q", clearHeader, want)
		}
	}
	if strings.Contains(clearHeader, "Secure") {
		t.Fatalf("expected non-secure clear cookie, got %q", clearHeader)
	}

	subSecondRec := httptest.NewRecorder()
	SetSessionCookie(subSecondRec, CookieConfig{Name: "wasteland_session"}, "sid_short", 500*time.Millisecond)
	if !strings.Contains(subSecondRec.Header().Get("Set-Cookie"), "Max-Age=1") {
		t.Fatalf("expected sub-second ttl to clamp to Max-Age=1, got %q", subSecondRec.Header().Get("Set-Cookie"))
	}

	nonPositiveRec := httptest.NewRecorder()
	SetSessionCookie(nonPositiveRec, CookieConfig{Name: "wasteland_session"}, "sid_zero", 0)
	if !strings.Contains(nonPositiveRec.Header().Get("Set-Cookie"), "Max-Age=0") {
		t.Fatalf("expected non-positive ttl to clear cookie with Max-Age=0, got %q", nonPositiveRec.Header().Get("Set-Cookie"))
	}

	emptyIDRec := httptest.NewRecorder()
	SetSessionCookie(emptyIDRec, CookieConfig{Name: "wasteland_session"}, "", time.Hour)
	if !strings.Contains(emptyIDRec.Header().Get("Set-Cookie"), "Max-Age=0") {
		t.Fatalf("expected empty sessionID to clear cookie with Max-Age=0, got %q", emptyIDRec.Header().Get("Set-Cookie"))
	}
}

func TestOAuthStateCookieHelpers(t *testing.T) {
	rec := httptest.NewRecorder()
	SetOAuthStateCookie(rec, true, "state_opaque_123", 10*time.Minute)

	setHeader := rec.Header().Get("Set-Cookie")
	for _, want := range []string{
		"wasteland_oauth_state=state_opaque_123",
		"Path=/api/auth/lark/callback",
		"Max-Age=600",
		"HttpOnly",
		"Secure",
		"SameSite=Lax",
	} {
		if !strings.Contains(setHeader, want) {
			t.Fatalf("Set-Cookie = %q, missing %q", setHeader, want)
		}
	}

	req := httptest.NewRequest(http.MethodGet, LarkCallbackPath, nil)
	req.AddCookie(&http.Cookie{Name: DefaultOAuthStateCookieName, Value: "state_opaque_123"})
	if got := ReadOAuthStateCookie(req); got != "state_opaque_123" {
		t.Fatalf("ReadOAuthStateCookie() = %q, want %q", got, "state_opaque_123")
	}

	clearRec := httptest.NewRecorder()
	ClearOAuthStateCookie(clearRec, false)
	clearHeader := clearRec.Header().Get("Set-Cookie")
	if !strings.Contains(clearHeader, "wasteland_oauth_state=") || !strings.Contains(clearHeader, "Path=/api/auth/lark/callback") || !strings.Contains(clearHeader, "Max-Age=0") {
		t.Fatalf("unexpected clear oauth state cookie: %q", clearHeader)
	}
}
