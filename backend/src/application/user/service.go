package user

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/shanglihong/wasteland/backend/src/common/apperr"
	commonauth "github.com/shanglihong/wasteland/backend/src/common/auth"
	domainuser "github.com/shanglihong/wasteland/backend/src/domain/user"
)

// GetByUserIDReq 表示按系统业务 user_id 查询用户的应用层请求。
type GetByUserIDReq struct {
	UserID string
}

// GetByIdentityReq 表示按第三方身份 (provider, open_id) 查询用户的应用层请求。
type GetByIdentityReq struct {
	Provider commonauth.Provider
	OpenID   string
}

// CreateIdentityReq 表示创建用户时可选绑定的第三方身份参数。
type CreateIdentityReq struct {
	Provider  commonauth.Provider
	OpenID    string
	UnionID   string
	TenantKey string
}

// CreateUserReq 表示创建用户的应用层请求。
type CreateUserReq struct {
	DisplayName string
	AvatarURL   string
	Email       string
	Identity    *CreateIdentityReq
}

const (
	// UserStatusActive 表示用户账号处于正常可用状态（跨应用层状态契约）。
	UserStatusActive = string(domainuser.StatusActive)
	// UserStatusDisabled 表示用户账号已被禁用（跨应用层状态契约）。
	UserStatusDisabled = string(domainuser.StatusDisabled)
)

// UserDTO 表示跨应用层流转的只读用户契约。
// 刻意剔除物理自增主键 ID 与第三方敏感身份字段（open_id/union_id/tenant_key），防止敏感信息向上泄露。
type UserDTO struct {
	UserID      string
	DisplayName string
	AvatarURL   string
	Email       string
	Status      string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// IsActive 判断该用户是否处于正常可用状态。
func (u UserDTO) IsActive() bool {
	return u.Status == UserStatusActive
}

// UserResp 表示查询或创建单个用户的应用层响应。
type UserResp struct {
	User UserDTO
}

// Service 定义用户应用服务契约，统一遵循 (ctx, req) -> (resp, error) 签名规范。
type Service interface {
	GetByUserID(ctx context.Context, req GetByUserIDReq) (UserResp, error)
	GetByIdentity(ctx context.Context, req GetByIdentityReq) (UserResp, error)
	Create(ctx context.Context, req CreateUserReq) (UserResp, error)
}

// Options 定义用户应用服务的运行参数。
type Options struct {
	Now func() time.Time
}

var _ Service = (*service)(nil)

type service struct {
	userDomain domainuser.DomainService
	now        func() time.Time
	logger     *slog.Logger
}

// NewService 创建用户应用服务，编排用户领域服务。
func NewService(
	userDomain domainuser.DomainService,
	logger *slog.Logger,
	opts Options,
) (Service, error) {
	if userDomain == nil {
		return nil, errors.New("user domain service must not be nil")
	}
	if logger == nil {
		logger = slog.Default()
	}

	nowFn := opts.Now
	if nowFn == nil {
		nowFn = func() time.Time {
			return time.Now().UTC()
		}
	}

	return &service{
		userDomain: userDomain,
		now:        nowFn,
		logger:     logger,
	}, nil
}

// GetByUserID 按系统业务 user_id 查询单个用户。
func (s *service) GetByUserID(ctx context.Context, req GetByUserIDReq) (UserResp, error) {
	u, err := s.userDomain.GetByUserID(ctx, req.UserID)
	if err != nil {
		return UserResp{}, s.mapDomainError("failed to query user by user_id", err,
			slog.String("user_id", req.UserID),
		)
	}
	return UserResp{User: toUserDTO(u)}, nil
}

// GetByIdentity 按第三方身份 (provider, open_id) 查询单个用户。
func (s *service) GetByIdentity(ctx context.Context, req GetByIdentityReq) (UserResp, error) {
	u, err := s.userDomain.GetByIdentity(ctx, req.Provider, req.OpenID)
	if err != nil {
		return UserResp{}, s.mapDomainError("failed to query user by identity", err,
			slog.String("provider", string(req.Provider)),
		)
	}
	return UserResp{User: toUserDTO(u)}, nil
}

// Create 创建新用户主档及可选的第三方身份绑定（单聚合落库事务由仓储层内部原子保障）。
func (s *service) Create(ctx context.Context, req CreateUserReq) (UserResp, error) {
	input := domainuser.CreateUserInput{
		DisplayName: req.DisplayName,
		AvatarURL:   req.AvatarURL,
		Email:       req.Email,
	}
	if req.Identity != nil {
		input.Identity = &domainuser.IdentityInput{
			Provider:  req.Identity.Provider,
			OpenID:    req.Identity.OpenID,
			UnionID:   req.Identity.UnionID,
			TenantKey: req.Identity.TenantKey,
		}
	}

	created, err := s.userDomain.CreateUser(ctx, input, s.now().UTC())
	if err != nil {
		return UserResp{}, s.mapDomainError("failed to create user", err)
	}

	return UserResp{User: toUserDTO(created)}, nil
}

func (s *service) mapDomainError(logMsg string, err error, attrs ...any) error {
	switch {
	case errors.Is(err, domainuser.ErrInvalidUser), errors.Is(err, domainuser.ErrInvalidIdentity):
		return apperr.BadRequest(apperr.CodeUserInvalidParams, "用户参数无效", err)
	case errors.Is(err, domainuser.ErrUserNotFound):
		return apperr.NotFound(apperr.CodeUserNotFound, "用户不存在", err)
	case errors.Is(err, domainuser.ErrIdentityAlreadyBound):
		return apperr.Conflict(apperr.CodeUserIdentityConflict, "该第三方身份已绑定账号", err)
	default:
		allAttrs := append(attrs, slog.String("error", err.Error()))
		if errors.Is(err, context.Canceled) {
			s.logger.Debug(logMsg, allAttrs...)
		} else {
			s.logger.Error(logMsg, allAttrs...)
		}
		return apperr.Internal("用户服务处理失败，请稍后重试", err)
	}
}

func toUserDTO(u *domainuser.User) UserDTO {
	return UserDTO{
		UserID:      u.UserID,
		DisplayName: u.DisplayName,
		AvatarURL:   u.AvatarURL,
		Email:       u.Email,
		Status:      string(u.Status),
		CreatedAt:   u.CreatedAt,
		UpdatedAt:   u.UpdatedAt,
	}
}
