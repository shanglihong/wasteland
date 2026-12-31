package redis

import (
	"context"
	"errors"
	"strings"
	"time"

	goredis "github.com/redis/go-redis/v9"
	domainnote "github.com/shanglihong/wasteland/backend/src/domain/reading/note"
	"github.com/shanglihong/wasteland/backend/src/utils"
)

var (
	errWeReadChapterCacheNotFound = errors.New("weread chapter cache not found")
	errInvalidWeReadChapterCache  = errors.New("invalid weread chapter cache")

	_ domainnote.ExternalBookChapterCache = (*ReadingWeReadChapterCache)(nil)
)

type weReadChapterCacheDO struct {
	ChapterID string `json:"chapterUid"`
	Order     int    `json:"chapterIdx"`
	Title     string `json:"title"`
	Level     int    `json:"level"`
}

// ReadingWeReadChapterCache 封装按微信读书 bookId 跨用户共享的章节目录 Redis 长缓存（无状态、并发安全）。
type ReadingWeReadChapterCache struct {
	base baseStore
}

// NewReadingWeReadChapterCache 创建微信读书章节目录 Redis 缓存组件。
func NewReadingWeReadChapterCache(client *Client, keyPrefix string) (*ReadingWeReadChapterCache, error) {
	base, err := newBaseStore(client, keyPrefix, "weread chapter cache")
	if err != nil {
		return nil, err
	}
	return &ReadingWeReadChapterCache{base: base}, nil
}

func newReadingWeReadChapterCacheWithCmdable(cmd goredis.Cmdable, keyPrefix string) (*ReadingWeReadChapterCache, error) {
	base, err := newBaseStoreWithCmdable(cmd, keyPrefix, "weread chapter cache")
	if err != nil {
		return nil, err
	}
	return &ReadingWeReadChapterCache{base: base}, nil
}

func (c *ReadingWeReadChapterCache) store() *baseStore {
	if c == nil {
		return nil
	}
	return &c.base
}

// GetChapters 读取指定微信读书 bookId 的章节目录缓存；未命中时返回 hit=false, err=nil，损坏时返回错误供上层降级回源。
func (c *ReadingWeReadChapterCache) GetChapters(ctx context.Context, sourceBookID string) ([]domainnote.ExternalBookChapter, bool, error) {
	if err := c.store().ready("weread chapter cache"); err != nil {
		return nil, false, err
	}
	bookID := strings.TrimSpace(sourceBookID)
	if !utils.IsStrictToken(bookID, 0) {
		return nil, false, nil
	}
	rows, err := getJSON[[]weReadChapterCacheDO](
		ctx, c.store(), bookID,
		errWeReadChapterCacheNotFound, errInvalidWeReadChapterCache, "weread chapter cache",
	)
	if err != nil {
		if errors.Is(err, errWeReadChapterCacheNotFound) {
			return nil, false, nil
		}
		return nil, false, err
	}
	if len(rows) == 0 {
		return nil, false, nil
	}
	return toDomainExternalBookChapters(rows), true, nil
}

// SaveChapters 写入或覆盖指定微信读书 bookId 的章节目录缓存并设置 TTL（空目录不落盘）。
func (c *ReadingWeReadChapterCache) SaveChapters(
	ctx context.Context,
	sourceBookID string,
	chapters []domainnote.ExternalBookChapter,
	ttl time.Duration,
) error {
	if err := c.store().ready("weread chapter cache"); err != nil {
		return err
	}
	bookID := strings.TrimSpace(sourceBookID)
	if !utils.IsStrictToken(bookID, 0) || len(chapters) == 0 {
		return nil
	}
	return setJSON(
		ctx, c.store(), bookID,
		toWeReadChapterCacheDOs(chapters), ttl,
		errInvalidWeReadChapterCache, "weread chapter cache",
	)
}

func toWeReadChapterCacheDOs(chapters []domainnote.ExternalBookChapter) []weReadChapterCacheDO {
	out := make([]weReadChapterCacheDO, 0, len(chapters))
	for _, ch := range chapters {
		out = append(out, weReadChapterCacheDO{
			ChapterID: strings.TrimSpace(ch.ChapterID),
			Order:     ch.Order,
			Title:     strings.TrimSpace(ch.Title),
			Level:     ch.Level,
		})
	}
	return out
}

func toDomainExternalBookChapters(rows []weReadChapterCacheDO) []domainnote.ExternalBookChapter {
	out := make([]domainnote.ExternalBookChapter, 0, len(rows))
	for _, row := range rows {
		out = append(out, domainnote.ExternalBookChapter{
			ChapterID: strings.TrimSpace(row.ChapterID),
			Order:     row.Order,
			Title:     strings.TrimSpace(row.Title),
			Level:     row.Level,
		})
	}
	return out
}
