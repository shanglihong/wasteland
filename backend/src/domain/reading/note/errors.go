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
	// ErrInvalidNoteFolder 表示碎片目录名称或参数不合法。
	ErrInvalidNoteFolder = errors.New("invalid note folder")
	// ErrNoteFolderNotFound 表示指定碎片目录不存在或不属于当前用户书籍。
	ErrNoteFolderNotFound = errors.New("note folder not found")
	// ErrNoteFolderAlreadyExists 表示同本书下已存在同名碎片目录。
	ErrNoteFolderAlreadyExists = errors.New("note folder already exists")
	// ErrNoteFolderNotEmpty 表示碎片目录下仍存在可见笔记，不允许删除。
	ErrNoteFolderNotEmpty = errors.New("note folder is not empty")
	// ErrInvalidNoteHeading 表示目录小节标题参数不合法。
	ErrInvalidNoteHeading = errors.New("invalid note heading")
	// ErrNoteHeadingNotFound 表示指定目录小节标题不存在或不属于目标目录。
	ErrNoteHeadingNotFound = errors.New("note heading not found")
	// ErrInvalidNote 表示碎片笔记参数不合法。
	ErrInvalidNote = errors.New("invalid note")
	// ErrNoteNotFound 表示指定碎片笔记不存在或已删除。
	ErrNoteNotFound = errors.New("note not found")
)
