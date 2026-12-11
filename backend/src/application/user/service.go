package user

import (
	"context"
	"errors"
	"log/slog"
	"strings"

	"github.com/shanglihong/wasteland/backend/src/common/apperr"
	commonauth "github.com/shanglihong/wasteland/backend/src/common/auth"
	domainuser "github.com/shanglihong/wasteland/backend/src/domain/user"
)

// CurrentUserReq 表示查询当前登录用户主档的应用层空请求（身份从标准 context 读取）。
type CurrentUserReq struct{}

// CurrentUserView 表示返回给前端的当前登录用户最小展示视图模型（严格不含物理 id、status 及第三方身份 ID）。
type CurrentUserView struct {
	ID        string              `json:"id"`
	Name      string              `json:"name"`
	Provider  commonauth.Provider `json:"provider"`
	AvatarURL string              `json:"avatarUrl,omitempty"`
	Email     string              `json:"email,omitempty"`
}

// CurrentUserResp 表示当前登录用户的最小展示视图响应。
type CurrentUserResp struct {
	User CurrentUserView `json:"user"`
}

// Service 定义用户应用服务契约，统一遵循 (ctx, req) -> (resp, error) 签名规范。
type Service interface {
	GetCurrentUser(ctx context.Context, req CurrentUserReq) (CurrentUserResp, error)
}

var _ Service = (*service)(nil)

type service struct {
	userDomain domainuser.DomainService
	logger     *slog.Logger
}

// NewService 创建用户应用服务，编排用户领域服务。
func NewService(userDomain domainuser.DomainService, logger *slog.Logger) (Service, error) {
	if userDomain == nil {
		return nil, errors.New("user domain service must not be nil")
	}
	if logger == nil {
		logger = slog.Default()
	}
	return &service{
		userDomain: userDomain,
		logger:     logger,
	}, nil
}

// GetCurrentUser 从已鉴权的标准 context 中提取 user_id 并查询 users 主档，构建当前登录用户的最小展示视图模型。
// 若会话缺失、用户主档不存在或账号已被禁用，统一返回 401 AUTH_UNAUTHORIZED。
func (s *service) GetCurrentUser(ctx context.Context, _ CurrentUserReq) (CurrentUserResp, error) {
	sess, ok := commonauth.SessionFromContext(ctx)
	if !ok || strings.TrimSpace(sess.UserID) == "" || !sess.Provider.IsValid() {
		return CurrentUserResp{}, apperr.Unauthorized(apperr.CodeAuthUnauthorized, "未登录或会话已失效", nil)
	}

	u, err := s.userDomain.GetByUserID(ctx, sess.UserID)
	if err != nil {
		if errors.Is(err, domainuser.ErrUserNotFound) || errors.Is(err, domainuser.ErrInvalidUser) {
			return CurrentUserResp{}, apperr.Unauthorized(apperr.CodeAuthUnauthorized, "未登录或会话已失效", err)
		}
		if errors.Is(err, context.Canceled) {
			s.logger.Debug("failed to query current user by user_id",
				slog.String("user_id", sess.UserID),
				slog.String("error", err.Error()),
			)
		} else {
			s.logger.Error("failed to query current user by user_id",
				slog.String("user_id", sess.UserID),
				slog.String("error", err.Error()),
			)
		}
		return CurrentUserResp{}, apperr.Internal("用户服务处理失败，请稍后重试", err)
	}
	if !u.IsActive() {
		return CurrentUserResp{}, apperr.Unauthorized(apperr.CodeAuthUnauthorized, "未登录或会话已失效", nil)
	}

	return CurrentUserResp{
		User: CurrentUserView{
			ID:        u.UserID,
			Name:      u.DisplayName,
			Provider:  sess.Provider,
			AvatarURL: u.AvatarURL,
			Email:     u.Email,
		},
	}, nil
}
