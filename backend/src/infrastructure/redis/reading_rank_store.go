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
	domainreading "github.com/shanglihong/wasteland/backend/src/domain/reading"
)

var _ domainreading.RankSnapshotStore = (*ReadingRankStore)(nil)

type readingRankSnapshotDO struct {
	UpdatedAt  string                    `json:"updatedAt"`
	Categories []readingRankCategoryDO   `json:"categories"`
	Items      []readingRankItemDO       `json:"items"`
	RankIndex  map[string]map[string]int `json:"rankIndex,omitempty"`
}

type readingRankCategoryDO struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

type readingRankSignalDO struct {
	Type  string `json:"type"`
	Label string `json:"label"`
}

type readingRankItemDO struct {
	ID          string               `json:"id"`
	BookID      string               `json:"bookId"`
	CategoryID  string               `json:"categoryId"`
	Rank        int                  `json:"rank"`
	Title       string               `json:"title"`
	Author      string               `json:"author"`
	Cover       string               `json:"cover,omitempty"`
	Genre       string               `json:"genre,omitempty"`
	RatingLabel string               `json:"ratingLabel,omitempty"`
	Summary     string               `json:"summary,omitempty"`
	Signal      *readingRankSignalDO `json:"signal,omitempty"`
	URL         string               `json:"url"`
}

type rawRankBookDO struct {
	CategoryID  string `json:"categoryId"`
	BookID      string `json:"bookId"`
	Title       string `json:"title"`
	Author      string `json:"author"`
	Cover       string `json:"cover,omitempty"`
	Genre       string `json:"genre,omitempty"`
	RatingLabel string `json:"ratingLabel,omitempty"`
	Summary     string `json:"summary,omitempty"`
	URL         string `json:"url"`
}

// ReadingRankStore 基于 Redis 实现阅读榜单快照与单榜兜底缓存仓储（无状态、并发安全）。
type ReadingRankStore struct {
	client    goredis.Cmdable
	keyPrefix string
}

// NewReadingRankStore 创建 Redis 阅读榜单快照存储适配器。
func NewReadingRankStore(client *Client, keyPrefix string) (*ReadingRankStore, error) {
	if client == nil || client.Raw() == nil {
		return nil, errors.New("redis client is not initialized")
	}
	return newReadingRankStoreWithCmdable(client.Raw(), keyPrefix)
}

func newReadingRankStoreWithCmdable(cmd goredis.Cmdable, keyPrefix string) (*ReadingRankStore, error) {
	if cmd == nil {
		return nil, errors.New("redis command executor is not initialized")
	}
	if keyPrefix == "" || strings.IndexFunc(keyPrefix, unicode.IsSpace) >= 0 {
		return nil, errors.New("redis reading rank key prefix must be non-empty without whitespace")
	}
	return &ReadingRankStore{
		client:    cmd,
		keyPrefix: keyPrefix,
	}, nil
}

// GetCurrent 读取当前对外生效的阅读榜单快照。
func (s *ReadingRankStore) GetCurrent(ctx context.Context) (*domainreading.RankSnapshot, error) {
	return s.getSnapshotByKey(ctx, s.currentKey(), "current")
}

// GetPrev 读取上一版有差异的阅读榜单基准快照。
func (s *ReadingRankStore) GetPrev(ctx context.Context) (*domainreading.RankSnapshot, error) {
	return s.getSnapshotByKey(ctx, s.prevKey(), "prev")
}

func (s *ReadingRankStore) getSnapshotByKey(
	ctx context.Context,
	key string,
	slot string,
) (*domainreading.RankSnapshot, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("redis reading rank store is not initialized")
	}

	raw, err := s.client.Get(ctx, key).Bytes()
	if err != nil {
		if errors.Is(err, goredis.Nil) {
			return nil, domainreading.ErrRankSnapshotNotFound
		}
		return nil, fmt.Errorf("redis get %s reading rank snapshot: %w", slot, err)
	}

	return decodeReadingRankSnapshot(raw)
}

// SaveSnapshots 写入最新阅读榜单快照与可选的上一版基准快照。
// 当 prev 为 nil 时不覆盖 Redis 中已有的 prev 键。
func (s *ReadingRankStore) SaveSnapshots(
	ctx context.Context,
	current *domainreading.RankSnapshot,
	prev *domainreading.RankSnapshot,
	ttl time.Duration,
) error {
	if s == nil || s.client == nil {
		return errors.New("redis reading rank store is not initialized")
	}
	if err := current.Validate(); err != nil {
		return err
	}
	if ttl <= 0 {
		return domainreading.ErrInvalidRankSnapshot
	}

	currentBytes, err := encodeReadingRankSnapshot(current)
	if err != nil {
		return fmt.Errorf("marshal current reading rank snapshot: %w", err)
	}

	var prevBytes []byte
	if prev != nil {
		if err := prev.Validate(); err != nil {
			return err
		}
		prevBytes, err = encodeReadingRankSnapshot(prev)
		if err != nil {
			return fmt.Errorf("marshal prev reading rank snapshot: %w", err)
		}
	}

	if len(prevBytes) > 0 {
		if err := s.client.Set(ctx, s.prevKey(), prevBytes, ttl).Err(); err != nil {
			return fmt.Errorf("redis save prev reading rank snapshot: %w", err)
		}
	}
	if err := s.client.Set(ctx, s.currentKey(), currentBytes, ttl).Err(); err != nil {
		return fmt.Errorf("redis save current reading rank snapshot: %w", err)
	}
	return nil
}

// GetSourceCache 读取指定子榜最近一次成功的抓取兜底数据。
func (s *ReadingRankStore) GetSourceCache(
	ctx context.Context,
	categoryID domainreading.RankCategoryID,
) ([]domainreading.RawRankBook, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("redis reading rank store is not initialized")
	}
	if !categoryID.IsValid() {
		return nil, domainreading.ErrRankSnapshotNotFound
	}

	raw, err := s.client.Get(ctx, s.sourceKey(categoryID)).Bytes()
	if err != nil {
		if errors.Is(err, goredis.Nil) {
			return nil, domainreading.ErrRankSnapshotNotFound
		}
		return nil, fmt.Errorf("redis get reading rank source cache %q: %w", categoryID, err)
	}

	var items []rawRankBookDO
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil, fmt.Errorf("unmarshal reading rank source cache %q: %w", categoryID, domainreading.ErrInvalidRankSnapshot)
	}

	out := make([]domainreading.RawRankBook, 0, len(items))
	for _, item := range items {
		out = append(out, domainreading.RawRankBook{
			CategoryID:  domainreading.RankCategoryID(item.CategoryID),
			BookID:      item.BookID,
			Title:       item.Title,
			Author:      item.Author,
			Cover:       item.Cover,
			Genre:       item.Genre,
			RatingLabel: item.RatingLabel,
			Summary:     item.Summary,
			URL:         item.URL,
		})
	}
	return out, nil
}

// SaveSourceCache 写入指定子榜最近一次成功的抓取数据用于故障兜底。
func (s *ReadingRankStore) SaveSourceCache(
	ctx context.Context,
	categoryID domainreading.RankCategoryID,
	books []domainreading.RawRankBook,
	ttl time.Duration,
) error {
	if s == nil || s.client == nil {
		return errors.New("redis reading rank store is not initialized")
	}
	if !categoryID.IsValid() || len(books) == 0 || ttl <= 0 {
		return domainreading.ErrInvalidRankSnapshot
	}

	payload := make([]rawRankBookDO, 0, len(books))
	for _, book := range books {
		payload = append(payload, rawRankBookDO{
			CategoryID:  string(book.CategoryID),
			BookID:      book.BookID,
			Title:       book.Title,
			Author:      book.Author,
			Cover:       book.Cover,
			Genre:       book.Genre,
			RatingLabel: book.RatingLabel,
			Summary:     book.Summary,
			URL:         book.URL,
		})
	}

	raw, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal reading rank source cache %q: %w", categoryID, err)
	}
	if err := s.client.Set(ctx, s.sourceKey(categoryID), raw, ttl).Err(); err != nil {
		return fmt.Errorf("redis set reading rank source cache %q: %w", categoryID, err)
	}
	return nil
}

func (s *ReadingRankStore) currentKey() string {
	return s.keyPrefix + "current"
}

func (s *ReadingRankStore) prevKey() string {
	return s.keyPrefix + "prev"
}

func (s *ReadingRankStore) sourceKey(categoryID domainreading.RankCategoryID) string {
	return s.keyPrefix + "source:" + string(categoryID)
}

func encodeReadingRankSnapshot(snap *domainreading.RankSnapshot) ([]byte, error) {
	cats := make([]readingRankCategoryDO, 0, len(snap.Categories))
	for _, c := range snap.Categories {
		cats = append(cats, readingRankCategoryDO{
			ID:    string(c.ID),
			Label: c.Label,
		})
	}

	items := make([]readingRankItemDO, 0, len(snap.Items))
	for _, item := range snap.Items {
		var sig *readingRankSignalDO
		if item.Signal != nil {
			sig = &readingRankSignalDO{
				Type:  string(item.Signal.Type),
				Label: item.Signal.Label,
			}
		}
		items = append(items, readingRankItemDO{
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

	var rankIndex map[string]map[string]int
	if len(snap.RankIndex) > 0 {
		rankIndex = make(map[string]map[string]int, len(snap.RankIndex))
		for catID, idxMap := range snap.RankIndex {
			copied := make(map[string]int, len(idxMap))
			for bookID, rank := range idxMap {
				copied[bookID] = rank
			}
			rankIndex[string(catID)] = copied
		}
	}

	return json.Marshal(readingRankSnapshotDO{
		UpdatedAt:  snap.UpdatedAt.UTC().Format(time.RFC3339),
		Categories: cats,
		Items:      items,
		RankIndex:  rankIndex,
	})
}

func decodeReadingRankSnapshot(raw []byte) (*domainreading.RankSnapshot, error) {
	var payload readingRankSnapshotDO
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, fmt.Errorf("unmarshal reading rank snapshot: %w", domainreading.ErrInvalidRankSnapshot)
	}

	updatedAt, err := time.Parse(time.RFC3339, payload.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("parse reading rank snapshot updatedAt: %w", domainreading.ErrInvalidRankSnapshot)
	}

	cats := make([]domainreading.RankCategory, 0, len(payload.Categories))
	for _, c := range payload.Categories {
		cats = append(cats, domainreading.RankCategory{
			ID:    domainreading.RankCategoryID(c.ID),
			Label: c.Label,
		})
	}

	items := make([]domainreading.RankItem, 0, len(payload.Items))
	for _, item := range payload.Items {
		var sig *domainreading.RankSignal
		if item.Signal != nil {
			sig = &domainreading.RankSignal{
				Type:  domainreading.RankSignalType(item.Signal.Type),
				Label: item.Signal.Label,
			}
		}
		items = append(items, domainreading.RankItem{
			ID:          item.ID,
			BookID:      item.BookID,
			CategoryID:  domainreading.RankCategoryID(item.CategoryID),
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

	var rankIndex map[domainreading.RankCategoryID]map[string]int
	if len(payload.RankIndex) > 0 {
		rankIndex = make(map[domainreading.RankCategoryID]map[string]int, len(payload.RankIndex))
		for catKey, idxMap := range payload.RankIndex {
			copied := make(map[string]int, len(idxMap))
			for bookID, rank := range idxMap {
				copied[bookID] = rank
			}
			rankIndex[domainreading.RankCategoryID(catKey)] = copied
		}
	}

	snap := &domainreading.RankSnapshot{
		UpdatedAt:  updatedAt.UTC(),
		Categories: cats,
		Items:      items,
		RankIndex:  rankIndex,
	}
	if err := snap.Validate(); err != nil {
		return nil, err
	}
	return snap, nil
}
