package utils

import (
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestCloneNoRedirectClient(t *testing.T) {
	t.Parallel()

	c := CloneNoRedirectClient(nil, 5*time.Second)
	if c.Timeout != 5*time.Second {
		t.Fatalf("Timeout = %v, want 5s", c.Timeout)
	}
	if c.CheckRedirect == nil || !errors.Is(c.CheckRedirect(nil, nil), http.ErrUseLastResponse) {
		t.Fatalf("expected default CheckRedirect to return http.ErrUseLastResponse")
	}

	custom := &http.Client{}
	cloned := CloneNoRedirectClient(custom, 3*time.Second)
	if cloned == custom {
		t.Fatal("expected cloned client to be a distinct pointer")
	}
	if cloned.Timeout != 3*time.Second {
		t.Fatalf("cloned Timeout = %v, want 3s", cloned.Timeout)
	}
	if custom.CheckRedirect != nil {
		t.Fatal("original client must not be mutated")
	}
}

func TestReadLimitedBody(t *testing.T) {
	t.Parallel()

	data, err := ReadLimitedBody(io.NopCloser(strings.NewReader("hello")), 5)
	if err != nil || string(data) != "hello" {
		t.Fatalf("ReadLimitedBody() = (%q, %v), want (hello, nil)", string(data), err)
	}

	_, err = ReadLimitedBody(io.NopCloser(strings.NewReader("123456")), 5)
	if !errors.Is(err, ErrHTTPBodyTooLarge) {
		t.Fatalf("ReadLimitedBody() error = %v, want ErrHTTPBodyTooLarge", err)
	}
}

func TestParseAndSanitizeHTTPURL(t *testing.T) {
	t.Parallel()

	if _, err := ParseHTTPURL("https://example.com/a"); err != nil {
		t.Fatalf("ParseHTTPURL valid failed: %v", err)
	}
	if _, err := ParseHTTPURL("ftp://example.com/a"); err == nil {
		t.Fatal("expected error for ftp scheme")
	}
	if got := SanitizeHTTPURL(" //cdn.example.com/a.jpg ", true); got != "https://cdn.example.com/a.jpg" {
		t.Fatalf("SanitizeHTTPURL(protocol-relative) = %q", got)
	}
	if got := SanitizeHTTPURL("//cdn.example.com/a.jpg", false); got != "" {
		t.Fatalf("SanitizeHTTPURL(strict) = %q, want empty", got)
	}
}

func TestCheckPublicFetchRedirect(t *testing.T) {
	t.Parallel()

	mustReq := func(rawURL string) *http.Request {
		u, err := url.Parse(rawURL)
		if err != nil {
			t.Fatalf("url.Parse(%q) failed: %v", rawURL, err)
		}
		return &http.Request{URL: u}
	}

	// 允许正常的公网 HTTP/HTTPS 重定向（最多 5 跳）
	fiveHops := make([]*http.Request, 5)
	if err := CheckPublicFetchRedirect(mustReq("https://news.example.com/article/1"), fiveHops); err != nil {
		t.Fatalf("expected 5th public redirect allowed, got error: %v", err)
	}

	// 超过 5 跳拒绝
	sixHops := make([]*http.Request, 6)
	if err := CheckPublicFetchRedirect(mustReq("https://news.example.com/article/2"), sixHops); err == nil {
		t.Fatal("expected 6th redirect to be rejected")
	}

	blockedTargets := []string{
		"file:///etc/passwd",
		"ftp://example.com/file",
		"http://localhost/admin",
		"https://sub.localhost./internal",
		"http://127.0.0.1:8080/health",
		"http://[::1]:8080/health",
		"http://10.0.0.1/secret",
		"http://172.16.0.5/secret",
		"http://192.168.1.1/router",
		"http://169.254.169.254/latest/meta-data/",
		"http://[fe80::1]/link-local",
		"http://[fc00::1]/ula",
		"http://0.0.0.0/",
		"http://[::ffff:127.0.0.1]/mapped",
	}
	for _, target := range blockedTargets {
		if err := CheckPublicFetchRedirect(mustReq(target), []*http.Request{mustReq("https://example.com")}); err == nil {
			t.Errorf("expected redirect to %q to be blocked, got nil", target)
		}
	}
}
