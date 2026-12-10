package feishu

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	commonauth "github.com/shanglihong/wasteland/backend/src/common/auth"
	"github.com/shanglihong/wasteland/backend/src/common/config"
	domainauth "github.com/shanglihong/wasteland/backend/src/domain/auth"
)

const maxResponseBodyBytes = 1 << 20 // 1 MiB

var _ domainauth.OAuthProvider = (*OAuthClient)(nil)

// OAuthClient 实现飞书 Passport OAuth 换票与用户信息查询端口（无状态、并发安全）。
type OAuthClient struct {
	appID       string
	appSecret   string
	tokenURL    string
	userInfoURL string
	httpClient  *http.Client
}

type tokenResponseDTO struct {
	AccessToken      string `json:"access_token"`
	Error            string `json:"error"`
	ErrorDescription string `json:"error_description"`
}

type userInfoResponseDTO struct {
	Sub              string `json:"sub"`
	OpenID           string `json:"open_id"`
	UnionID          string `json:"union_id"`
	TenantKey        string `json:"tenant_key"`
	Name             string `json:"name"`
	EnName           string `json:"en_name"`
	AvatarURL        string `json:"avatar_url"`
	AvatarMiddle     string `json:"avatar_middle"`
	AvatarBig        string `json:"avatar_big"`
	AvatarThumb      string `json:"avatar_thumb"`
	Picture          string `json:"picture"`
	Email            string `json:"email"`
	EnterpriseEmail  string `json:"enterprise_email"`
	Error            string `json:"error"`
	ErrorDescription string `json:"error_description"`
}

// NewOAuthClient 创建飞书 OAuth 基础设施客户端；无论是否传入自定义 httpClient，均默认禁止 3xx 自动重定向以防凭据泄露。
func NewOAuthClient(cfg config.FeishuOAuthConfig, httpClient *http.Client) (*OAuthClient, error) {
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("validate feishu oauth config: %w", err)
	}

	var clientCopy http.Client
	if httpClient == nil {
		clientCopy.Timeout = cfg.HTTPTimeout
	} else {
		clientCopy = *httpClient
	}
	if clientCopy.CheckRedirect == nil {
		clientCopy.CheckRedirect = func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		}
	}

	return &OAuthClient{
		appID:       strings.TrimSpace(cfg.AppID),
		appSecret:   cfg.AppSecret,
		tokenURL:    strings.TrimSpace(cfg.TokenURL),
		userInfoURL: strings.TrimSpace(cfg.UserInfoURL),
		httpClient:  &clientCopy,
	}, nil
}

// Provider 返回当前 OAuth 适配器对应的渠道枚举。
func (c *OAuthClient) Provider() commonauth.Provider {
	return commonauth.ProviderFeishu
}

// ExchangeCode 使用一次性授权码向飞书换取 access_token 并拉取标准化用户身份资料。
func (c *OAuthClient) ExchangeCode(
	ctx context.Context,
	code string,
	redirectURI string,
) (domainauth.OAuthIdentity, error) {
	if c == nil || c.httpClient == nil {
		return domainauth.OAuthIdentity{}, errors.New("feishu oauth client is not initialized")
	}
	if c.appID == "" || c.appSecret == "" {
		return domainauth.OAuthIdentity{}, domainauth.ErrProviderNotConfigured
	}

	trimmedCode := strings.TrimSpace(code)
	trimmedRedirectURI := strings.TrimSpace(redirectURI)
	if trimmedCode == "" || trimmedRedirectURI == "" {
		return domainauth.OAuthIdentity{}, domainauth.ErrInvalidCode
	}

	accessToken, err := c.exchangeAccessToken(ctx, trimmedCode, trimmedRedirectURI)
	if err != nil {
		return domainauth.OAuthIdentity{}, err
	}

	return c.fetchUserInfo(ctx, accessToken)
}

func (c *OAuthClient) exchangeAccessToken(
	ctx context.Context,
	code string,
	redirectURI string,
) (string, error) {
	form := url.Values{
		"grant_type":    {"authorization_code"},
		"client_id":     {c.appID},
		"client_secret": {c.appSecret},
		"code":          {code},
		"redirect_uri":  {redirectURI},
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return "", fmt.Errorf("build feishu token request: %w: %w", domainauth.ErrProviderUnavailable, err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("request feishu token endpoint: %w: %w", domainauth.ErrProviderUnavailable, err)
	}
	defer resp.Body.Close()

	body, err := readBoundedBody(resp.Body)
	if err != nil {
		return "", fmt.Errorf("read feishu token response: %w: %w", domainauth.ErrProviderUnavailable, err)
	}

	var dto tokenResponseDTO
	decodeErr := json.Unmarshal(body, &dto)

	if decodeErr == nil && isInvalidCodeError(dto.Error) {
		return "", fmt.Errorf("feishu token rejected (%s): %w", dto.Error, domainauth.ErrInvalidCode)
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("feishu token endpoint status %d: %w", resp.StatusCode, domainauth.ErrProviderUnavailable)
	}
	if decodeErr != nil {
		return "", fmt.Errorf("decode feishu token response: %w: %w", domainauth.ErrProviderUnavailable, decodeErr)
	}
	if dto.Error != "" {
		return "", fmt.Errorf("feishu token error (%s): %w", dto.Error, domainauth.ErrProviderUnavailable)
	}

	accessToken := strings.TrimSpace(dto.AccessToken)
	if accessToken == "" {
		return "", fmt.Errorf("feishu token response missing access_token: %w", domainauth.ErrProviderUnavailable)
	}
	return accessToken, nil
}

func (c *OAuthClient) fetchUserInfo(ctx context.Context, accessToken string) (domainauth.OAuthIdentity, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.userInfoURL, nil)
	if err != nil {
		return domainauth.OAuthIdentity{}, fmt.Errorf("build feishu userinfo request: %w: %w", domainauth.ErrProviderUnavailable, err)
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return domainauth.OAuthIdentity{}, fmt.Errorf("request feishu userinfo endpoint: %w: %w", domainauth.ErrProviderUnavailable, err)
	}
	defer resp.Body.Close()

	body, err := readBoundedBody(resp.Body)
	if err != nil {
		return domainauth.OAuthIdentity{}, fmt.Errorf("read feishu userinfo response: %w: %w", domainauth.ErrProviderUnavailable, err)
	}
	if resp.StatusCode != http.StatusOK {
		return domainauth.OAuthIdentity{}, fmt.Errorf("feishu userinfo endpoint status %d: %w", resp.StatusCode, domainauth.ErrProviderUnavailable)
	}

	var dto userInfoResponseDTO
	if err := json.Unmarshal(body, &dto); err != nil {
		return domainauth.OAuthIdentity{}, fmt.Errorf("decode feishu userinfo response: %w: %w", domainauth.ErrProviderUnavailable, err)
	}
	if dto.Error != "" {
		return domainauth.OAuthIdentity{}, fmt.Errorf("feishu userinfo error (%s): %w", dto.Error, domainauth.ErrProviderUnavailable)
	}

	return domainauth.NewOAuthIdentity(
		commonauth.ProviderFeishu,
		firstNonEmpty(dto.OpenID, dto.Sub),
		dto.UnionID,
		dto.TenantKey,
		firstNonEmpty(dto.Name, dto.EnName),
		firstNonEmpty(dto.AvatarURL, dto.AvatarMiddle, dto.AvatarBig, dto.AvatarThumb, dto.Picture),
		firstNonEmpty(dto.Email, dto.EnterpriseEmail),
	)
}

func readBoundedBody(r io.Reader) ([]byte, error) {
	limited := io.LimitReader(r, maxResponseBodyBytes+1)
	data, err := io.ReadAll(limited)
	if err != nil {
		return nil, err
	}
	if len(data) > maxResponseBodyBytes {
		return nil, errors.New("response body exceeds size limit")
	}
	return data, nil
}

func isInvalidCodeError(oauthErr string) bool {
	switch strings.ToLower(strings.TrimSpace(oauthErr)) {
	case "invalid_grant", "invalid_code":
		return true
	default:
		return false
	}
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			return trimmed
		}
	}
	return ""
}
