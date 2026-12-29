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
