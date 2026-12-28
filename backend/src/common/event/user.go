package event

import "time"

const (
	// TopicUserWeReadCredentialChanged 表示用户微信读书密钥绑定/换绑/解绑变更事件主题。
	TopicUserWeReadCredentialChanged = "user.weread_credential.changed"
)

// WeReadCredentialAction 表示微信读书凭据变更动作枚举。
type WeReadCredentialAction string

const (
	// WeReadCredentialActionBound 表示首次绑定或换绑了新的微信读书密钥。
	WeReadCredentialActionBound WeReadCredentialAction = "bound"
	// WeReadCredentialActionUnbound 表示解除了微信读书密钥绑定。
	WeReadCredentialActionUnbound WeReadCredentialAction = "unbound"
)

// UserWeReadCredentialChanged 表示用户微信读书凭据状态发生变更的领域事件。
type UserWeReadCredentialChanged struct {
	UserID string
	Action WeReadCredentialAction
	At     time.Time
}

// Topic 返回事件主题标识。
func (e UserWeReadCredentialChanged) Topic() string {
	return TopicUserWeReadCredentialChanged
}

// OccurredAt 返回事件发生时间（UTC）。
func (e UserWeReadCredentialChanged) OccurredAt() time.Time {
	return e.At.UTC()
}
