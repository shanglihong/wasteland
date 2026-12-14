package reading

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/shanglihong/wasteland/backend/src/common/apperr"
	domainreading "github.com/shanglihong/wasteland/backend/src/domain/reading"
)

const (
	defaultRankFetchTimeout   = 8 * time.Second
	defaultRankMaxItems       = 8
	defaultRankSnapshotTTL    = 72 * time.Hour
	defaultRankSourceCacheTTL = 24 * time.Hour
)

// RankOptions 定义阅读榜单应用服务的运行参数。
type RankOptions struct {
	FetchTimeout        time.Duration
	MaxItemsPerCategory int
	SnapshotTTL         time.Duration
	SourceCacheTTL      time.Duration
}

// RankService 定义面向驱动层（API / Schedulers）的阅读榜单应用服务接口。
type RankService interface {
	GetRankSnapshot(ctx context.Context, req GetRanksRequest) (RankSnapshotResponse, error)
	RefreshRankSnapshot(ctx context.Context, req RefreshRanksRequest) (RefreshRanksResponse, error)
}

type rankService struct {
	domainSvc domainreading.RankDomainService
	store     domainreading.RankSnapshotStore
	fetchers  []domainreading.RankSourceFetcher
	opts      RankOptions
	logger    *slog.Logger
	now       func() time.Time
	refreshMu sync.Mutex
}

// NewRankService 创建阅读榜单应用层服务。
func NewRankService(
	domainSvc domainreading.RankDomainService,
	store domainreading.RankSnapshotStore,
	fetchers []domainreading.RankSourceFetcher,
	opts RankOptions,
	logger *slog.Logger,
) (RankService, error) {
	if domainSvc == nil {
		return nil, errors.New("reading rank domain service must not be nil")
	}
	if store == nil {
		return nil, errors.New("reading rank snapshot store must not be nil")
	}
	if opts.FetchTimeout <= 0 {
		opts.FetchTimeout = defaultRankFetchTimeout
	}
	if opts.MaxItemsPerCategory <= 0 {
		opts.MaxItemsPerCategory = defaultRankMaxItems
	}
	if opts.SnapshotTTL <= 0 {
		opts.SnapshotTTL = defaultRankSnapshotTTL
	}
	if opts.SourceCacheTTL <= 0 {
		opts.SourceCacheTTL = defaultRankSourceCacheTTL
	}
	if logger == nil {
		logger = slog.Default()
	}

	copiedFetchers := make([]domainreading.RankSourceFetcher, 0, len(fetchers))
	for _, f := range fetchers {
		if f != nil {
			copiedFetchers = append(copiedFetchers, f)
		}
	}

	return &rankService{
		domainSvc: domainSvc,
		store:     store,
		fetchers:  copiedFetchers,
		opts:      opts,
		logger:    logger,
		now:       func() time.Time { return time.Now().UTC() },
	}, nil
}

// GetRankSnapshot 从 Redis 读取当前生效的阅读榜单快照并转换为协议响应对象。
func (s *rankService) GetRankSnapshot(ctx context.Context, _ GetRanksRequest) (RankSnapshotResponse, error) {
	snap, err := s.store.GetCurrent(ctx)
	if err != nil {
		if errors.Is(err, domainreading.ErrRankSnapshotNotFound) {
			return RankSnapshotResponse{}, apperr.ServiceUnavailable(
				apperr.CodeReadingRankUnavailable,
				"阅读榜单正在更新中，请稍后重试",
				err,
			)
		}
		s.logger.ErrorContext(ctx, "failed to load reading rank snapshot", slog.String("error", err.Error()))
		return RankSnapshotResponse{}, apperr.Internal("读取阅读榜单失败，请稍后重试", err)
	}

	return toRankSnapshotResponse(snap), nil
}

// RefreshRankSnapshot 并发拉取各子榜数据，单榜失败时自动回退至兜底缓存，
// 并依据变更感知策略决定是否滚动 prev 基准快照，最终写入最新快照。
func (s *rankService) RefreshRankSnapshot(ctx context.Context, _ RefreshRanksRequest) (RefreshRanksResponse, error) {
	if !s.refreshMu.TryLock() {
		return RefreshRanksResponse{}, apperr.Conflict(
			apperr.CodeReadingRankRefreshInProgress,
			"阅读榜单正在刷新中，请勿重复触发",
			nil,
		)
	}
	defer s.refreshMu.Unlock()

	if len(s.fetchers) == 0 {
		return RefreshRanksResponse{}, apperr.ServiceUnavailable(
			apperr.CodeReadingRankUnavailable,
			"未配置可用的阅读榜单信息源",
			errors.New("no reading rank fetchers configured"),
		)
	}

	batches := make([]domainreading.RankBatch, len(s.fetchers))
	var wg sync.WaitGroup

	for idx, fetcher := range s.fetchers {
		wg.Add(1)
		go func(i int, f domainreading.RankSourceFetcher) {
			defer wg.Done()
			books := s.fetchCategoryWithFallback(ctx, f)
			batches[i] = domainreading.RankBatch{
				CategoryID: f.CategoryID(),
				Books:      books,
			}
		}(idx, fetcher)
	}
	wg.Wait()

	if err := ctx.Err(); err != nil {
		return RefreshRanksResponse{}, apperr.Internal("阅读榜单刷新已取消", err)
	}

	totalRaw := 0
	for _, b := range batches {
		totalRaw += len(b.Books)
	}
	if totalRaw == 0 {
		s.logger.ErrorContext(ctx, "all reading rank sources returned empty results")
		return RefreshRanksResponse{}, apperr.ServiceUnavailable(
			apperr.CodeReadingRankUnavailable,
			"所有阅读榜单信息源暂时不可用，已保留原有快照",
			errors.New("all reading rank sources returned empty results"),
		)
	}

	now := s.now()
	preview := s.domainSvc.BuildSnapshot(now, batches, nil, s.opts.MaxItemsPerCategory)
	if len(preview.Items) == 0 {
		s.logger.ErrorContext(ctx, "built reading rank snapshot has no valid items")
		return RefreshRanksResponse{}, apperr.ServiceUnavailable(
			apperr.CodeReadingRankUnavailable,
			"未聚合出有效阅读榜单条目，已保留原有快照",
			errors.New("built reading rank snapshot has no valid items"),
		)
	}

	current, err := s.store.GetCurrent(ctx)
	if err != nil && !errors.Is(err, domainreading.ErrRankSnapshotNotFound) {
		s.logger.WarnContext(ctx, "failed to read current reading rank snapshot, proceeding without diff",
			slog.String("error", err.Error()),
		)
		current = nil
	}

	var (
		next       *domainreading.RankSnapshot
		savePrev   *domainreading.RankSnapshot
		prevRolled bool
	)

	if current != nil && preview.HasSameDisplayOrder(current) {
		// 展示条目 BookID 序列未发生变化：继续以原 prev 为 diff 基准计算信号，
		// 若存在 prev 则原样写回以同步续期 TTL，避免连续多日无变化时 prev 提前过期。
		prev, prevErr := s.store.GetPrev(ctx)
		if prevErr != nil && !errors.Is(prevErr, domainreading.ErrRankSnapshotNotFound) {
			s.logger.WarnContext(ctx, "failed to read previous reading rank snapshot, proceeding without diff",
				slog.String("error", prevErr.Error()),
			)
			prev = nil
		}
		if prev != nil {
			next = s.domainSvc.BuildSnapshot(now, batches, prev, s.opts.MaxItemsPerCategory)
			savePrev = prev
		} else {
			next = preview
			savePrev = nil
		}
	} else if current != nil {
		// 榜单发生实际变化：以旧 current 作为 diff 基准，并将其滚存为 prev。
		next = s.domainSvc.BuildSnapshot(now, batches, current, s.opts.MaxItemsPerCategory)
		savePrev = current
		prevRolled = true
	} else {
		// 首次冷启动：无历史快照，仅保存 current。
		next = preview
		savePrev = nil
	}

	if err := s.store.SaveSnapshots(ctx, next, savePrev, s.opts.SnapshotTTL); err != nil {
		s.logger.ErrorContext(ctx, "failed to save refreshed reading rank snapshots", slog.String("error", err.Error()))
		return RefreshRanksResponse{}, apperr.Internal("保存阅读榜单快照失败，请稍后重试", fmt.Errorf("save refreshed reading rank snapshots: %w", err))
	}

	s.logger.InfoContext(ctx, "reading rank snapshot refreshed",
		slog.Int("items", len(next.Items)),
		slog.Bool("prev_rolled", prevRolled),
		slog.Time("updated_at", next.UpdatedAt),
	)
	return RefreshRanksResponse{
		UpdatedAt: next.UpdatedAt.UTC().Format(time.RFC3339),
		ItemCount: len(next.Items),
	}, nil
}

func (s *rankService) fetchCategoryWithFallback(
	ctx context.Context,
	fetcher domainreading.RankSourceFetcher,
) []domainreading.RawRankBook {
	catID := fetcher.CategoryID()
	fetchCtx, cancel := context.WithTimeout(ctx, s.opts.FetchTimeout)
	defer cancel()

	books, err := fetcher.Fetch(fetchCtx)
	if err == nil && len(books) > 0 {
		if saveErr := s.store.SaveSourceCache(ctx, catID, books, s.opts.SourceCacheTTL); saveErr != nil {
			s.logger.WarnContext(ctx, "failed to save reading rank source fallback cache",
				slog.String("category", string(catID)),
				slog.String("error", saveErr.Error()),
			)
		}
		return books
	}

	if err != nil {
		s.logger.WarnContext(ctx, "reading rank source fetch failed, attempting fallback cache",
			slog.String("category", string(catID)),
			slog.String("error", err.Error()),
		)
	} else {
		s.logger.WarnContext(ctx, "reading rank source returned empty list, attempting fallback cache",
			slog.String("category", string(catID)),
		)
	}

	cached, cacheErr := s.store.GetSourceCache(ctx, catID)
	if cacheErr != nil {
		if !errors.Is(cacheErr, domainreading.ErrRankSnapshotNotFound) {
			s.logger.WarnContext(ctx, "failed to read reading rank source fallback cache",
				slog.String("category", string(catID)),
				slog.String("error", cacheErr.Error()),
			)
		}
		return nil
	}
	return cached
}

func toRankSnapshotResponse(snap *domainreading.RankSnapshot) RankSnapshotResponse {
	categories := make([]RankCategoryDTO, 0, len(snap.Categories))
	for _, cat := range snap.Categories {
		categories = append(categories, RankCategoryDTO{
			ID:    string(cat.ID),
			Label: cat.Label,
		})
	}

	items := make([]RankItemDTO, 0, len(snap.Items))
	for _, item := range snap.Items {
		var sig *RankSignalDTO
		if item.Signal != nil {
			sig = &RankSignalDTO{
				Type:  string(item.Signal.Type),
				Label: item.Signal.Label,
			}
		}
		items = append(items, RankItemDTO{
			ID:          item.ID,
			BookID:      item.BookID,
			CategoryID:  string(item.CategoryID),
			Rank:        item.Rank,
			Title:       item.Title,
			Author:      item.Author,
			Cover:       item.Cover,
			Genre:       item.Genre,
			RatingLabel: item.RatingLabel,
			Summary:     item.Summary,
			Signal:      sig,
			URL:         item.URL,
		})
	}

	return RankSnapshotResponse{
		UpdatedAt:  snap.UpdatedAt.UTC().Format(time.RFC3339),
		Categories: categories,
		Items:      items,
	}
}
