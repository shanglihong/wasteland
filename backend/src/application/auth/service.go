package auth

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"strings"
	"time"
	"unicode"

	"github.com/shanglihong/wasteland/backend/src/common/apperr"
	commonauth "github.com/shanglihong/wasteland/backend/src/common/auth"
	domainauth "github.com/shanglihong/wasteland/backend/src/domain/auth"
	"github.com/shanglihong/wasteland/backend/src/utils"
)

const (
	maxOAuthCodeLen        = 512
	maxOAuthStateLen       = 256
	maxOAuthRedirectURILen = 1024
	defaultFeishuUserName  = "飞书用户"
)

// FeishuCallbackReq 表示飞书授权回调登录与换票的应用层请求。
type FeishuCallbackReq struct {
	Code        string `json:"code"`
	State       string `json:"state"`
	RedirectURI string `json:"redirectUri"`
}

// BindErrorCode 指定飞书回调请求解码失败时使用的业务错误码。
func (FeishuCallbackReq) BindErrorCode() string {
	return apperr.CodeAuthInvalidParams
}

// IssueSessionReq 表示签发新会话的应用层请求。
type IssueSessionReq struct {
	UserID   string
	Provider commonauth.Provider
}

// VerifySessionReq 表示校验会话的应用层请求；SessionID 留空时自动从标准 context 读取。
type VerifySessionReq struct {
	SessionID string `json:"-"`
}

// RevokeSessionReq 表示销毁会话的应用层请求；SessionID 留空时自动从标准 context 读取。
type RevokeSessionReq struct {
	SessionID string `json:"-"`
}

// RevokeSessionResp 表示销毁会话的应用层空响应。
type RevokeSessionResp struct{}

// OAuthIdentity 表示第三方 OAuth 换票成功后的标准化身份资料（不包含 access_token）。
type OAuthIdentity struct {
	Provider    commonauth.Provider
	OpenID      string
	UnionID     string
	TenantKey   string
	DisplayName string
	AvatarURL   string
	Email       string
}

// Session 表示应用层对外暴露的认证会话信息。
type Session struct {
	ID        string
	UserID    string
	Provider  commonauth.Provider
	CreatedAt time.Time
	MaxAge    time.Duration
}

// AuthenticatedUser 表示登录回调返回给前端的最小展示用户模型（严格不含 open_id/union_id/tenant_key/access_token）。
type AuthenticatedUser struct {
	ID        string              `json:"id"`
	Name      string              `json:"name"`
	Provider  commonauth.Provider `json:"provider"`
	AvatarURL string              `json:"avatarUrl,omitempty"`
	Email     string              `json:"email,omitempty"`
}

// FeishuLoginResp 表示飞书授权回调登录成功后的应用层响应；SessionID 与 MaxAge 严禁序列化到响应体。
type FeishuLoginResp struct {
	User      AuthenticatedUser `json:"user"`
	SessionID string            `json:"-"`
	MaxAge    time.Duration     `json:"-"`
}

// Service 定义认证与会话应用服务契约，全部接口统一遵循 (ctx, req) -> (resp, error) 签名规范。
type Service interface {
	LoginWithFeishu(ctx context.Context, req FeishuCallbackReq) (FeishuLoginResp, error)
	ExchangeFeishuCode(ctx context.Context, req FeishuCallbackReq) (OAuthIdentity, error)
	IssueSession(ctx context.Context, req IssueSessionReq) (Session, error)
	VerifySession(ctx context.Context, req VerifySessionReq) (Session, error)
	RevokeSession(ctx context.Context, req RevokeSessionReq) (RevokeSessionResp, error)
}

// Options 定义认证应用服务的运行参数。
type Options struct {
	SessionTTL                time.Duration
	FeishuAllowedRedirectURIs []string
	Now                       func() time.Time
	UserIDGenerator           func() (string, error)
}

var _ Service = (*service)(nil)

type service struct {
	authDomain         domainauth.DomainService
	oauthProviders     map[commonauth.Provider]domainauth.OAuthProvider
	feishuRedirectURIs map[string]struct{}
	sessionTTL         time.Duration
	now                func() time.Time
	userIDGen          func() (string, error)
	logger             *slog.Logger
}

// NewService 创建认证应用服务，编排第三方 OAuth 端口与会话领域服务。
func NewService(
	authDomain domainauth.DomainService,
	logger *slog.Logger,
	opts Options,
	oauthProviders ...domainauth.OAuthProvider,
) (Service, error) {
	if authDomain == nil {
		return nil, errors.New("auth domain service must not be nil")
	}
	if opts.SessionTTL <= 0 {
		return nil, errors.New("auth session ttl must be greater than 0")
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

	userIDGen := opts.UserIDGenerator
	if userIDGen == nil {
		userIDGen = utils.GenerateSnowflakeID
	}

	providerMap := make(map[commonauth.Provider]domainauth.OAuthProvider, len(oauthProviders))
	for _, provider := range oauthProviders {
		if provider == nil {
			continue
		}
		name := provider.Provider()
		if !name.IsValid() {
			return nil, fmt.Errorf("invalid oauth provider %q", name)
		}
		if _, exists := providerMap[name]; exists {
			return nil, fmt.Errorf("duplicate oauth provider %q", name)
		}
		providerMap[name] = provider
	}

	redirectAllowlist := make(map[string]struct{}, len(opts.FeishuAllowedRedirectURIs))
	for _, raw := range opts.FeishuAllowedRedirectURIs {
		if trimmed := strings.TrimSpace(raw); trimmed != "" {
			redirectAllowlist[trimmed] = struct{}{}
		}
	}

	return &service{
		authDomain:         authDomain,
		oauthProviders:     providerMap,
		feishuRedirectURIs: redirectAllowlist,
		sessionTTL:         opts.SessionTTL,
		now:                nowFn,
		userIDGen:          userIDGen,
		logger:             logger,
	}, nil
}

// LoginWithFeishu 编排飞书授权回调登录：换票拉取资料 -> 雪花算法生成内部 user_id -> 签发 Redis 会话。
func (s *service) LoginWithFeishu(ctx context.Context, req FeishuCallbackReq) (FeishuLoginResp, error) {
	identity, err := s.ExchangeFeishuCode(ctx, req)
	if err != nil {
		return FeishuLoginResp{}, err
	}

	userID, err := s.userIDGen()
	if err != nil || userID == "" || hasWhitespaceOrControl(userID) {
		if err != nil {
			s.logger.Error("failed to generate user id for feishu login", slog.String("error", err.Error()))
		} else {
			s.logger.Error("generated invalid empty or whitespace user id for feishu login")
		}
		return FeishuLoginResp{}, apperr.Internal("登录处理失败，请稍后重试", err)
	}

	session, err := s.authDomain.IssueSession(ctx, userID, commonauth.ProviderFeishu, s.sessionTTL, s.now().UTC())
	if err != nil {
		s.logFailure("failed to issue auth session for feishu login", err,
			slog.String("user_id", userID),
			slog.String("provider", string(commonauth.ProviderFeishu)),
		)
		return FeishuLoginResp{}, apperr.Internal("登录会话创建失败，请稍后重试", err)
	}

	displayName := strings.TrimSpace(identity.DisplayName)
	if displayName == "" {
		displayName = defaultFeishuUserName
	}

	return FeishuLoginResp{
		User: AuthenticatedUser{
			ID:        session.UserID,
			Name:      displayName,
			Provider:  session.Provider,
			AvatarURL: identity.AvatarURL,
			Email:     identity.Email,
		},
		SessionID: session.ID,
		MaxAge:    s.sessionTTL,
	}, nil
}

// ExchangeFeishuCode 校验回调参数与白名单，调用飞书 OAuth 端口换票并拉取标准化第三方身份资料。
func (s *service) ExchangeFeishuCode(ctx context.Context, req FeishuCallbackReq) (OAuthIdentity, error) {
	if err := validateFeishuCallbackReq(req); err != nil {
		return OAuthIdentity{}, err
	}

	if _, allowed := s.feishuRedirectURIs[req.RedirectURI]; !allowed {
		return OAuthIdentity{}, apperr.BadRequest(
			apperr.CodeAuthRedirectURIMismatch,
			"回调地址不在允许的白名单内",
			nil,
		)
	}

	feishuProvider, ok := s.oauthProviders[commonauth.ProviderFeishu]
	if !ok {
		s.logger.Error("feishu oauth provider is not registered")
		return OAuthIdentity{}, apperr.Internal("登录服务暂不可用，请稍后重试", nil)
	}

	identity, err := feishuProvider.ExchangeCode(ctx, req.Code, req.RedirectURI)
	if err != nil {
		return OAuthIdentity{}, s.mapOAuthExchangeError(err)
	}
	if err := identity.Validate(); err != nil || identity.Provider != commonauth.ProviderFeishu {
		s.logger.Warn("feishu oauth provider returned invalid or mismatched identity",
			slog.String("provider", string(identity.Provider)),
		)
		return OAuthIdentity{}, apperr.BadGateway(
			apperr.CodeAuthProviderError,
			"飞书认证服务暂时异常，请稍后重试",
			domainauth.ErrInvalidOAuthIdentity,
		)
	}

	return OAuthIdentity{
		Provider:    identity.Provider,
		OpenID:      identity.OpenID,
		UnionID:     identity.UnionID,
		TenantKey:   identity.TenantKey,
		DisplayName: identity.DisplayName,
		AvatarURL:   identity.AvatarURL,
		Email:       identity.Email,
	}, nil
}

// IssueSession 为指定系统用户签发新的服务端会话。
func (s *service) IssueSession(ctx context.Context, req IssueSessionReq) (Session, error) {
	session, err := s.authDomain.IssueSession(ctx, req.UserID, req.Provider, s.sessionTTL, s.now().UTC())
	if err != nil {
		if errors.Is(err, domainauth.ErrInvalidSession) {
			return Session{}, apperr.BadRequest(apperr.CodeAuthInvalidParams, "会话参数无效", err)
		}
		s.logFailure("failed to issue auth session", err,
			slog.String("user_id", req.UserID),
			slog.String("provider", string(req.Provider)),
		)
		return Session{}, apperr.Internal("登录会话创建失败，请稍后重试", err)
	}

	return Session{
		ID:        session.ID,
		UserID:    session.UserID,
		Provider:  session.Provider,
		CreatedAt: session.CreatedAt,
		MaxAge:    s.sessionTTL,
	}, nil
}

// VerifySession 校验会话有效性并返回会话信息。
func (s *service) VerifySession(ctx context.Context, req VerifySessionReq) (Session, error) {
	sessionID := req.SessionID
	if sessionID == "" {
		sessionID = commonauth.SessionIDFromContext(ctx)
	}
	session, err := s.authDomain.VerifySession(ctx, sessionID)
	if err != nil {
		if errors.Is(err, domainauth.ErrSessionNotFound) {
			return Session{}, apperr.Unauthorized(apperr.CodeAuthUnauthorized, "未登录或会话已失效", err)
		}
		s.logFailure("failed to verify auth session", err)
		return Session{}, apperr.Internal("会话状态校验失败，请稍后重试", err)
	}

	return Session{
		ID:        session.ID,
		UserID:    session.UserID,
		Provider:  session.Provider,
		CreatedAt: session.CreatedAt,
		MaxAge:    s.sessionTTL,
	}, nil
}

// RevokeSession 幂等销毁指定会话。
func (s *service) RevokeSession(ctx context.Context, req RevokeSessionReq) (RevokeSessionResp, error) {
	sessionID := req.SessionID
	if sessionID == "" {
		sessionID = commonauth.SessionIDFromContext(ctx)
	}
	if err := s.authDomain.RevokeSession(ctx, sessionID); err != nil {
		s.logFailure("failed to revoke auth session", err)
		return RevokeSessionResp{}, apperr.Internal("退出登录失败，请稍后重试", err)
	}
	return RevokeSessionResp{}, nil
}

func (s *service) mapOAuthExchangeError(err error) error {
	switch {
	case errors.Is(err, domainauth.ErrInvalidCode):
		return apperr.Unauthorized(apperr.CodeAuthInvalidCode, "授权码无效或已过期，请重新扫码登录", err)
	case errors.Is(err, domainauth.ErrProviderNotConfigured):
		s.logger.Error("feishu oauth credentials are not configured")
		return apperr.Internal("飞书登录配置未完成，请联系管理员", err)
	case errors.Is(err, domainauth.ErrProviderUnavailable), errors.Is(err, domainauth.ErrInvalidOAuthIdentity):
		if errors.Is(err, context.Canceled) {
			s.logger.Debug("feishu oauth exchange canceled by caller", slog.String("error", err.Error()))
		} else {
			s.logger.Warn("feishu oauth upstream exchange failed", slog.String("error", err.Error()))
		}
		return apperr.BadGateway(apperr.CodeAuthProviderError, "飞书认证服务暂时异常，请稍后重试", err)
	default:
		s.logFailure("unexpected feishu oauth exchange error", err)
		return apperr.BadGateway(apperr.CodeAuthProviderError, "飞书认证服务暂时异常，请稍后重试", err)
	}
}

func (s *service) logFailure(msg string, err error, attrs ...any) {
	allAttrs := append(attrs, slog.String("error", err.Error()))
	if errors.Is(err, context.Canceled) {
		s.logger.Debug(msg, allAttrs...)
		return
	}
	s.logger.Error(msg, allAttrs...)
}

func validateFeishuCallbackReq(req FeishuCallbackReq) error {
	if req.Code == "" || req.State == "" || req.RedirectURI == "" {
		return apperr.BadRequest(apperr.CodeAuthInvalidParams, "缺少必要的登录回调参数", nil)
	}
	if len(req.Code) > maxOAuthCodeLen || hasWhitespaceOrControl(req.Code) {
		return apperr.BadRequest(apperr.CodeAuthInvalidParams, "授权码格式无效", nil)
	}
	if len(req.State) > maxOAuthStateLen || hasWhitespaceOrControl(req.State) {
		return apperr.BadRequest(apperr.CodeAuthInvalidParams, "安全校验参数 state 格式无效", nil)
	}
	if len(req.RedirectURI) > maxOAuthRedirectURILen || hasWhitespaceOrControl(req.RedirectURI) {
		return apperr.BadRequest(apperr.CodeAuthInvalidParams, "回调地址格式无效", nil)
	}
	parsed, err := url.Parse(req.RedirectURI)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") ||
		parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
		return apperr.BadRequest(apperr.CodeAuthInvalidParams, "回调地址格式无效", nil)
	}
	return nil
}

func hasWhitespaceOrControl(value string) bool {
	return strings.IndexFunc(value, func(r rune) bool {
		return unicode.IsSpace(r) || unicode.IsControl(r)
	}) >= 0
}
