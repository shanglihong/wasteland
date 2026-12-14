package redis

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"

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
	client    goredis.Cmdable
	keyPrefix string
}

// NewHotTopicStore 创建 Redis 热点快照存储适配器。
func NewHotTopicStore(client *Client, keyPrefix string) (*HotTopicStore, error) {
	if client == nil || client.Raw() == nil {
		return nil, errors.New("redis client is not initialized")
	}
	return newHotTopicStoreWithCmdable(client.Raw(), keyPrefix)
}

func newHotTopicStoreWithCmdable(cmd goredis.Cmdable, keyPrefix string) (*HotTopicStore, error) {
	if cmd == nil {
		return nil, errors.New("redis command executor is not initialized")
	}
	if keyPrefix == "" || strings.IndexFunc(keyPrefix, unicode.IsSpace) >= 0 {
		return nil, errors.New("redis hot topic key prefix must be non-empty without whitespace")
	}
	return &HotTopicStore{
		client:    cmd,
		keyPrefix: keyPrefix,
	}, nil
}

// GetCurrent 读取当前对外生效的热点榜单快照。
func (s *HotTopicStore) GetCurrent(ctx context.Context) (*domainhottopic.Snapshot, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("redis hot topic store is not initialized")
	}

	raw, err := s.client.Get(ctx, s.currentKey()).Bytes()
	if err != nil {
		if errors.Is(err, goredis.Nil) {
			return nil, domainhottopic.ErrSnapshotNotFound
		}
		return nil, fmt.Errorf("redis get current hot topic snapshot: %w", err)
	}

	return decodeSnapshot(raw)
}

// SaveSnapshots 写入最新快照与上一轮快照（prev 允许为空，冷启动首次仅写 current）。
func (s *HotTopicStore) SaveSnapshots(
	ctx context.Context,
	current *domainhottopic.Snapshot,
	prev *domainhottopic.Snapshot,
	ttl time.Duration,
) error {
	if s == nil || s.client == nil {
		return errors.New("redis hot topic store is not initialized")
	}
	if err := current.Validate(); err != nil {
		return err
	}
	if ttl <= 0 {
		return domainhottopic.ErrInvalidSnapshot
	}

	currentBytes, err := encodeSnapshot(current)
	if err != nil {
		return fmt.Errorf("marshal current hot topic snapshot: %w", err)
	}

	var prevBytes []byte
	if prev != nil {
		if err := prev.Validate(); err != nil {
			return err
		}
		prevBytes, err = encodeSnapshot(prev)
		if err != nil {
			return fmt.Errorf("marshal prev hot topic snapshot: %w", err)
		}
	}

	if len(prevBytes) > 0 {
		if err := s.client.Set(ctx, s.prevKey(), prevBytes, ttl).Err(); err != nil {
			return fmt.Errorf("redis save prev hot topic snapshot: %w", err)
		}
	}
	if err := s.client.Set(ctx, s.currentKey(), currentBytes, ttl).Err(); err != nil {
		return fmt.Errorf("redis save current hot topic snapshot: %w", err)
	}
	return nil
}

// GetSourceCache 读取指定信源最近一次成功的抓取兜底数据。
func (s *HotTopicStore) GetSourceCache(ctx context.Context, sourceKey string) ([]domainhottopic.RawTopic, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("redis hot topic store is not initialized")
	}
	trimmed := strings.TrimSpace(sourceKey)
	if trimmed == "" {
		return nil, domainhottopic.ErrSnapshotNotFound
	}

	raw, err := s.client.Get(ctx, s.sourceKey(trimmed)).Bytes()
	if err != nil {
		if errors.Is(err, goredis.Nil) {
			return nil, domainhottopic.ErrSnapshotNotFound
		}
		return nil, fmt.Errorf("redis get hot topic source cache %q: %w", trimmed, err)
	}

	var items []rawTopicDO
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil, fmt.Errorf("unmarshal hot topic source cache %q: %w", trimmed, domainhottopic.ErrInvalidSnapshot)
	}

	out := make([]domainhottopic.RawTopic, 0, len(items))
	for _, item := range items {
		var pub *time.Time
		if item.PublishedAt != "" {
			if parsed, parseErr := time.Parse(time.RFC3339, item.PublishedAt); parseErr == nil {
				utc := parsed.UTC()
				pub = &utc
			}
		}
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
func (s *HotTopicStore) SaveSourceCache(
	ctx context.Context,
	sourceKey string,
	topics []domainhottopic.RawTopic,
	ttl time.Duration,
) error {
	if s == nil || s.client == nil {
		return errors.New("redis hot topic store is not initialized")
	}
	trimmed := strings.TrimSpace(sourceKey)
	if trimmed == "" || len(topics) == 0 || ttl <= 0 {
		return domainhottopic.ErrInvalidSnapshot
	}

	payload := make([]rawTopicDO, 0, len(topics))
	for _, topic := range topics {
		var pub string
		if topic.PublishedAt != nil && !topic.PublishedAt.IsZero() {
			pub = topic.PublishedAt.UTC().Format(time.RFC3339)
		}
		payload = append(payload, rawTopicDO{
			SourceKey:   topic.SourceKey,
			SourceName:  topic.SourceName,
			CategoryID:  string(topic.CategoryID),
			ExternalID:  topic.ExternalID,
			Title:       topic.Title,
			URL:         topic.URL,
			Summary:     topic.Summary,
			HeatLabel:   topic.HeatLabel,
			PublishedAt: pub,
		})
	}

	raw, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal hot topic source cache %q: %w", trimmed, err)
	}
	if err := s.client.Set(ctx, s.sourceKey(trimmed), raw, ttl).Err(); err != nil {
		return fmt.Errorf("redis set hot topic source cache %q: %w", trimmed, err)
	}
	return nil
}

func (s *HotTopicStore) currentKey() string {
	return s.keyPrefix + "current"
}

func (s *HotTopicStore) prevKey() string {
	return s.keyPrefix + "prev"
}

func (s *HotTopicStore) sourceKey(sourceKey string) string {
	return s.keyPrefix + "source:" + sourceKey
}

func encodeSnapshot(snap *domainhottopic.Snapshot) ([]byte, error) {
	cats := make([]categoryDO, 0, len(snap.Categories))
	for _, c := range snap.Categories {
		cats = append(cats, categoryDO{
			ID:    string(c.ID),
			Label: c.Label,
		})
	}

	items := make([]topicItemDO, 0, len(snap.Items))
	for _, item := range snap.Items {
		var pub string
		if item.PublishedAt != nil && !item.PublishedAt.IsZero() {
			pub = item.PublishedAt.UTC().Format(time.RFC3339)
		}
		var sig *signalDO
		if item.Signal != nil {
			sig = &signalDO{
				Type:  string(item.Signal.Type),
				Label: item.Signal.Label,
			}
		}
		items = append(items, topicItemDO{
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

	return json.Marshal(snapshotDO{
		UpdatedAt:  snap.UpdatedAt.UTC().Format(time.RFC3339),
		Categories: cats,
		Items:      items,
	})
}

func decodeSnapshot(raw []byte) (*domainhottopic.Snapshot, error) {
	var payload snapshotDO
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, fmt.Errorf("unmarshal hot topic snapshot: %w", domainhottopic.ErrInvalidSnapshot)
	}

	updatedAt, err := time.Parse(time.RFC3339, payload.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("parse hot topic snapshot updatedAt: %w", domainhottopic.ErrInvalidSnapshot)
	}

	cats := make([]domainhottopic.Category, 0, len(payload.Categories))
	for _, c := range payload.Categories {
		cats = append(cats, domainhottopic.Category{
			ID:    domainhottopic.CategoryID(c.ID),
			Label: c.Label,
		})
	}

	items := make([]domainhottopic.TopicItem, 0, len(payload.Items))
	for _, item := range payload.Items {
		var pub *time.Time
		if item.PublishedAt != "" {
			parsed, parseErr := time.Parse(time.RFC3339, item.PublishedAt)
			if parseErr != nil {
				return nil, fmt.Errorf("parse hot topic item publishedAt: %w", domainhottopic.ErrInvalidSnapshot)
			}
			utc := parsed.UTC()
			pub = &utc
		}
		var sig *domainhottopic.Signal
		if item.Signal != nil {
			sig = &domainhottopic.Signal{
				Type:  domainhottopic.SignalType(item.Signal.Type),
				Label: item.Signal.Label,
			}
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
