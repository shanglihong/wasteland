package auth

import "errors"

var (
	// ErrInvalidSession 表示会话实体字段缺失或不符合领域不变式。
	ErrInvalidSession = errors.New("invalid auth session")
	// ErrSessionNotFound 表示会话不存在或已过期。
	ErrSessionNotFound = errors.New("auth session not found")
	// ErrInvalidOAuthIdentity 表示第三方 OAuth 返回的身份资料不完整或非法。
	ErrInvalidOAuthIdentity = errors.New("invalid oauth identity")
	// ErrInvalidCode 表示第三方授权码无效、已使用或已过期。
	ErrInvalidCode = errors.New("invalid oauth authorization code")
	// ErrProviderUnavailable 表示第三方认证上游不可用或返回异常。
	ErrProviderUnavailable = errors.New("oauth provider unavailable")
	// ErrProviderNotConfigured 表示第三方认证所需服务端凭据未配置完整。
	ErrProviderNotConfigured = errors.New("oauth provider not configured")
)
