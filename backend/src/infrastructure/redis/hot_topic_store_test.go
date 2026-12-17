package redis

import (
	"context"
	"errors"
	"testing"
	"time"

	goredis "github.com/redis/go-redis/v9"
	domainhottopic "github.com/shanglihong/wasteland/backend/src/domain/hottopic"
)

type memoryRedisCmdable struct {
	goredis.Cmdable
	data   map[string][]byte
	ttls   map[string]time.Duration
	setErr error
	getErr error
	delErr error
}

func newMemoryRedisCmdable() *memoryRedisCmdable {
	return &memoryRedisCmdable{
		data: make(map[string][]byte),
		ttls: make(map[string]time.Duration),
	}
}

func (m *memoryRedisCmdable) Set(ctx context.Context, key string, value any, expiration time.Duration) *goredis.StatusCmd {
	cmd := goredis.NewStatusCmd(ctx)
	if m.setErr != nil {
		cmd.SetErr(m.setErr)
		return cmd
	}
	if raw, ok := value.([]byte); ok {
		m.data[key] = append([]byte(nil), raw...)
	}
	m.ttls[key] = expiration
	cmd.SetVal("OK")
	return cmd
}

func (m *memoryRedisCmdable) Get(ctx context.Context, key string) *goredis.StringCmd {
	cmd := goredis.NewStringCmd(ctx)
	if m.getErr != nil {
		cmd.SetErr(m.getErr)
		return cmd
	}
	val, ok := m.data[key]
	if !ok {
		cmd.SetErr(goredis.Nil)
		return cmd
	}
	cmd.SetVal(string(val))
	return cmd
}

func (m *memoryRedisCmdable) Del(ctx context.Context, keys ...string) *goredis.IntCmd {
	cmd := goredis.NewIntCmd(ctx)
	if m.delErr != nil {
		cmd.SetErr(m.delErr)
		return cmd
	}
	var deleted int64
	for _, k := range keys {
		if _, ok := m.data[k]; ok {
			delete(m.data, k)
			delete(m.ttls, k)
			deleted++
		}
	}
	cmd.SetVal(deleted)
	return cmd
}

type pendingSetOp struct {
	key string
	val []byte
	ttl time.Duration
	cmd *goredis.StatusCmd
}

type memoryTxPipeliner struct {
	goredis.Pipeliner
	parent *memoryRedisCmdable
	ops    []pendingSetOp
}

func (m *memoryRedisCmdable) TxPipeline() goredis.Pipeliner {
	return &memoryTxPipeliner{parent: m}
}

func (p *memoryTxPipeliner) Set(ctx context.Context, key string, value any, expiration time.Duration) *goredis.StatusCmd {
	cmd := goredis.NewStatusCmd(ctx)
	var copied []byte
	if raw, ok := value.([]byte); ok {
		copied = append([]byte(nil), raw...)
	}
	p.ops = append(p.ops, pendingSetOp{key: key, val: copied, ttl: expiration, cmd: cmd})
	return cmd
}

func (p *memoryTxPipeliner) Exec(_ context.Context) ([]goredis.Cmder, error) {
	cmds := make([]goredis.Cmder, 0, len(p.ops))
	if p.parent.setErr != nil {
		for _, op := range p.ops {
			op.cmd.SetErr(p.parent.setErr)
			cmds = append(cmds, op.cmd)
		}
		return cmds, p.parent.setErr
	}
	for _, op := range p.ops {
		p.parent.data[op.key] = op.val
		p.parent.ttls[op.key] = op.ttl
		op.cmd.SetVal("OK")
		cmds = append(cmds, op.cmd)
	}
	return cmds, nil
}

func TestHotTopicStore_SaveAndGetSnapshot(t *testing.T) {
	mem := newMemoryRedisCmdable()
	store, err := newHotTopicStoreWithCmdable(mem, "wasteland:hot_topics:")
	if err != nil {
		t.Fatalf("newHotTopicStoreWithCmdable error: %v", err)
	}

	ctx := context.Background()
	if _, err := store.GetCurrent(ctx); !errors.Is(err, domainhottopic.ErrSnapshotNotFound) {
		t.Fatalf("expected ErrSnapshotNotFound, got %v", err)
	}

	pub := time.Date(2026, 12, 14, 11, 0, 0, 0, time.UTC)
	prev := &domainhottopic.Snapshot{
		UpdatedAt:  time.Date(2026, 12, 14, 11, 45, 0, 0, time.UTC),
		Categories: domainhottopic.DefaultCategories(),
		Items: []domainhottopic.TopicItem{
			{ID: "thepaper:1", CategoryID: domainhottopic.CategoryNews, Rank: 1, Title: "旧新闻", Source: "澎湃新闻", URL: "https://thepaper.cn/1"},
		},
	}
	curr := &domainhottopic.Snapshot{
		UpdatedAt:  time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC),
		Categories: domainhottopic.DefaultCategories(),
		Items: []domainhottopic.TopicItem{
			{
				ID:          "thepaper:2",
				CategoryID:  domainhottopic.CategoryNews,
				Rank:        1,
				Title:       "新新闻",
				Source:      "澎湃新闻",
				HeatLabel:   "120 互动",
				PublishedAt: &pub,
				Summary:     "摘要",
				Signal:      &domainhottopic.Signal{Type: domainhottopic.SignalNew, Label: "新"},
				URL:         "https://thepaper.cn/2",
			},
		},
	}

	if err := store.SaveSnapshots(ctx, curr, prev, 24*time.Hour); err != nil {
		t.Fatalf("SaveSnapshots error: %v", err)
	}
	if _, ok := mem.data["wasteland:hot_topics:prev"]; ok {
		t.Fatal("expected unused prev key not to be written in redis")
	}

	loaded, err := store.GetCurrent(ctx)
	if err != nil {
		t.Fatalf("GetCurrent error: %v", err)
	}
	if len(loaded.Items) != 1 || loaded.Items[0].ID != "thepaper:2" || loaded.Items[0].Signal == nil || loaded.Items[0].Signal.Type != domainhottopic.SignalNew {
		t.Fatalf("unexpected loaded snapshot: %+v", loaded)
	}
}

func TestHotTopicStore_SourceCache(t *testing.T) {
	mem := newMemoryRedisCmdable()
	store, err := newHotTopicStoreWithCmdable(mem, "wasteland:hot_topics:")
	if err != nil {
		t.Fatalf("newHotTopicStoreWithCmdable error: %v", err)
	}

	ctx := context.Background()
	pub := time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC)
	topics := []domainhottopic.RawTopic{
		{
			SourceKey:   "sspai",
			SourceName:  "少数派",
			CategoryID:  domainhottopic.CategoryTech,
			ExternalID:  "abc",
			Title:       "测试文章",
			URL:         "https://sspai.com/post/1",
			Summary:     "测试摘要",
			PublishedAt: &pub,
		},
	}

	if err := store.SaveSourceCache(ctx, "sspai", topics, 6*time.Hour); err != nil {
		t.Fatalf("SaveSourceCache error: %v", err)
	}

	got, err := store.GetSourceCache(ctx, "sspai")
	if err != nil {
		t.Fatalf("GetSourceCache error: %v", err)
	}
	if len(got) != 1 || got[0].Title != "测试文章" || got[0].PublishedAt == nil {
		t.Fatalf("unexpected source cache: %+v", got)
	}
}

func TestHotTopicStore_ValidationAndErrors(t *testing.T) {
	if _, err := NewHotTopicStore(nil, "wasteland:hot_topics:"); err == nil {
		t.Fatal("NewHotTopicStore(nil) expected error")
	}
	if _, err := newHotTopicStoreWithCmdable(newMemoryRedisCmdable(), ""); err == nil {
		t.Fatal("empty key prefix expected error")
	}
	if _, err := newHotTopicStoreWithCmdable(newMemoryRedisCmdable(), "bad prefix:"); err == nil {
		t.Fatal("whitespace key prefix expected error")
	}

	mem := newMemoryRedisCmdable()
	store, err := newHotTopicStoreWithCmdable(mem, "wasteland:hot_topics:")
	if err != nil {
		t.Fatalf("newHotTopicStoreWithCmdable error: %v", err)
	}

	ctx := context.Background()
	mem.data["wasteland:hot_topics:current"] = []byte("{broken json")
	if _, err := store.GetCurrent(ctx); !errors.Is(err, domainhottopic.ErrInvalidSnapshot) {
		t.Fatalf("expected ErrInvalidSnapshot for corrupted payload, got %v", err)
	}

	badSnap := &domainhottopic.Snapshot{
		UpdatedAt:  time.Now().UTC(),
		Categories: domainhottopic.DefaultCategories(),
		Items: []domainhottopic.TopicItem{
			{
				ID:         "thepaper:1",
				CategoryID: domainhottopic.CategoryNews,
				Rank:       1,
				Title:      "非法信号",
				Source:     "澎湃新闻",
				Signal:     &domainhottopic.Signal{Type: "unknown", Label: "错"},
				URL:        "https://thepaper.cn/1",
			},
		},
	}
	if err := store.SaveSnapshots(ctx, badSnap, nil, time.Hour); !errors.Is(err, domainhottopic.ErrInvalidSnapshot) {
		t.Fatalf("expected ErrInvalidSnapshot for invalid signal, got %v", err)
	}
	if err := store.SaveSourceCache(ctx, "sspai", nil, time.Hour); !errors.Is(err, domainhottopic.ErrInvalidSnapshot) {
		t.Fatalf("expected ErrInvalidSnapshot for empty source cache, got %v", err)
	}

	mem.data["wasteland:hot_topics:source:bad_time"] = []byte(`[{"sourceKey":"sspai","sourceName":"少数派","categoryId":"tech","externalId":"1","title":"标题","url":"https://sspai.com/1","publishedAt":"not-rfc3339"}]`)
	if _, err := store.GetSourceCache(ctx, "bad_time"); !errors.Is(err, domainhottopic.ErrInvalidSnapshot) {
		t.Fatalf("expected ErrInvalidSnapshot for invalid source cache publishedAt, got %v", err)
	}
}
