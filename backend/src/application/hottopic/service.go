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
	"github.com/shanglihong/wasteland/backend/src/utils"
)

// Options 定义热点应用服务的运行参数。
type Options struct {
	FetchTimeout        time.Duration
	MaxItemsPerCategory int
	SnapshotTTL         time.Duration
	SourceCacheTTL      time.Duration
}

func (o Options) withDefaults() Options {
	if o.FetchTimeout <= 0 {
		o.FetchTimeout = 8 * time.Second
	}
	if o.MaxItemsPerCategory <= 0 {
		o.MaxItemsPerCategory = 8
	}
	if o.SnapshotTTL <= 0 {
		o.SnapshotTTL = 24 * time.Hour
	}
	if o.SourceCacheTTL <= 0 {
		o.SourceCacheTTL = 6 * time.Hour
	}
	return o
}

// Service 定义面向驱动层（API / Schedulers）的热点应用服务接口。
type Service interface {
	GetSnapshot(ctx context.Context, req GetSnapshotRequest) (SnapshotResponse, error)
	RefreshSnapshot(ctx context.Context, req RefreshSnapshotRequest) (RefreshSnapshotResponse, error)
}

type service struct {
	domainSvc domainhottopic.DomainService
	fetchers  []domainhottopic.SourceFetcher
	opts      Options
	logger    *slog.Logger
	now       func() time.Time
	refreshMu sync.Mutex
}

// NewService 创建热点榜单应用层服务（仅依赖领域服务与抓取端口，不直接接触底层存储）。
func NewService(
	domainSvc domainhottopic.DomainService,
	fetchers []domainhottopic.SourceFetcher,
	opts Options,
	logger *slog.Logger,
) (Service, error) {
	if domainSvc == nil {
		return nil, errors.New("hot topic domain service must not be nil")
	}
	if logger == nil {
		logger = slog.Default()
	}

	copied := make([]domainhottopic.SourceFetcher, 0, len(fetchers))
	for _, f := range fetchers {
		if f != nil {
			copied = append(copied, f)
		}
	}
	return &service{
		domainSvc: domainSvc,
		fetchers:  copied,
		opts:      opts.withDefaults(),
		logger:    logger,
		now:       func() time.Time { return time.Now().UTC() },
	}, nil
}

// GetSnapshot 通过领域服务读取当前生效的热点快照并转换为协议响应对象。
func (s *service) GetSnapshot(ctx context.Context, _ GetSnapshotRequest) (SnapshotResponse, error) {
	snap, err := s.domainSvc.GetCurrentSnapshot(ctx)
	if err != nil {
		if errors.Is(err, domainhottopic.ErrSnapshotNotFound) {
			return SnapshotResponse{}, apperr.Of(apperr.KindHotTopicUnavailable, err)
		}
		s.logger.ErrorContext(ctx, "failed to load hot topic snapshot", slog.String("error", err.Error()))
		return SnapshotResponse{}, apperr.Of(apperr.KindHotTopicServiceFailed, err)
	}
	return toSnapshotResponse(snap), nil
}

// RefreshSnapshot 并发拉取各信源数据，单源失败自动回退兜底缓存，由领域服务聚合发布快照。
func (s *service) RefreshSnapshot(ctx context.Context, _ RefreshSnapshotRequest) (RefreshSnapshotResponse, error) {
	if !s.refreshMu.TryLock() {
		return RefreshSnapshotResponse{}, apperr.Of(apperr.KindHotTopicRefreshInProgress, nil)
	}
	defer s.refreshMu.Unlock()

	if len(s.fetchers) == 0 {
		return RefreshSnapshotResponse{}, apperr.Of(apperr.KindHotTopicUnavailable, errors.New("no hot topic source fetchers configured"))
	}

	batches := utils.ParallelMap(ctx, s.fetchers, 0, func(ctx context.Context, f domainhottopic.SourceFetcher) domainhottopic.SourceBatch {
		return domainhottopic.SourceBatch{
			SourceKey:  f.SourceKey(),
			CategoryID: f.CategoryID(),
			Topics:     s.fetchSourceWithFallback(ctx, f),
		}
	})
	if err := ctx.Err(); err != nil {
		return RefreshSnapshotResponse{}, apperr.Of(apperr.KindHotTopicRefreshFailed, err)
	}

	totalRaw := 0
	for _, b := range batches {
		totalRaw += len(b.Topics)
	}
	if totalRaw == 0 {
		s.logger.ErrorContext(ctx, "all hot topic sources returned empty results")
		return RefreshSnapshotResponse{}, apperr.Of(apperr.KindHotTopicUnavailable, errors.New("all hot topic sources returned empty results"))
	}

	next, err := s.domainSvc.PublishSnapshot(ctx, s.now(), batches, s.opts.MaxItemsPerCategory, s.opts.SnapshotTTL)
	if err != nil {
		if errors.Is(err, domainhottopic.ErrEmptySnapshot) {
			s.logger.ErrorContext(ctx, "built hot topic snapshot has no valid items")
			return RefreshSnapshotResponse{}, apperr.Of(apperr.KindHotTopicUnavailable, err)
		}
		s.logger.ErrorContext(ctx, "failed to save refreshed hot topic snapshots", slog.String("error", err.Error()))
		return RefreshSnapshotResponse{}, apperr.Of(apperr.KindHotTopicRefreshFailed, fmt.Errorf("save refreshed hot topic snapshots: %w", err))
	}

	s.logger.InfoContext(ctx, "hot topic snapshot refreshed", slog.Int("items", len(next.Items)), slog.Time("updated_at", next.UpdatedAt))
	return RefreshSnapshotResponse{
		UpdatedAt: next.UpdatedAt.UTC().Format(time.RFC3339),
		ItemCount: len(next.Items),
	}, nil
}

func (s *service) fetchSourceWithFallback(ctx context.Context, fetcher domainhottopic.SourceFetcher) []domainhottopic.RawTopic {
	sourceKey := fetcher.SourceKey()
	return utils.FetchWithFallback(
		ctx,
		s.opts.FetchTimeout,
		fetcher.Fetch,
		func(topics []domainhottopic.RawTopic) bool { return len(topics) > 0 },
		func(ctx context.Context, topics []domainhottopic.RawTopic) error {
			return s.domainSvc.SaveSourceCache(ctx, sourceKey, topics, s.opts.SourceCacheTTL)
		},
		func(ctx context.Context) ([]domainhottopic.RawTopic, error) {
			return s.domainSvc.GetSourceCache(ctx, sourceKey)
		},
		func(stage string, err error) {
			if stage == "load_cache" && errors.Is(err, domainhottopic.ErrSnapshotNotFound) {
				return
			}
			attrs := []any{slog.String("source", sourceKey), slog.String("stage", stage)}
			if err != nil {
				attrs = append(attrs, slog.String("error", err.Error()))
			}
			s.logger.WarnContext(ctx, "hot topic fallback event", attrs...)
		},
	)
}

func toSnapshotResponse(snap *domainhottopic.Snapshot) SnapshotResponse {
	categories := make([]CategoryDTO, 0, len(snap.Categories))
	for _, cat := range snap.Categories {
		categories = append(categories, CategoryDTO{ID: string(cat.ID), Label: cat.Label})
	}

	items := make([]TopicItemDTO, 0, len(snap.Items))
	for _, item := range snap.Items {
		var pub string
		if item.PublishedAt != nil && !item.PublishedAt.IsZero() {
			pub = item.PublishedAt.UTC().Format(time.RFC3339)
		}
		var sig *SignalDTO
		if item.Signal != nil {
			sig = &SignalDTO{Type: string(item.Signal.Type), Label: item.Signal.Label}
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
