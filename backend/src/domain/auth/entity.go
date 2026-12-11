package auth

import (
	"strings"
	"time"
	"unicode"

	commonauth "github.com/shanglihong/wasteland/backend/src/common/auth"
)

// SessionProfile 表示随会话缓存的最小用户展示资料快照（严禁包含第三方 open_id/union_id/access_token）。
type SessionProfile struct {
	DisplayName string
	AvatarURL   string
	Email       string
}

// Session 表示服务端维护的用户登录会话实体。
type Session struct {
	ID        string
	UserID    string
	Provider  commonauth.Provider
	Profile   SessionProfile
	CreatedAt time.Time
}

// NewSession 构造并校验合法的会话实体。
func NewSession(id, userID string, provider commonauth.Provider, profile SessionProfile, createdAt time.Time) (*Session, error) {
	session := &Session{
		ID:       id,
		UserID:   userID,
		Provider: provider,
		Profile: SessionProfile{
			DisplayName: strings.TrimSpace(profile.DisplayName),
			AvatarURL:   strings.TrimSpace(profile.AvatarURL),
			Email:       strings.TrimSpace(profile.Email),
		},
		CreatedAt: createdAt.UTC(),
	}
	if err := session.Validate(); err != nil {
		return nil, err
	}
	return session, nil
}

// Validate 校验会话实体的领域不变式。
func (s *Session) Validate() error {
	if s == nil {
		return ErrInvalidSession
	}
	if !isStrictToken(s.ID) {
		return ErrInvalidSession
	}
	if !isStrictToken(s.UserID) {
		return ErrInvalidSession
	}
	if !s.Provider.IsValid() {
		return ErrInvalidSession
	}
	if s.CreatedAt.IsZero() {
		return ErrInvalidSession
	}
	return nil
}

// OAuthIdentity 表示从第三方 OAuth 上游换票并拉取到的标准化身份资料值对象。
// 仅保留身份绑定与展示同步所需字段，严禁承载第三方 access_token 等敏感临时凭证。
type OAuthIdentity struct {
	Provider    commonauth.Provider
	OpenID      string
	UnionID     string
	TenantKey   string
	DisplayName string
	AvatarURL   string
	Email       string
}

// NewOAuthIdentity 构造并校验第三方标准化身份资料值对象。
func NewOAuthIdentity(
	provider commonauth.Provider,
	openID string,
	unionID string,
	tenantKey string,
	displayName string,
	avatarURL string,
	email string,
) (OAuthIdentity, error) {
	identity := OAuthIdentity{
		Provider:    provider,
		OpenID:      strings.TrimSpace(openID),
		UnionID:     strings.TrimSpace(unionID),
		TenantKey:   strings.TrimSpace(tenantKey),
		DisplayName: strings.TrimSpace(displayName),
		AvatarURL:   strings.TrimSpace(avatarURL),
		Email:       strings.TrimSpace(email),
	}
	if err := identity.Validate(); err != nil {
		return OAuthIdentity{}, err
	}
	return identity, nil
}

// Validate 校验第三方身份资料的核心必填字段。
func (i OAuthIdentity) Validate() error {
	if !i.Provider.IsValid() {
		return ErrInvalidOAuthIdentity
	}
	if !isStrictToken(i.OpenID) {
		return ErrInvalidOAuthIdentity
	}
	return nil
}

func isStrictToken(value string) bool {
	if value == "" {
		return false
	}
	return strings.IndexFunc(value, unicode.IsSpace) < 0
}
