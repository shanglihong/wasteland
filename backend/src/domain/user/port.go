package user

import (
	"context"
	"time"

	commonauth "github.com/shanglihong/wasteland/backend/src/common/auth"
)

// IDGenerator 定义系统业务 user_id 生成函数类型（默认使用雪花算法）。
type IDGenerator func() (string, error)

// Repository 定义用户聚合持久化仓储端口，由基础设施层实现。
type Repository interface {
	FindByUserID(ctx context.Context, userID string) (*User, error)
	FindByIdentity(ctx context.Context, provider commonauth.Provider, openID string) (*User, error)
	Create(ctx context.Context, user *User) error
}

// DomainService 定义用户领域服务接口，当前提供查询与创建能力。
type DomainService interface {
	GetByUserID(ctx context.Context, userID string) (*User, error)
	GetByIdentity(ctx context.Context, provider commonauth.Provider, openID string) (*User, error)
	CreateUser(ctx context.Context, input CreateUserInput, now time.Time) (*User, error)
}
