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
	"github.com/shanglihong/wasteland/backend/src/utils"
)

// RankOptions 定义阅读榜单应用服务的运行参数。
type RankOptions struct {
	FetchTimeout        time.Duration
	MaxItemsPerCategory int
	SnapshotTTL         time.Duration
	SourceCacheTTL      time.Duration
}

func (o RankOptions) withDefaults() RankOptions {
	if o.FetchTimeout <= 0 {
		o.FetchTimeout = 8 * time.Second
	}
	if o.MaxItemsPerCategory <= 0 {
		o.MaxItemsPerCategory = 8
	}
	if o.SnapshotTTL <= 0 {
		o.SnapshotTTL = 72 * time.Hour
	}
	if o.SourceCacheTTL <= 0 {
		o.SourceCacheTTL = 24 * time.Hour
	}
	return o
}

// RankService 定义面向驱动层（API / Schedulers）的阅读榜单应用服务接口。
type RankService interface {
	GetRankSnapshot(ctx context.Context, req GetRanksRequest) (RankSnapshotResponse, error)
	RefreshRankSnapshot(ctx context.Context, req RefreshRanksRequest) (RefreshRanksResponse, error)
}

type rankService struct {
	domainSvc domainreading.RankDomainService
	fetchers  []domainreading.RankSourceFetcher
	opts      RankOptions
	logger    *slog.Logger
	now       func() time.Time
	refreshMu sync.Mutex
}

// NewRankService 创建阅读榜单应用层服务（仅依赖领域服务与抓取端口，不直接接触底层存储）。
func NewRankService(
	domainSvc domainreading.RankDomainService,
	fetchers []domainreading.RankSourceFetcher,
	opts RankOptions,
	logger *slog.Logger,
) (RankService, error) {
	if domainSvc == nil {
		return nil, errors.New("reading rank domain service must not be nil")
	}
	if logger == nil {
		logger = slog.Default()
	}

	copied := make([]domainreading.RankSourceFetcher, 0, len(fetchers))
	for _, f := range fetchers {
		if f != nil {
			copied = append(copied, f)
		}
	}
	return &rankService{
		domainSvc: domainSvc,
		fetchers:  copied,
		opts:      opts.withDefaults(),
		logger:    logger,
		now:       func() time.Time { return time.Now().UTC() },
	}, nil
}

// GetRankSnapshot 通过领域服务读取当前生效的阅读榜单快照并转换为协议响应对象。
func (s *rankService) GetRankSnapshot(ctx context.Context, _ GetRanksRequest) (RankSnapshotResponse, error) {
	snap, err := s.domainSvc.GetCurrentSnapshot(ctx)
	if err != nil {
		if errors.Is(err, domainreading.ErrRankSnapshotNotFound) {
			return RankSnapshotResponse{}, apperr.Of(apperr.KindReadingRankUnavailable, err)
		}
		s.logger.ErrorContext(ctx, "failed to load reading rank snapshot", slog.String("error", err.Error()))
		return RankSnapshotResponse{}, apperr.Of(apperr.KindReadingRankServiceFailed, err)
	}
	return toRankSnapshotResponse(snap), nil
}

// RefreshRankSnapshot 并发拉取各子榜数据，单榜失败自动回退兜底缓存，由领域服务完成变更感知发布。
func (s *rankService) RefreshRankSnapshot(ctx context.Context, _ RefreshRanksRequest) (RefreshRanksResponse, error) {
	if !s.refreshMu.TryLock() {
		return RefreshRanksResponse{}, apperr.Of(apperr.KindReadingRankRefreshInProgress, nil)
	}
	defer s.refreshMu.Unlock()

	if len(s.fetchers) == 0 {
		return RefreshRanksResponse{}, apperr.Of(apperr.KindReadingRankUnavailable, errors.New("no reading rank fetchers configured"))
	}

	batches := utils.ParallelMap(ctx, s.fetchers, 0, func(ctx context.Context, f domainreading.RankSourceFetcher) domainreading.RankBatch {
		return domainreading.RankBatch{
			CategoryID: f.CategoryID(),
			Books:      s.fetchCategoryWithFallback(ctx, f),
		}
	})
	if err := ctx.Err(); err != nil {
		return RefreshRanksResponse{}, apperr.Of(apperr.KindReadingRankRefreshFailed, err)
	}

	totalRaw := 0
	for _, b := range batches {
		totalRaw += len(b.Books)
	}
	if totalRaw == 0 {
		s.logger.ErrorContext(ctx, "all reading rank sources returned empty results")
		return RefreshRanksResponse{}, apperr.Of(apperr.KindReadingRankUnavailable, errors.New("all reading rank sources returned empty results"))
	}

	next, prevRolled, err := s.domainSvc.PublishSnapshot(ctx, s.now(), batches, s.opts.MaxItemsPerCategory, s.opts.SnapshotTTL)
	if err != nil {
		if errors.Is(err, domainreading.ErrEmptyRankSnapshot) {
			s.logger.ErrorContext(ctx, "built reading rank snapshot has no valid items")
			return RefreshRanksResponse{}, apperr.Of(apperr.KindReadingRankUnavailable, err)
		}
		s.logger.ErrorContext(ctx, "failed to save refreshed reading rank snapshots", slog.String("error", err.Error()))
		return RefreshRanksResponse{}, apperr.Of(apperr.KindReadingRankRefreshFailed, fmt.Errorf("save refreshed reading rank snapshots: %w", err))
	}

	s.logger.InfoContext(ctx, "reading rank snapshot refreshed", slog.Int("items", len(next.Items)), slog.Bool("prev_rolled", prevRolled), slog.Time("updated_at", next.UpdatedAt))
	return RefreshRanksResponse{
		UpdatedAt: next.UpdatedAt.UTC().Format(time.RFC3339),
		ItemCount: len(next.Items),
	}, nil
}

func (s *rankService) fetchCategoryWithFallback(ctx context.Context, fetcher domainreading.RankSourceFetcher) []domainreading.RawRankBook {
	catID := fetcher.CategoryID()
	return utils.FetchWithFallback(
		ctx,
		s.opts.FetchTimeout,
		fetcher.Fetch,
		func(books []domainreading.RawRankBook) bool { return len(books) > 0 },
		func(ctx context.Context, books []domainreading.RawRankBook) error {
			return s.domainSvc.SaveSourceCache(ctx, catID, books, s.opts.SourceCacheTTL)
		},
		func(ctx context.Context) ([]domainreading.RawRankBook, error) {
			return s.domainSvc.GetSourceCache(ctx, catID)
		},
		func(stage string, err error) {
			if stage == "load_cache" && errors.Is(err, domainreading.ErrRankSnapshotNotFound) {
				return
			}
			attrs := []any{slog.String("category", string(catID)), slog.String("stage", stage)}
			if err != nil {
				attrs = append(attrs, slog.String("error", err.Error()))
			}
			s.logger.WarnContext(ctx, "reading rank fallback event", attrs...)
		},
	)
}

func toRankSnapshotResponse(snap *domainreading.RankSnapshot) RankSnapshotResponse {
	categories := make([]RankCategoryDTO, 0, len(snap.Categories))
	for _, cat := range snap.Categories {
		categories = append(categories, RankCategoryDTO{ID: string(cat.ID), Label: cat.Label})
	}

	items := make([]RankItemDTO, 0, len(snap.Items))
	for _, item := range snap.Items {
		var sig *RankSignalDTO
		if item.Signal != nil {
			sig = &RankSignalDTO{Type: string(item.Signal.Type), Label: item.Signal.Label}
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
