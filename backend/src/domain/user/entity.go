package user

import (
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	commonauth "github.com/shanglihong/wasteland/backend/src/common/auth"
)

const (
	maxUserIDLen        = 64
	maxDisplayNameLen   = 128
	maxAvatarURLLen     = 512
	maxEmailLen         = 255
	maxIdentityTokenLen = 128
)

// Status 表示用户账号状态字符串枚举。
type Status string

const (
	StatusActive   Status = "active"
	StatusDisabled Status = "disabled"
)

// IsValid 判断账号状态枚举值是否合法。
func (s Status) IsValid() bool {
	switch s {
	case StatusActive, StatusDisabled:
		return true
	default:
		return false
	}
}

// ParseStatus 规范化并解析账号状态字符串。
func ParseStatus(raw string) (Status, bool) {
	status := Status(strings.ToLower(strings.TrimSpace(raw)))
	return status, status.IsValid()
}

// Identity 表示用户绑定的第三方渠道身份子实体（仅限服务端内部使用）。
type Identity struct {
	ID        uint64
	UserID    string
	Provider  commonauth.Provider
	OpenID    string
	UnionID   string
	TenantKey string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// NewIdentity 构造并校验合法的第三方身份绑定子实体。
func NewIdentity(
	userID string,
	provider commonauth.Provider,
	openID string,
	unionID string,
	tenantKey string,
	createdAt time.Time,
	updatedAt time.Time,
) (Identity, error) {
	identity := Identity{
		UserID:    strings.TrimSpace(userID),
		Provider:  provider,
		OpenID:    strings.TrimSpace(openID),
		UnionID:   strings.TrimSpace(unionID),
		TenantKey: strings.TrimSpace(tenantKey),
		CreatedAt: createdAt.UTC(),
		UpdatedAt: updatedAt.UTC(),
	}
	if err := identity.Validate(); err != nil {
		return Identity{}, err
	}
	return identity, nil
}

// Validate 校验第三方身份绑定子实体的领域不变式。
func (i Identity) Validate() error {
	if !isStrictToken(i.UserID, maxUserIDLen) {
		return ErrInvalidIdentity
	}
	if !i.Provider.IsValid() {
		return ErrInvalidIdentity
	}
	if !isStrictToken(i.OpenID, maxIdentityTokenLen) {
		return ErrInvalidIdentity
	}
	if !isOptionalToken(i.UnionID, maxIdentityTokenLen) {
		return ErrInvalidIdentity
	}
	if !isOptionalToken(i.TenantKey, maxIdentityTokenLen) {
		return ErrInvalidIdentity
	}
	if i.CreatedAt.IsZero() || i.UpdatedAt.IsZero() {
		return ErrInvalidIdentity
	}
	return nil
}

// User 表示用户域聚合根，统一承载用户主档、关联的第三方身份集合及外部服务凭据集合。
type User struct {
	ID          uint64
	UserID      string
	DisplayName string
	AvatarURL   string
	Email       string
	Status      Status
	Identities  []Identity
	Credentials []Credential
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// NewUser 构造并校验合法的用户聚合根。
func NewUser(
	userID string,
	displayName string,
	avatarURL string,
	email string,
	status Status,
	identities []Identity,
	createdAt time.Time,
	updatedAt time.Time,
) (*User, error) {
	var copiedIdentities []Identity
	if len(identities) > 0 {
		copiedIdentities = make([]Identity, len(identities))
		copy(copiedIdentities, identities)
	}

	u := &User{
		UserID:      strings.TrimSpace(userID),
		DisplayName: strings.TrimSpace(displayName),
		AvatarURL:   strings.TrimSpace(avatarURL),
		Email:       strings.TrimSpace(email),
		Status:      status,
		Identities:  copiedIdentities,
		CreatedAt:   createdAt.UTC(),
		UpdatedAt:   updatedAt.UTC(),
	}
	if err := u.Validate(); err != nil {
		return nil, err
	}
	return u, nil
}

// Validate 校验用户聚合根及其挂载的第三方身份子实体的完整领域不变式。
func (u *User) Validate() error {
	if u == nil {
		return ErrInvalidUser
	}
	if !isStrictToken(u.UserID, maxUserIDLen) {
		return ErrInvalidUser
	}
	if u.DisplayName == "" || utf8.RuneCountInString(u.DisplayName) > maxDisplayNameLen || hasControlRune(u.DisplayName) {
		return ErrInvalidUser
	}
	if utf8.RuneCountInString(u.AvatarURL) > maxAvatarURLLen || hasControlRune(u.AvatarURL) {
		return ErrInvalidUser
	}
	if utf8.RuneCountInString(u.Email) > maxEmailLen || hasControlRune(u.Email) {
		return ErrInvalidUser
	}
	if !u.Status.IsValid() {
		return ErrInvalidUser
	}
	if u.CreatedAt.IsZero() || u.UpdatedAt.IsZero() {
		return ErrInvalidUser
	}

	seen := make(map[string]struct{}, len(u.Identities))
	for _, identity := range u.Identities {
		if err := identity.Validate(); err != nil {
			return err
		}
		if identity.UserID != u.UserID {
			return ErrInvalidIdentity
		}
		key := string(identity.Provider) + ":" + identity.OpenID
		if _, exists := seen[key]; exists {
			return ErrInvalidIdentity
		}
		seen[key] = struct{}{}
	}
	seenCredProviders := make(map[CredentialProvider]struct{}, len(u.Credentials))
	for _, cred := range u.Credentials {
		if err := cred.Validate(); err != nil {
			return err
		}
		if cred.UserID != u.UserID {
			return ErrInvalidCredential
		}
		if _, exists := seenCredProviders[cred.Provider]; exists {
			return ErrInvalidCredential
		}
		seenCredProviders[cred.Provider] = struct{}{}
	}
	return nil
}

// Credential 按外部服务渠道查找当前用户绑定的凭据副本。
func (u *User) Credential(provider CredentialProvider) (Credential, bool) {
	if u == nil {
		return Credential{}, false
	}
	for _, cred := range u.Credentials {
		if cred.Provider == provider {
			return cred, true
		}
	}
	return Credential{}, false
}

// HasCredential 判断当前用户是否已绑定指定外部服务凭据。
func (u *User) HasCredential(provider CredentialProvider) bool {
	_, ok := u.Credential(provider)
	return ok
}

// IsActive 判断用户是否处于正常可用状态。
func (u *User) IsActive() bool {
	return u != nil && u.Status == StatusActive
}

// IsDisabled 判断用户是否处于禁用状态。
func (u *User) IsDisabled() bool {
	return u != nil && u.Status == StatusDisabled
}

// IdentityInput 定义创建用户时可选绑定的初始第三方身份入参。
type IdentityInput struct {
	Provider  commonauth.Provider
	OpenID    string
	UnionID   string
	TenantKey string
}

// CreateUserInput 定义创建新用户的领域入参。
type CreateUserInput struct {
	DisplayName string
	AvatarURL   string
	Email       string
	Identity    *IdentityInput
}

func isStrictToken(value string, maxLen int) bool {
	if value == "" || utf8.RuneCountInString(value) > maxLen {
		return false
	}
	return strings.IndexFunc(value, func(r rune) bool {
		return unicode.IsSpace(r) || unicode.IsControl(r)
	}) < 0
}

func isOptionalToken(value string, maxLen int) bool {
	if value == "" {
		return true
	}
	return isStrictToken(value, maxLen)
}

func hasControlRune(value string) bool {
	return strings.IndexFunc(value, unicode.IsControl) >= 0
}
