package user

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/shanglihong/wasteland/backend/src/utils"
)

// BindCredential 按外部服务渠道校验明文密钥，使用 AES-256-GCM 加密后幂等写入或更新凭据绑定记录。
func (s *service) BindCredential(
	ctx context.Context,
	userID string,
	provider CredentialProvider,
	rawSecret string,
	now time.Time,
) (Credential, error) {
	if err := s.requireRepo(); err != nil {
		return Credential{}, err
	}
	if s.secretKey == "" {
		return Credential{}, ErrCredentialCipherUnconfigured
	}

	normalizedID := strings.TrimSpace(userID)
	if !utils.IsStrictToken(normalizedID, maxUserIDLen) {
		return Credential{}, ErrInvalidUser
	}
	if !provider.IsValid() {
		return Credential{}, ErrInvalidCredential
	}

	normalizedSecret, err := ValidateCredentialSecret(provider, rawSecret)
	if err != nil {
		return Credential{}, err
	}

	now = utils.NowUTCOr(now)
	ciphertext, err := utils.EncryptAESGCM(s.secretKey, normalizedSecret)
	if err != nil {
		return Credential{}, fmt.Errorf("encrypt user credential: %w", err)
	}

	cred, err := NewCredential(normalizedID, provider, ciphertext, MaskCredentialSecret(provider, normalizedSecret), now, now)
	if err != nil {
		return Credential{}, err
	}
	cred.Secret = normalizedSecret

	if err := s.repo.UpsertCredential(ctx, &cred); err != nil {
		return Credential{}, fmt.Errorf("upsert user credential: %w", err)
	}
	return cred, nil
}

// UnbindCredential 按 (user_id, provider) 幂等解除指定用户的外部服务凭据绑定。
func (s *service) UnbindCredential(ctx context.Context, userID string, provider CredentialProvider) error {
	if err := s.requireRepo(); err != nil {
		return err
	}
	normalizedID := strings.TrimSpace(userID)
	if !utils.IsStrictToken(normalizedID, maxUserIDLen) {
		return ErrInvalidUser
	}
	if !provider.IsValid() {
		return ErrInvalidCredential
	}
	if err := s.repo.DeleteCredential(ctx, normalizedID, provider); err != nil {
		return fmt.Errorf("delete user credential: %w", err)
	}
	return nil
}

// ListActiveCredentialsByProvider 查询所有 active 状态用户绑定的指定渠道凭据，
// 若服务端已配置加密主密钥，则在内存中按需解密还原 Secret（单条解密失败时留空 Secret，不阻断其他用户）。
func (s *service) ListActiveCredentialsByProvider(ctx context.Context, provider CredentialProvider) ([]Credential, error) {
	if err := s.requireRepo(); err != nil {
		return nil, err
	}
	if !provider.IsValid() {
		return nil, ErrInvalidCredential
	}

	creds, err := s.repo.ListActiveCredentialsByProvider(ctx, provider)
	if err != nil {
		return nil, fmt.Errorf("list active user credentials: %w", err)
	}

	out := make([]Credential, 0, len(creds))
	for _, cred := range creds {
		if err := cred.Validate(); err != nil {
			continue
		}
		cred.Secret = s.decryptCredentialSecret(cred)
		out = append(out, cred)
	}
	return out, nil
}
