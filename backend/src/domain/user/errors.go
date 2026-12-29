package user

import "errors"

var (
	// ErrUserNotFound 表示按业务 user_id 或第三方身份未找到对应用户。
	ErrUserNotFound = errors.New("user not found")
	// ErrUserDisabled 表示对应用户账号已被禁用。
	ErrUserDisabled = errors.New("user is disabled")
	// ErrUserAlreadyExists 表示系统业务 user_id 已存在（唯一键冲突）。
	ErrUserAlreadyExists = errors.New("user already exists")
	// ErrIdentityAlreadyBound 表示第三方身份 (provider, provider_open_id) 已被绑定。
	ErrIdentityAlreadyBound = errors.New("user identity already bound")
	// ErrInvalidUser 表示用户聚合根字段不满足领域不变式。
	ErrInvalidUser = errors.New("invalid user")
	// ErrInvalidIdentity 表示第三方身份子实体字段不满足领域不变式。
	ErrInvalidIdentity = errors.New("invalid user identity")
	// ErrInvalidCredential 表示外部服务凭据子实体或渠道枚举不满足领域不变式。
	ErrInvalidCredential = errors.New("invalid user credential")
	// ErrInvalidCredentialSecret 表示提交的外部服务明文密钥格式不合法。
	ErrInvalidCredentialSecret = errors.New("invalid user credential secret")
	// ErrCredentialCipherUnconfigured 表示服务端尚未配置外部凭据加密主密钥。
	ErrCredentialCipherUnconfigured = errors.New("user credential cipher is not configured")
	// ErrCredentialVerifyRejected 表示外部服务上游拒绝了提交的凭据（密钥无效、过期或无权限）。
	ErrCredentialVerifyRejected = errors.New("user credential verification rejected")
	// ErrCredentialVerifyUnavailable 表示外部服务上游暂不可达或返回异常，无法完成凭据连通性校验。
	ErrCredentialVerifyUnavailable = errors.New("user credential verification unavailable")
	// ErrInvalidQuickLinks 表示用户快捷入口配置不满足领域不变式。
	ErrInvalidQuickLinks = errors.New("invalid user quick links")
	// ErrInvalidSearchEngines 表示用户搜索引擎配置不满足领域不变式。
	ErrInvalidSearchEngines = errors.New("invalid user search engines")
	// ErrInvalidConfigKey 表示用户配置项键名不合法。
	ErrInvalidConfigKey = errors.New("invalid user config key")
	// ErrInvalidUserConfig 表示用户通用配置项实体或 JSON 格式不合法。
	ErrInvalidUserConfig = errors.New("invalid user config")
)
