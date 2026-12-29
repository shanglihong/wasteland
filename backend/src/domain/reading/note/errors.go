package note

import "errors"

var (
	// ErrInvalidBookMindmap 表示思维导图数据结构、节点数、深度或体积不满足领域不变式。
	ErrInvalidBookMindmap = errors.New("invalid book mindmap")
	// ErrMindmapVersionConflict 表示思维导图乐观锁版本号冲突（已在其他页面更新）。
	ErrMindmapVersionConflict = errors.New("book mindmap version conflict")
)
