package redis

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	goredis "github.com/redis/go-redis/v9"
	domainbook "github.com/shanglihong/wasteland/backend/src/domain/reading/book"
	"github.com/shanglihong/wasteland/backend/src/utils"
)

const (
	defaultWeReadShelfCacheTTL     = 5 * time.Minute
	defaultWeReadShelfFetchTimeout = 10 * time.Second
)

var (
	errWeReadShelfCacheNotFound = errors.New("weread shelf cache not found")
	errInvalidWeReadShelfCache  = errors.New("invalid weread shelf cache")

	_ domainbook.WeReadShelfReader = (*CachedWeReadShelfReader)(nil)
)

type weReadShelfBookCacheDO struct {
	BookID         string `json:"bookId"`
	Title          string `json:"title"`
	Author         string `json:"author,omitempty"`
	Cover          string `json:"cover,omitempty"`
	Genre          string `json:"genre,omitempty"`
	ReadUpdateTime string `json:"readUpdateTime,omitempty"`
	FinishReading  bool   `json:"finishReading"`
	URL            string `json:"url"`
}

// ReadingWeReadShelfCache 封装按用户隔离的微信读书个人书架 Redis 短缓存读写（无状态、并发安全）。
type ReadingWeReadShelfCache struct {
	base baseStore
}

// NewReadingWeReadShelfCache 创建微信读书个人书架短缓存存储组件。
func NewReadingWeReadShelfCache(client *Client, keyPrefix string) (*ReadingWeReadShelfCache, error) {
	base, err := newBaseStore(client, keyPrefix, "weread shelf cache")
	if err != nil {
		return nil, err
	}
	return &ReadingWeReadShelfCache{base: base}, nil
}

func newReadingWeReadShelfCacheWithCmdable(cmd goredis.Cmdable, keyPrefix string) (*ReadingWeReadShelfCache, error) {
	base, err := newBaseStoreWithCmdable(cmd, keyPrefix, "weread shelf cache")
	if err != nil {
		return nil, err
	}
	return &ReadingWeReadShelfCache{base: base}, nil
}

func (c *ReadingWeReadShelfCache) store() *baseStore {
	if c == nil {
		return nil
	}
	return &c.base
}

// GetByUserID 读取指定用户的微信读书个人书架短缓存。
func (c *ReadingWeReadShelfCache) GetByUserID(ctx context.Context, userID string) (domainbook.RawShelfBooks, error) {
	if err := c.store().ready("weread shelf cache"); err != nil {
		return nil, err
	}
	normalizedUserID := strings.TrimSpace(userID)
	if !utils.IsStrictToken(normalizedUserID, 0) {
		return nil, errWeReadShelfCacheNotFound
	}
	rows, err := getJSON[[]weReadShelfBookCacheDO](
		ctx, c.store(), normalizedUserID,
		errWeReadShelfCacheNotFound, errInvalidWeReadShelfCache, "weread shelf cache",
	)
	if err != nil {
		return nil, err
	}
	return toDomainRawShelfBooks(rows)
}

// Save 写入或覆盖指定用户的微信读书个人书架短缓存并设置 TTL。
func (c *ReadingWeReadShelfCache) Save(ctx context.Context, userID string, books domainbook.RawShelfBooks, ttl time.Duration) error {
	if err := c.store().ready("weread shelf cache"); err != nil {
		return err
	}
	normalizedUserID := strings.TrimSpace(userID)
	if !utils.IsStrictToken(normalizedUserID, 0) {
		return errInvalidWeReadShelfCache
	}
	return setJSON(
		ctx, c.store(), normalizedUserID,
		toWeReadShelfBookCacheDOs(books), ttl,
		errInvalidWeReadShelfCache, "weread shelf cache",
	)
}

// DeleteByUserID 幂等删除指定用户的微信读书个人书架短缓存。
func (c *ReadingWeReadShelfCache) DeleteByUserID(ctx context.Context, userID string) error {
	if err := c.store().ready("weread shelf cache"); err != nil {
		return err
	}
	normalizedUserID := strings.TrimSpace(userID)
	if !utils.IsStrictToken(normalizedUserID, 0) {
		return nil
	}
	return c.store().del(ctx, normalizedUserID, "weread shelf cache")
}

type inflightShelfFetch struct {
	done    chan struct{}
	waiters atomic.Int32
	books   domainbook.RawShelfBooks
	err     error
}

// CachedWeReadShelfReader 为 WeReadShelfFetcher 提供透明的 Redis 短缓存与同用户防穿透合并装饰器。
type CachedWeReadShelfReader struct {
	fetcher domainbook.WeReadShelfFetcher
	cache   *ReadingWeReadShelfCache
	ttl     time.Duration
	logger  *slog.Logger

	mu       sync.Mutex
	inflight map[string]*inflightShelfFetch
}

// NewCachedWeReadShelfReader 创建带短缓存与 singleflight 防穿透能力的微信读书个人书架读取器。
func NewCachedWeReadShelfReader(
	fetcher domainbook.WeReadShelfFetcher,
	cache *ReadingWeReadShelfCache,
	ttl time.Duration,
	logger *slog.Logger,
) (*CachedWeReadShelfReader, error) {
	if fetcher == nil {
		return nil, errors.New("weread shelf fetcher must not be nil")
	}
	if cache == nil {
		return nil, errors.New("weread shelf cache must not be nil")
	}
	if ttl <= 0 {
		ttl = defaultWeReadShelfCacheTTL
	}
	if logger == nil {
		logger = slog.Default()
	}
	return &CachedWeReadShelfReader{
		fetcher:  fetcher,
		cache:    cache,
		ttl:      ttl,
		logger:   logger,
		inflight: make(map[string]*inflightShelfFetch),
	}, nil
}

// ListShelfBooks 读取用户微信读书个人书架（优先命中短缓存；未命中或 forceRefresh 时走 singleflight 穿透上游并回填）。
func (r *CachedWeReadShelfReader) ListShelfBooks(
	ctx context.Context,
	userID string,
	apiKey string,
	forceRefresh bool,
) (domainbook.RawShelfBooks, error) {
	if r == nil || r.fetcher == nil || r.cache == nil {
		return nil, errors.New("cached weread shelf reader is not initialized")
	}
	normalizedUserID := strings.TrimSpace(userID)
	if !forceRefresh {
		cached, err := r.cache.GetByUserID(ctx, normalizedUserID)
		if err == nil {
			return cached, nil
		}
		if !errors.Is(err, errWeReadShelfCacheNotFound) && !errors.Is(err, errInvalidWeReadShelfCache) {
			r.logger.WarnContext(ctx, "failed to read weread shelf cache, falling back to gateway",
				slog.String("user_id", normalizedUserID),
				slog.String("error", err.Error()),
			)
		}
	}
	return r.fetchSingleflight(ctx, normalizedUserID, apiKey)
}

// InvalidateUserShelf 幂等清除指定用户的微信读书个人书架短缓存。
func (r *CachedWeReadShelfReader) InvalidateUserShelf(ctx context.Context, userID string) error {
	if r == nil || r.cache == nil {
		return errors.New("cached weread shelf reader is not initialized")
	}
	return r.cache.DeleteByUserID(ctx, userID)
}

func (r *CachedWeReadShelfReader) fetchSingleflight(ctx context.Context, userID, apiKey string) (domainbook.RawShelfBooks, error) {
	r.mu.Lock()
	if call, exists := r.inflight[userID]; exists {
		r.mu.Unlock()
		return awaitInflightFetch(ctx, call)
	}
	call := &inflightShelfFetch{done: make(chan struct{})}
	r.inflight[userID] = call
	r.mu.Unlock()

	// 脱离首个调用方的 cancel 信号并施加独立超时，避免首个请求断连牵连后续合并等待的请求。
	go func() {
		fetchCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), defaultWeReadShelfFetchTimeout)
		defer cancel()
		defer func() {
			r.mu.Lock()
			delete(r.inflight, userID)
			r.mu.Unlock()
			close(call.done)
		}()

		books, err := r.fetcher.FetchShelfBooks(fetchCtx, apiKey)
		if err != nil {
			call.err = err
			return
		}

		sanitized := books.SanitizeVisible()
		if saveErr := r.cache.Save(fetchCtx, userID, sanitized, r.ttl); saveErr != nil {
			r.logger.WarnContext(fetchCtx, "failed to save weread shelf short cache",
				slog.String("user_id", userID),
				slog.String("error", saveErr.Error()),
			)
		}
		call.books = sanitized
	}()

	return awaitInflightFetch(ctx, call)
}

func awaitInflightFetch(ctx context.Context, call *inflightShelfFetch) (domainbook.RawShelfBooks, error) {
	call.waiters.Add(1)
	select {
	case <-call.done:
		return call.books, call.err
	case <-ctx.Done():
		return nil, fmt.Errorf("%w: %w", domainbook.ErrProgressUpstreamUnavailable, ctx.Err())
	}
}

func toWeReadShelfBookCacheDOs(books domainbook.RawShelfBooks) []weReadShelfBookCacheDO {
	out := make([]weReadShelfBookCacheDO, 0, len(books))
	for _, b := range books {
		row := weReadShelfBookCacheDO{
			BookID:        strings.TrimSpace(b.BookID),
			Title:         strings.TrimSpace(b.Title),
			Author:        strings.TrimSpace(b.Author),
			Cover:         strings.TrimSpace(b.Cover),
			Genre:         strings.TrimSpace(b.Genre),
			FinishReading: b.FinishReading,
			URL:           strings.TrimSpace(b.URL),
		}
		if !b.ReadUpdateTime.IsZero() {
			row.ReadUpdateTime = b.ReadUpdateTime.UTC().Format(time.RFC3339)
		}
		out = append(out, row)
	}
	return out
}

func toDomainRawShelfBooks(rows []weReadShelfBookCacheDO) (domainbook.RawShelfBooks, error) {
	out := make(domainbook.RawShelfBooks, 0, len(rows))
	for _, row := range rows {
		var readTime time.Time
		if strings.TrimSpace(row.ReadUpdateTime) != "" {
			parsed, err := time.Parse(time.RFC3339, row.ReadUpdateTime)
			if err != nil {
				return nil, fmt.Errorf("parse weread shelf cache readUpdateTime: %w", errInvalidWeReadShelfCache)
			}
			readTime = parsed.UTC()
		}
		out = append(out, domainbook.RawShelfBook{
			BookID:         strings.TrimSpace(row.BookID),
			Title:          strings.TrimSpace(row.Title),
			Author:         strings.TrimSpace(row.Author),
			Cover:          strings.TrimSpace(row.Cover),
			Genre:          strings.TrimSpace(row.Genre),
			ReadUpdateTime: readTime,
			FinishReading:  row.FinishReading,
			URL:            strings.TrimSpace(row.URL),
		})
	}
	return out, nil
}
