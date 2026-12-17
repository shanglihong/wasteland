package reading

import (
	"context"
	"errors"
	"sort"
	"strings"
	"time"

	"github.com/shanglihong/wasteland/backend/src/utils"
)

var _ ProgressDomainService = (*progressDomainService)(nil)

type progressDomainService struct {
	store ProgressSnapshotStore
}

// NewProgressDomainService 创建个人阅读进度领域服务实例，封装跨实体集合编排与快照仓储访问。
func NewProgressDomainService(store ProgressSnapshotStore) ProgressDomainService {
	return &progressDomainService{store: store}
}

// GetSnapshot 按 user_id 从仓储读取当前生效的个人阅读进度快照。
func (s *progressDomainService) GetSnapshot(ctx context.Context, userID string) (*ProgressSnapshot, error) {
	if s == nil || s.store == nil {
		return nil, errors.New("reading progress snapshot store is not initialized")
	}
	return s.store.GetByUserID(ctx, userID)
}

// BuildSnapshot 将候选书集合与单书精确进度集合按 BookID 关联、去重、排序并截取上限，装配为 ProgressSnapshot 聚合。
// 单条进度条目的合成与状态校验内聚在 NewProgressItem / RawBookProgress 中。
func (s *progressDomainService) BuildSnapshot(
	userID string,
	now time.Time,
	candidates RawShelfBooks,
	progressByBookID map[string]RawBookProgress,
	activeWindowDays int,
	maxItems int,
) *ProgressSnapshot {
	now, cutoff := resolveProgressWindow(now, activeWindowDays)
	if maxItems <= 0 {
		maxItems = defaultProgressMaxItems
	}

	items := make([]ProgressItem, 0, len(candidates))
	seen := make(map[string]struct{}, len(candidates))

	for _, book := range candidates {
		bookID := strings.TrimSpace(book.BookID)
		if bookID == "" {
			continue
		}
		if _, dup := seen[bookID]; dup {
			continue
		}
		prog, ok := progressByBookID[bookID]
		if !ok {
			continue
		}
		item, ok := NewProgressItem(book, prog, cutoff)
		if !ok {
			continue
		}
		seen[bookID] = struct{}{}
		items = append(items, item)
	}

	sort.Slice(items, func(i, j int) bool {
		if !items[i].LastReadAt.Equal(items[j].LastReadAt) {
			return items[i].LastReadAt.After(items[j].LastReadAt)
		}
		return items[i].BookID < items[j].BookID
	})

	if len(items) > maxItems {
		items = items[:maxItems]
	}

	return &ProgressSnapshot{
		UserID:    strings.TrimSpace(userID),
		Status:    ProgressStatusOK,
		UpdatedAt: now,
		Items:     items,
	}
}

// SaveSnapshot 校验并持久化个人阅读进度快照至仓储（支持同步成功快照与密钥失效快照）。
func (s *progressDomainService) SaveSnapshot(
	ctx context.Context,
	snapshot *ProgressSnapshot,
	ttl time.Duration,
) error {
	if s == nil || s.store == nil {
		return errors.New("reading progress snapshot store is not initialized")
	}
	if err := snapshot.Validate(); err != nil {
		return err
	}
	return s.store.Save(ctx, snapshot, ttl)
}

// DeleteSnapshot 校验 user_id 后按用户幂等删除个人阅读进度快照。
func (s *progressDomainService) DeleteSnapshot(ctx context.Context, userID string) error {
	if s == nil || s.store == nil {
		return errors.New("reading progress snapshot store is not initialized")
	}
	normalizedID := strings.TrimSpace(userID)
	if !utils.IsStrictToken(normalizedID, maxProgressUserIDLen) {
		return ErrInvalidProgressSnapshot
	}
	return s.store.DeleteByUserID(ctx, normalizedID)
}
