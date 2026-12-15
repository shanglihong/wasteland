package user

import (
	"context"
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
}

// DomainService 定义用户领域服务接口，统一提供聚合查询、建档与外部服务凭据绑定管理能力。
type DomainService interface {
	GetByUserID(ctx context.Context, userID string) (*User, error)
	GetByIdentity(ctx context.Context, provider commonauth.Provider, openID string) (*User, error)
	CreateUser(ctx context.Context, input CreateUserInput, now time.Time) (*User, error)
	BindCredential(ctx context.Context, userID string, provider CredentialProvider, rawSecret string, now time.Time) (Credential, error)
	UnbindCredential(ctx context.Context, userID string, provider CredentialProvider) error
}
