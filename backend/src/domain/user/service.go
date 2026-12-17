package user

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	commonauth "github.com/shanglihong/wasteland/backend/src/common/auth"
	"github.com/shanglihong/wasteland/backend/src/utils"
)

var _ DomainService = (*service)(nil)

type service struct {
	repo      Repository
	secretKey string
}

// NewDomainService 创建用户领域服务。
// secretKey 用于外部凭据（如微信读书密钥）的 AES-256-GCM 加解密；允许为空，此时仅禁止写入新密钥，不影响主档查询与解绑。
func NewDomainService(repo Repository, secretKey string) DomainService {
	return &service{repo: repo, secretKey: secretKey}
}

// IsCredentialCipherConfigured 判断服务端是否已配置外部凭据加密主密钥。
func (s *service) IsCredentialCipherConfigured() bool {
	return s != nil && s.secretKey != ""
}

func (s *service) requireRepo() error {
	if s == nil || s.repo == nil {
		return errors.New("user repository is not initialized")
	}
	return nil
}

// GetByUserID 按系统业务 user_id 查询用户聚合根（含第三方身份与微信读书绑定；配置主密钥时自动解密绑定密钥）。
func (s *service) GetByUserID(ctx context.Context, userID string) (*User, error) {
	if err := s.requireRepo(); err != nil {
		return nil, err
	}
	normalizedID := strings.TrimSpace(userID)
	if !utils.IsStrictToken(normalizedID, maxUserIDLen) {
		return nil, ErrInvalidUser
	}
	u, err := s.repo.FindByUserID(ctx, normalizedID)
	return s.finalizeLoadedUser(u, err, "find user by user_id")
}

// GetActiveByUserID 按 user_id 查询处于 active 状态的用户聚合根；若账号已禁用则返回 ErrUserDisabled。
func (s *service) GetActiveByUserID(ctx context.Context, userID string) (*User, error) {
	u, err := s.GetByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if !u.IsActive() {
		return nil, ErrUserDisabled
	}
	return u, nil
}

// GetByIdentity 按第三方身份 (provider, open_id) 查询对应用户聚合根。
func (s *service) GetByIdentity(ctx context.Context, provider commonauth.Provider, openID string) (*User, error) {
	if err := s.requireRepo(); err != nil {
		return nil, err
	}
	normalizedOpenID := strings.TrimSpace(openID)
	if !provider.IsValid() || !utils.IsStrictToken(normalizedOpenID, maxIdentityTokenLen) {
		return nil, ErrInvalidIdentity
	}
	u, err := s.repo.FindByIdentity(ctx, provider, normalizedOpenID)
	return s.finalizeLoadedUser(u, err, "find user by identity")
}

// CreateUser 构造新用户聚合根（含雪花 user_id、默认 active 状态及可选第三方身份绑定）并持久化。
func (s *service) CreateUser(ctx context.Context, input CreateUserInput, now time.Time) (*User, error) {
	if err := s.requireRepo(); err != nil {
		return nil, err
	}
	now = utils.NowUTCOr(now)

	userID, err := utils.GenerateSnowflakeID()
	if err != nil {
		return nil, fmt.Errorf("generate user_id: %w", err)
	}
	if !utils.IsStrictToken(userID, maxUserIDLen) {
		return nil, errors.New("generated invalid user_id")
	}

	var identities []Identity
	if input.Identity != nil {
		identity, err := NewIdentity(userID, input.Identity.Provider, input.Identity.OpenID, input.Identity.UnionID, input.Identity.TenantKey, now, now)
		if err != nil {
			return nil, err
		}
		identities = []Identity{identity}
	}

	u, err := NewUser(userID, input.DisplayName, input.AvatarURL, input.Email, StatusActive, identities, now, now)
	if err != nil {
		return nil, err
	}
	if err := s.repo.Create(ctx, u); err != nil {
		if errors.Is(err, ErrIdentityAlreadyBound) || errors.Is(err, ErrUserAlreadyExists) {
			return nil, err
		}
		return nil, fmt.Errorf("create user: %w", err)
	}
	return u, nil
}

func (s *service) finalizeLoadedUser(u *User, err error, op string) (*User, error) {
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	if u == nil {
		return nil, ErrUserNotFound
	}
	if err := u.Validate(); err != nil {
		return nil, fmt.Errorf("corrupted loaded user: %s", err.Error())
	}
	for i := range u.Credentials {
		u.Credentials[i].Secret = s.decryptCredentialSecret(u.Credentials[i])
	}
	return u, nil
}

// decryptCredentialSecret 在配置了主密钥时按需解密并校验凭据明文；解密或校验失败返回空串，避免阻断正常主档流转。
func (s *service) decryptCredentialSecret(cred Credential) string {
	if s.secretKey == "" {
		return ""
	}
	plaintext, err := utils.DecryptAESGCM(s.secretKey, cred.SecretCiphertext)
	if err != nil {
		return ""
	}
	normalized, err := ValidateCredentialSecret(cred.Provider, plaintext)
	if err != nil {
		return ""
	}
	return normalized
}
