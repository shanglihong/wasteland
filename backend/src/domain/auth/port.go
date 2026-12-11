package auth

import (
	"context"
	"time"

	commonauth "github.com/shanglihong/wasteland/backend/src/common/auth"
)

// SessionStore 定义会话持久化仓储端口，由基础设施层实现。
type SessionStore interface {
	Save(ctx context.Context, session *Session, ttl time.Duration) error
	Get(ctx context.Context, sessionID string) (*Session, error)
	Delete(ctx context.Context, sessionID string) error
}

// OAuthProvider 定义渠道无关的第三方 OAuth 上游换票与资料拉取端口，由基础设施层按渠道实现。
type OAuthProvider interface {
	Provider() commonauth.Provider
	ExchangeCode(ctx context.Context, code string, redirectURI string) (OAuthIdentity, error)
}

// TokenGenerator 定义高熵不透明会话 ID 生成函数类型。
type TokenGenerator func() (string, error)

// DomainService 定义认证领域服务接口，专注会话生命周期与规则校验。
type DomainService interface {
	IssueSession(ctx context.Context, userID string, provider commonauth.Provider, profile SessionProfile, ttl time.Duration, now time.Time) (*Session, error)
	VerifySession(ctx context.Context, sessionID string) (*Session, error)
	RevokeSession(ctx context.Context, sessionID string) error
}
