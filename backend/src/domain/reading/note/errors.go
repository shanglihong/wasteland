package note

import "errors"

var (
	// ErrInvalidBookMindmap 表示思维导图数据结构、节点数、深度或体积不满足领域不变式。
	ErrInvalidBookMindmap = errors.New("invalid book mindmap")
	// ErrMindmapVersionConflict 表示思维导图乐观锁版本号冲突（已在其他页面更新）。
	ErrMindmapVersionConflict = errors.New("book mindmap version conflict")
	// ErrUnsupportedNoteSource 表示不支持的外部笔记导入源。
	ErrUnsupportedNoteSource = errors.New("unsupported external note source")
	// ErrExternalNoteCredentialRejected 表示外部笔记源拒绝当前用户凭据。
	ErrExternalNoteCredentialRejected = errors.New("external note credential rejected")
	// ErrExternalNoteUpstreamUnavailable 表示外部笔记源上游暂时不可用。
	ErrExternalNoteUpstreamUnavailable = errors.New("external note upstream unavailable")
	// ErrInvalidSyncNote 表示同步笔记领域入参不合法。
	ErrInvalidSyncNote = errors.New("invalid sync note")
)
