package feishu

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	commonauth "github.com/shanglihong/wasteland/backend/src/common/auth"
	"github.com/shanglihong/wasteland/backend/src/common/config"
	domainauth "github.com/shanglihong/wasteland/backend/src/domain/auth"
)

type handlerRoundTripper struct {
	handler http.Handler
}

func (rt handlerRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	rec := httptest.NewRecorder()
	rt.handler.ServeHTTP(rec, req)
	resp := rec.Result()
	resp.Request = req
	return resp, nil
}

type errorRoundTripper struct {
	err error
}

func (rt errorRoundTripper) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, rt.err
}

func newTestClientWithHandler(t *testing.T, handler http.HandlerFunc) *OAuthClient {
	t.Helper()
	cfg := config.FeishuOAuthConfig{
		AppID:               "cli_test_app",
		AppSecret:           "sec_super_secret_value",
		AuthorizeURL:        "https://passport.feishu.cn/suite/passport/oauth/authorize",
		TokenURL:            "https://passport.feishu.cn/suite/passport/oauth/token",
		UserInfoURL:         "https://passport.feishu.cn/suite/passport/oauth/userinfo",
		AllowedRedirectURIs: []string{"http://localhost:5173/api/auth/lark/callback"},
		HTTPTimeout:         3 * time.Second,
	}

	client, err := NewOAuthClient(cfg, nil)
	if err != nil {
		t.Fatalf("NewOAuthClient() unexpected error: %v", err)
	}
	client.httpClient.Transport = handlerRoundTripper{handler: handler}
	return client
}

func TestOAuthClientExchangeCodeSuccess(t *testing.T) {
	var (
		gotTokenMethod      string
		gotTokenContentType string
		gotGrantType        string
		gotClientID         string
		gotClientSecret     string
		gotCode             string
		gotRedirectURI      string
		gotAuthHeader       string
	)

	client := newTestClientWithHandler(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/suite/passport/oauth/token":
			gotTokenMethod = r.Method
			gotTokenContentType = r.Header.Get("Content-Type")
			if err := r.ParseForm(); err != nil {
				t.Errorf("ParseForm() failed: %v", err)
			}
			gotGrantType = r.FormValue("grant_type")
			gotClientID = r.FormValue("client_id")
			gotClientSecret = r.FormValue("client_secret")
			gotCode = r.FormValue("code")
			gotRedirectURI = r.FormValue("redirect_uri")

			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"access_token": "u-secret-access-token",
				"token_type":   "Bearer",
				"expires_in":   7200,
			})
		case "/suite/passport/oauth/userinfo":
			gotAuthHeader = r.Header.Get("Authorization")
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"open_id":    "ou_123456",
				"union_id":   "on_654321",
				"tenant_key": "tk_tenant",
				"name":       "张三",
				"avatar_url": "https://s1-imfile.feishucdn.com/avatar.png",
				"email":      "zhangsan@example.com",
			})
		default:
			http.NotFound(w, r)
		}
	})

	if client.Provider() != commonauth.ProviderFeishu {
		t.Fatalf("Provider() = %q, want %q", client.Provider(), commonauth.ProviderFeishu)
	}

	identity, err := client.ExchangeCode(
		context.Background(),
		"oauth_code_123",
		"http://localhost:5173/api/auth/lark/callback",
	)
	if err != nil {
		t.Fatalf("ExchangeCode() unexpected error: %v", err)
	}

	if gotTokenMethod != http.MethodPost || !strings.HasPrefix(gotTokenContentType, "application/x-www-form-urlencoded") {
		t.Fatalf("unexpected token request method/content-type: %q %q", gotTokenMethod, gotTokenContentType)
	}
	if gotGrantType != "authorization_code" || gotClientID != "cli_test_app" || gotClientSecret != "sec_super_secret_value" ||
		gotCode != "oauth_code_123" || gotRedirectURI != "http://localhost:5173/api/auth/lark/callback" {
		t.Fatalf("unexpected token form values: grant=%q client_id=%q code=%q redirect=%q", gotGrantType, gotClientID, gotCode, gotRedirectURI)
	}
	if gotAuthHeader != "Bearer u-secret-access-token" {
		t.Fatalf("userinfo Authorization = %q, want Bearer u-secret-access-token", gotAuthHeader)
	}
	if identity.Provider != commonauth.ProviderFeishu || identity.OpenID != "ou_123456" ||
		identity.UnionID != "on_654321" || identity.TenantKey != "tk_tenant" ||
		identity.DisplayName != "张三" || identity.AvatarURL != "https://s1-imfile.feishucdn.com/avatar.png" ||
		identity.Email != "zhangsan@example.com" {
		t.Fatalf("unexpected OAuthIdentity: %+v", identity)
	}
}

func TestOAuthClientExchangeCodeFallbackFields(t *testing.T) {
	client := newTestClientWithHandler(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/suite/passport/oauth/token":
			_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "tok_fallback"})
		case "/suite/passport/oauth/userinfo":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"sub":              "ou_from_sub",
				"en_name":          "Alice",
				"avatar_middle":    "https://example.com/middle.png",
				"enterprise_email": "alice@corp.example.com",
			})
		}
	})

	identity, err := client.ExchangeCode(context.Background(), "code_1", "http://localhost:5173/api/auth/lark/callback")
	if err != nil {
		t.Fatalf("ExchangeCode() unexpected error: %v", err)
	}
	if identity.OpenID != "ou_from_sub" || identity.DisplayName != "Alice" ||
		identity.AvatarURL != "https://example.com/middle.png" || identity.Email != "alice@corp.example.com" {
		t.Fatalf("unexpected fallback identity: %+v", identity)
	}
}

func TestOAuthClientErrorsAndCredentialSafety(t *testing.T) {
	t.Run("rejects half configured credentials and returns ErrProviderNotConfigured when both empty", func(t *testing.T) {
		halfCfg := config.FeishuOAuthConfig{
			AppID:               "cli_test_app",
			AppSecret:           "",
			AuthorizeURL:        "https://passport.feishu.cn/suite/passport/oauth/authorize",
			TokenURL:            "https://passport.feishu.cn/suite/passport/oauth/token",
			UserInfoURL:         "https://passport.feishu.cn/suite/passport/oauth/userinfo",
			AllowedRedirectURIs: []string{"http://localhost:5173/api/auth/lark/callback"},
			HTTPTimeout:         3 * time.Second,
		}
		if _, err := NewOAuthClient(halfCfg, nil); err == nil {
			t.Fatal("NewOAuthClient(half configured) expected error, got nil")
		}

		emptyCfg := halfCfg
		emptyCfg.AppID = ""
		client, err := NewOAuthClient(emptyCfg, nil)
		if err != nil {
			t.Fatalf("NewOAuthClient(both empty) unexpected error: %v", err)
		}
		if _, err := client.ExchangeCode(context.Background(), "code_1", "http://localhost:5173/api/auth/lark/callback"); !errors.Is(err, domainauth.ErrProviderNotConfigured) {
			t.Fatalf("ExchangeCode() error = %v, want %v", err, domainauth.ErrProviderNotConfigured)
		}
	})

	t.Run("preserves underlying transport error and disables redirects on custom httpClient", func(t *testing.T) {
		cfg := config.FeishuOAuthConfig{
			AppID:               "cli_test_app",
			AppSecret:           "sec_super_secret_value",
			AuthorizeURL:        "https://passport.feishu.cn/suite/passport/oauth/authorize",
			TokenURL:            "https://passport.feishu.cn/suite/passport/oauth/token",
			UserInfoURL:         "https://passport.feishu.cn/suite/passport/oauth/userinfo",
			AllowedRedirectURIs: []string{"http://localhost:5173/api/auth/lark/callback"},
			HTTPTimeout:         3 * time.Second,
		}

		customHTTP := &http.Client{
			Transport: errorRoundTripper{err: context.DeadlineExceeded},
		}
		client, err := NewOAuthClient(cfg, customHTTP)
		if err != nil {
			t.Fatalf("NewOAuthClient() unexpected error: %v", err)
		}
		if customHTTP.CheckRedirect != nil {
			t.Fatal("NewOAuthClient must not mutate caller's http.Client")
		}

		_, err = client.ExchangeCode(context.Background(), "code_secret", "http://localhost:5173/api/auth/lark/callback")
		if !errors.Is(err, domainauth.ErrProviderUnavailable) || !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("ExchangeCode() error = %v, want wrapped ErrProviderUnavailable and DeadlineExceeded", err)
		}
		if strings.Contains(err.Error(), "sec_super_secret_value") || strings.Contains(err.Error(), "code_secret") {
			t.Fatalf("error leaked sensitive value: %v", err)
		}

		redirectHTTP := &http.Client{
			Transport: handlerRoundTripper{handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				http.Redirect(w, r, "https://evil.example.com", http.StatusFound)
			})},
		}
		redirectClient, err := NewOAuthClient(cfg, redirectHTTP)
		if err != nil {
			t.Fatalf("NewOAuthClient() unexpected error: %v", err)
		}
		if _, err := redirectClient.ExchangeCode(context.Background(), "code_1", "http://localhost:5173/api/auth/lark/callback"); !errors.Is(err, domainauth.ErrProviderUnavailable) {
			t.Fatalf("ExchangeCode(custom client 302) error = %v, want %v", err, domainauth.ErrProviderUnavailable)
		}
	})

	t.Run("returns ErrInvalidCode for blank code or upstream invalid_grant", func(t *testing.T) {
		client := newTestClientWithHandler(t, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"error":             "invalid_grant",
				"error_description": "code expired",
			})
		})

		if _, err := client.ExchangeCode(context.Background(), "  ", "http://localhost:5173/api/auth/lark/callback"); !errors.Is(err, domainauth.ErrInvalidCode) {
			t.Fatalf("ExchangeCode(blank) error = %v, want %v", err, domainauth.ErrInvalidCode)
		}

		_, err := client.ExchangeCode(context.Background(), "sensitive_code_xyz", "http://localhost:5173/api/auth/lark/callback")
		if !errors.Is(err, domainauth.ErrInvalidCode) {
			t.Fatalf("ExchangeCode(invalid_grant) error = %v, want %v", err, domainauth.ErrInvalidCode)
		}
		if strings.Contains(err.Error(), "sensitive_code_xyz") || strings.Contains(err.Error(), "sec_super_secret_value") {
			t.Fatalf("error leaked sensitive credentials: %v", err)
		}
	})

	t.Run("returns ErrProviderUnavailable on token server error, missing token, or redirect", func(t *testing.T) {
		cases := []struct {
			name    string
			handler http.HandlerFunc
		}{
			{
				name: "token 502",
				handler: func(w http.ResponseWriter, r *http.Request) {
					w.WriteHeader(http.StatusBadGateway)
					_, _ = w.Write([]byte("upstream down"))
				},
			},
			{
				name: "token invalid_client",
				handler: func(w http.ResponseWriter, r *http.Request) {
					w.WriteHeader(http.StatusUnauthorized)
					_ = json.NewEncoder(w).Encode(map[string]any{"error": "invalid_client"})
				},
			},
			{
				name: "token missing access_token",
				handler: func(w http.ResponseWriter, r *http.Request) {
					_ = json.NewEncoder(w).Encode(map[string]any{"token_type": "Bearer"})
				},
			},
			{
				name: "token 302 redirect rejected by default client",
				handler: func(w http.ResponseWriter, r *http.Request) {
					http.Redirect(w, r, "https://evil.example.com", http.StatusFound)
				},
			},
			{
				name: "userinfo 500",
				handler: func(w http.ResponseWriter, r *http.Request) {
					if r.URL.Path == "/suite/passport/oauth/token" {
						_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "tok_secret_123"})
						return
					}
					w.WriteHeader(http.StatusInternalServerError)
				},
			},
			{
				name: "userinfo error field",
				handler: func(w http.ResponseWriter, r *http.Request) {
					if r.URL.Path == "/suite/passport/oauth/token" {
						_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "tok_secret_123"})
						return
					}
					_ = json.NewEncoder(w).Encode(map[string]any{"error": "invalid_token"})
				},
			},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				client := newTestClientWithHandler(t, tc.handler)

				_, err := client.ExchangeCode(context.Background(), "code_secret", "http://localhost:5173/api/auth/lark/callback")
				if !errors.Is(err, domainauth.ErrProviderUnavailable) {
					t.Fatalf("ExchangeCode() error = %v, want %v", err, domainauth.ErrProviderUnavailable)
				}
				if strings.Contains(err.Error(), "tok_secret_123") || strings.Contains(err.Error(), "sec_super_secret_value") || strings.Contains(err.Error(), "code_secret") {
					t.Fatalf("error leaked sensitive value: %v", err)
				}
			})
		}
	})

	t.Run("returns ErrInvalidOAuthIdentity when userinfo lacks open_id and sub", func(t *testing.T) {
		client := newTestClientWithHandler(t, func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/suite/passport/oauth/token" {
				_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "tok_ok"})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"name": "NoOpenID"})
		})

		if _, err := client.ExchangeCode(context.Background(), "code_1", "http://localhost:5173/api/auth/lark/callback"); !errors.Is(err, domainauth.ErrInvalidOAuthIdentity) {
			t.Fatalf("ExchangeCode() error = %v, want %v", err, domainauth.ErrInvalidOAuthIdentity)
		}
	})
}
