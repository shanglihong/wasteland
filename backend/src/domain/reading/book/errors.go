package book

import "errors"

var (
	// ErrProgressSnapshotNotFound 表示当前用户尚未完成首次阅读进度同步或快照已过期。
	ErrProgressSnapshotNotFound = errors.New("reading progress snapshot not found")
	// ErrInvalidProgressSnapshot 表示用户阅读进度快照数据不合法或已损坏。
	ErrInvalidProgressSnapshot = errors.New("invalid reading progress snapshot")
	// ErrProgressWeReadKeyRejected 表示微信读书官方网关拒绝了用户的密钥（已失效或无权限）。
	ErrProgressWeReadKeyRejected = errors.New("reading progress weread key rejected")
	// ErrProgressUpstreamUnavailable 表示微信读书上游暂不可达或返回异常响应。
	ErrProgressUpstreamUnavailable = errors.New("reading progress upstream unavailable")
)
