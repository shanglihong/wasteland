package weread

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/shanglihong/wasteland/backend/src/common/config"
	domainuser "github.com/shanglihong/wasteland/backend/src/domain/user"
)

const testGatewayURL = "https://i.weread.qq.com/api/agent/gateway"

func TestNewCredentialVerifier_ValidatesConfig(t *testing.T) {
	t.Parallel()

	_, err := NewCredentialVerifier(config.UserWeReadConfig{
		GatewayURL:   "invalid-url",
		SkillVersion: "1.0.6",
		HTTPTimeout:  time.Second,
	}, nil)
	if err == nil {
		t.Fatal("expected error for invalid gateway_url")
	}

	customClient := &http.Client{}
	verifier, err := NewCredentialVerifier(config.UserWeReadConfig{
		GatewayURL:   testGatewayURL,
		SkillVersion: "1.0.6",
		HTTPTimeout:  3 * time.Second,
	}, customClient)
	if err != nil {
		t.Fatalf("NewCredentialVerifier() unexpected error: %v", err)
	}
	if verifier.httpClient.Timeout != 3*time.Second {
		t.Fatalf("httpClient.Timeout = %v, want fallback 3s", verifier.httpClient.Timeout)
	}
	if customClient.Timeout != 0 {
		t.Fatalf("expected original customClient not mutated, got Timeout=%v", customClient.Timeout)
	}
}

func TestCredentialVerifier_Verify_Success(t *testing.T) {
	t.Parallel()

	const testKey = "wrk-test-valid-secret-9988"

	var (
		gotMethod string
		gotURL    string
		gotAuth   string
		gotCT     string
		gotBody   map[string]any
	)
	client := newHandlerHTTPClient(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotURL = r.URL.String()
		gotAuth = r.Header.Get("Authorization")
		gotCT = r.Header.Get("Content-Type")
		defer r.Body.Close()
		if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
			t.Errorf("decode request body: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"books":[],"totalBookCount":0,"totalNoteCount":0}`))
	}))

	verifier, err := NewCredentialVerifier(config.UserWeReadConfig{
		GatewayURL:   testGatewayURL,
		SkillVersion: "1.0.6",
		HTTPTimeout:  2 * time.Second,
	}, client)
	if err != nil {
		t.Fatalf("NewCredentialVerifier() unexpected error = %v", err)
	}

	if verifier.Provider() != domainuser.CredentialProviderWeRead {
		t.Fatalf("Provider() = %q, want %q", verifier.Provider(), domainuser.CredentialProviderWeRead)
	}

	if err := verifier.Verify(context.Background(), "  "+testKey+"  "); err != nil {
		t.Fatalf("Verify() unexpected error = %v", err)
	}

	if gotMethod != http.MethodPost {
		t.Fatalf("method = %q, want POST", gotMethod)
	}
	if gotURL != testGatewayURL {
		t.Fatalf("url = %q, want %q", gotURL, testGatewayURL)
	}
	if gotAuth != "Bearer "+testKey {
		t.Fatalf("Authorization = %q, want Bearer %s", gotAuth, testKey)
	}
	if gotCT != "application/json" {
		t.Fatalf("Content-Type = %q, want application/json", gotCT)
	}
	if gotBody["api_name"] != "/user/notebooks" {
		t.Fatalf("api_name = %v, want /user/notebooks", gotBody["api_name"])
	}
	if gotBody["count"] != float64(1) {
		t.Fatalf("count = %v, want 1", gotBody["count"])
	}
	if gotBody["skill_version"] != "1.0.6" {
		t.Fatalf("skill_version = %v, want 1.0.6", gotBody["skill_version"])
	}
}

func TestCredentialVerifier_Verify_SuccessExplicitZeroErrCode(t *testing.T) {
	t.Parallel()

	client := newHandlerHTTPClient(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"errcode":0,"books":[]}`))
	}))

	verifier, err := NewCredentialVerifier(config.UserWeReadConfig{
		GatewayURL:   testGatewayURL,
		SkillVersion: "1.0.6",
		HTTPTimeout:  2 * time.Second,
	}, client)
	if err != nil {
		t.Fatalf("NewCredentialVerifier() error = %v", err)
	}

	if err := verifier.Verify(context.Background(), "wrk-valid-key-0001"); err != nil {
		t.Fatalf("Verify() unexpected error = %v", err)
	}
}

func TestCredentialVerifier_Verify_RejectedCases(t *testing.T) {
	t.Parallel()

	const testKey = "wrk-rejected-secret-1234"

	cases := []struct {
		name   string
		status int
		body   string
	}{
		{
			name:   "http 401",
			status: http.StatusUnauthorized,
			body:   `{"errmsg":"unauthorized"}`,
		},
		{
			name:   "http 403",
			status: http.StatusForbidden,
			body:   `{"errmsg":"forbidden"}`,
		},
		{
			name:   "errcode -2010 user not found",
			status: http.StatusOK,
			body:   `{"errcode":-2010,"errmsg":"用户不存在"}`,
		},
		{
			name:   "errcode -2012 token expired",
			status: http.StatusOK,
			body:   `{"errcode":-2012,"errmsg":"登录态失效"}`,
		},
		{
			name:   "errCode camelCase -2013 signature invalid",
			status: http.StatusOK,
			body:   `{"errCode":-2013,"errMsg":"鉴权失败"}`,
		},
		{
			name:   "http 400 with errcode -2013",
			status: http.StatusBadRequest,
			body:   `{"errcode":-2013,"errmsg":"invalid token"}`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			client := newHandlerHTTPClient(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))

			verifier, err := NewCredentialVerifier(config.UserWeReadConfig{
				GatewayURL:   testGatewayURL,
				SkillVersion: "1.0.6",
				HTTPTimeout:  2 * time.Second,
			}, client)
			if err != nil {
				t.Fatalf("NewCredentialVerifier() error = %v", err)
			}

			err = verifier.Verify(context.Background(), testKey)
			if !errors.Is(err, domainuser.ErrCredentialVerifyRejected) {
				t.Fatalf("Verify() error = %v, want ErrCredentialVerifyRejected", err)
			}
			if strings.Contains(err.Error(), testKey) {
				t.Fatalf("Verify() error leaked secret key: %q", err.Error())
			}
		})
	}
}

func TestCredentialVerifier_Verify_UnavailableCases(t *testing.T) {
	t.Parallel()

	const testKey = "wrk-unavailable-secret-5678"

	cases := []struct {
		name   string
		status int
		body   string
		header map[string]string
	}{
		{
			name:   "http 500",
			status: http.StatusInternalServerError,
			body:   `{"errmsg":"server error"}`,
		},
		{
			name:   "http 429",
			status: http.StatusTooManyRequests,
			body:   `{"errmsg":"rate limited"}`,
		},
		{
			name:   "redirect blocked",
			status: http.StatusFound,
			header: map[string]string{"Location": "https://evil.example.com/steal"},
			body:   "",
		},
		{
			name:   "non-json html page",
			status: http.StatusOK,
			body:   `<html><body>gateway error</body></html>`,
		},
		{
			name:   "json null",
			status: http.StatusOK,
			body:   `null`,
		},
		{
			name:   "unknown non-zero errcode",
			status: http.StatusOK,
			body:   `{"errcode":-1,"errmsg":"system busy"}`,
		},
		{
			name:   "non-integer string errcode fail-closed",
			status: http.StatusOK,
			body:   `{"errcode":"INVALID_TOKEN","errmsg":"bad token"}`,
		},
		{
			name:   "non-integer boolean errCode fail-closed",
			status: http.StatusOK,
			body:   `{"errCode":true}`,
		},
		{
			name:   "empty json object fail-closed",
			status: http.StatusOK,
			body:   `{}`,
		},
		{
			name:   "unrecognized proxy error payload fail-closed",
			status: http.StatusOK,
			body:   `{"code":401,"msg":"unauthorized"}`,
		},
		{
			name:   "oversized body",
			status: http.StatusOK,
			body:   `{"data":"` + strings.Repeat("a", maxVerifyBodyBytes+64) + `"}`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			calls := 0
			client := newHandlerHTTPClient(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				calls++
				for k, v := range tc.header {
					w.Header().Set(k, v)
				}
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))

			verifier, err := NewCredentialVerifier(config.UserWeReadConfig{
				GatewayURL:   testGatewayURL,
				SkillVersion: "1.0.6",
				HTTPTimeout:  2 * time.Second,
			}, client)
			if err != nil {
				t.Fatalf("NewCredentialVerifier() error = %v", err)
			}

			err = verifier.Verify(context.Background(), testKey)
			if !errors.Is(err, domainuser.ErrCredentialVerifyUnavailable) {
				t.Fatalf("Verify() error = %v, want ErrCredentialVerifyUnavailable", err)
			}
			if calls != 1 {
				t.Fatalf("expected exactly 1 HTTP request (no redirect follow), got %d", calls)
			}
			if strings.Contains(err.Error(), testKey) {
				t.Fatalf("Verify() error leaked secret key: %q", err.Error())
			}
		})
	}
}

func TestCredentialVerifier_Verify_TransportErrorAndInvalidFormat(t *testing.T) {
	t.Parallel()

	client := &http.Client{
		Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
			return nil, context.DeadlineExceeded
		}),
	}

	verifier, err := NewCredentialVerifier(config.UserWeReadConfig{
		GatewayURL:   testGatewayURL,
		SkillVersion: "1.0.6",
		HTTPTimeout:  time.Second,
	}, client)
	if err != nil {
		t.Fatalf("NewCredentialVerifier() error = %v", err)
	}

	if err := verifier.Verify(context.Background(), "invalid-key-without-prefix"); !errors.Is(err, domainuser.ErrInvalidCredentialSecret) {
		t.Fatalf("Verify(invalid) error = %v, want ErrInvalidCredentialSecret", err)
	}

	const timeoutKey = "wrk-timeout-secret-0001"
	err = verifier.Verify(context.Background(), timeoutKey)
	if !errors.Is(err, domainuser.ErrCredentialVerifyUnavailable) {
		t.Fatalf("Verify(timeout) error = %v, want ErrCredentialVerifyUnavailable", err)
	}
	if strings.Contains(err.Error(), timeoutKey) {
		t.Fatalf("Verify(timeout) error leaked secret key: %q", err.Error())
	}
}
