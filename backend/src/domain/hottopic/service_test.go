package hottopic

import (
	"testing"
	"time"
)

func TestBuildSnapshot_RoundRobinAndColdStart(t *testing.T) {
	svc := NewDomainService(nil)
	now := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)

	batches := []SourceBatch{
		{
			SourceKey:  "thepaper",
			CategoryID: CategoryNews,
			Topics: []RawTopic{
				{SourceKey: "thepaper", SourceName: "澎湃新闻", CategoryID: CategoryNews, ExternalID: "1", Title: "澎湃第一条事件标题", URL: "https://thepaper.cn/1"},
				{SourceKey: "thepaper", SourceName: "澎湃新闻", CategoryID: CategoryNews, ExternalID: "2", Title: "澎湃第二条事件标题", URL: "https://thepaper.cn/2"},
			},
		},
		{
			SourceKey:  "qqnews",
			CategoryID: CategoryNews,
			Topics: []RawTopic{
				{SourceKey: "qqnews", SourceName: "腾讯新闻", CategoryID: CategoryNews, ExternalID: "a", Title: "腾讯第一条新闻标题", URL: "https://news.qq.com/a"},
				{SourceKey: "qqnews", SourceName: "腾讯新闻", CategoryID: CategoryNews, ExternalID: "b", Title: "腾讯第二条新闻标题", URL: "https://news.qq.com/b"},
			},
		},
		{
			SourceKey:  "sspai",
			CategoryID: CategoryTech,
			Topics: []RawTopic{
				{SourceKey: "sspai", SourceName: "少数派", CategoryID: CategoryTech, ExternalID: "10", Title: "少数派深度评测", URL: "https://sspai.com/post/10"},
			},
		},
		{
			SourceKey:  "juejin",
			CategoryID: CategoryDev,
			Topics: []RawTopic{
				{SourceKey: "juejin", SourceName: "稀土掘金", CategoryID: CategoryDev, ExternalID: "20", Title: "Go 并发模式实战", URL: "https://juejin.cn/post/20"},
			},
		},
	}

	snap := svc.BuildSnapshot(now, batches, nil, 3)
	if err := snap.Validate(); err != nil {
		t.Fatalf("expected valid snapshot, got error: %v", err)
	}
	if len(snap.Categories) != 3 {
		t.Fatalf("expected 3 categories, got %d", len(snap.Categories))
	}

	var newsItems, techItems, devItems []TopicItem
	for _, item := range snap.Items {
		switch item.CategoryID {
		case CategoryNews:
			newsItems = append(newsItems, item)
		case CategoryTech:
			techItems = append(techItems, item)
		case CategoryDev:
			devItems = append(devItems, item)
		}
	}

	if len(newsItems) != 3 {
		t.Fatalf("expected 3 news items limited by maxPerCategory, got %d", len(newsItems))
	}
	if newsItems[0].ID != "thepaper:1" || newsItems[1].ID != "qqnews:a" || newsItems[2].ID != "thepaper:2" {
		t.Fatalf("unexpected round-robin order: %+v", newsItems)
	}
	// 冷启动无 prev 快照且未跨源命中时，不应打信号标签。
	for _, item := range newsItems {
		if item.Signal != nil {
			t.Fatalf("expected nil signal on cold start single-source item %s, got %+v", item.ID, item.Signal)
		}
	}
	if len(techItems) != 1 || techItems[0].Rank != 1 {
		t.Fatalf("unexpected tech items: %+v", techItems)
	}
	if len(devItems) != 1 || devItems[0].Rank != 1 || devItems[0].ID != "juejin:20" {
		t.Fatalf("unexpected dev items: %+v", devItems)
	}
}

func TestBuildSnapshot_CrossSourceDedupAndSignals(t *testing.T) {
	svc := NewDomainService(nil)
	now := time.Date(2026, 12, 14, 12, 30, 0, 0, time.UTC)
	pub := time.Date(2026, 12, 14, 11, 0, 0, 0, time.UTC)

	prev := &Snapshot{
		UpdatedAt:  now.Add(-15 * time.Minute),
		Categories: DefaultCategories(),
		Items: []TopicItem{
			{ID: "thepaper:old1", CategoryID: CategoryNews, Rank: 1, Title: "持续关注的重要宏观政策解读", Source: "澎湃新闻", URL: "https://thepaper.cn/old1"},
			{ID: "qqnews:stay", CategoryID: CategoryNews, Rank: 2, Title: "平稳在榜的日常话题", Source: "腾讯新闻", URL: "https://news.qq.com/stay"},
			{ID: "toutiao:jump", CategoryID: CategoryNews, Rank: 5, Title: "迅速升温的突发科技大会", Source: "今日头条", URL: "https://toutiao.com/jump"},
		},
	}

	batches := []SourceBatch{
		{
			SourceKey:  "thepaper",
			CategoryID: CategoryNews,
			Topics: []RawTopic{
				{SourceKey: "thepaper", SourceName: "澎湃新闻", CategoryID: CategoryNews, ExternalID: "cross", Title: "国际峰会在迈阿密正式拉开帷幕", URL: "https://thepaper.cn/cross"},
				{SourceKey: "thepaper", SourceName: "澎湃新闻", CategoryID: CategoryNews, ExternalID: "old1", Title: "持续关注的重要宏观政策解读", URL: "https://thepaper.cn/old1"},
			},
		},
		{
			SourceKey:  "qqnews",
			CategoryID: CategoryNews,
			Topics: []RawTopic{
				// 与澎湃新闻标题核心相同，且携带前缀和摘要，应去重合并并升为沸，同时补全摘要与发布时间
				{SourceKey: "qqnews", SourceName: "腾讯新闻", CategoryID: CategoryNews, ExternalID: "cross2", Title: "视频丨国际峰会在迈阿密正式拉开帷幕", Summary: "来自腾讯新闻的补充摘要", PublishedAt: &pub, URL: "https://news.qq.com/cross2"},
				{SourceKey: "qqnews", SourceName: "腾讯新闻", CategoryID: CategoryNews, ExternalID: "brandnew", Title: "全新上榜的城市更新试点名单", URL: "https://news.qq.com/brandnew"},
			},
		},
		{
			SourceKey:  "toutiao",
			CategoryID: CategoryNews,
			Topics: []RawTopic{
				// 上一批第 5，本批第 3 -> 飙升
				{SourceKey: "toutiao", SourceName: "今日头条", CategoryID: CategoryNews, ExternalID: "jump", Title: "迅速升温的突发科技大会", URL: "https://toutiao.com/jump"},
			},
		},
	}

	snap := svc.BuildSnapshot(now, batches, prev, 8)
	if len(snap.Items) != 4 {
		t.Fatalf("expected 4 deduplicated items, got %d: %+v", len(snap.Items), snap.Items)
	}

	// #1 跨源重复合并 -> hot(沸) 且摘要和时间补全
	if snap.Items[0].ID != "thepaper:cross" {
		t.Fatalf("expected first item thepaper:cross, got %s", snap.Items[0].ID)
	}
	if snap.Items[0].Signal == nil || snap.Items[0].Signal.Type != SignalHot {
		t.Fatalf("expected cross-source item to be hot, got %+v", snap.Items[0].Signal)
	}
	if snap.Items[0].Summary != "来自腾讯新闻的补充摘要" || snap.Items[0].PublishedAt == nil {
		t.Fatalf("expected summary and publishedAt enriched from duplicate, got %+v", snap.Items[0])
	}

	// #2 新上榜 brandnew -> new(新)
	if snap.Items[1].ID != "qqnews:brandnew" {
		t.Fatalf("expected second item qqnews:brandnew, got %s", snap.Items[1].ID)
	}
	if snap.Items[1].Signal == nil || snap.Items[1].Signal.Type != SignalNew {
		t.Fatalf("expected new item signal, got %+v", snap.Items[1].Signal)
	}

	// #3 从第 5 升至第 3 -> rising(飙升)
	if snap.Items[2].ID != "toutiao:jump" {
		t.Fatalf("expected third item toutiao:jump, got %s", snap.Items[2].ID)
	}
	if snap.Items[2].Signal == nil || snap.Items[2].Signal.Type != SignalRising {
		t.Fatalf("expected rising signal, got %+v", snap.Items[2].Signal)
	}

	// #4 old1 从第 1 降到第 4 -> 无信号
	if snap.Items[3].ID != "thepaper:old1" || snap.Items[3].Signal != nil {
		t.Fatalf("expected fourth item old1 with nil signal, got %+v", snap.Items[3])
	}
}

func TestHotTopicURLValidation(t *testing.T) {
	now := time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)

	invalidURLs := []string{
		"",
		"https://",
		"http://",
		"javascript:alert(1)",
		"//example.com/no-scheme",
	}
	for _, rawURL := range invalidURLs {
		topic := RawTopic{
			SourceKey:  "thepaper",
			SourceName: "澎湃新闻",
			CategoryID: CategoryNews,
			ExternalID: "1",
			Title:      "测试标题",
			URL:        rawURL,
		}
		if topic.IsValid() {
			t.Errorf("RawTopic.IsValid() expected false for URL %q", rawURL)
		}

		snap := &Snapshot{
			UpdatedAt:  now,
			Categories: DefaultCategories(),
			Items: []TopicItem{
				{
					ID:         "thepaper:1",
					CategoryID: CategoryNews,
					Rank:       1,
					Title:      "测试标题",
					Source:     "澎湃新闻",
					URL:        rawURL,
				},
			},
		}
		if err := snap.Validate(); err == nil {
			t.Errorf("Snapshot.Validate() expected error for URL %q", rawURL)
		}
	}
}
