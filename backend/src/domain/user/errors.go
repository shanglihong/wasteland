package user

import "errors"

var (
	// ErrUserNotFound 表示按业务 user_id 或第三方身份未找到对应用户。
	ErrUserNotFound = errors.New("user not found")
	// ErrUserAlreadyExists 表示系统业务 user_id 已存在（唯一键冲突）。
	ErrUserAlreadyExists = errors.New("user already exists")
	// ErrIdentityAlreadyBound 表示第三方身份 (provider, provider_open_id) 已被绑定。
	ErrIdentityAlreadyBound = errors.New("user identity already bound")
	// ErrInvalidUser 表示用户聚合根字段不满足领域不变式。
	ErrInvalidUser = errors.New("invalid user")
	// ErrInvalidIdentity 表示第三方身份子实体字段不满足领域不变式。
	ErrInvalidIdentity = errors.New("invalid user identity")
)
