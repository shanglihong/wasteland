package book

import (
	"context"
	"time"
)

// WeReadShelfFetcher 定义微信读书个人书架列表原始抓取端口（基于 /shelf/sync）。
type WeReadShelfFetcher interface {
	FetchShelfBooks(ctx context.Context, apiKey string) (RawShelfBooks, error)
}

// WeReadShelfReader 定义面向应用层的个人微信读书书架读取端口（底层可由基础设施装饰器透明提供短缓存与防穿透合并）。
type WeReadShelfReader interface {
	ListShelfBooks(ctx context.Context, userID string, apiKey string, forceRefresh bool) (RawShelfBooks, error)
	InvalidateUserShelf(ctx context.Context, userID string) error
}

// WeReadBookProgressFetcher 定义微信读书单书精确进度抓取端口（基于 /book/getprogress）。
type WeReadBookProgressFetcher interface {
	FetchBookProgress(ctx context.Context, apiKey string, bookID string) (RawBookProgress, error)
}

// ShelfBookProgressUpdate 表示定时任务回写单本在读书籍微信读书进度的最小更新单元。
type ShelfBookProgressUpdate struct {
	BookID       string
	Progress     int
	LastReadAt   time.Time
	WeReadStatus BookStatus
	UpdatedAt    time.Time
}

// ShelfRepository 定义个人书架书籍、自定义标签及多对多关联的持久化仓储端口（基于 MySQL 实现）。
type ShelfRepository interface {
	ListBooks(ctx context.Context, filter ShelfBookFilter) ([]ShelfBook, error)
	CountBooksByStatus(ctx context.Context, userID string) (ShelfStatusCounts, error)
	ListInShelfSourceBookIDs(ctx context.Context, userID string, source BookSource) (map[string]struct{}, error)
	ListReadingBooksForProgress(ctx context.Context, userID string, limit int) ([]ShelfBook, error)
	GetBookByID(ctx context.Context, userID string, bookID string) (*ShelfBook, error)
	CreateBook(ctx context.Context, book *ShelfBook) error
	UpdateShelfStatus(ctx context.Context, userID string, bookID string, status BookStatus, updatedAt time.Time) error
	UpdateReadingGoal(ctx context.Context, userID string, bookID string, readingGoal string, updatedAt time.Time) error
	ReplaceBookTags(ctx context.Context, userID string, bookID string, tagIDs []string, now time.Time) error
	DeleteBook(ctx context.Context, userID string, bookID string) error
	BatchUpdateWeReadProgress(ctx context.Context, userID string, updates []ShelfBookProgressUpdate) error

	ListConcepts(ctx context.Context, userID string, bookID string) ([]BookConcept, error)
	CreateConcept(ctx context.Context, concept *BookConcept) error
	UpdateConcept(ctx context.Context, userID string, bookID string, conceptID string, name string, description string, updatedAt time.Time) (*BookConcept, error)
	DeleteConcept(ctx context.Context, userID string, bookID string, conceptID string) error

	ListTags(ctx context.Context, userID string) ([]ShelfTag, error)
	CreateTag(ctx context.Context, tag *ShelfTag) error
	RenameTag(ctx context.Context, userID string, tagID string, name string, updatedAt time.Time) (*ShelfTag, error)
	DeleteTag(ctx context.Context, userID string, tagID string) error
}

// ShelfDomainService 定义个人书架领域服务接口，收口书架实体不变式、在读上限、选书检索与仓储访问。
type ShelfDomainService interface {
	SearchWeReadCandidates(ctx context.Context, userID string, apiKey string, keyword string, forceRefresh bool) ([]WeReadBookCandidate, error)
	ResolveWeReadBook(ctx context.Context, userID string, apiKey string, sourceBookID string) (RawShelfBook, error)
	InvalidateWeReadShelf(ctx context.Context, userID string) error
	EnsureReadingLimitAvailable(ctx context.Context, userID string) error

	ListBooks(ctx context.Context, filter ShelfBookFilter) ([]ShelfBook, ShelfStatusCounts, error)
	ListInShelfSourceBookIDs(ctx context.Context, userID string, source BookSource) (map[string]struct{}, error)
	ListReadingBooksForProgress(ctx context.Context, userID string, limit int) ([]ShelfBook, error)
	GetBook(ctx context.Context, userID string, bookID string) (*ShelfBook, error)
	CreateBook(ctx context.Context, book *ShelfBook) error
	UpdateShelfStatus(ctx context.Context, userID string, bookID string, targetStatus BookStatus, now time.Time) (*ShelfBook, error)
	UpdateReadingGoal(ctx context.Context, userID string, bookID string, readingGoal string, now time.Time) (*ShelfBook, error)
	ReplaceBookTags(ctx context.Context, userID string, bookID string, tagIDs []string, now time.Time) (*ShelfBook, error)
	DeleteBook(ctx context.Context, userID string, bookID string) error
	BatchUpdateWeReadProgress(ctx context.Context, userID string, updates []ShelfBookProgressUpdate) error

	ListConcepts(ctx context.Context, userID string, bookID string) ([]BookConcept, error)
	CreateConcept(ctx context.Context, concept *BookConcept) error
	UpdateConcept(ctx context.Context, userID string, bookID string, conceptID string, name string, description string, now time.Time) (*BookConcept, error)
	DeleteConcept(ctx context.Context, userID string, bookID string, conceptID string) error

	ListTags(ctx context.Context, userID string) ([]ShelfTag, error)
	CreateTag(ctx context.Context, tag *ShelfTag) error
	RenameTag(ctx context.Context, userID string, tagID string, newName string, now time.Time) (*ShelfTag, error)
	DeleteTag(ctx context.Context, userID string, tagID string) error
}
