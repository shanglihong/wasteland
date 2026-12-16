package utils

import (
	"errors"
	"io"
	"net/http"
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
