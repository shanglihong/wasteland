package hottopic

import (
	"context"
	"time"
)

// SourceFetcher 定义单个外部热点信源的抓取端口。
type SourceFetcher interface {
	SourceKey() string
	SourceName() string
	CategoryID() CategoryID
	Fetch(ctx context.Context) ([]RawTopic, error)
}

// SnapshotStore 定义热点快照与单源兜底缓存的仓储端口（基于 Redis 实现）。
type SnapshotStore interface {
	GetCurrent(ctx context.Context) (*Snapshot, error)
	SaveSnapshots(ctx context.Context, current *Snapshot, prev *Snapshot, ttl time.Duration) error
	GetSourceCache(ctx context.Context, sourceKey string) ([]RawTopic, error)
	SaveSourceCache(ctx context.Context, sourceKey string, topics []RawTopic, ttl time.Duration) error
}

// DomainService 定义热点榜单纯领域编排服务接口。
type DomainService interface {
	BuildSnapshot(now time.Time, batches []SourceBatch, prev *Snapshot, maxPerCategory int) *Snapshot
}
