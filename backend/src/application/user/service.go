package user

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/shanglihong/wasteland/backend/src/common/apperr"
	commonauth "github.com/shanglihong/wasteland/backend/src/common/auth"
	domainuser "github.com/shanglihong/wasteland/backend/src/domain/user"
)

// CurrentUserReq 表示查询当前登录用户主档的应用层空请求（身份从标准 context 读取）。
type CurrentUserReq struct{}

// WeReadBindingView 表示返回给前端的微信读书密钥脱敏绑定状态视图（严禁包含明文或密文密钥）。
type WeReadBindingView struct {
	Bound     bool   `json:"bound"`
	KeyMask   string `json:"keyMask,omitempty"`
	UpdatedAt string `json:"updatedAt,omitempty"`
}

// CurrentUserView 表示返回给前端的当前登录用户最小展示视图模型（严格不含物理 id、status 及第三方身份 ID）。
type CurrentUserView struct {
	ID        string              `json:"id"`
	Name      string              `json:"name"`
	Provider  commonauth.Provider `json:"provider"`
	AvatarURL string              `json:"avatarUrl,omitempty"`
	Email     string              `json:"email,omitempty"`
	WeRead    WeReadBindingView   `json:"weread"`
}

// CurrentUserResp 表示当前登录用户的最小展示视图响应。
type CurrentUserResp struct {
	User CurrentUserView `json:"user"`
}

// BindWeReadReq 表示当前登录用户绑定或更换微信读书 Skill 密钥的请求体。
type BindWeReadReq struct {
	APIKey string `json:"apiKey"`
}

// BindErrorCode 指定请求体 JSON 解码失败时统一返回用户域参数错误码。
func (BindWeReadReq) BindErrorCode() string {
	return apperr.CodeUserInvalidParams
}

// UnbindWeReadReq 表示解除当前登录用户微信读书密钥绑定的空请求。
type UnbindWeReadReq struct{}

// WeReadBindingResp 表示绑定、更新或解除微信读书密钥后的状态响应。
type WeReadBindingResp struct {
	WeRead WeReadBindingView `json:"weread"`
}

// Service 定义用户应用服务契约，统一遵循 (ctx, req) -> (resp, error) 签名规范。
type Service interface {
	GetCurrentUser(ctx context.Context, req CurrentUserReq) (CurrentUserResp, error)
	BindWeReadKey(ctx context.Context, req BindWeReadReq) (WeReadBindingResp, error)
	UnbindWeReadKey(ctx context.Context, req UnbindWeReadReq) (WeReadBindingResp, error)
}

var _ Service = (*service)(nil)

type service struct {
	userDomain domainuser.DomainService
	// verifiers 按外部服务渠道索引实时连通性校验适配器，在加密持久化凭据前执行前置校验。
	verifiers map[domainuser.CredentialProvider]domainuser.CredentialVerifier
	logger    *slog.Logger
	now       func() time.Time
}

// NewService 创建用户应用服务，编排用户领域服务与外部凭据实时校验端口。
func NewService(
	userDomain domainuser.DomainService,
	logger *slog.Logger,
	verifiers ...domainuser.CredentialVerifier,
) (Service, error) {
	if userDomain == nil {
		return nil, errors.New("user domain service must not be nil")
	}
	if logger == nil {
		logger = slog.Default()
	}
	verifierMap := make(map[domainuser.CredentialProvider]domainuser.CredentialVerifier, len(verifiers))
	for _, verifier := range verifiers {
		if verifier == nil || !verifier.Provider().IsValid() {
			continue
		}
		verifierMap[verifier.Provider()] = verifier
	}
	return &service{
		userDomain: userDomain,
		verifiers:  verifierMap,
		logger:     logger,
		now: func() time.Time {
			return time.Now().UTC()
		},
	}, nil
}

// GetCurrentUser 从已鉴权的标准 context 中提取 user_id，查询完整用户聚合根并组装展示视图与微信读书绑定摘要。
// 若会话缺失、用户主档不存在或账号已被禁用，统一返回 apperr.KindAuthUnauthorized。
func (s *service) GetCurrentUser(ctx context.Context, _ CurrentUserReq) (CurrentUserResp, error) {
	sess, u, err := s.requireActiveUser(ctx)
	if err != nil {
		return CurrentUserResp{}, err
	}

	var wereadView WeReadBindingView
	if cred, ok := u.Credential(domainuser.CredentialProviderWeRead); ok {
		wereadView = toWeReadBindingView(cred)
	}

	return CurrentUserResp{
		User: CurrentUserView{
			ID:        u.UserID,
			Name:      u.DisplayName,
			Provider:  sess.Provider,
			AvatarURL: u.AvatarURL,
			Email:     u.Email,
			WeRead:    wereadView,
		},
	}, nil
}

// BindWeReadKey 校验格式、实时探测微信读书官方网关连通性，验证通过后再加密保存密钥，仅返回脱敏绑定状态。
func (s *service) BindWeReadKey(ctx context.Context, req BindWeReadReq) (WeReadBindingResp, error) {
	_, u, err := s.requireActiveUser(ctx)
	if err != nil {
		return WeReadBindingResp{}, err
	}

	normalizedKey, err := domainuser.ValidateCredentialSecret(domainuser.CredentialProviderWeRead, req.APIKey)
	if err != nil {
		return WeReadBindingResp{}, apperr.Of(apperr.KindUserInvalidWeReadKey, err)
	}

	verifier := s.verifiers[domainuser.CredentialProviderWeRead]
	if verifier == nil {
		s.logError("weread credential verifier is not configured", u.UserID, domainuser.ErrCredentialVerifyUnavailable)
		return WeReadBindingResp{}, apperr.Of(apperr.KindUserWeReadUnavailable, domainuser.ErrCredentialVerifyUnavailable)
	}
	if err := verifier.Verify(ctx, normalizedKey); err != nil {
		if errors.Is(err, domainuser.ErrInvalidCredentialSecret) {
			return WeReadBindingResp{}, apperr.Of(apperr.KindUserInvalidWeReadKey, err)
		}
		if errors.Is(err, domainuser.ErrCredentialVerifyRejected) {
			return WeReadBindingResp{}, apperr.Of(apperr.KindUserWeReadKeyRejected, err)
		}
		s.logError("failed to verify user weread credential", u.UserID, err)
		return WeReadBindingResp{}, apperr.Of(apperr.KindUserWeReadUnavailable, err)
	}

	cred, err := s.userDomain.BindCredential(ctx, u.UserID, domainuser.CredentialProviderWeRead, normalizedKey, s.now())
	if err != nil {
		if errors.Is(err, domainuser.ErrInvalidCredentialSecret) || errors.Is(err, domainuser.ErrInvalidCredential) {
			return WeReadBindingResp{}, apperr.Of(apperr.KindUserInvalidWeReadKey, err)
		}
		if errors.Is(err, domainuser.ErrCredentialCipherUnconfigured) {
			return WeReadBindingResp{}, apperr.Of(apperr.KindUserCredentialUnconfigured, err)
		}
		s.logError("failed to bind user weread credential", u.UserID, err)
		return WeReadBindingResp{}, apperr.Of(apperr.KindUserWeReadSaveFailed, err)
	}

	return WeReadBindingResp{
		WeRead: toWeReadBindingView(cred),
	}, nil
}

// UnbindWeReadKey 幂等解除当前登录用户的微信读书密钥绑定。
func (s *service) UnbindWeReadKey(ctx context.Context, _ UnbindWeReadReq) (WeReadBindingResp, error) {
	_, u, err := s.requireActiveUser(ctx)
	if err != nil {
		return WeReadBindingResp{}, err
	}

	if err := s.userDomain.UnbindCredential(ctx, u.UserID, domainuser.CredentialProviderWeRead); err != nil {
		s.logError("failed to unbind user weread credential", u.UserID, err)
		return WeReadBindingResp{}, apperr.Of(apperr.KindUserWeReadUnbindFailed, err)
	}

	return WeReadBindingResp{
		WeRead: WeReadBindingView{Bound: false},
	}, nil
}

func (s *service) requireActiveUser(ctx context.Context) (commonauth.SessionContext, *domainuser.User, error) {
	sess, ok := commonauth.SessionFromContext(ctx)
	if !ok || strings.TrimSpace(sess.UserID) == "" || !sess.Provider.IsValid() {
		return commonauth.SessionContext{}, nil, apperr.Of(apperr.KindAuthUnauthorized, nil)
	}

	u, err := s.userDomain.GetByUserID(ctx, sess.UserID)
	if err != nil {
		if errors.Is(err, domainuser.ErrUserNotFound) || errors.Is(err, domainuser.ErrInvalidUser) {
			return commonauth.SessionContext{}, nil, apperr.Of(apperr.KindAuthUnauthorized, err)
		}
		s.logError("failed to query current user by user_id", sess.UserID, err)
		return commonauth.SessionContext{}, nil, apperr.Of(apperr.KindUserServiceFailed, err)
	}
	if !u.IsActive() {
		return commonauth.SessionContext{}, nil, apperr.Of(apperr.KindAuthUnauthorized, nil)
	}
	return sess, u, nil
}

func (s *service) logError(msg, userID string, err error) {
	if errors.Is(err, context.Canceled) {
		s.logger.Debug(msg,
			slog.String("user_id", userID),
			slog.String("error", err.Error()),
		)
		return
	}
	s.logger.Error(msg,
		slog.String("user_id", userID),
		slog.String("error", err.Error()),
	)
}

func toWeReadBindingView(cred domainuser.Credential) WeReadBindingView {
	return WeReadBindingView{
		Bound:     true,
		KeyMask:   cred.SecretMask,
		UpdatedAt: cred.UpdatedAt.UTC().Format(time.RFC3339),
	}
}
