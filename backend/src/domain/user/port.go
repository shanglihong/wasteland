package user

import (
	"context"
	"encoding/json"
	"time"

	commonauth "github.com/shanglihong/wasteland/backend/src/common/auth"
)

// Repository 定义用户聚合持久化仓储端口，由基础设施层实现。
type Repository interface {
	FindByUserID(ctx context.Context, userID string) (*User, error)
	FindByIdentity(ctx context.Context, provider commonauth.Provider, openID string) (*User, error)
	Create(ctx context.Context, user *User) error
	UpsertCredential(ctx context.Context, cred *Credential) error
	DeleteCredential(ctx context.Context, userID string, provider CredentialProvider) error
	ListActiveCredentialsByProvider(ctx context.Context, provider CredentialProvider) ([]Credential, error)
	SaveQuickLinks(ctx context.Context, userID string, items []QuickLink, now time.Time) error
	ResetQuickLinks(ctx context.Context, userID string, now time.Time) error
	SaveSearchEngines(ctx context.Context, userID string, items []SearchEngine, now time.Time) error
	ResetSearchEngines(ctx context.Context, userID string, now time.Time) error
	GetConfig(ctx context.Context, userID string, configKey string) (*Config, error)
	UpsertConfig(ctx context.Context, cfg *Config) error
	ListActiveUserIDsByEnabledConfig(ctx context.Context, configKey string) ([]string, error)
}

// CredentialVerifier 定义渠道无关的外部服务凭据实时连通性校验端口（与 domain/auth.OAuthProvider 对称）。
// 用户域统一托管各外部服务的个人凭据（Credential），因此由本域作为消费方声明校验契约，
// 具体第三方网关协议由基础设施层按 CredentialProvider 实现，并由 application/user 在加密落库前编排调用，
// 以保持领域层纯净、便于后续无侵入扩展新的外部服务渠道。
type CredentialVerifier interface {
	Provider() CredentialProvider
	Verify(ctx context.Context, secret string) error
}

// DomainService 定义用户领域服务接口，统一提供聚合查询、建档与外部服务凭据绑定管理能力。
type DomainService interface {
	GetByUserID(ctx context.Context, userID string) (*User, error)
	GetActiveByUserID(ctx context.Context, userID string) (*User, error)
	GetByIdentity(ctx context.Context, provider commonauth.Provider, openID string) (*User, error)
	CreateUser(ctx context.Context, input CreateUserInput, now time.Time) (*User, error)
	IsCredentialCipherConfigured() bool
	BindCredential(ctx context.Context, userID string, provider CredentialProvider, rawSecret string, now time.Time) (Credential, error)
	UnbindCredential(ctx context.Context, userID string, provider CredentialProvider) error
	ListActiveCredentialsByProvider(ctx context.Context, provider CredentialProvider) ([]Credential, error)
	SaveQuickLinks(ctx context.Context, userID string, items []QuickLink, now time.Time) ([]QuickLink, error)
	ResetQuickLinks(ctx context.Context, userID string, now time.Time) error
	SaveSearchEngines(ctx context.Context, userID string, items []SearchEngine, now time.Time) ([]SearchEngine, error)
	ResetSearchEngines(ctx context.Context, userID string, now time.Time) error
	GetUserConfig(ctx context.Context, userID string, configKey string) (*Config, error)
	SaveUserConfig(ctx context.Context, userID string, configKey string, enabled bool, configJSON json.RawMessage, now time.Time) (*Config, error)
	ListActiveUserIDsByEnabledConfig(ctx context.Context, configKey string) ([]string, error)
}
