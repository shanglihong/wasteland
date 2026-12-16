package weread

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/shanglihong/wasteland/backend/src/common/config"
	domainuser "github.com/shanglihong/wasteland/backend/src/domain/user"
)

const (
	verifyProbeAPIName = "/user/notebooks"
	verifyProbeCount   = 1
	maxVerifyBodyBytes = 1 << 20 // 1 MiB
)

var _ domainuser.CredentialVerifier = (*CredentialVerifier)(nil)

// CredentialVerifier 实现微信读书 Skill 密钥的实时连通性校验端口（无状态、并发安全）。
type CredentialVerifier struct {
	gatewayURL   string
	skillVersion string
	httpClient   *http.Client
}

type gatewayVerifyRequest struct {
	APIName      string `json:"api_name"`
	Count        int    `json:"count"`
	SkillVersion string `json:"skill_version"`
}

// NewCredentialVerifier 创建微信读书密钥校验客户端；无论是否传入自定义 httpClient，均默认禁止 3xx 自动重定向以防密钥泄露。
func NewCredentialVerifier(cfg config.UserWeReadConfig, httpClient *http.Client) (*CredentialVerifier, error) {
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("validate user weread config: %w", err)
	}

	var clientCopy http.Client
	if httpClient != nil {
		clientCopy = *httpClient
	}
	if clientCopy.Timeout <= 0 {
		clientCopy.Timeout = cfg.HTTPTimeout
	}
	if clientCopy.CheckRedirect == nil {
		clientCopy.CheckRedirect = func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		}
	}

	return &CredentialVerifier{
		gatewayURL:   strings.TrimSpace(cfg.GatewayURL),
		skillVersion: strings.TrimSpace(cfg.SkillVersion),
		httpClient:   &clientCopy,
	}, nil
}

// Provider 返回当前凭据校验适配器对应的外部服务渠道枚举。
func (v *CredentialVerifier) Provider() domainuser.CredentialProvider {
	return domainuser.CredentialProviderWeRead
}

// Verify 向微信读书官方 Agent Gateway 发起最小探测请求，校验密钥是否有效且可连通。
// 任何错误消息均严禁包含明文密钥。
func (v *CredentialVerifier) Verify(ctx context.Context, secret string) error {
	if v == nil || v.httpClient == nil {
		return fmt.Errorf("weread credential verifier is not initialized: %w", domainuser.ErrCredentialVerifyUnavailable)
	}

	normalizedSecret, err := domainuser.ValidateCredentialSecret(domainuser.CredentialProviderWeRead, secret)
	if err != nil {
		return err
	}

	payload, err := json.Marshal(gatewayVerifyRequest{
		APIName:      verifyProbeAPIName,
		Count:        verifyProbeCount,
		SkillVersion: v.skillVersion,
	})
	if err != nil {
		return fmt.Errorf("marshal weread verify request: %w", domainuser.ErrCredentialVerifyUnavailable)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, v.gatewayURL, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("build weread verify request: %w", domainuser.ErrCredentialVerifyUnavailable)
	}
	req.Header.Set("Authorization", "Bearer "+normalizedSecret)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := v.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("request weread gateway: %w: %w", domainuser.ErrCredentialVerifyUnavailable, err)
	}
	defer func() {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4<<10))
		_ = resp.Body.Close()
	}()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxVerifyBodyBytes+1))
	if err != nil {
		return fmt.Errorf("read weread gateway response: %w: %w", domainuser.ErrCredentialVerifyUnavailable, err)
	}
	if int64(len(body)) > maxVerifyBodyBytes {
		return fmt.Errorf("weread gateway response exceeds %d bytes: %w", maxVerifyBodyBytes, domainuser.ErrCredentialVerifyUnavailable)
	}

	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return fmt.Errorf("weread gateway rejected credential with status %d: %w", resp.StatusCode, domainuser.ErrCredentialVerifyRejected)
	}

	parsed := parseGatewayProbePayload(body)
	if resp.StatusCode != http.StatusOK {
		if parsed.isJSONObject && parsed.hasErrCode && !parsed.errCodeInvalid && isWeReadAuthRejectedErrCode(parsed.errCode) {
			return fmt.Errorf("weread gateway rejected credential (status=%d errcode=%d errmsg=%q): %w", resp.StatusCode, parsed.errCode, parsed.errMsg, domainuser.ErrCredentialVerifyRejected)
		}
		return fmt.Errorf("weread gateway returned unexpected status %d: %w", resp.StatusCode, domainuser.ErrCredentialVerifyUnavailable)
	}

	if !parsed.isJSONObject {
		return fmt.Errorf("weread gateway returned non-object json response: %w", domainuser.ErrCredentialVerifyUnavailable)
	}
	if parsed.errCodeInvalid {
		return fmt.Errorf("weread gateway returned non-integer errcode: %w", domainuser.ErrCredentialVerifyUnavailable)
	}
	if parsed.errCode != 0 {
		if isWeReadAuthRejectedErrCode(parsed.errCode) {
			return fmt.Errorf("weread gateway rejected credential (errcode=%d errmsg=%q): %w", parsed.errCode, parsed.errMsg, domainuser.ErrCredentialVerifyRejected)
		}
		return fmt.Errorf("weread gateway returned error (errcode=%d errmsg=%q): %w", parsed.errCode, parsed.errMsg, domainuser.ErrCredentialVerifyUnavailable)
	}
	if !parsed.hasErrCode && !parsed.hasExpectedNotebook {
		return fmt.Errorf("weread gateway returned unrecognized payload structure: %w", domainuser.ErrCredentialVerifyUnavailable)
	}
	return nil
}

type gatewayProbePayload struct {
	isJSONObject        bool
	hasErrCode          bool
	errCodeInvalid      bool
	errCode             int
	errMsg              string
	hasExpectedNotebook bool
}

func parseGatewayProbePayload(body []byte) gatewayProbePayload {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(body, &fields); err != nil || fields == nil {
		return gatewayProbePayload{}
	}

	out := gatewayProbePayload{isJSONObject: true}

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

	for _, key := range []string{"books", "totalBookCount", "totalNoteCount"} {
		if _, ok := fields[key]; ok {
			out.hasExpectedNotebook = true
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
