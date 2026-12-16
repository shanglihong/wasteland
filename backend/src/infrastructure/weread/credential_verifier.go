package weread

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/shanglihong/wasteland/backend/src/common/config"
	domainuser "github.com/shanglihong/wasteland/backend/src/domain/user"
)

const (
	verifyProbeAPIName = "/user/notebooks"
	verifyProbeCount   = 1
)

var _ domainuser.CredentialVerifier = (*CredentialVerifier)(nil)

// CredentialVerifier 实现微信读书 Skill 密钥的实时连通性校验端口（无状态、并发安全）。
type CredentialVerifier struct {
	gateway *GatewayClient
}

// NewCredentialVerifier 创建微信读书密钥校验客户端；默认禁止 3xx 自动重定向以防密钥泄露。
func NewCredentialVerifier(cfg config.WeReadConfig, httpClient *http.Client) (*CredentialVerifier, error) {
	gateway, err := NewGatewayClient(cfg, httpClient)
	if err != nil {
		return nil, err
	}
	return NewCredentialVerifierWithGateway(gateway)
}

// NewCredentialVerifierWithGateway 复用共享的 GatewayClient 创建微信读书密钥校验适配器。
func NewCredentialVerifierWithGateway(gateway *GatewayClient) (*CredentialVerifier, error) {
	if gateway == nil {
		return nil, errors.New("weread gateway client must not be nil")
	}
	return &CredentialVerifier{gateway: gateway}, nil
}

// Provider 返回当前凭据校验适配器对应的外部服务渠道枚举。
func (v *CredentialVerifier) Provider() domainuser.CredentialProvider {
	return domainuser.CredentialProviderWeRead
}

// Verify 向微信读书官方 Agent Gateway 发起最小探测请求，校验密钥是否有效且可连通。
// 任何错误消息均严禁包含明文密钥。
func (v *CredentialVerifier) Verify(ctx context.Context, secret string) error {
	if v == nil || v.gateway == nil {
		return fmt.Errorf("weread credential verifier is not initialized: %w", domainuser.ErrCredentialVerifyUnavailable)
	}

	res, err := v.gateway.Call(
		ctx,
		secret,
		verifyProbeAPIName,
		map[string]any{"count": verifyProbeCount},
		smallGatewayMaxBodyBytes,
	)
	if err != nil {
		if errors.Is(err, domainuser.ErrInvalidCredentialSecret) {
			return err
		}
		if errors.Is(err, errGatewayRejected) {
			return fmt.Errorf("%w: %w", domainuser.ErrCredentialVerifyRejected, err)
		}
		return fmt.Errorf("%w: %w", domainuser.ErrCredentialVerifyUnavailable, err)
	}

	if !res.HasErrCode && !hasExpectedNotebookFields(res.Fields) {
		return fmt.Errorf("weread gateway returned unrecognized payload structure: %w", domainuser.ErrCredentialVerifyUnavailable)
	}
	return nil
}

func hasExpectedNotebookFields(fields map[string]json.RawMessage) bool {
	for _, key := range []string{"books", "totalBookCount", "totalNoteCount"} {
		if _, ok := fields[key]; ok {
			return true
		}
	}
	return false
}
