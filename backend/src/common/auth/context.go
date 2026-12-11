package auth

import "context"

type sessionContextKey struct{}

// SessionContext 表示通过鉴权后注入标准 context 的当前登录会话元数据。
type SessionContext struct {
	SessionID   string
	UserID      string
	Provider    Provider
	DisplayName string
	AvatarURL   string
	Email       string
}

// WithSession 将已校验通过的会话元数据写入标准 context，供下游应用服务读取当前登录用户。
func WithSession(ctx context.Context, session SessionContext) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, sessionContextKey{}, session)
}

// SessionFromContext 从标准 context 中提取已通过鉴权的会话元数据。
func SessionFromContext(ctx context.Context) (SessionContext, bool) {
	if ctx == nil {
		return SessionContext{}, false
	}
	sess, ok := ctx.Value(sessionContextKey{}).(SessionContext)
	return sess, ok
}

// SessionIDFromContext 从标准 context 中提取会话 ID。
func SessionIDFromContext(ctx context.Context) string {
	if sess, ok := SessionFromContext(ctx); ok {
		return sess.SessionID
	}
	return ""
}
