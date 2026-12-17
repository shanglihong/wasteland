package reading

import (
	"context"
	"time"
)

// RankSourceFetcher 定义单个外部阅读子榜的抓取端口。
type RankSourceFetcher interface {
	CategoryID() RankCategoryID
	Fetch(ctx context.Context) ([]RawRankBook, error)
}

// RankSnapshotStore 定义阅读榜单快照与单榜兜底缓存的仓储端口（基于 Redis 实现）。
type RankSnapshotStore interface {
	GetCurrent(ctx context.Context) (*RankSnapshot, error)
	GetPrev(ctx context.Context) (*RankSnapshot, error)
	SaveSnapshots(ctx context.Context, current *RankSnapshot, prev *RankSnapshot, ttl time.Duration) error
	GetSourceCache(ctx context.Context, categoryID RankCategoryID) ([]RawRankBook, error)
	SaveSourceCache(ctx context.Context, categoryID RankCategoryID, books []RawRankBook, ttl time.Duration) error
}

// RankDomainService 定义阅读榜单领域服务接口，封装聚合计算、变更感知滚动与快照仓储访问。
type RankDomainService interface {
	GetCurrentSnapshot(ctx context.Context) (*RankSnapshot, error)
	GetSourceCache(ctx context.Context, categoryID RankCategoryID) ([]RawRankBook, error)
	SaveSourceCache(ctx context.Context, categoryID RankCategoryID, books []RawRankBook, ttl time.Duration) error
	BuildSnapshot(now time.Time, batches []RankBatch, prev *RankSnapshot, maxPerCategory int) *RankSnapshot
	PublishSnapshot(ctx context.Context, now time.Time, batches []RankBatch, maxPerCategory int, ttl time.Duration) (snapshot *RankSnapshot, prevRolled bool, err error)
}

// ProgressFetcher 定义用户个人阅读进度外部抓取端口（由基础设施层基于微信读书网关实现）。
type ProgressFetcher interface {
	FetchShelfBooks(ctx context.Context, apiKey string) (RawShelfBooks, error)
	FetchBookProgress(ctx context.Context, apiKey string, bookID string) (RawBookProgress, error)
}

// ProgressSnapshotStore 定义按用户隔离的个人阅读进度快照仓储端口（基于 Redis 实现）。
type ProgressSnapshotStore interface {
	GetByUserID(ctx context.Context, userID string) (*ProgressSnapshot, error)
	Save(ctx context.Context, snapshot *ProgressSnapshot, ttl time.Duration) error
	DeleteByUserID(ctx context.Context, userID string) error
}

// ProgressDomainService 定义个人阅读进度领域服务接口，封装跨实体快照构建与仓储访问。
type ProgressDomainService interface {
	GetSnapshot(ctx context.Context, userID string) (*ProgressSnapshot, error)
	BuildSnapshot(userID string, now time.Time, candidates RawShelfBooks, progressByBookID map[string]RawBookProgress, activeWindowDays int, maxItems int) *ProgressSnapshot
	SaveSnapshot(ctx context.Context, snapshot *ProgressSnapshot, ttl time.Duration) error
	DeleteSnapshot(ctx context.Context, userID string) error
}
