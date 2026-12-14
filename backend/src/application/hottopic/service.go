package hottopic

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/shanglihong/wasteland/backend/src/common/apperr"
	domainhottopic "github.com/shanglihong/wasteland/backend/src/domain/hottopic"
)

// Options 定义热点应用服务的运行参数。
type Options struct {
	FetchTimeout        time.Duration
	MaxItemsPerCategory int
	SnapshotTTL         time.Duration
	SourceCacheTTL      time.Duration
}

// Service 定义面向驱动层（API / Schedulers）的热点应用服务接口。
type Service interface {
	GetSnapshot(ctx context.Context, req GetSnapshotRequest) (SnapshotResponse, error)
	RefreshSnapshot(ctx context.Context, req RefreshSnapshotRequest) (RefreshSnapshotResponse, error)
}

type service struct {
	domainSvc domainhottopic.DomainService
	store     domainhottopic.SnapshotStore
	fetchers  []domainhottopic.SourceFetcher
	opts      Options
	logger    *slog.Logger
	now       func() time.Time
	refreshMu sync.Mutex
}

// NewService 创建热点榜单应用层服务。
func NewService(
	domainSvc domainhottopic.DomainService,
	store domainhottopic.SnapshotStore,
	fetchers []domainhottopic.SourceFetcher,
	opts Options,
	logger *slog.Logger,
) (Service, error) {
	if domainSvc == nil {
		return nil, errors.New("hot topic domain service must not be nil")
	}
	if store == nil {
		return nil, errors.New("hot topic snapshot store must not be nil")
	}
	if opts.FetchTimeout <= 0 {
		opts.FetchTimeout = 8 * time.Second
	}
	if opts.MaxItemsPerCategory <= 0 {
		opts.MaxItemsPerCategory = 8
	}
	if opts.SnapshotTTL <= 0 {
		opts.SnapshotTTL = 24 * time.Hour
	}
	if opts.SourceCacheTTL <= 0 {
		opts.SourceCacheTTL = 6 * time.Hour
	}
	if logger == nil {
		logger = slog.Default()
	}

	copiedFetchers := make([]domainhottopic.SourceFetcher, 0, len(fetchers))
	for _, f := range fetchers {
		if f != nil {
			copiedFetchers = append(copiedFetchers, f)
		}
	}

	return &service{
		domainSvc: domainSvc,
		store:     store,
		fetchers:  copiedFetchers,
		opts:      opts,
		logger:    logger,
		now:       func() time.Time { return time.Now().UTC() },
	}, nil
}

// GetSnapshot 从 Redis 读取当前生效的热点快照并转换为协议响应对象。
func (s *service) GetSnapshot(ctx context.Context, _ GetSnapshotRequest) (SnapshotResponse, error) {
	snap, err := s.store.GetCurrent(ctx)
	if err != nil {
		if errors.Is(err, domainhottopic.ErrSnapshotNotFound) {
			return SnapshotResponse{}, apperr.ServiceUnavailable(
				apperr.CodeHotTopicUnavailable,
				"热点榜单正在更新中，请稍后重试",
				err,
			)
		}
		s.logger.ErrorContext(ctx, "failed to load hot topic snapshot", slog.String("error", err.Error()))
		return SnapshotResponse{}, apperr.Internal("读取热点榜单失败，请稍后重试", err)
	}

	return toSnapshotResponse(snap), nil
}

// RefreshSnapshot 并发拉取各信源数据，单源失败时自动回退至该源兜底缓存，聚合计算变化信号后切换快照。
func (s *service) RefreshSnapshot(ctx context.Context, _ RefreshSnapshotRequest) (RefreshSnapshotResponse, error) {
	if !s.refreshMu.TryLock() {
		return RefreshSnapshotResponse{}, apperr.Conflict(
			apperr.CodeHotTopicRefreshInProgress,
			"热点榜单正在刷新中，请勿重复触发",
			nil,
		)
	}
	defer s.refreshMu.Unlock()

	if len(s.fetchers) == 0 {
		return RefreshSnapshotResponse{}, apperr.ServiceUnavailable(
			apperr.CodeHotTopicUnavailable,
			"未配置可用的热点信息源",
			errors.New("no hot topic source fetchers configured"),
		)
	}

	batches := make([]domainhottopic.SourceBatch, len(s.fetchers))
	var wg sync.WaitGroup

	for idx, fetcher := range s.fetchers {
		wg.Add(1)
		go func(i int, f domainhottopic.SourceFetcher) {
			defer wg.Done()
			topics := s.fetchSourceWithFallback(ctx, f)
			batches[i] = domainhottopic.SourceBatch{
				SourceKey:  f.SourceKey(),
				CategoryID: f.CategoryID(),
				Topics:     topics,
			}
		}(idx, fetcher)
	}
	wg.Wait()

	if err := ctx.Err(); err != nil {
		return RefreshSnapshotResponse{}, apperr.Internal("热点榜单刷新已取消", err)
	}

	totalRaw := 0
	for _, b := range batches {
		totalRaw += len(b.Topics)
	}
	if totalRaw == 0 {
		s.logger.ErrorContext(ctx, "all hot topic sources returned empty results")
		return RefreshSnapshotResponse{}, apperr.ServiceUnavailable(
			apperr.CodeHotTopicUnavailable,
			"所有热点信息源暂时不可用，已保留原有快照",
			errors.New("all hot topic sources returned empty results"),
		)
	}

	prev, err := s.store.GetCurrent(ctx)
	if err != nil && !errors.Is(err, domainhottopic.ErrSnapshotNotFound) {
		s.logger.WarnContext(ctx, "failed to read previous hot topic snapshot, proceeding without diff",
			slog.String("error", err.Error()),
		)
		prev = nil
	}

	next := s.domainSvc.BuildSnapshot(s.now(), batches, prev, s.opts.MaxItemsPerCategory)
	if len(next.Items) == 0 {
		s.logger.ErrorContext(ctx, "built hot topic snapshot has no valid items")
		return RefreshSnapshotResponse{}, apperr.ServiceUnavailable(
			apperr.CodeHotTopicUnavailable,
			"未聚合出有效热点条目，已保留原有快照",
			errors.New("built hot topic snapshot has no valid items"),
		)
	}

	if err := s.store.SaveSnapshots(ctx, next, prev, s.opts.SnapshotTTL); err != nil {
		s.logger.ErrorContext(ctx, "failed to save refreshed hot topic snapshots", slog.String("error", err.Error()))
		return RefreshSnapshotResponse{}, apperr.Internal("保存热点快照失败，请稍后重试", fmt.Errorf("save refreshed hot topic snapshots: %w", err))
	}

	s.logger.InfoContext(ctx, "hot topic snapshot refreshed",
		slog.Int("items", len(next.Items)),
		slog.Time("updated_at", next.UpdatedAt),
	)
	return RefreshSnapshotResponse{
		UpdatedAt: next.UpdatedAt.UTC().Format(time.RFC3339),
		ItemCount: len(next.Items),
	}, nil
}

func (s *service) fetchSourceWithFallback(ctx context.Context, fetcher domainhottopic.SourceFetcher) []domainhottopic.RawTopic {
	sourceKey := fetcher.SourceKey()
	fetchCtx, cancel := context.WithTimeout(ctx, s.opts.FetchTimeout)
	defer cancel()

	topics, err := fetcher.Fetch(fetchCtx)
	if err == nil && len(topics) > 0 {
		if saveErr := s.store.SaveSourceCache(ctx, sourceKey, topics, s.opts.SourceCacheTTL); saveErr != nil {
			s.logger.WarnContext(ctx, "failed to save hot topic source fallback cache",
				slog.String("source", sourceKey),
				slog.String("error", saveErr.Error()),
			)
		}
		return topics
	}

	if err != nil {
		s.logger.WarnContext(ctx, "hot topic source fetch failed, attempting fallback cache",
			slog.String("source", sourceKey),
			slog.String("error", err.Error()),
		)
	} else {
		s.logger.WarnContext(ctx, "hot topic source returned empty list, attempting fallback cache",
			slog.String("source", sourceKey),
		)
	}

	cached, cacheErr := s.store.GetSourceCache(ctx, sourceKey)
	if cacheErr != nil {
		if !errors.Is(cacheErr, domainhottopic.ErrSnapshotNotFound) {
			s.logger.WarnContext(ctx, "failed to read hot topic source fallback cache",
				slog.String("source", sourceKey),
				slog.String("error", cacheErr.Error()),
			)
		}
		return nil
	}
	return cached
}

func toSnapshotResponse(snap *domainhottopic.Snapshot) SnapshotResponse {
	categories := make([]CategoryDTO, 0, len(snap.Categories))
	for _, cat := range snap.Categories {
		categories = append(categories, CategoryDTO{
			ID:    string(cat.ID),
			Label: cat.Label,
		})
	}

	items := make([]TopicItemDTO, 0, len(snap.Items))
	for _, item := range snap.Items {
		var pub string
		if item.PublishedAt != nil && !item.PublishedAt.IsZero() {
			pub = item.PublishedAt.UTC().Format(time.RFC3339)
		}
		var sig *SignalDTO
		if item.Signal != nil {
			sig = &SignalDTO{
				Type:  string(item.Signal.Type),
				Label: item.Signal.Label,
			}
		}
		items = append(items, TopicItemDTO{
			ID:          item.ID,
			CategoryID:  string(item.CategoryID),
			Rank:        item.Rank,
			Title:       item.Title,
			Source:      item.Source,
			HeatLabel:   item.HeatLabel,
			PublishedAt: pub,
			Summary:     item.Summary,
			Signal:      sig,
			URL:         item.URL,
		})
	}

	return SnapshotResponse{
		UpdatedAt:  snap.UpdatedAt.UTC().Format(time.RFC3339),
		Categories: categories,
		Items:      items,
	}
}
