package auth

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"strings"
	"time"
	"unicode"

	appuser "github.com/shanglihong/wasteland/backend/src/application/user"
	"github.com/shanglihong/wasteland/backend/src/common/apperr"
	commonauth "github.com/shanglihong/wasteland/backend/src/common/auth"
	domainauth "github.com/shanglihong/wasteland/backend/src/domain/auth"
	"github.com/shanglihong/wasteland/backend/src/utils"
)

const (
	maxOAuthCodeLen           = 512
	maxOAuthStateLen          = 256
	maxOAuthRedirectURILen    = 1024
	defaultFeishuUserName     = "飞书用户"
	defaultWechatUserName     = "微信用户"
	defaultGenericUserName    = "用户"
	defaultFeishuAuthorizeURL = "https://passport.feishu.cn/suite/passport/oauth/authorize"
	defaultOAuthStateTTL      = 10 * time.Minute
	defaultOAuthStateBytes    = 32
)

// FeishuAuthorizeReq 表示生成飞书扫码授权地址的应用层空请求。
type FeishuAuthorizeReq struct{}

// FeishuAuthorizeResp 表示飞书扫码授权地址及状态参数响应；State 与 MaxAge 严禁序列化到响应体。
type FeishuAuthorizeResp struct {
	GotoURL string        `json:"gotoUrl"`
	State   string        `json:"-"`
	MaxAge  time.Duration `json:"-"`
}

// FeishuCallbackReq 表示飞书授权回调登录与换票的应用层请求。
type FeishuCallbackReq struct {
	Code          string
	State         string
	ExpectedState string
	ProviderError string
	RedirectURI   string
}

// CurrentUserReq 表示查询当前登录用户的应用层空请求（身份从标准 context 读取）。
type CurrentUserReq struct{}

// CurrentUserResp 表示当前登录用户的最小展示视图响应。
type CurrentUserResp struct {
	User AuthenticatedUser `json:"user"`
}

// IssueSessionReq 表示签发新会话的应用层请求。
type IssueSessionReq struct {
	UserID      string
	Provider    commonauth.Provider
	DisplayName string
	AvatarURL   string
	Email       string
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

// Session 表示应用层对外暴露的认证会话信息。
type Session struct {
	ID          string
	UserID      string
	Provider    commonauth.Provider
	DisplayName string
	AvatarURL   string
	Email       string
	CreatedAt   time.Time
	MaxAge      time.Duration
}

// AuthenticatedUser 表示返回给前端的最小展示用户模型（严格不含 open_id/union_id/tenant_key/access_token）。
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
	PrepareFeishuAuthorize(ctx context.Context, req FeishuAuthorizeReq) (FeishuAuthorizeResp, error)
	LoginWithFeishu(ctx context.Context, req FeishuCallbackReq) (FeishuLoginResp, error)
	GetCurrentUser(ctx context.Context, req CurrentUserReq) (CurrentUserResp, error)
	IssueSession(ctx context.Context, req IssueSessionReq) (Session, error)
	VerifySession(ctx context.Context, req VerifySessionReq) (Session, error)
	RevokeSession(ctx context.Context, req RevokeSessionReq) (RevokeSessionResp, error)
}

// Options 定义认证应用服务的运行参数。
type Options struct {
	SessionTTL                time.Duration
	OAuthStateTTL             time.Duration
	FeishuAppID               string
	FeishuAuthorizeURL        string
	FeishuAllowedRedirectURIs []string
	Now                       func() time.Time
	OAuthStateGenerator       func() (string, error)
}

var _ Service = (*service)(nil)

type service struct {
	authDomain               domainauth.DomainService
	userService              appuser.Service
	oauthProviders           map[commonauth.Provider]domainauth.OAuthProvider
	feishuAppID              string
	feishuAuthorizeURL       string
	feishuDefaultRedirectURI string
	feishuRedirectURIs       map[string]struct{}
	sessionTTL               time.Duration
	oauthStateTTL            time.Duration
	now                      func() time.Time
	oauthStateGen            func() (string, error)
	logger                   *slog.Logger
}

// NewService 创建认证应用服务，编排第三方 OAuth 端口、用户应用服务与会话领域服务。
func NewService(
	authDomain domainauth.DomainService,
	userService appuser.Service,
	logger *slog.Logger,
	opts Options,
	oauthProviders ...domainauth.OAuthProvider,
) (Service, error) {
	if authDomain == nil {
		return nil, errors.New("auth domain service must not be nil")
	}
	if userService == nil {
		return nil, errors.New("user application service must not be nil")
	}
	if opts.SessionTTL <= 0 {
		return nil, errors.New("auth session ttl must be greater than 0")
	}
	if logger == nil {
		logger = slog.Default()
	}

	oauthStateTTL := opts.OAuthStateTTL
	if oauthStateTTL <= 0 {
		oauthStateTTL = defaultOAuthStateTTL
	}

	nowFn := opts.Now
	if nowFn == nil {
		nowFn = func() time.Time {
			return time.Now().UTC()
		}
	}

	oauthStateGen := opts.OAuthStateGenerator
	if oauthStateGen == nil {
		oauthStateGen = func() (string, error) {
			return utils.GenerateOpaqueToken(defaultOAuthStateBytes)
		}
	}

	authorizeURL := strings.TrimSpace(opts.FeishuAuthorizeURL)
	if authorizeURL == "" {
		authorizeURL = defaultFeishuAuthorizeURL
	}
	parsedAuthorizeURL, err := url.Parse(authorizeURL)
	if err != nil || parsedAuthorizeURL.Host == "" || parsedAuthorizeURL.Scheme != "https" {
		return nil, fmt.Errorf("invalid feishu authorize url %q: must be a valid https URL", authorizeURL)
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
	defaultRedirectURI := ""
	for _, raw := range opts.FeishuAllowedRedirectURIs {
		if trimmed := strings.TrimSpace(raw); trimmed != "" {
			if defaultRedirectURI == "" {
				defaultRedirectURI = trimmed
			}
			redirectAllowlist[trimmed] = struct{}{}
		}
	}

	return &service{
		authDomain:               authDomain,
		userService:              userService,
		oauthProviders:           providerMap,
		feishuAppID:              strings.TrimSpace(opts.FeishuAppID),
		feishuAuthorizeURL:       authorizeURL,
		feishuDefaultRedirectURI: defaultRedirectURI,
		feishuRedirectURIs:       redirectAllowlist,
		sessionTTL:               opts.SessionTTL,
		oauthStateTTL:            oauthStateTTL,
		now:                      nowFn,
		oauthStateGen:            oauthStateGen,
		logger:                   logger,
	}, nil
}

// PrepareFeishuAuthorize 生成防 CSRF 随机 state 并拼接飞书扫码授权地址。
func (s *service) PrepareFeishuAuthorize(_ context.Context, _ FeishuAuthorizeReq) (FeishuAuthorizeResp, error) {
	if _, ok := s.oauthProviders[commonauth.ProviderFeishu]; !ok ||
		s.feishuAppID == "" ||
		s.feishuDefaultRedirectURI == "" {
		return FeishuAuthorizeResp{}, apperr.ServiceUnavailable(
			apperr.CodeAuthProviderUnconfigured,
			"飞书登录服务尚未配置",
			nil,
		)
	}

	parsed, err := url.Parse(s.feishuAuthorizeURL)
	if err != nil || parsed.Host == "" || parsed.Scheme != "https" {
		s.logger.Error("invalid feishu authorize url configured", slog.String("url", s.feishuAuthorizeURL))
		return FeishuAuthorizeResp{}, apperr.Internal("飞书登录配置异常，请联系管理员", err)
	}

	state, err := s.oauthStateGen()
	if err != nil || state == "" || len(state) > maxOAuthStateLen || hasWhitespaceOrControl(state) {
		if err != nil {
			s.logger.Error("failed to generate oauth state for feishu authorize", slog.String("error", err.Error()))
		} else {
			s.logger.Error("generated invalid empty or malformed oauth state for feishu authorize")
		}
		return FeishuAuthorizeResp{}, apperr.Internal("登录授权初始化失败，请稍后重试", err)
	}

	query := parsed.Query()
	query.Set("client_id", s.feishuAppID)
	query.Set("redirect_uri", s.feishuDefaultRedirectURI)
	query.Set("response_type", "code")
	query.Set("state", state)
	parsed.RawQuery = query.Encode()

	return FeishuAuthorizeResp{
		GotoURL: parsed.String(),
		State:   state,
		MaxAge:  s.oauthStateTTL,
	}, nil
}

// LoginWithFeishu 编排飞书授权回调登录：校验取消标记与 state -> 换票拉取资料 -> 查询或创建系统用户 -> 签发含展示快照的 Redis 会话。
func (s *service) LoginWithFeishu(ctx context.Context, req FeishuCallbackReq) (FeishuLoginResp, error) {
	if strings.TrimSpace(req.ProviderError) != "" {
		return FeishuLoginResp{}, apperr.BadRequest(
			apperr.CodeAuthCancelled,
			"飞书授权未完成，请重新扫码登录",
			nil,
		)
	}

	if err := validateOAuthStateMatch(req.State, req.ExpectedState); err != nil {
		return FeishuLoginResp{}, err
	}

	if strings.TrimSpace(req.RedirectURI) == "" {
		req.RedirectURI = s.feishuDefaultRedirectURI
	}

	identity, err := s.exchangeFeishuCode(ctx, req)
	if err != nil {
		return FeishuLoginResp{}, err
	}

	userDTO, err := s.resolveOrCreateUser(ctx, identity)
	if err != nil {
		return FeishuLoginResp{}, err
	}

	displayName := strings.TrimSpace(userDTO.DisplayName)
	if displayName == "" {
		displayName = defaultDisplayNameForProvider(commonauth.ProviderFeishu)
	}

	profile := domainauth.SessionProfile{
		DisplayName: displayName,
		AvatarURL:   userDTO.AvatarURL,
		Email:       userDTO.Email,
	}
	session, err := s.authDomain.IssueSession(ctx, userDTO.UserID, commonauth.ProviderFeishu, profile, s.sessionTTL, s.now().UTC())
	if err != nil {
		s.logFailure("failed to issue auth session for feishu login", err,
			slog.String("user_id", userDTO.UserID),
			slog.String("provider", string(commonauth.ProviderFeishu)),
		)
		return FeishuLoginResp{}, apperr.Internal("登录会话创建失败，请稍后重试", err)
	}

	return FeishuLoginResp{
		User: AuthenticatedUser{
			ID:        session.UserID,
			Name:      displayName,
			Provider:  session.Provider,
			AvatarURL: session.Profile.AvatarURL,
			Email:     session.Profile.Email,
		},
		SessionID: session.ID,
		MaxAge:    s.sessionTTL,
	}, nil
}

// resolveOrCreateUser 按第三方身份查询系统用户主档；未命中时自动创建并绑定，并发首次登录触发唯一键冲突时回查一次确保幂等。
func (s *service) resolveOrCreateUser(ctx context.Context, identity domainauth.OAuthIdentity) (appuser.UserDTO, error) {
	foundResp, err := s.userService.GetByIdentity(ctx, appuser.GetByIdentityReq{
		Provider: identity.Provider,
		OpenID:   identity.OpenID,
	})
	if err == nil {
		return validateLoginUserActive(foundResp.User)
	}

	appErr, ok := apperr.As(err)
	if !ok || appErr.Code != apperr.CodeUserNotFound {
		s.logFailure("failed to query user by oauth identity", err,
			slog.String("provider", string(identity.Provider)),
		)
		return appuser.UserDTO{}, apperr.Internal("登录用户信息查询失败，请稍后重试", err)
	}

	displayName := strings.TrimSpace(identity.DisplayName)
	if displayName == "" {
		displayName = defaultDisplayNameForProvider(identity.Provider)
	}

	createdResp, err := s.userService.Create(ctx, appuser.CreateUserReq{
		DisplayName: displayName,
		AvatarURL:   identity.AvatarURL,
		Email:       identity.Email,
		Identity: &appuser.CreateIdentityReq{
			Provider:  identity.Provider,
			OpenID:    identity.OpenID,
			UnionID:   identity.UnionID,
			TenantKey: identity.TenantKey,
		},
	})
	if err == nil {
		return validateLoginUserActive(createdResp.User)
	}

	if createErr, ok := apperr.As(err); ok && createErr.Code == apperr.CodeUserIdentityConflict {
		retryResp, retryErr := s.userService.GetByIdentity(ctx, appuser.GetByIdentityReq{
			Provider: identity.Provider,
			OpenID:   identity.OpenID,
		})
		if retryErr != nil {
			s.logFailure("failed to reload user after identity conflict", retryErr,
				slog.String("provider", string(identity.Provider)),
			)
			return appuser.UserDTO{}, apperr.Internal("登录处理失败，请稍后重试", retryErr)
		}
		return validateLoginUserActive(retryResp.User)
	}

	s.logFailure("failed to create user for oauth login", err,
		slog.String("provider", string(identity.Provider)),
	)
	return appuser.UserDTO{}, apperr.Internal("登录用户信息创建失败，请稍后重试", err)
}

func validateLoginUserActive(u appuser.UserDTO) (appuser.UserDTO, error) {
	if !u.IsActive() {
		return appuser.UserDTO{}, apperr.Forbidden(
			apperr.CodeAuthUserDisabled,
			"当前账号已被禁用，请联系管理员",
			nil,
		)
	}
	return u, nil
}

// exchangeFeishuCode 校验回调参数与白名单，调用飞书 OAuth 端口换票并拉取标准化第三方身份资料。
func (s *service) exchangeFeishuCode(ctx context.Context, req FeishuCallbackReq) (domainauth.OAuthIdentity, error) {
	if err := validateFeishuCallbackReq(req); err != nil {
		return domainauth.OAuthIdentity{}, err
	}

	if _, allowed := s.feishuRedirectURIs[req.RedirectURI]; !allowed {
		return domainauth.OAuthIdentity{}, apperr.BadRequest(
			apperr.CodeAuthRedirectURIMismatch,
			"回调地址不在允许的白名单内",
			nil,
		)
	}

	feishuProvider, ok := s.oauthProviders[commonauth.ProviderFeishu]
	if !ok {
		s.logger.Error("feishu oauth provider is not registered")
		return domainauth.OAuthIdentity{}, apperr.Internal("登录服务暂不可用，请稍后重试", nil)
	}

	identity, err := feishuProvider.ExchangeCode(ctx, req.Code, req.RedirectURI)
	if err != nil {
		return domainauth.OAuthIdentity{}, s.mapOAuthExchangeError(err)
	}
	if err := identity.Validate(); err != nil || identity.Provider != commonauth.ProviderFeishu {
		s.logger.Warn("feishu oauth provider returned invalid or mismatched identity",
			slog.String("provider", string(identity.Provider)),
		)
		return domainauth.OAuthIdentity{}, apperr.BadGateway(
			apperr.CodeAuthProviderError,
			"飞书认证服务暂时异常，请稍后重试",
			domainauth.ErrInvalidOAuthIdentity,
		)
	}

	return identity, nil
}

// GetCurrentUser 从已鉴权的标准 context 中构建当前用户的最小展示视图模型。
func (s *service) GetCurrentUser(ctx context.Context, _ CurrentUserReq) (CurrentUserResp, error) {
	sess, ok := commonauth.SessionFromContext(ctx)
	if !ok || sess.UserID == "" || !sess.Provider.IsValid() {
		return CurrentUserResp{}, apperr.Unauthorized(apperr.CodeAuthUnauthorized, "未登录或会话已失效", nil)
	}

	displayName := strings.TrimSpace(sess.DisplayName)
	if displayName == "" {
		displayName = defaultDisplayNameForProvider(sess.Provider)
	}

	return CurrentUserResp{
		User: AuthenticatedUser{
			ID:        sess.UserID,
			Name:      displayName,
			Provider:  sess.Provider,
			AvatarURL: strings.TrimSpace(sess.AvatarURL),
			Email:     strings.TrimSpace(sess.Email),
		},
	}, nil
}

// IssueSession 为指定系统用户签发新的服务端会话。
func (s *service) IssueSession(ctx context.Context, req IssueSessionReq) (Session, error) {
	profile := domainauth.SessionProfile{
		DisplayName: req.DisplayName,
		AvatarURL:   req.AvatarURL,
		Email:       req.Email,
	}
	session, err := s.authDomain.IssueSession(ctx, req.UserID, req.Provider, profile, s.sessionTTL, s.now().UTC())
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
		ID:          session.ID,
		UserID:      session.UserID,
		Provider:    session.Provider,
		DisplayName: session.Profile.DisplayName,
		AvatarURL:   session.Profile.AvatarURL,
		Email:       session.Profile.Email,
		CreatedAt:   session.CreatedAt,
		MaxAge:      s.sessionTTL,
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
		ID:          session.ID,
		UserID:      session.UserID,
		Provider:    session.Provider,
		DisplayName: session.Profile.DisplayName,
		AvatarURL:   session.Profile.AvatarURL,
		Email:       session.Profile.Email,
		CreatedAt:   session.CreatedAt,
		MaxAge:      s.sessionTTL,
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

func validateOAuthStateMatch(state, expectedState string) error {
	if state == "" || expectedState == "" ||
		len(state) > maxOAuthStateLen || len(expectedState) > maxOAuthStateLen ||
		hasWhitespaceOrControl(state) || hasWhitespaceOrControl(expectedState) {
		return apperr.BadRequest(apperr.CodeAuthStateInvalid, "登录校验状态已失效或不匹配，请重新扫码登录", nil)
	}
	if subtle.ConstantTimeCompare([]byte(state), []byte(expectedState)) != 1 {
		return apperr.BadRequest(apperr.CodeAuthStateInvalid, "登录校验状态已失效或不匹配，请重新扫码登录", nil)
	}
	return nil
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

func defaultDisplayNameForProvider(provider commonauth.Provider) string {
	switch provider {
	case commonauth.ProviderFeishu:
		return defaultFeishuUserName
	case commonauth.ProviderWechat:
		return defaultWechatUserName
	default:
		return defaultGenericUserName
	}
}

func hasWhitespaceOrControl(value string) bool {
	return strings.IndexFunc(value, func(r rune) bool {
		return unicode.IsSpace(r) || unicode.IsControl(r)
	}) >= 0
}
