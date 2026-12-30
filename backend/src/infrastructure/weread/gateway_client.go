package weread

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/shanglihong/wasteland/backend/src/common/config"
	domainuser "github.com/shanglihong/wasteland/backend/src/domain/user"
	"github.com/shanglihong/wasteland/backend/src/utils"
)

const (
	defaultGatewayMaxBodyBytes int64 = 4 << 20 // 4 MiB（兼容较大个人书架 /shelf/sync）
	smallGatewayMaxBodyBytes   int64 = 1 << 20 // 1 MiB（适用于轻量探测与单书进度接口）
)

var (
	errGatewayRejected    = errors.New("weread gateway rejected credential")
	errGatewayUnavailable = errors.New("weread gateway unavailable")
)

// GatewayClient 封装微信读书官方 Agent Gateway 的统一 HTTP 协议调用（无状态、并发安全）。
// 同时支撑 user 域凭据校验与 reading 域个人进度同步。
type GatewayClient struct {
	gatewayURL   string
	skillVersion string
	httpClient   *http.Client
}

type gatewayCallResult struct {
	Body       []byte
	Fields     map[string]json.RawMessage
	HasErrCode bool
}

// NewGatewayClient 创建共享的微信读书官方 Agent Gateway 客户端。
// 无论是否传入自定义 httpClient，均默认补齐超时并禁止 3xx 自动重定向以防止 Bearer 密钥外泄。
func NewGatewayClient(cfg config.WeReadConfig, httpClient *http.Client) (*GatewayClient, error) {
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("validate weread gateway config: %w", err)
	}

	return &GatewayClient{
		gatewayURL:   strings.TrimSpace(cfg.GatewayURL),
		skillVersion: strings.TrimSpace(cfg.SkillVersion),
		httpClient:   utils.CloneNoRedirectClient(httpClient, cfg.HTTPTimeout),
	}, nil
}

// Call 向微信读书官方 Agent Gateway 发起平铺 JSON 请求并完成通用协议层错误判定。
// 任何错误消息均严禁包含明文 API Key。
func (c *GatewayClient) Call(
	ctx context.Context,
	apiKey string,
	apiName string,
	params map[string]any,
	maxBytes int64,
) (gatewayCallResult, error) {
	if c == nil || c.httpClient == nil {
		return gatewayCallResult{}, fmt.Errorf("weread gateway client is not initialized: %w", errGatewayUnavailable)
	}

	normalizedKey, err := domainuser.ValidateCredentialSecret(domainuser.CredentialProviderWeRead, apiKey)
	if err != nil {
		return gatewayCallResult{}, err
	}

	trimmedAPI := strings.TrimSpace(apiName)
	if trimmedAPI == "" {
		return gatewayCallResult{}, fmt.Errorf("weread gateway api_name must not be empty: %w", errGatewayUnavailable)
	}

	if maxBytes <= 0 {
		maxBytes = defaultGatewayMaxBodyBytes
	}

	bodyMap := make(map[string]any, len(params)+2)
	for k, v := range params {
		bodyMap[k] = v
	}
	bodyMap["api_name"] = trimmedAPI
	bodyMap["skill_version"] = c.skillVersion

	payload, err := json.Marshal(bodyMap)
	if err != nil {
		return gatewayCallResult{}, fmt.Errorf("marshal weread gateway request %q: %w", trimmedAPI, errGatewayUnavailable)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.gatewayURL, bytes.NewReader(payload))
	if err != nil {
		return gatewayCallResult{}, fmt.Errorf("build weread gateway request %q: %w", trimmedAPI, errGatewayUnavailable)
	}
	req.Header.Set("Authorization", "Bearer "+normalizedKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return gatewayCallResult{}, fmt.Errorf("request weread gateway %q: %w: %w", trimmedAPI, errGatewayUnavailable, err)
	}

	body, err := utils.ReadLimitedBody(resp.Body, maxBytes)
	if err != nil {
		return gatewayCallResult{}, fmt.Errorf("read weread gateway %q response: %w: %w", trimmedAPI, errGatewayUnavailable, err)
	}

	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return gatewayCallResult{}, fmt.Errorf("weread gateway %q rejected credential with status %d: %w", trimmedAPI, resp.StatusCode, errGatewayRejected)
	}

	parsed := parseGatewayEnvelope(body)
	if resp.StatusCode != http.StatusOK {
		if parsed.isJSONObject && parsed.hasErrCode && !parsed.errCodeInvalid {
			if isWeReadAuthRejectedErrCode(parsed.errCode) {
				return gatewayCallResult{}, fmt.Errorf("weread gateway %q rejected credential (status=%d errcode=%d errmsg=%q): %w", trimmedAPI, resp.StatusCode, parsed.errCode, parsed.errMsg, errGatewayRejected)
			}
			return gatewayCallResult{}, fmt.Errorf("weread gateway %q returned error (status=%d errcode=%d errmsg=%q): %w", trimmedAPI, resp.StatusCode, parsed.errCode, parsed.errMsg, errGatewayUnavailable)
		}
		return gatewayCallResult{}, fmt.Errorf("weread gateway %q returned unexpected status %d: %w", trimmedAPI, resp.StatusCode, errGatewayUnavailable)
	}

	if !parsed.isJSONObject {
		return gatewayCallResult{}, fmt.Errorf("weread gateway %q returned non-object json response: %w", trimmedAPI, errGatewayUnavailable)
	}
	if parsed.errCodeInvalid {
		return gatewayCallResult{}, fmt.Errorf("weread gateway %q returned non-integer errcode: %w", trimmedAPI, errGatewayUnavailable)
	}
	if parsed.errCode != 0 {
		if isWeReadAuthRejectedErrCode(parsed.errCode) {
			return gatewayCallResult{}, fmt.Errorf("weread gateway %q rejected credential (errcode=%d errmsg=%q): %w", trimmedAPI, parsed.errCode, parsed.errMsg, errGatewayRejected)
		}
		return gatewayCallResult{}, fmt.Errorf("weread gateway %q returned error (errcode=%d errmsg=%q): %w", trimmedAPI, parsed.errCode, parsed.errMsg, errGatewayUnavailable)
	}

	return gatewayCallResult{
		Body:       body,
		Fields:     parsed.fields,
		HasErrCode: parsed.hasErrCode,
	}, nil
}

type gatewayEnvelope struct {
	isJSONObject   bool
	fields         map[string]json.RawMessage
	hasErrCode     bool
	errCodeInvalid bool
	errCode        int
	errMsg         string
}

func parseGatewayEnvelope(body []byte) gatewayEnvelope {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(body, &fields); err != nil || fields == nil {
		return gatewayEnvelope{}
	}

	out := gatewayEnvelope{
		isJSONObject: true,
		fields:       fields,
	}

	for _, key := range []string{"errcode", "errCode"} {
		raw, ok := fields[key]
		if !ok {
			continue
		}
		trimmed := bytes.TrimSpace(raw)
		if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
			continue
		}
		out.hasErrCode = true
		var parsed int
		if err := json.Unmarshal(trimmed, &parsed); err != nil {
			out.errCodeInvalid = true
			break
		}
		out.errCode = parsed
		break
	}

	for _, key := range []string{"errmsg", "errMsg"} {
		raw, ok := fields[key]
		if !ok {
			continue
		}
		var parsed string
		if err := json.Unmarshal(raw, &parsed); err == nil {
			out.errMsg = strings.TrimSpace(parsed)
			break
		}
	}

	return out
}

func isWeReadAuthRejectedErrCode(code int) bool {
	switch code {
	case -2010, -2012, -2013:
		return true
	default:
		return false
	}
}
