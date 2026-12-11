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
	repo  Repository
	idGen IDGenerator
}

// NewDomainService 创建用户领域服务；未传入自定义 idGen 时默认使用雪花 ID 生成器。
func NewDomainService(repo Repository, idGen IDGenerator) DomainService {
	if idGen == nil {
		idGen = utils.GenerateSnowflakeID
	}
	return &service{
		repo:  repo,
		idGen: idGen,
	}
}

// GetByUserID 按系统业务 user_id 查询用户聚合根。
func (s *service) GetByUserID(ctx context.Context, userID string) (*User, error) {
	if s == nil || s.repo == nil {
		return nil, errors.New("user repository is not initialized")
	}

	normalizedID := strings.TrimSpace(userID)
	if !isStrictToken(normalizedID, maxUserIDLen) {
		return nil, ErrInvalidUser
	}

	u, err := s.repo.FindByUserID(ctx, normalizedID)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("find user by user_id: %w", err)
	}
	if u == nil {
		return nil, ErrUserNotFound
	}
	if err := u.Validate(); err != nil {
		return nil, fmt.Errorf("corrupted loaded user: %s", err.Error())
	}
	return u, nil
}

// GetByIdentity 按第三方身份 (provider, open_id) 查询对应用户聚合根。
func (s *service) GetByIdentity(ctx context.Context, provider commonauth.Provider, openID string) (*User, error) {
	if s == nil || s.repo == nil {
		return nil, errors.New("user repository is not initialized")
	}

	normalizedOpenID := strings.TrimSpace(openID)
	if !provider.IsValid() || !isStrictToken(normalizedOpenID, maxIdentityTokenLen) {
		return nil, ErrInvalidIdentity
	}

	u, err := s.repo.FindByIdentity(ctx, provider, normalizedOpenID)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("find user by identity: %w", err)
	}
	if u == nil {
		return nil, ErrUserNotFound
	}
	if err := u.Validate(); err != nil {
		return nil, fmt.Errorf("corrupted loaded user: %s", err.Error())
	}
	return u, nil
}

// CreateUser 构造新用户聚合根（含雪花 user_id、默认 active 状态及可选第三方身份绑定）并持久化。
func (s *service) CreateUser(ctx context.Context, input CreateUserInput, now time.Time) (*User, error) {
	if s == nil || s.repo == nil {
		return nil, errors.New("user repository is not initialized")
	}

	if now.IsZero() {
		now = time.Now().UTC()
	} else {
		now = now.UTC()
	}

	userID, err := s.idGen()
	if err != nil {
		return nil, fmt.Errorf("generate user_id: %w", err)
	}
	if !isStrictToken(userID, maxUserIDLen) {
		return nil, errors.New("generated invalid user_id")
	}

	var identities []Identity
	if input.Identity != nil {
		identity, err := NewIdentity(
			userID,
			input.Identity.Provider,
			input.Identity.OpenID,
			input.Identity.UnionID,
			input.Identity.TenantKey,
			now,
			now,
		)
		if err != nil {
			return nil, err
		}
		identities = []Identity{identity}
	}

	u, err := NewUser(
		userID,
		input.DisplayName,
		input.AvatarURL,
		input.Email,
		StatusActive,
		identities,
		now,
		now,
	)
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
