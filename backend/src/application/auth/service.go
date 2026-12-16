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

	"github.com/shanglihong/wasteland/backend/src/common/apperr"
	commonauth "github.com/shanglihong/wasteland/backend/src/common/auth"
	domainauth "github.com/shanglihong/wasteland/backend/src/domain/auth"
	domainuser "github.com/shanglihong/wasteland/backend/src/domain/user"
	"github.com/shanglihong/wasteland/backend/src/utils"
)

const (
	maxOAuthCodeLen           = 512
	maxOAuthStateLen          = 256
	maxOAuthRedirectURILen    = 1024
	defaultFeishuUserName     = "飞书用户"
	defaultFeishuAuthorizeURL = "https://passport.feishu.cn/suite/passport/oauth/authorize"
	defaultOAuthStateTTL      = 10 * time.Minute
	defaultOAuthStateBytes    = 32
)

// Service 定义认证与会话应用服务契约，全部接口统一遵循 (ctx, req) -> (resp, error) 签名规范。
type Service interface {
	PrepareFeishuAuthorize(ctx context.Context, req FeishuAuthorizeReq) (FeishuAuthorizeResp, error)
	LoginWithFeishu(ctx context.Context, req FeishuCallbackReq) (FeishuLoginResp, error)
	IssueSession(ctx context.Context, req IssueSessionReq) (Session, error)
	VerifySession(ctx context.Context, req VerifySessionReq) (Session, error)
	RevokeSession(ctx context.Context, req RevokeSessionReq) (RevokeSessionResp, error)
}

var _ Service = (*service)(nil)

type service struct {
	authDomain               domainauth.DomainService
	userDomain               domainuser.DomainService
	oauthProviders           map[commonauth.Provider]domainauth.OAuthProvider
	feishuAppID              string
	feishuAuthorizeURL       url.URL
	feishuDefaultRedirectURI string
	feishuRedirectURIs       map[string]struct{}
	sessionTTL               time.Duration
	oauthStateTTL            time.Duration
	now                      func() time.Time
	oauthStateGen            func() (string, error)
	logger                   *slog.Logger
}

// NewService 创建认证应用服务，编排第三方 OAuth 端口、用户领域服务与会话领域服务。
func NewService(
	authDomain domainauth.DomainService,
	userDomain domainuser.DomainService,
	logger *slog.Logger,
	opts Options,
	oauthProviders ...domainauth.OAuthProvider,
) (Service, error) {
	if authDomain == nil || userDomain == nil {
		return nil, errors.New("auth and user domain services must not be nil")
	}
	if opts.SessionTTL <= 0 {
		return nil, errors.New("auth session ttl must be greater than 0")
	}
	if logger == nil {
		logger = slog.Default()
	}
	if opts.OAuthStateTTL <= 0 {
		opts.OAuthStateTTL = defaultOAuthStateTTL
	}
	if opts.Now == nil {
		opts.Now = func() time.Time { return time.Now().UTC() }
	}
	if opts.OAuthStateGenerator == nil {
		opts.OAuthStateGenerator = func() (string, error) { return utils.GenerateOpaqueToken(defaultOAuthStateBytes) }
	}

	rawAuthorizeURL := strings.TrimSpace(opts.FeishuAuthorizeURL)
	if rawAuthorizeURL == "" {
		rawAuthorizeURL = defaultFeishuAuthorizeURL
	}
	parsedAuthorizeURL, err := url.Parse(rawAuthorizeURL)
	if err != nil || parsedAuthorizeURL.Host == "" || parsedAuthorizeURL.Scheme != "https" {
		return nil, fmt.Errorf("invalid feishu authorize url %q: must be a valid https URL", rawAuthorizeURL)
	}

	providerMap := make(map[commonauth.Provider]domainauth.OAuthProvider, len(oauthProviders))
	for _, p := range oauthProviders {
		if p == nil {
			continue
		}
		name := p.Provider()
		if !name.IsValid() {
			return nil, fmt.Errorf("invalid oauth provider %q", name)
		}
		if _, exists := providerMap[name]; exists {
			return nil, fmt.Errorf("duplicate oauth provider %q", name)
		}
		providerMap[name] = p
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
		userDomain:               userDomain,
		oauthProviders:           providerMap,
		feishuAppID:              strings.TrimSpace(opts.FeishuAppID),
		feishuAuthorizeURL:       *parsedAuthorizeURL,
		feishuDefaultRedirectURI: defaultRedirectURI,
		feishuRedirectURIs:       redirectAllowlist,
		sessionTTL:               opts.SessionTTL,
		oauthStateTTL:            opts.OAuthStateTTL,
		now:                      opts.Now,
		oauthStateGen:            opts.OAuthStateGenerator,
		logger:                   logger,
	}, nil
}

// PrepareFeishuAuthorize 生成防 CSRF 随机 state 并拼接飞书扫码授权地址。
func (s *service) PrepareFeishuAuthorize(_ context.Context, _ FeishuAuthorizeReq) (FeishuAuthorizeResp, error) {
	if _, ok := s.oauthProviders[commonauth.ProviderFeishu]; !ok || s.feishuAppID == "" || s.feishuDefaultRedirectURI == "" {
		return FeishuAuthorizeResp{}, apperr.Of(apperr.KindAuthProviderUnconfigured, nil)
	}

	state, err := s.oauthStateGen()
	if err != nil || !utils.IsStrictToken(state, maxOAuthStateLen) {
		if err != nil {
			s.logger.Error("failed to generate oauth state for feishu authorize", slog.String("error", err.Error()))
		} else {
			s.logger.Error("generated invalid oauth state for feishu authorize")
		}
		return FeishuAuthorizeResp{}, apperr.Of(apperr.KindAuthServiceFailed, err)
	}

	target := s.feishuAuthorizeURL
	query := target.Query()
	query.Set("client_id", s.feishuAppID)
	query.Set("redirect_uri", s.feishuDefaultRedirectURI)
	query.Set("response_type", "code")
	query.Set("state", state)
	target.RawQuery = query.Encode()

	return FeishuAuthorizeResp{GotoURL: target.String(), State: state, MaxAge: s.oauthStateTTL}, nil
}

// LoginWithFeishu 编排飞书授权回调登录：校验取消标记与 state -> 换票拉取资料 -> 查询或建档 -> 签发 Redis 会话。
func (s *service) LoginWithFeishu(ctx context.Context, req FeishuCallbackReq) (FeishuLoginResp, error) {
	if strings.TrimSpace(req.ProviderError) != "" {
		return FeishuLoginResp{}, apperr.Of(apperr.KindAuthCancelled, nil)
	}
	if !isMatchingOAuthState(req.State, req.ExpectedState) {
		return FeishuLoginResp{}, apperr.Of(apperr.KindAuthStateInvalid, nil)
	}
	if strings.TrimSpace(req.RedirectURI) == "" {
		req.RedirectURI = s.feishuDefaultRedirectURI
	}

	identity, err := s.exchangeFeishuCode(ctx, req)
	if err != nil {
		return FeishuLoginResp{}, err
	}
	userEntity, err := s.resolveOrCreateUser(ctx, identity)
	if err != nil {
		return FeishuLoginResp{}, err
	}

	displayName := strings.TrimSpace(userEntity.DisplayName)
	if displayName == "" {
		displayName = defaultDisplayNameForProvider(commonauth.ProviderFeishu)
	}
	profile := domainauth.SessionProfile{DisplayName: displayName, AvatarURL: userEntity.AvatarURL, Email: userEntity.Email}
	session, err := s.authDomain.IssueSession(ctx, userEntity.UserID, commonauth.ProviderFeishu, profile, s.sessionTTL, s.now().UTC())
	if err != nil {
		s.logFailure("failed to issue auth session for feishu login", err, slog.String("user_id", userEntity.UserID))
		return FeishuLoginResp{}, apperr.Of(apperr.KindAuthServiceFailed, err)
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

func (s *service) resolveOrCreateUser(ctx context.Context, identity domainauth.OAuthIdentity) (*domainuser.User, error) {
	if found, err := s.userDomain.GetByIdentity(ctx, identity.Provider, identity.OpenID); err == nil {
		return requireActiveLoginUser(found)
	} else if !errors.Is(err, domainuser.ErrUserNotFound) {
		s.logFailure("failed to query user by oauth identity", err, slog.String("provider", string(identity.Provider)))
		return nil, apperr.Of(apperr.KindAuthServiceFailed, err)
	}

	displayName := strings.TrimSpace(identity.DisplayName)
	if displayName == "" {
		displayName = defaultDisplayNameForProvider(identity.Provider)
	}
	created, err := s.userDomain.CreateUser(ctx, domainuser.CreateUserInput{
		DisplayName: displayName,
		AvatarURL:   identity.AvatarURL,
		Email:       identity.Email,
		Identity: &domainuser.IdentityInput{
			Provider:  identity.Provider,
			OpenID:    identity.OpenID,
			UnionID:   identity.UnionID,
			TenantKey: identity.TenantKey,
		},
	}, s.now().UTC())
	if err == nil {
		return requireActiveLoginUser(created)
	}
	if errors.Is(err, domainuser.ErrIdentityAlreadyBound) {
		retried, retryErr := s.userDomain.GetByIdentity(ctx, identity.Provider, identity.OpenID)
		if retryErr != nil {
			s.logFailure("failed to reload user after identity conflict", retryErr, slog.String("provider", string(identity.Provider)))
			return nil, apperr.Of(apperr.KindAuthServiceFailed, retryErr)
		}
		return requireActiveLoginUser(retried)
	}

	s.logFailure("failed to create user for oauth login", err, slog.String("provider", string(identity.Provider)))
	return nil, apperr.Of(apperr.KindAuthServiceFailed, err)
}

func (s *service) exchangeFeishuCode(ctx context.Context, req FeishuCallbackReq) (domainauth.OAuthIdentity, error) {
	if !isValidFeishuCallbackReq(req) {
		return domainauth.OAuthIdentity{}, apperr.Of(apperr.KindAuthInvalidParams, nil)
	}
	if _, allowed := s.feishuRedirectURIs[req.RedirectURI]; !allowed {
		return domainauth.OAuthIdentity{}, apperr.Of(apperr.KindAuthRedirectURIMismatch, nil)
	}
	feishuProvider, ok := s.oauthProviders[commonauth.ProviderFeishu]
	if !ok {
		s.logger.Error("feishu oauth provider is not registered")
		return domainauth.OAuthIdentity{}, apperr.Of(apperr.KindAuthServiceFailed, nil)
	}

	identity, err := feishuProvider.ExchangeCode(ctx, req.Code, req.RedirectURI)
	if err != nil {
		return domainauth.OAuthIdentity{}, s.mapOAuthExchangeError(err)
	}
	if err := identity.Validate(); err != nil || identity.Provider != commonauth.ProviderFeishu {
		s.logger.Warn("feishu oauth provider returned invalid or mismatched identity", slog.String("provider", string(identity.Provider)))
		return domainauth.OAuthIdentity{}, apperr.Of(apperr.KindAuthProviderError, domainauth.ErrInvalidOAuthIdentity)
	}
	return identity, nil
}

// IssueSession 为指定系统用户签发新的服务端会话。
func (s *service) IssueSession(ctx context.Context, req IssueSessionReq) (Session, error) {
	profile := domainauth.SessionProfile{DisplayName: req.DisplayName, AvatarURL: req.AvatarURL, Email: req.Email}
	session, err := s.authDomain.IssueSession(ctx, req.UserID, req.Provider, profile, s.sessionTTL, s.now().UTC())
	if err != nil {
		if errors.Is(err, domainauth.ErrInvalidSession) {
			return Session{}, apperr.Of(apperr.KindAuthInvalidParams, err)
		}
		s.logFailure("failed to issue auth session", err, slog.String("user_id", req.UserID))
		return Session{}, apperr.Of(apperr.KindAuthServiceFailed, err)
	}
	return s.toSession(session), nil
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
			return Session{}, apperr.Of(apperr.KindAuthUnauthorized, err)
		}
		s.logFailure("failed to verify auth session", err)
		return Session{}, apperr.Of(apperr.KindAuthServiceFailed, err)
	}
	return s.toSession(session), nil
}

// RevokeSession 幂等销毁指定会话。
func (s *service) RevokeSession(ctx context.Context, req RevokeSessionReq) (RevokeSessionResp, error) {
	sessionID := req.SessionID
	if sessionID == "" {
		sessionID = commonauth.SessionIDFromContext(ctx)
	}
	if err := s.authDomain.RevokeSession(ctx, sessionID); err != nil {
		s.logFailure("failed to revoke auth session", err)
		return RevokeSessionResp{}, apperr.Of(apperr.KindAuthServiceFailed, err)
	}
	return RevokeSessionResp{}, nil
}

func (s *service) toSession(session *domainauth.Session) Session {
	return Session{
		ID:          session.ID,
		UserID:      session.UserID,
		Provider:    session.Provider,
		DisplayName: session.Profile.DisplayName,
		AvatarURL:   session.Profile.AvatarURL,
		Email:       session.Profile.Email,
		CreatedAt:   session.CreatedAt,
		MaxAge:      s.sessionTTL,
	}
}

func (s *service) mapOAuthExchangeError(err error) error {
	switch {
	case errors.Is(err, domainauth.ErrInvalidCode):
		return apperr.Of(apperr.KindAuthInvalidCode, err)
	case errors.Is(err, domainauth.ErrProviderNotConfigured):
		s.logger.Error("feishu oauth credentials are not configured")
		return apperr.Of(apperr.KindAuthServiceFailed, err)
	case errors.Is(err, domainauth.ErrProviderUnavailable), errors.Is(err, domainauth.ErrInvalidOAuthIdentity):
		if errors.Is(err, context.Canceled) {
			s.logger.Debug("feishu oauth exchange canceled by caller", slog.String("error", err.Error()))
		} else {
			s.logger.Warn("feishu oauth upstream exchange failed", slog.String("error", err.Error()))
		}
		return apperr.Of(apperr.KindAuthProviderError, err)
	default:
		s.logFailure("unexpected feishu oauth exchange error", err)
		return apperr.Of(apperr.KindAuthProviderError, err)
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

func requireActiveLoginUser(u *domainuser.User) (*domainuser.User, error) {
	if !u.IsActive() {
		return nil, apperr.Of(apperr.KindAuthUserDisabled, nil)
	}
	return u, nil
}

func isMatchingOAuthState(state, expectedState string) bool {
	return utils.IsStrictToken(state, maxOAuthStateLen) &&
		utils.IsStrictToken(expectedState, maxOAuthStateLen) &&
		subtle.ConstantTimeCompare([]byte(state), []byte(expectedState)) == 1
}

func isValidFeishuCallbackReq(req FeishuCallbackReq) bool {
	if !utils.IsStrictToken(req.Code, maxOAuthCodeLen) ||
		!utils.IsStrictToken(req.State, maxOAuthStateLen) ||
		!utils.IsStrictToken(req.RedirectURI, maxOAuthRedirectURILen) {
		return false
	}
	parsed, err := utils.ParseHTTPURL(req.RedirectURI)
	return err == nil && parsed.User == nil && parsed.RawQuery == "" && parsed.Fragment == ""
}

func defaultDisplayNameForProvider(provider commonauth.Provider) string {
	switch provider {
	case commonauth.ProviderFeishu:
		return defaultFeishuUserName
	case commonauth.ProviderWechat:
		return "微信用户"
	default:
		return "用户"
	}
}
