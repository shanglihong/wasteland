package note

import (
	"context"
	"encoding/json"
	"time"
)

// MindmapRepository 定义书籍全局思维导图持久化仓储端口（基于 MySQL 实现）。
type MindmapRepository interface {
	GetMindmap(ctx context.Context, userID string, bookID string) (*BookMindmap, error)
	SaveMindmap(ctx context.Context, userID string, bookID string, expectedVersion uint32, force bool, dataJSON json.RawMessage, nodeCount int, now time.Time) (*BookMindmap, error)
}

// MindmapDomainService 定义笔记子领域的思维导图领域服务接口，收口导图不变式与仓储访问。
type MindmapDomainService interface {
	GetMindmap(ctx context.Context, userID string, bookID string) (*BookMindmap, error)
	SaveMindmap(ctx context.Context, userID string, bookID string, expectedVersion uint32, force bool, rawData json.RawMessage, now time.Time) (*BookMindmap, error)
}

// ExternalBookChapterCache 定义按外部来源书籍 ID 跨用户共享的章节目录长缓存端口。
type ExternalBookChapterCache interface {
	GetChapters(ctx context.Context, sourceBookID string) ([]ExternalBookChapter, bool, error)
	SaveChapters(ctx context.Context, sourceBookID string, chapters []ExternalBookChapter, ttl time.Duration) error
}

// ExternalNoteFetcher 定义平台无关的外部笔记抓取端口，由基础设施层按渠道实现（如微信读书）。
type ExternalNoteFetcher interface {
	Source() NoteSource
	FetchBookNotes(ctx context.Context, secret string, sourceBookID string) ([]RawExternalNote, error)
}

// ExternalNoteChangeDetector 定义可选的外部笔记变更探测端口（供定时同步按最近笔记时间跳过无变化书籍）。
type ExternalNoteChangeDetector interface {
	Source() NoteSource
	FetchLatestNoteTimes(ctx context.Context, secret string) (map[string]time.Time, error)
}

// NoteSyncRepository 定义单书笔记增量同步所需的持久化仓储端口（收口在领域服务内部）。
type NoteSyncRepository interface {
	ListFoldersByBook(ctx context.Context, userID string, bookID string) ([]NoteFolder, error)
	ListHeadingsByBook(ctx context.Context, userID string, bookID string) ([]NoteHeading, error)
	ListSourceRefIDsByBook(ctx context.Context, userID string, bookID string, source NoteSource) (map[string]struct{}, error)
	MaxNoteSortOrderByGroup(ctx context.Context, userID string, bookID string) (map[NoteGroupKey]uint32, error)
	LatestSyncedNoteTime(ctx context.Context, userID string, bookID string, source NoteSource) (time.Time, error)
	BatchCreateSyncData(ctx context.Context, folders []NoteFolder, headings []NoteHeading, notes []Note) (createdFolders int, createdNotes int, err error)
}

// SyncNoteTransformer 定义外部原始笔记到标准化同步候选的领域转换策略。
// 默认实现供各外部读书源共享，后续可扩展前缀识别、颜色映射或按源定制策略。
type SyncNoteTransformer interface {
	Transform(source NoteSource, rawNotes []RawExternalNote, fallbackURL string) []SyncCandidate
}

// NoteSyncDomainService 定义单书外部笔记增量同步领域服务接口，收口合并映射、目录落位与去重落库逻辑。
type NoteSyncDomainService interface {
	SyncBookNotes(
		ctx context.Context,
		userID string,
		bookID string,
		fallbackURL string,
		source NoteSource,
		rawNotes []RawExternalNote,
		now time.Time,
	) (NoteSyncResult, error)
	LatestSyncedNoteTime(ctx context.Context, userID string, bookID string, source NoteSource) (time.Time, error)
}

// NoteFolderRepository 定义单书碎片目录及目录内小节标题持久化仓储端口（收口在领域服务内部）。
type NoteFolderRepository interface {
	ListFoldersWithCount(ctx context.Context, userID string, bookID string) ([]NoteFolder, error)
	GetFolderContent(ctx context.Context, userID string, bookID string, folderID string) (*NoteFolderContent, error)
	CreateFolder(ctx context.Context, folder *NoteFolder) error
	RenameFolder(ctx context.Context, userID string, bookID string, folderID string, name string, updatedAt time.Time) (*NoteFolder, error)
	DeleteEmptyFolder(ctx context.Context, userID string, bookID string, folderID string) error
	CreateHeading(ctx context.Context, heading *NoteHeading) error
	RenameHeading(ctx context.Context, userID string, bookID string, folderID string, headingID string, title string, updatedAt time.Time) (*NoteHeading, error)
	DeleteHeading(ctx context.Context, userID string, bookID string, folderID string, headingID string) error
}

// NoteFolderDomainService 定义单书碎片目录及目录内小节标题领域服务接口。
type NoteFolderDomainService interface {
	ListFolders(ctx context.Context, userID string, bookID string) ([]NoteFolder, error)
	GetFolderContent(ctx context.Context, userID string, bookID string, folderID string) (*NoteFolderContent, error)
	CreateFolder(ctx context.Context, userID string, bookID string, name string, now time.Time) (*NoteFolder, error)
	RenameFolder(ctx context.Context, userID string, bookID string, folderID string, name string, now time.Time) (*NoteFolder, error)
	DeleteFolder(ctx context.Context, userID string, bookID string, folderID string) error
	CreateHeading(ctx context.Context, userID string, bookID string, folderID string, level uint8, parentID string, title string, now time.Time) (*NoteHeading, error)
	RenameHeading(ctx context.Context, userID string, bookID string, folderID string, headingID string, title string, now time.Time) (*NoteHeading, error)
	DeleteHeading(ctx context.Context, userID string, bookID string, folderID string, headingID string) error
}

// NoteRepository 定义单书碎片笔记持久化仓储端口（收口在领域服务内部）。
type NoteRepository interface {
	ListNotes(ctx context.Context, filter NoteListFilter) (NoteListResult, error)
	CreateNote(ctx context.Context, note *Note) error
	UpdateNote(ctx context.Context, userID string, bookID string, noteID string, mutate func(*Note) error) (*Note, error)
	SoftDeleteNote(ctx context.Context, userID string, bookID string, noteID string, deletedAt time.Time) error
	MoveNote(ctx context.Context, userID string, bookID string, noteID string, targetFolderID string, targetHeadingID string, targetNoteID string, position string, updatedAt time.Time) (*Note, error)
	LinkMindmapNode(ctx context.Context, userID string, bookID string, noteID string, nodeID string, now time.Time) (*Note, error)
	UnlinkMindmapNode(ctx context.Context, userID string, bookID string, noteID string, nodeID string) (*Note, error)
}

// NoteDomainService 定义单书碎片笔记领域服务接口，收口笔记检索、增删改、排序落位与导图挂载逻辑。
type NoteDomainService interface {
	ListNotes(ctx context.Context, filter NoteListFilter) (NoteListResult, error)
	CreateNote(ctx context.Context, userID string, bookID string, input CreateNoteInput, now time.Time) (*Note, error)
	UpdateNote(ctx context.Context, userID string, bookID string, noteID string, patch UpdateNotePatch, now time.Time) (*Note, error)
	DeleteNote(ctx context.Context, userID string, bookID string, noteID string, now time.Time) error
	MoveNote(ctx context.Context, userID string, bookID string, noteID string, input MoveNoteInput, now time.Time) (*Note, error)
	LinkMindmapNode(ctx context.Context, userID string, bookID string, noteID string, nodeID string, now time.Time) (*Note, error)
	UnlinkMindmapNode(ctx context.Context, userID string, bookID string, noteID string, nodeID string) (*Note, error)
}
