package reading

import "errors"

var (
	// ErrRankSnapshotNotFound 表示当前尚未生成或缓存已过期而无可用阅读榜单快照。
	ErrRankSnapshotNotFound = errors.New("reading rank snapshot not found")
	// ErrInvalidRankSnapshot 表示阅读榜单快照数据不合法或已损坏。
	ErrInvalidRankSnapshot = errors.New("invalid reading rank snapshot")
	// ErrEmptyRankSnapshot 表示本轮聚合未产出有效阅读榜单条目。
	ErrEmptyRankSnapshot = errors.New("built reading rank snapshot has no valid items")
)
