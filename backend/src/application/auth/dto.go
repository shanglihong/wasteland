package auth

import (
	"time"

	commonauth "github.com/shanglihong/wasteland/backend/src/common/auth"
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
