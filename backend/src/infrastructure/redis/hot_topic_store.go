package redis

import (
	"context"
	"fmt"
	"strings"
	"time"

	goredis "github.com/redis/go-redis/v9"
	domainhottopic "github.com/shanglihong/wasteland/backend/src/domain/hottopic"
)

var _ domainhottopic.SnapshotStore = (*HotTopicStore)(nil)

type snapshotDO struct {
	UpdatedAt  string        `json:"updatedAt"`
	Categories []categoryDO  `json:"categories"`
	Items      []topicItemDO `json:"items"`
}

type categoryDO struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

type signalDO struct {
	Type  string `json:"type"`
	Label string `json:"label"`
}

type topicItemDO struct {
	ID          string    `json:"id"`
	CategoryID  string    `json:"categoryId"`
	Rank        int       `json:"rank"`
	Title       string    `json:"title"`
	Source      string    `json:"source"`
	HeatLabel   string    `json:"heatLabel,omitempty"`
	PublishedAt string    `json:"publishedAt,omitempty"`
	Summary     string    `json:"summary,omitempty"`
	Signal      *signalDO `json:"signal,omitempty"`
	URL         string    `json:"url"`
}

type rawTopicDO struct {
	SourceKey   string `json:"sourceKey"`
	SourceName  string `json:"sourceName"`
	CategoryID  string `json:"categoryId"`
	ExternalID  string `json:"externalId"`
	Title       string `json:"title"`
	URL         string `json:"url"`
	Summary     string `json:"summary,omitempty"`
	HeatLabel   string `json:"heatLabel,omitempty"`
	PublishedAt string `json:"publishedAt,omitempty"`
}

// HotTopicStore 基于 Redis 实现热点快照与单源兜底缓存仓储（无状态、并发安全）。
type HotTopicStore struct {
	base baseStore
}

// NewHotTopicStore 创建 Redis 热点快照存储适配器。
func NewHotTopicStore(client *Client, keyPrefix string) (*HotTopicStore, error) {
	base, err := newBaseStore(client, keyPrefix, "hot topic")
	if err != nil {
		return nil, err
	}
	return &HotTopicStore{base: base}, nil
}

func newHotTopicStoreWithCmdable(cmd goredis.Cmdable, keyPrefix string) (*HotTopicStore, error) {
	base, err := newBaseStoreWithCmdable(cmd, keyPrefix, "hot topic")
	if err != nil {
		return nil, err
	}
	return &HotTopicStore{base: base}, nil
}

func (s *HotTopicStore) store() *baseStore {
	if s == nil {
		return nil
	}
	return &s.base
}

// GetCurrent 读取当前对外生效的热点榜单快照。
func (s *HotTopicStore) GetCurrent(ctx context.Context) (*domainhottopic.Snapshot, error) {
	payload, err := getJSON[snapshotDO](
		ctx, s.store(), "current",
		domainhottopic.ErrSnapshotNotFound, domainhottopic.ErrInvalidSnapshot, "current hot topic snapshot",
	)
	if err != nil {
		return nil, err
	}
	return toDomainHotTopicSnapshot(payload)
}

// SaveSnapshots 写入最新快照与上一轮快照（prev 允许为空，冷启动首次仅写 current）。
func (s *HotTopicStore) SaveSnapshots(ctx context.Context, current, prev *domainhottopic.Snapshot, ttl time.Duration) error {
	if err := s.store().ready("hot topic"); err != nil {
		return err
	}
	if err := current.Validate(); err != nil {
		return err
	}
	if prev != nil {
		if err := prev.Validate(); err != nil {
			return err
		}
		if err := setJSON(ctx, s.store(), "prev", toHotTopicSnapshotDO(prev), ttl, domainhottopic.ErrInvalidSnapshot, "prev hot topic snapshot"); err != nil {
			return err
		}
	}
	return setJSON(ctx, s.store(), "current", toHotTopicSnapshotDO(current), ttl, domainhottopic.ErrInvalidSnapshot, "current hot topic snapshot")
}

// GetSourceCache 读取指定信源最近一次成功的抓取兜底数据。
func (s *HotTopicStore) GetSourceCache(ctx context.Context, sourceKey string) ([]domainhottopic.RawTopic, error) {
	if err := s.store().ready("hot topic"); err != nil {
		return nil, err
	}
	trimmed := strings.TrimSpace(sourceKey)
	if trimmed == "" {
		return nil, domainhottopic.ErrSnapshotNotFound
	}
	items, err := getJSON[[]rawTopicDO](
		ctx, s.store(), "source:"+trimmed,
		domainhottopic.ErrSnapshotNotFound, domainhottopic.ErrInvalidSnapshot, fmt.Sprintf("hot topic source cache %q", trimmed),
	)
	if err != nil {
		return nil, err
	}

	out := make([]domainhottopic.RawTopic, 0, len(items))
	for _, item := range items {
		pub, _ := parseOptionalRFC3339(item.PublishedAt)
		out = append(out, domainhottopic.RawTopic{
			SourceKey:   item.SourceKey,
			SourceName:  item.SourceName,
			CategoryID:  domainhottopic.CategoryID(item.CategoryID),
			ExternalID:  item.ExternalID,
			Title:       item.Title,
			URL:         item.URL,
			Summary:     item.Summary,
			HeatLabel:   item.HeatLabel,
			PublishedAt: pub,
		})
	}
	return out, nil
}

// SaveSourceCache 写入指定信源最近一次成功的抓取数据用于故障兜底。
func (s *HotTopicStore) SaveSourceCache(ctx context.Context, sourceKey string, topics []domainhottopic.RawTopic, ttl time.Duration) error {
	if err := s.store().ready("hot topic"); err != nil {
		return err
	}
	trimmed := strings.TrimSpace(sourceKey)
	if trimmed == "" || len(topics) == 0 {
		return domainhottopic.ErrInvalidSnapshot
	}
	payload := make([]rawTopicDO, 0, len(topics))
	for _, topic := range topics {
		payload = append(payload, rawTopicDO{
			SourceKey:   topic.SourceKey,
			SourceName:  topic.SourceName,
			CategoryID:  string(topic.CategoryID),
			ExternalID:  topic.ExternalID,
			Title:       topic.Title,
			URL:         topic.URL,
			Summary:     topic.Summary,
			HeatLabel:   topic.HeatLabel,
			PublishedAt: formatOptionalRFC3339(topic.PublishedAt),
		})
	}
	return setJSON(ctx, s.store(), "source:"+trimmed, payload, ttl, domainhottopic.ErrInvalidSnapshot, fmt.Sprintf("hot topic source cache %q", trimmed))
}

func toHotTopicSnapshotDO(snap *domainhottopic.Snapshot) snapshotDO {
	cats := make([]categoryDO, 0, len(snap.Categories))
	for _, c := range snap.Categories {
		cats = append(cats, categoryDO{ID: string(c.ID), Label: c.Label})
	}
	items := make([]topicItemDO, 0, len(snap.Items))
	for _, item := range snap.Items {
		var sig *signalDO
		if item.Signal != nil {
			sig = &signalDO{Type: string(item.Signal.Type), Label: item.Signal.Label}
		}
		items = append(items, topicItemDO{
			ID:          item.ID,
			CategoryID:  string(item.CategoryID),
			Rank:        item.Rank,
			Title:       item.Title,
			Source:      item.Source,
			HeatLabel:   item.HeatLabel,
			PublishedAt: formatOptionalRFC3339(item.PublishedAt),
			Summary:     item.Summary,
			Signal:      sig,
			URL:         item.URL,
		})
	}
	return snapshotDO{
		UpdatedAt:  snap.UpdatedAt.UTC().Format(time.RFC3339),
		Categories: cats,
		Items:      items,
	}
}

func toDomainHotTopicSnapshot(payload snapshotDO) (*domainhottopic.Snapshot, error) {
	updatedAt, err := time.Parse(time.RFC3339, payload.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("parse hot topic snapshot updatedAt: %w", domainhottopic.ErrInvalidSnapshot)
	}
	cats := make([]domainhottopic.Category, 0, len(payload.Categories))
	for _, c := range payload.Categories {
		cats = append(cats, domainhottopic.Category{ID: domainhottopic.CategoryID(c.ID), Label: c.Label})
	}
	items := make([]domainhottopic.TopicItem, 0, len(payload.Items))
	for _, item := range payload.Items {
		pub, err := parseOptionalRFC3339(item.PublishedAt)
		if err != nil {
			return nil, fmt.Errorf("parse hot topic item publishedAt: %w", domainhottopic.ErrInvalidSnapshot)
		}
		var sig *domainhottopic.Signal
		if item.Signal != nil {
			sig = &domainhottopic.Signal{Type: domainhottopic.SignalType(item.Signal.Type), Label: item.Signal.Label}
		}
		items = append(items, domainhottopic.TopicItem{
			ID:          item.ID,
			CategoryID:  domainhottopic.CategoryID(item.CategoryID),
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
	snap := &domainhottopic.Snapshot{
		UpdatedAt:  updatedAt.UTC(),
		Categories: cats,
		Items:      items,
	}
	if err := snap.Validate(); err != nil {
		return nil, err
	}
	return snap, nil
}
