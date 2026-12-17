package redis

import (
	"context"
	"errors"
	"testing"
	"time"

	domainreading "github.com/shanglihong/wasteland/backend/src/domain/reading"
)

func TestReadingProgressStore_SaveGetAndValidation(t *testing.T) {
	mem := newMemoryRedisCmdable()
	store, err := newReadingProgressStoreWithCmdable(mem, "wasteland:reading:progress:")
	if err != nil {
		t.Fatalf("newReadingProgressStoreWithCmdable() error: %v", err)
	}

	ctx := context.Background()
	if _, err := store.GetByUserID(ctx, "800001"); !errors.Is(err, domainreading.ErrProgressSnapshotNotFound) {
		t.Fatalf("expected ErrProgressSnapshotNotFound, got %v", err)
	}

	now := time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC)
	snap := &domainreading.ProgressSnapshot{
		UserID:    "800001",
		Status:    domainreading.ProgressStatusOK,
		UpdatedAt: now,
		Items: []domainreading.ProgressItem{
			{
				BookID:     "3300243951",
				Title:      "置身事内",
				Author:     "兰小欢",
				Progress:   68,
				LastReadAt: now.Add(-2 * time.Hour),
				URL:        "https://weread.qq.com/web/reader/3300243951",
			},
		},
	}

	if err := store.Save(ctx, snap, 72*time.Hour); err != nil {
		t.Fatalf("Save() error: %v", err)
	}

	loaded, err := store.GetByUserID(ctx, "800001")
	if err != nil {
		t.Fatalf("GetByUserID() error: %v", err)
	}
	if loaded.UserID != "800001" || loaded.Status != domainreading.ProgressStatusOK || len(loaded.Items) != 1 || loaded.Items[0].Progress != 68 {
		t.Fatalf("unexpected loaded snapshot: %+v", loaded)
	}

	// 保存 key_invalid 快照覆盖原快照
	invalidSnap := &domainreading.ProgressSnapshot{
		UserID:    "800001",
		Status:    domainreading.ProgressStatusKeyInvalid,
		UpdatedAt: now.Add(time.Hour),
		Items:     []domainreading.ProgressItem{},
	}
	if err := store.Save(ctx, invalidSnap, 72*time.Hour); err != nil {
		t.Fatalf("Save(key_invalid) error: %v", err)
	}
	loadedInvalid, err := store.GetByUserID(ctx, "800001")
	if err != nil {
		t.Fatalf("GetByUserID(key_invalid) error: %v", err)
	}
	if loadedInvalid.Status != domainreading.ProgressStatusKeyInvalid || len(loadedInvalid.Items) != 0 {
		t.Fatalf("unexpected key_invalid snapshot: %+v", loadedInvalid)
	}

	// 损坏 JSON -> ErrInvalidProgressSnapshot
	if err := mem.Set(ctx, "wasteland:reading:progress:800002", []byte("{broken"), time.Hour).Err(); err != nil {
		t.Fatalf("seed broken json error: %v", err)
	}
	if _, err := store.GetByUserID(ctx, "800002"); !errors.Is(err, domainreading.ErrInvalidProgressSnapshot) {
		t.Fatalf("expected ErrInvalidProgressSnapshot for broken json, got %v", err)
	}

	// 删除已有快照与幂等删除不存在快照
	if err := store.DeleteByUserID(ctx, "800001"); err != nil {
		t.Fatalf("DeleteByUserID(800001) error: %v", err)
	}
	if _, err := store.GetByUserID(ctx, "800001"); !errors.Is(err, domainreading.ErrProgressSnapshotNotFound) {
		t.Fatalf("expected ErrProgressSnapshotNotFound after DeleteByUserID, got %v", err)
	}
	if err := store.DeleteByUserID(ctx, "800001"); err != nil {
		t.Fatalf("second DeleteByUserID(800001) should be idempotent, got %v", err)
	}
	if err := store.DeleteByUserID(ctx, "   "); err != nil {
		t.Fatalf("DeleteByUserID(blank) should be no-op, got %v", err)
	}
}
