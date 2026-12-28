package redis

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	domainbook "github.com/shanglihong/wasteland/backend/src/domain/reading/book"
)

type stubWeReadShelfFetcher struct {
	fn func(ctx context.Context, apiKey string) (domainbook.RawShelfBooks, error)
}

func (s *stubWeReadShelfFetcher) FetchShelfBooks(ctx context.Context, apiKey string) (domainbook.RawShelfBooks, error) {
	return s.fn(ctx, apiKey)
}

func TestReadingWeReadShelfCache_SaveGetDelete(t *testing.T) {
	mem := newMemoryRedisCmdable()
	cache, err := newReadingWeReadShelfCacheWithCmdable(mem, "wasteland:reading:weread_shelf:")
	if err != nil {
		t.Fatalf("newReadingWeReadShelfCacheWithCmdable() error: %v", err)
	}

	ctx := context.Background()
	if _, err := cache.GetByUserID(ctx, "800001"); !errors.Is(err, errWeReadShelfCacheNotFound) {
		t.Fatalf("expected errWeReadShelfCacheNotFound, got %v", err)
	}

	now := time.Date(2026, 12, 28, 10, 0, 0, 0, time.UTC)
	books := domainbook.RawShelfBooks{
		{
			BookID:         "3300243951",
			Title:          "置身事内",
			Author:         "兰小欢",
			Cover:          "https://cdn.weread.qq.com/cover/1.jpg",
			Genre:          "经济学",
			ReadUpdateTime: now,
			FinishReading:  false,
			URL:            "https://weread.qq.com/web/reader/1",
		},
		{
			BookID:        "3300243952",
			Title:         "未翻开的书",
			Author:        "作者B",
			FinishReading: true,
			URL:           "https://weread.qq.com/web/reader/2",
		},
	}

	if err := cache.Save(ctx, "800001", books, 5*time.Minute); err != nil {
		t.Fatalf("Save() error: %v", err)
	}

	loaded, err := cache.GetByUserID(ctx, "800001")
	if err != nil {
		t.Fatalf("GetByUserID() error: %v", err)
	}
	if len(loaded) != 2 || loaded[0].Cover != books[0].Cover || loaded[0].Genre != "经济学" || !loaded[0].ReadUpdateTime.Equal(now) {
		t.Fatalf("unexpected loaded[0]: %+v", loaded)
	}
	if !loaded[1].ReadUpdateTime.IsZero() || !loaded[1].FinishReading {
		t.Fatalf("unexpected loaded[1]: %+v", loaded[1])
	}

	if err := mem.Set(ctx, "wasteland:reading:weread_shelf:800002", []byte("{broken"), time.Minute).Err(); err != nil {
		t.Fatalf("seed broken json error: %v", err)
	}
	if _, err := cache.GetByUserID(ctx, "800002"); !errors.Is(err, errInvalidWeReadShelfCache) {
		t.Fatalf("expected errInvalidWeReadShelfCache, got %v", err)
	}

	if err := cache.DeleteByUserID(ctx, "800001"); err != nil {
		t.Fatalf("DeleteByUserID() error: %v", err)
	}
	if _, err := cache.GetByUserID(ctx, "800001"); !errors.Is(err, errWeReadShelfCacheNotFound) {
		t.Fatalf("expected errWeReadShelfCacheNotFound after delete, got %v", err)
	}
}

func TestCachedWeReadShelfReader_CacheHitRefreshAndInvalidate(t *testing.T) {
	mem := newMemoryRedisCmdable()
	cache, _ := newReadingWeReadShelfCacheWithCmdable(mem, "wasteland:reading:weread_shelf:")
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	var calls atomic.Int32
	fetcher := &stubWeReadShelfFetcher{
		fn: func(_ context.Context, _ string) (domainbook.RawShelfBooks, error) {
			calls.Add(1)
			return domainbook.RawShelfBooks{
				{BookID: "1", Title: "置身事内", URL: "https://weread.qq.com/1"},
				{BookID: "2", Title: "私密书", Secret: true, URL: "https://weread.qq.com/2"},
			}, nil
		},
	}

	reader, err := NewCachedWeReadShelfReader(fetcher, cache, 5*time.Minute, logger)
	if err != nil {
		t.Fatalf("NewCachedWeReadShelfReader() error: %v", err)
	}

	ctx := context.Background()
	// 首次穿透上游并过滤私密书写入缓存
	books, err := reader.ListShelfBooks(ctx, "800001", "wrk-key", false)
	if err != nil || len(books) != 1 || books[0].BookID != "1" || calls.Load() != 1 {
		t.Fatalf("first ListShelfBooks = (%+v, %v, calls=%d)", books, err, calls.Load())
	}
	// 第二次直接命中缓存
	if _, err := reader.ListShelfBooks(ctx, "800001", "wrk-key", false); err != nil || calls.Load() != 1 {
		t.Fatalf("second ListShelfBooks err=%v calls=%d, want 1", err, calls.Load())
	}
	// forceRefresh 穿透上游
	if _, err := reader.ListShelfBooks(ctx, "800001", "wrk-key", true); err != nil || calls.Load() != 2 {
		t.Fatalf("forceRefresh ListShelfBooks err=%v calls=%d, want 2", err, calls.Load())
	}
	// Invalidate 后再次读取触发上游
	if err := reader.InvalidateUserShelf(ctx, "800001"); err != nil {
		t.Fatalf("InvalidateUserShelf() error: %v", err)
	}
	if _, err := reader.ListShelfBooks(ctx, "800001", "wrk-key", false); err != nil || calls.Load() != 3 {
		t.Fatalf("post-invalidate ListShelfBooks err=%v calls=%d, want 3", err, calls.Load())
	}
}

func TestCachedWeReadShelfReader_SingleflightIsolatesCallerCancel(t *testing.T) {
	mem := newMemoryRedisCmdable()
	cache, _ := newReadingWeReadShelfCacheWithCmdable(mem, "wasteland:reading:weread_shelf:")
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	started := make(chan struct{})
	var startOnce sync.Once
	release := make(chan struct{})
	var calls atomic.Int32
	fetcher := &stubWeReadShelfFetcher{
		fn: func(ctx context.Context, _ string) (domainbook.RawShelfBooks, error) {
			calls.Add(1)
			startOnce.Do(func() { close(started) })
			<-release
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			return domainbook.RawShelfBooks{
				{BookID: "1", Title: "置身事内", URL: "https://weread.qq.com/1"},
			}, nil
		},
	}

	reader, _ := NewCachedWeReadShelfReader(fetcher, cache, 5*time.Minute, logger)

	ctxA, cancelA := context.WithCancel(context.Background())
	errChA := make(chan error, 1)
	go func() {
		_, err := reader.ListShelfBooks(ctxA, "800001", "wrk-key", true)
		errChA <- err
	}()
	<-started

	booksChB := make(chan domainbook.RawShelfBooks, 1)
	errChB := make(chan error, 1)
	go func() {
		books, err := reader.ListShelfBooks(context.Background(), "800001", "wrk-key", true)
		booksChB <- books
		errChB <- err
	}()

	// 等待调用方 A 与 B 均已挂载到同一 singleflight 后再取消 A 并放行上游，避免调度竞态导致 B 错过合并
	deadline := time.Now().Add(2 * time.Second)
	for {
		reader.mu.Lock()
		call := reader.inflight["800001"]
		reader.mu.Unlock()
		if call != nil && call.waiters.Load() >= 2 {
			break
		}
		if time.Now().After(deadline) {
			close(release)
			t.Fatal("timed out waiting for caller B to join singleflight")
		}
		time.Sleep(time.Millisecond)
	}

	// 取消首个调用方 A，不应影响正在等待同一 singleflight 的调用方 B
	cancelA()
	if err := <-errChA; !errors.Is(err, context.Canceled) {
		t.Fatalf("caller A err = %v, want context.Canceled", err)
	}

	close(release)
	if err := <-errChB; err != nil {
		t.Fatalf("caller B unexpected error: %v", err)
	}
	if books := <-booksChB; len(books) != 1 || books[0].BookID != "1" || calls.Load() != 1 {
		t.Fatalf("caller B books=%+v calls=%d, want 1 book with 1 upstream call", books, calls.Load())
	}
}
