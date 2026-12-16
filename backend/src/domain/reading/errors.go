package reading

import "errors"

var (
	// ErrRankSnapshotNotFound 表示当前尚未生成或缓存已过期而无可用阅读榜单快照。
	ErrRankSnapshotNotFound = errors.New("reading rank snapshot not found")
	// ErrInvalidRankSnapshot 表示阅读榜单快照数据不合法或已损坏。
	ErrInvalidRankSnapshot = errors.New("invalid reading rank snapshot")
	// ErrEmptyRankSnapshot 表示本轮聚合未产出有效阅读榜单条目。
	ErrEmptyRankSnapshot = errors.New("built reading rank snapshot has no valid items")
	// ErrProgressSnapshotNotFound 表示当前用户尚未完成首次阅读进度同步或快照已过期。
	ErrProgressSnapshotNotFound = errors.New("reading progress snapshot not found")
	// ErrInvalidProgressSnapshot 表示用户阅读进度快照数据不合法或已损坏。
	ErrInvalidProgressSnapshot = errors.New("invalid reading progress snapshot")
	// ErrProgressWeReadKeyRejected 表示微信读书官方网关拒绝了用户的密钥（已失效或无权限）。
	ErrProgressWeReadKeyRejected = errors.New("reading progress weread key rejected")
	// ErrProgressUpstreamUnavailable 表示微信读书上游暂不可达或返回异常响应。
	ErrProgressUpstreamUnavailable = errors.New("reading progress upstream unavailable")
)
