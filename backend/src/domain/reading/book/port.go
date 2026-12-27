package book

import (
	"context"
	"time"
)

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
