package redis

import (
	"context"
	"errors"
	"testing"
	"time"

	domainnote "github.com/shanglihong/wasteland/backend/src/domain/reading/note"
)

func TestReadingWeReadChapterCache_SaveAndGet(t *testing.T) {
	mem := newMemoryRedisCmdable()
	cache, err := newReadingWeReadChapterCacheWithCmdable(mem, "wasteland:reading:weread_chapters:")
	if err != nil {
		t.Fatalf("newReadingWeReadChapterCacheWithCmdable() error: %v", err)
	}

	ctx := context.Background()
	if chapters, hit, err := cache.GetChapters(ctx, "3300243951"); err != nil || hit || len(chapters) != 0 {
		t.Fatalf("expected cache miss, got chapters=%+v hit=%v err=%v", chapters, hit, err)
	}

	input := []domainnote.ExternalBookChapter{
		{ChapterID: "10", Order: 1, Title: "第一章 分税制", Level: 1},
		{ChapterID: "11", Order: 2, Title: "第一节 央地关系", Level: 2},
	}
	if err := cache.SaveChapters(ctx, "3300243951", input, 7*24*time.Hour); err != nil {
		t.Fatalf("SaveChapters() error: %v", err)
	}

	loaded, hit, err := cache.GetChapters(ctx, "3300243951")
	if err != nil || !hit {
		t.Fatalf("GetChapters() hit=%v err=%v", hit, err)
	}
	if len(loaded) != 2 || loaded[0].ChapterID != "10" || loaded[0].Level != 1 || loaded[1].Title != "第一节 央地关系" || loaded[1].Level != 2 {
		t.Fatalf("unexpected loaded chapters: %+v", loaded)
	}

	// 空目录不落盘。
	if err := cache.SaveChapters(ctx, "3300243952", nil, time.Hour); err != nil {
		t.Fatalf("SaveChapters(empty) error: %v", err)
	}
	if _, hit, err := cache.GetChapters(ctx, "3300243952"); err != nil || hit {
		t.Fatalf("expected empty chapters not cached, got hit=%v err=%v", hit, err)
	}

	// 损坏 JSON 返回 invalid 错误（由上层降级回源）。
	if err := mem.Set(ctx, "wasteland:reading:weread_chapters:3300243953", []byte("{broken"), time.Minute).Err(); err != nil {
		t.Fatalf("seed broken json error: %v", err)
	}
	if _, hit, err := cache.GetChapters(ctx, "3300243953"); hit || !errors.Is(err, errInvalidWeReadChapterCache) {
		t.Fatalf("expected errInvalidWeReadChapterCache, got hit=%v err=%v", hit, err)
	}
}
