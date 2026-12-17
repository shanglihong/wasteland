package redis

import (
	"context"
	"fmt"
	"strings"
	"time"

	goredis "github.com/redis/go-redis/v9"
	domainreading "github.com/shanglihong/wasteland/backend/src/domain/reading"
	"github.com/shanglihong/wasteland/backend/src/utils"
)

var _ domainreading.ProgressSnapshotStore = (*ReadingProgressStore)(nil)

type readingProgressSnapshotDO struct {
	UserID    string                  `json:"userId"`
	Status    string                  `json:"status"`
	UpdatedAt string                  `json:"updatedAt"`
	Items     []readingProgressItemDO `json:"items"`
}

type readingProgressItemDO struct {
	BookID     string `json:"bookId"`
	Title      string `json:"title"`
	Author     string `json:"author,omitempty"`
	Progress   int    `json:"progress"`
	LastReadAt string `json:"lastReadAt"`
	URL        string `json:"url"`
}

// ReadingProgressStore 基于 Redis 实现按用户隔离的个人阅读进度快照仓储（无状态、并发安全）。
type ReadingProgressStore struct {
	base baseStore
}

// NewReadingProgressStore 创建 Redis 个人阅读进度快照存储适配器。
func NewReadingProgressStore(client *Client, keyPrefix string) (*ReadingProgressStore, error) {
	base, err := newBaseStore(client, keyPrefix, "reading progress")
	if err != nil {
		return nil, err
	}
	return &ReadingProgressStore{base: base}, nil
}

func newReadingProgressStoreWithCmdable(cmd goredis.Cmdable, keyPrefix string) (*ReadingProgressStore, error) {
	base, err := newBaseStoreWithCmdable(cmd, keyPrefix, "reading progress")
	if err != nil {
		return nil, err
	}
	return &ReadingProgressStore{base: base}, nil
}

func (s *ReadingProgressStore) store() *baseStore {
	if s == nil {
		return nil
	}
	return &s.base
}

// GetByUserID 按 user_id 读取当前生效的个人阅读进度快照。
func (s *ReadingProgressStore) GetByUserID(ctx context.Context, userID string) (*domainreading.ProgressSnapshot, error) {
	if err := s.store().ready("reading progress"); err != nil {
		return nil, err
	}
	normalizedUserID := strings.TrimSpace(userID)
	if !utils.IsStrictToken(normalizedUserID, 0) {
		return nil, domainreading.ErrProgressSnapshotNotFound
	}
	payload, err := getJSON[readingProgressSnapshotDO](
		ctx, s.store(), normalizedUserID,
		domainreading.ErrProgressSnapshotNotFound, domainreading.ErrInvalidProgressSnapshot, "reading progress snapshot",
	)
	if err != nil {
		return nil, err
	}
	snap, err := toDomainProgressSnapshot(payload)
	if err != nil {
		return nil, err
	}
	if snap.UserID != normalizedUserID {
		return nil, domainreading.ErrInvalidProgressSnapshot
	}
	return snap, nil
}

// Save 写入或覆盖指定用户的个人阅读进度快照并设置过期时间。
func (s *ReadingProgressStore) Save(ctx context.Context, snapshot *domainreading.ProgressSnapshot, ttl time.Duration) error {
	if err := s.store().ready("reading progress"); err != nil {
		return err
	}
	if err := snapshot.Validate(); err != nil {
		return err
	}
	return setJSON(
		ctx, s.store(), strings.TrimSpace(snapshot.UserID),
		toProgressSnapshotDO(snapshot), ttl,
		domainreading.ErrInvalidProgressSnapshot, "reading progress snapshot",
	)
}

// DeleteByUserID 按 user_id 幂等删除个人阅读进度快照。
func (s *ReadingProgressStore) DeleteByUserID(ctx context.Context, userID string) error {
	if err := s.store().ready("reading progress"); err != nil {
		return err
	}
	normalizedUserID := strings.TrimSpace(userID)
	if !utils.IsStrictToken(normalizedUserID, 0) {
		return nil
	}
	return s.store().del(ctx, normalizedUserID, "reading progress snapshot")
}

func toProgressSnapshotDO(snap *domainreading.ProgressSnapshot) readingProgressSnapshotDO {
	items := make([]readingProgressItemDO, 0, len(snap.Items))
	for _, item := range snap.Items {
		items = append(items, readingProgressItemDO{
			BookID:     item.BookID,
			Title:      item.Title,
			Author:     item.Author,
			Progress:   item.Progress,
			LastReadAt: item.LastReadAt.UTC().Format(time.RFC3339),
			URL:        item.URL,
		})
	}
	return readingProgressSnapshotDO{
		UserID:    strings.TrimSpace(snap.UserID),
		Status:    string(snap.Status),
		UpdatedAt: snap.UpdatedAt.UTC().Format(time.RFC3339),
		Items:     items,
	}
}

func toDomainProgressSnapshot(payload readingProgressSnapshotDO) (*domainreading.ProgressSnapshot, error) {
	updatedAt, err := time.Parse(time.RFC3339, payload.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("parse reading progress snapshot updatedAt: %w", domainreading.ErrInvalidProgressSnapshot)
	}
	items := make([]domainreading.ProgressItem, 0, len(payload.Items))
	for _, item := range payload.Items {
		lastReadAt, err := time.Parse(time.RFC3339, item.LastReadAt)
		if err != nil {
			return nil, fmt.Errorf("parse reading progress item lastReadAt: %w", domainreading.ErrInvalidProgressSnapshot)
		}
		items = append(items, domainreading.ProgressItem{
			BookID:     item.BookID,
			Title:      item.Title,
			Author:     item.Author,
			Progress:   item.Progress,
			LastReadAt: lastReadAt.UTC(),
			URL:        item.URL,
		})
	}
	snap := &domainreading.ProgressSnapshot{
		UserID:    strings.TrimSpace(payload.UserID),
		Status:    domainreading.ProgressStatus(payload.Status),
		UpdatedAt: updatedAt.UTC(),
		Items:     items,
	}
	if err := snap.Validate(); err != nil {
		return nil, err
	}
	return snap, nil
}
