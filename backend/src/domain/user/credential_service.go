package user

import (
	"context"
	"errors"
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
	if s == nil || s.repo == nil {
		return Credential{}, errors.New("user repository is not initialized")
	}
	if s.secretKey == "" {
		return Credential{}, ErrCredentialCipherUnconfigured
	}

	normalizedID := strings.TrimSpace(userID)
	if !isStrictToken(normalizedID, maxUserIDLen) {
		return Credential{}, ErrInvalidUser
	}
	if !provider.IsValid() {
		return Credential{}, ErrInvalidCredential
	}

	normalizedSecret, err := ValidateCredentialSecret(provider, rawSecret)
	if err != nil {
		return Credential{}, err
	}

	if now.IsZero() {
		now = time.Now().UTC()
	} else {
		now = now.UTC()
	}

	ciphertext, err := utils.EncryptAESGCM(s.secretKey, normalizedSecret)
	if err != nil {
		return Credential{}, fmt.Errorf("encrypt user credential: %w", err)
	}

	cred, err := NewCredential(
		normalizedID,
		provider,
		ciphertext,
		MaskCredentialSecret(provider, normalizedSecret),
		now,
		now,
	)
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
	if s == nil || s.repo == nil {
		return errors.New("user repository is not initialized")
	}

	normalizedID := strings.TrimSpace(userID)
	if !isStrictToken(normalizedID, maxUserIDLen) {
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
