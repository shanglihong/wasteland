package redis

import (
	"context"
	"errors"
	"testing"
	"time"

	domainreading "github.com/shanglihong/wasteland/backend/src/domain/reading"
)

func TestReadingRankStore_SaveGetCurrentPrevAndRankIndex(t *testing.T) {
	mem := newMemoryRedisCmdable()
	store, err := newReadingRankStoreWithCmdable(mem, "wasteland:reading:ranks:")
	if err != nil {
		t.Fatalf("newReadingRankStoreWithCmdable error: %v", err)
	}

	ctx := context.Background()
	if _, err := store.GetCurrent(ctx); !errors.Is(err, domainreading.ErrRankSnapshotNotFound) {
		t.Fatalf("expected ErrRankSnapshotNotFound for current, got %v", err)
	}
	if _, err := store.GetPrev(ctx); !errors.Is(err, domainreading.ErrRankSnapshotNotFound) {
		t.Fatalf("expected ErrRankSnapshotNotFound for prev, got %v", err)
	}

	prev := &domainreading.RankSnapshot{
		UpdatedAt:  time.Date(2026, 12, 14, 2, 0, 0, 0, time.UTC),
		Categories: domainreading.DefaultRankCategories(),
		Items: []domainreading.RankItem{
			{
				ID:         "rising:101",
				BookID:     "101",
				CategoryID: domainreading.RankCategoryRising,
				Rank:       1,
				Title:      "旧书",
				Author:     "旧作者",
				URL:        "https://weread.qq.com/web/reader/101",
			},
		},
		RankIndex: map[domainreading.RankCategoryID]map[string]int{
			domainreading.RankCategoryRising: {"101": 1, "102": 14},
		},
	}
	curr := &domainreading.RankSnapshot{
		UpdatedAt:  time.Date(2026, 12, 14, 6, 0, 0, 0, time.UTC),
		Categories: domainreading.DefaultRankCategories(),
		Items: []domainreading.RankItem{
			{
				ID:          "rising:102",
				BookID:      "102",
				CategoryID:  domainreading.RankCategoryRising,
				Rank:        1,
				Title:       "跃升新书",
				Author:      "测试作者",
				Cover:       "https://cdn.weread.qq.com/cover/102.jpg",
				Genre:       "外国文学",
				RatingLabel: "推荐值 94%",
				Summary:     "精彩简介",
				Signal:      &domainreading.RankSignal{Type: domainreading.RankSignalRising, Label: "13"},
				URL:         "https://weread.qq.com/web/reader/102",
			},
		},
		RankIndex: map[domainreading.RankCategoryID]map[string]int{
			domainreading.RankCategoryRising: {"102": 1, "101": 2},
		},
	}

	if err := store.SaveSnapshots(ctx, curr, prev, 72*time.Hour); err != nil {
		t.Fatalf("SaveSnapshots error: %v", err)
	}

	loadedCurr, err := store.GetCurrent(ctx)
	if err != nil {
		t.Fatalf("GetCurrent error: %v", err)
	}
	if len(loadedCurr.Items) != 1 || loadedCurr.Items[0].BookID != "102" || loadedCurr.Items[0].Cover == "" ||
		loadedCurr.Items[0].Signal == nil || loadedCurr.Items[0].Signal.Type != domainreading.RankSignalRising || loadedCurr.Items[0].Signal.Label != "13" {
		t.Fatalf("unexpected loaded current snapshot: %+v", loadedCurr)
	}
	if loadedCurr.RankIndex[domainreading.RankCategoryRising]["101"] != 2 {
		t.Fatalf("expected RankIndex preserved on current, got %+v", loadedCurr.RankIndex)
	}

	loadedPrev, err := store.GetPrev(ctx)
	if err != nil {
		t.Fatalf("GetPrev error: %v", err)
	}
	if loadedPrev.RankIndex[domainreading.RankCategoryRising]["102"] != 14 {
		t.Fatalf("expected RankIndex preserved on prev, got %+v", loadedPrev.RankIndex)
	}

	// 验证 prev == nil 时只刷新 current，不覆盖原有 prev
	updatedCurr := *curr
	updatedCurr.UpdatedAt = time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC)
	if err := store.SaveSnapshots(ctx, &updatedCurr, nil, 72*time.Hour); err != nil {
		t.Fatalf("SaveSnapshots with nil prev error: %v", err)
	}
	stillPrev, err := store.GetPrev(ctx)
	if err != nil {
		t.Fatalf("GetPrev after nil-prev save error: %v", err)
	}
	if !stillPrev.UpdatedAt.Equal(prev.UpdatedAt) {
		t.Fatalf("expected prev preserved when saving with prev=nil, got %v", stillPrev.UpdatedAt)
	}
}

func TestReadingRankStore_SourceCache(t *testing.T) {
	mem := newMemoryRedisCmdable()
	store, err := newReadingRankStoreWithCmdable(mem, "wasteland:reading:ranks:")
	if err != nil {
		t.Fatalf("newReadingRankStoreWithCmdable error: %v", err)
	}

	ctx := context.Background()
	books := []domainreading.RawRankBook{
		{
			CategoryID:  domainreading.RankCategoryNewBooks,
			BookID:      "33001",
			Title:       "新书测试",
			Author:      "作者甲",
			Cover:       "https://cdn.weread.qq.com/cover/33001.jpg",
			Genre:       "历史",
			RatingLabel: "推荐值 91%",
			Summary:     "新书简介",
			URL:         "https://weread.qq.com/web/reader/33001",
		},
	}

	if err := store.SaveSourceCache(ctx, domainreading.RankCategoryNewBooks, books, 24*time.Hour); err != nil {
		t.Fatalf("SaveSourceCache error: %v", err)
	}
	if _, ok := mem.data["wasteland:reading:ranks:source:new-books"]; !ok {
		t.Fatal("expected source cache key with category id")
	}

	got, err := store.GetSourceCache(ctx, domainreading.RankCategoryNewBooks)
	if err != nil {
		t.Fatalf("GetSourceCache error: %v", err)
	}
	if len(got) != 1 || got[0].BookID != "33001" || got[0].Cover == "" || got[0].Genre != "历史" {
		t.Fatalf("unexpected source cache: %+v", got)
	}
}

func TestReadingRankStore_ValidationAndErrors(t *testing.T) {
	if _, err := NewReadingRankStore(nil, "wasteland:reading:ranks:"); err == nil {
		t.Fatal("NewReadingRankStore(nil) expected error")
	}
	if _, err := newReadingRankStoreWithCmdable(newMemoryRedisCmdable(), ""); err == nil {
		t.Fatal("empty key prefix expected error")
	}
	if _, err := newReadingRankStoreWithCmdable(newMemoryRedisCmdable(), "bad prefix:"); err == nil {
		t.Fatal("whitespace key prefix expected error")
	}

	mem := newMemoryRedisCmdable()
	store, err := newReadingRankStoreWithCmdable(mem, "wasteland:reading:ranks:")
	if err != nil {
		t.Fatalf("newReadingRankStoreWithCmdable error: %v", err)
	}

	ctx := context.Background()
	mem.data["wasteland:reading:ranks:current"] = []byte("{corrupted")
	if _, err := store.GetCurrent(ctx); !errors.Is(err, domainreading.ErrInvalidRankSnapshot) {
		t.Fatalf("expected ErrInvalidRankSnapshot for corrupted current, got %v", err)
	}

	badSnap := &domainreading.RankSnapshot{
		UpdatedAt:  time.Now().UTC(),
		Categories: domainreading.DefaultRankCategories(),
		Items: []domainreading.RankItem{
			{
				ID:         "rising:1",
				BookID:     "1",
				CategoryID: domainreading.RankCategoryRising,
				Rank:       1,
				Title:      "坏信号",
				Author:     "作者",
				Signal:     &domainreading.RankSignal{Type: "invalid", Label: "错"},
				URL:        "https://weread.qq.com/1",
			},
		},
	}
	if err := store.SaveSnapshots(ctx, badSnap, nil, time.Hour); !errors.Is(err, domainreading.ErrInvalidRankSnapshot) {
		t.Fatalf("expected ErrInvalidRankSnapshot for invalid signal, got %v", err)
	}
	if err := store.SaveSourceCache(ctx, domainreading.RankCategoryRising, nil, time.Hour); !errors.Is(err, domainreading.ErrInvalidRankSnapshot) {
		t.Fatalf("expected ErrInvalidRankSnapshot for empty source cache, got %v", err)
	}
	if err := store.SaveSourceCache(ctx, domainreading.RankCategoryID("unknown"), []domainreading.RawRankBook{{BookID: "1"}}, time.Hour); !errors.Is(err, domainreading.ErrInvalidRankSnapshot) {
		t.Fatalf("expected ErrInvalidRankSnapshot for invalid category, got %v", err)
	}

	// 验证 TxPipeline 失败时 prev 和 current 均不部分写入
	atomicMem := newMemoryRedisCmdable()
	atomicMem.setErr = errors.New("redis tx failed")
	atomicStore, _ := newReadingRankStoreWithCmdable(atomicMem, "wasteland:reading:ranks:")
	validSnap := &domainreading.RankSnapshot{
		UpdatedAt:  time.Now().UTC(),
		Categories: domainreading.DefaultRankCategories(),
		Items: []domainreading.RankItem{
			{ID: "rising:1", BookID: "1", CategoryID: domainreading.RankCategoryRising, Rank: 1, Title: "书", Author: "作者", URL: "https://weread.qq.com/1"},
		},
	}
	if err := atomicStore.SaveSnapshots(ctx, validSnap, validSnap, time.Hour); err == nil {
		t.Fatal("expected SaveSnapshots tx failure error, got nil")
	}
	if len(atomicMem.data) != 0 {
		t.Fatalf("expected atomic failure to leave no partial keys, got %d keys", len(atomicMem.data))
	}
}
