package reading

import "errors"

var (
	// ErrRankSnapshotNotFound 表示当前尚未生成或缓存已过期而无可用阅读榜单快照。
	ErrRankSnapshotNotFound = errors.New("reading rank snapshot not found")
	// ErrInvalidRankSnapshot 表示阅读榜单快照数据不合法或已损坏。
	ErrInvalidRankSnapshot = errors.New("invalid reading rank snapshot")
)
