package user

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/shanglihong/wasteland/backend/src/common/apperr"
	commonauth "github.com/shanglihong/wasteland/backend/src/common/auth"
	commonevent "github.com/shanglihong/wasteland/backend/src/common/event"
	domainuser "github.com/shanglihong/wasteland/backend/src/domain/user"
)

// Service 定义用户应用服务契约；HTTP 业务入口方法遵循 (ctx, req) -> (resp, error) 规范。
type Service interface {
	GetCurrentUser(ctx context.Context, req CurrentUserReq) (CurrentUserResp, error)
	EnsureWeReadBound(ctx context.Context) error
	BindWeReadKey(ctx context.Context, req BindWeReadReq) (WeReadBindingResp, error)
	UnbindWeReadKey(ctx context.Context, req UnbindWeReadReq) (WeReadBindingResp, error)
	UpdateQuickLinks(ctx context.Context, req UpdateQuickLinksReq) (QuickLinksResp, error)
	ResetQuickLinks(ctx context.Context, req ResetQuickLinksReq) (QuickLinksResp, error)
	UpdateSearchEngines(ctx context.Context, req UpdateSearchEnginesReq) (SearchEnginesResp, error)
	ResetSearchEngines(ctx context.Context, req ResetSearchEnginesReq) (SearchEnginesResp, error)
}

var _ Service = (*service)(nil)

type service struct {
	userDomain domainuser.DomainService
	publisher  commonevent.Publisher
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
	return NewServiceWithPublisher(userDomain, nil, logger, verifiers...)
}

// NewServiceWithPublisher 创建带领域事件发布能力的用户应用服务。
// 当用户微信读书凭据绑定/换绑或解绑成功后，向事件总线发布 UserWeReadCredentialChanged 事件，由下游域自行订阅响应。
func NewServiceWithPublisher(
	userDomain domainuser.DomainService,
	publisher commonevent.Publisher,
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
	for _, v := range verifiers {
		if v != nil && v.Provider().IsValid() {
			verifierMap[v.Provider()] = v
		}
	}
	return &service{
		userDomain: userDomain,
		publisher:  publisher,
		verifiers:  verifierMap,
		logger:     logger,
		now:        func() time.Time { return time.Now().UTC() },
	}, nil
}

// GetCurrentUser 从已鉴权的标准 context 中提取 user_id，查询活跃用户聚合根并组装展示视图、微信读书绑定摘要与个人偏好。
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
			ID:          u.UserID,
			Name:        u.DisplayName,
			Provider:    sess.Provider,
			AvatarURL:   u.AvatarURL,
			Email:       u.Email,
			WeRead:      wereadView,
			Preferences: toUserPreferencesView(u.Preferences),
		},
	}, nil
}

// EnsureWeReadBound 校验当前会话用户为活跃态且已绑定微信读书密钥，不向调用方暴露明文凭据。
func (s *service) EnsureWeReadBound(ctx context.Context) error {
	_, u, err := s.requireActiveUser(ctx)
	if err != nil {
		return err
	}
	if _, bound := u.Credential(domainuser.CredentialProviderWeRead); !bound {
		return apperr.Of(apperr.KindReadingWeReadUnbound, nil)
	}
	return nil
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

	if !s.userDomain.IsCredentialCipherConfigured() {
		return WeReadBindingResp{}, apperr.Of(apperr.KindUserCredentialUnconfigured, domainuser.ErrCredentialCipherUnconfigured)
	}

	if err := s.verifyWeReadKey(ctx, u.UserID, normalizedKey); err != nil {
		return WeReadBindingResp{}, err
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
	s.publishWeReadCredentialChanged(ctx, u.UserID, commonevent.WeReadCredentialActionBound)
	return WeReadBindingResp{WeRead: toWeReadBindingView(cred)}, nil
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
	s.publishWeReadCredentialChanged(ctx, u.UserID, commonevent.WeReadCredentialActionUnbound)
	return WeReadBindingResp{WeRead: WeReadBindingView{Bound: false}}, nil
}

// UpdateQuickLinks 全量校验并保存当前登录用户的快捷入口有序列表。
func (s *service) UpdateQuickLinks(ctx context.Context, req UpdateQuickLinksReq) (QuickLinksResp, error) {
	_, u, err := s.requireActiveUser(ctx)
	if err != nil {
		return QuickLinksResp{}, err
	}

	var domainItems []domainuser.QuickLink
	if req.Items != nil {
		domainItems = make([]domainuser.QuickLink, 0, len(req.Items))
		for _, item := range req.Items {
			domainItems = append(domainItems, domainuser.QuickLink{
				ID:   item.ID,
				Name: item.Name,
				URL:  item.URL,
			})
		}
	}

	saved, err := s.userDomain.SaveQuickLinks(ctx, u.UserID, domainItems, s.now())
	if err != nil {
		if errors.Is(err, domainuser.ErrInvalidQuickLinks) {
			return QuickLinksResp{}, apperr.Of(apperr.KindUserInvalidQuickLinks, err)
		}
		s.logError("failed to save user quick links", u.UserID, err)
		return QuickLinksResp{}, apperr.Of(apperr.KindUserPreferencesSaveFailed, err)
	}
	views := toQuickLinkViews(saved)
	return QuickLinksResp{QuickLinks: &views}, nil
}

// ResetQuickLinks 幂等恢复当前登录用户的快捷入口为系统默认。
func (s *service) ResetQuickLinks(ctx context.Context, _ ResetQuickLinksReq) (QuickLinksResp, error) {
	_, u, err := s.requireActiveUser(ctx)
	if err != nil {
		return QuickLinksResp{}, err
	}
	if err := s.userDomain.ResetQuickLinks(ctx, u.UserID, s.now()); err != nil {
		s.logError("failed to reset user quick links", u.UserID, err)
		return QuickLinksResp{}, apperr.Of(apperr.KindUserPreferencesResetFailed, err)
	}
	return QuickLinksResp{QuickLinks: nil}, nil
}

// UpdateSearchEngines 全量校验并保存当前登录用户的搜索引擎有序列表。
func (s *service) UpdateSearchEngines(ctx context.Context, req UpdateSearchEnginesReq) (SearchEnginesResp, error) {
	_, u, err := s.requireActiveUser(ctx)
	if err != nil {
		return SearchEnginesResp{}, err
	}

	var domainItems []domainuser.SearchEngine
	if req.Items != nil {
		domainItems = make([]domainuser.SearchEngine, 0, len(req.Items))
		for _, item := range req.Items {
			domainItems = append(domainItems, domainuser.SearchEngine{
				ID:                item.ID,
				Name:              item.Name,
				SearchURLTemplate: item.SearchURLTemplate,
				Placeholder:       item.Placeholder,
			})
		}
	}

	saved, err := s.userDomain.SaveSearchEngines(ctx, u.UserID, domainItems, s.now())
	if err != nil {
		if errors.Is(err, domainuser.ErrInvalidSearchEngines) {
			return SearchEnginesResp{}, apperr.Of(apperr.KindUserInvalidSearchEngines, err)
		}
		s.logError("failed to save user search engines", u.UserID, err)
		return SearchEnginesResp{}, apperr.Of(apperr.KindUserPreferencesSaveFailed, err)
	}
	views := toSearchEngineViews(saved)
	return SearchEnginesResp{SearchEngines: &views}, nil
}

// ResetSearchEngines 幂等恢复当前登录用户的搜索引擎为系统默认。
func (s *service) ResetSearchEngines(ctx context.Context, _ ResetSearchEnginesReq) (SearchEnginesResp, error) {
	_, u, err := s.requireActiveUser(ctx)
	if err != nil {
		return SearchEnginesResp{}, err
	}
	if err := s.userDomain.ResetSearchEngines(ctx, u.UserID, s.now()); err != nil {
		s.logError("failed to reset user search engines", u.UserID, err)
		return SearchEnginesResp{}, apperr.Of(apperr.KindUserPreferencesResetFailed, err)
	}
	return SearchEnginesResp{SearchEngines: nil}, nil
}

func (s *service) verifyWeReadKey(ctx context.Context, userID, normalizedKey string) error {
	verifier := s.verifiers[domainuser.CredentialProviderWeRead]
	if verifier == nil {
		s.logError("weread credential verifier is not configured", userID, domainuser.ErrCredentialVerifyUnavailable)
		return apperr.Of(apperr.KindUserWeReadUnavailable, domainuser.ErrCredentialVerifyUnavailable)
	}
	if err := verifier.Verify(ctx, normalizedKey); err != nil {
		if errors.Is(err, domainuser.ErrInvalidCredentialSecret) {
			return apperr.Of(apperr.KindUserInvalidWeReadKey, err)
		}
		if errors.Is(err, domainuser.ErrCredentialVerifyRejected) {
			return apperr.Of(apperr.KindUserWeReadKeyRejected, err)
		}
		s.logError("failed to verify user weread credential", userID, err)
		return apperr.Of(apperr.KindUserWeReadUnavailable, err)
	}
	return nil
}

func (s *service) requireActiveUser(ctx context.Context) (commonauth.SessionContext, *domainuser.User, error) {
	sess, ok := commonauth.SessionFromContext(ctx)
	if !ok || strings.TrimSpace(sess.UserID) == "" || !sess.Provider.IsValid() {
		return commonauth.SessionContext{}, nil, apperr.Of(apperr.KindAuthUnauthorized, nil)
	}

	u, err := s.userDomain.GetActiveByUserID(ctx, sess.UserID)
	if err != nil {
		if errors.Is(err, domainuser.ErrUserNotFound) || errors.Is(err, domainuser.ErrInvalidUser) || errors.Is(err, domainuser.ErrUserDisabled) {
			return commonauth.SessionContext{}, nil, apperr.Of(apperr.KindAuthUnauthorized, err)
		}
		s.logError("failed to query current user by user_id", sess.UserID, err)
		return commonauth.SessionContext{}, nil, apperr.Of(apperr.KindUserServiceFailed, err)
	}
	return sess, u, nil
}

func (s *service) publishWeReadCredentialChanged(ctx context.Context, userID string, action commonevent.WeReadCredentialAction) {
	if s.publisher == nil {
		return
	}
	evt := commonevent.UserWeReadCredentialChanged{
		UserID: userID,
		Action: action,
		At:     s.now(),
	}
	if err := s.publisher.Publish(ctx, evt); err != nil {
		s.logger.WarnContext(ctx, "failed to publish weread credential changed event",
			slog.String("user_id", userID),
			slog.String("action", string(action)),
			slog.String("error", err.Error()),
		)
	}
}

func (s *service) logError(msg, userID string, err error) {
	if errors.Is(err, context.Canceled) {
		s.logger.Debug(msg, slog.String("user_id", userID), slog.String("error", err.Error()))
		return
	}
	s.logger.Error(msg, slog.String("user_id", userID), slog.String("error", err.Error()))
}

func toWeReadBindingView(cred domainuser.Credential) WeReadBindingView {
	return WeReadBindingView{
		Bound:     true,
		KeyMask:   cred.SecretMask,
		UpdatedAt: cred.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

func toQuickLinkViews(items []domainuser.QuickLink) []QuickLinkView {
	out := make([]QuickLinkView, 0, len(items))
	for _, item := range items {
		out = append(out, QuickLinkView{
			ID:   item.ID,
			Name: item.Name,
			URL:  item.URL,
		})
	}
	return out
}

func toSearchEngineViews(items []domainuser.SearchEngine) []SearchEngineView {
	out := make([]SearchEngineView, 0, len(items))
	for _, item := range items {
		out = append(out, SearchEngineView{
			ID:                item.ID,
			Name:              item.Name,
			SearchURLTemplate: item.SearchURLTemplate,
			Placeholder:       item.Placeholder,
		})
	}
	return out
}

func toUserPreferencesView(prefs domainuser.Preferences) *UserPreferencesView {
	if prefs.QuickLinks == nil && prefs.SearchEngines == nil {
		return nil
	}
	view := &UserPreferencesView{}
	if prefs.QuickLinks != nil {
		links := toQuickLinkViews(*prefs.QuickLinks)
		view.QuickLinks = &links
	}
	if prefs.SearchEngines != nil {
		engines := toSearchEngineViews(*prefs.SearchEngines)
		view.SearchEngines = &engines
	}
	return view
}
