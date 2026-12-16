package reading

import (
	"errors"
	"fmt"
	"testing"
	"time"
)

func makeRawBook(cat RankCategoryID, id, title string) RawRankBook {
	return RawRankBook{
		CategoryID:  cat,
		BookID:      id,
		Title:       title,
		Author:      "测试作者",
		Cover:       "https://cdn.weread.qq.com/cover/" + id + ".jpg",
		Genre:       "文学",
		RatingLabel: "推荐值 92%",
		Summary:     "简介文本",
		URL:         "https://weread.qq.com/web/reader/" + id,
	}
}

func TestBuildSnapshot_ColdStartDedupAndCrossCategoryHot(t *testing.T) {
	svc := NewRankDomainService(nil)
	now := time.Date(2026, 12, 14, 6, 0, 0, 0, time.UTC)

	risingBooks := make([]RawRankBook, 0, 12)
	// 放入 10 本有效书，其中第 2 本与第 1 本重复，再混入一条无效条目
	risingBooks = append(risingBooks, makeRawBook(RankCategoryRising, "b-cross", "跨榜畅销书"))
	risingBooks = append(risingBooks, makeRawBook(RankCategoryRising, "b-cross", "跨榜畅销书-重复"))
	risingBooks = append(risingBooks, RawRankBook{CategoryID: RankCategoryRising, BookID: "bad-url", Title: "非法链接", Author: "作者", URL: "javascript:alert(1)"})
	for i := 2; i <= 10; i++ {
		risingBooks = append(risingBooks, makeRawBook(RankCategoryRising, fmt.Sprintf("r-%d", i), fmt.Sprintf("飙升书%d", i)))
	}

	batches := []RankBatch{
		{CategoryID: RankCategoryRising, Books: risingBooks},
		{
			CategoryID: RankCategoryHotSearch,
			Books: []RawRankBook{
				makeRawBook(RankCategoryHotSearch, "b-cross", "跨榜畅销书"),
				makeRawBook(RankCategoryHotSearch, "hs-2", "热搜独有书"),
			},
		},
		{
			CategoryID: RankCategoryNewBooks,
			Books: []RawRankBook{
				{
					CategoryID: RankCategoryNewBooks,
					BookID:     "nb-1",
					Title:      "无作者新书",
					Author:     "   ",
					URL:        "https://weread.qq.com/web/reader/nb-1",
				},
			},
		},
	}

	snap := svc.BuildSnapshot(now, batches, nil, 8)
	if err := snap.Validate(); err != nil {
		t.Fatalf("expected valid snapshot, got error: %v", err)
	}
	if len(snap.Categories) != 3 {
		t.Fatalf("expected 3 categories, got %d", len(snap.Categories))
	}

	// 验证 RankIndex 保留了去重后的全部 10 本飙升榜书籍（超出展示上限 8 本）
	if len(snap.RankIndex[RankCategoryRising]) != 10 {
		t.Fatalf("expected 10 books in rising RankIndex, got %d", len(snap.RankIndex[RankCategoryRising]))
	}
	if snap.RankIndex[RankCategoryRising]["r-10"] != 10 {
		t.Fatalf("expected r-10 rank 10 in RankIndex, got %d", snap.RankIndex[RankCategoryRising]["r-10"])
	}

	var risingItems, hotSearchItems, newBookItems []RankItem
	for _, item := range snap.Items {
		switch item.CategoryID {
		case RankCategoryRising:
			risingItems = append(risingItems, item)
		case RankCategoryHotSearch:
			hotSearchItems = append(hotSearchItems, item)
		case RankCategoryNewBooks:
			newBookItems = append(newBookItems, item)
		}
	}

	if len(risingItems) != 8 {
		t.Fatalf("expected 8 displayed rising items, got %d", len(risingItems))
	}
	if risingItems[0].ID != "rising:b-cross" || risingItems[0].Rank != 1 {
		t.Fatalf("unexpected first rising item: %+v", risingItems[0])
	}
	// 冷启动跨多榜命中 -> hot("热")
	if risingItems[0].Signal == nil || risingItems[0].Signal.Type != RankSignalHot || risingItems[0].Signal.Label != "热" {
		t.Fatalf("expected cross-category book to have hot signal on cold start, got %+v", risingItems[0].Signal)
	}
	if hotSearchItems[0].Signal == nil || hotSearchItems[0].Signal.Type != RankSignalHot || hotSearchItems[0].Signal.Label != "热" {
		t.Fatalf("expected hot-search cross-category book to have hot signal, got %+v", hotSearchItems[0].Signal)
	}
	// 冷启动单榜条目不应标 rising 或 new，也不应因为 rank <= 2 标 hot
	if risingItems[1].Signal != nil {
		t.Fatalf("expected nil signal for cold-start single-category item, got %+v", risingItems[1].Signal)
	}
	if hotSearchItems[1].Signal != nil {
		t.Fatalf("expected nil signal for cold-start single-category hot-search item, got %+v", hotSearchItems[1].Signal)
	}
	if newBookItems[0].Signal != nil {
		t.Fatalf("expected nil signal for cold-start new-books item, got %+v", newBookItems[0].Signal)
	}
	if newBookItems[0].Author != "佚名" {
		t.Fatalf("expected empty author defaulted to '佚名' in domain layer, got %q", newBookItems[0].Author)
	}
}

func TestBuildSnapshot_SignalsPriorityAndTop20JumpIntoTop8(t *testing.T) {
	svc := NewRankDomainService(nil)
	now := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)

	// 构造包含 Top 20 完整索引的 prev 快照
	prev := &RankSnapshot{
		UpdatedAt:  now.Add(-6 * time.Hour),
		Categories: DefaultRankCategories(),
		Items: []RankItem{
			{ID: "rising:stay-top1", BookID: "stay-top1", CategoryID: RankCategoryRising, Rank: 1, Title: "稳居第一", Author: "作者", URL: "https://weread.qq.com/1"},
			{ID: "rising:stay-top2", BookID: "stay-top2", CategoryID: RankCategoryRising, Rank: 2, Title: "稳居第二", Author: "作者", URL: "https://weread.qq.com/2"},
			{ID: "rising:small-up", BookID: "small-up", CategoryID: RankCategoryRising, Rank: 5, Title: "微升一位", Author: "作者", URL: "https://weread.qq.com/5"},
		},
		RankIndex: map[RankCategoryID]map[string]int{
			RankCategoryRising: {
				"stay-top1": 1,
				"stay-top2": 2,
				"small-up":  5,
				// 上一轮在 Top 9-20（第 15 名），本轮冲进 Top 8（第 3 名），应准确算出上升 12 位而非误判为新上榜
				"jump-from-15": 15,
			},
			RankCategoryNewBooks: {
				"old-newbook": 1,
			},
		},
	}

	batches := []RankBatch{
		{
			CategoryID: RankCategoryRising,
			Books: []RawRankBook{
				// #1：常驻 Top 2 且未上升 >= 2 -> hot("热")
				makeRawBook(RankCategoryRising, "stay-top1", "稳居第一"),
				// #2：新上榜且跨榜（同时在热搜榜出现），验证 new 优先级高于 hot -> new("新")
				makeRawBook(RankCategoryRising, "new-and-cross", "新上榜跨榜书"),
				// #3：从上一轮第 15 名跃升至第 3 名且跨榜，验证 rising 优先级高于 hot -> rising("12")
				makeRawBook(RankCategoryRising, "jump-from-15", "从十五名冲进前三"),
				// #4：从第 5 升至第 4，上升仅 1 位（< 2），非跨榜且非 Top 2 -> nil
				makeRawBook(RankCategoryRising, "small-up", "微升一位"),
				// #5：从第 2 跌至第 5，非跨榜 -> nil
				makeRawBook(RankCategoryRising, "stay-top2", "稳居第二"),
			},
		},
		{
			CategoryID: RankCategoryHotSearch,
			Books: []RawRankBook{
				// 热搜榜在 prev 中没有基准索引，只靠跨榜命中 -> hot("热")
				makeRawBook(RankCategoryHotSearch, "new-and-cross", "新上榜跨榜书"),
				makeRawBook(RankCategoryHotSearch, "jump-from-15", "从十五名冲进前三"),
			},
		},
		{
			CategoryID: RankCategoryNewBooks,
			Books: []RawRankBook{
				// 新书榜新上榜文案应为 "新上榜"
				makeRawBook(RankCategoryNewBooks, "fresh-newbook", "全新上市新书"),
				// 新书榜常驻 Top 2 -> hot("热")
				makeRawBook(RankCategoryNewBooks, "old-newbook", "老新书"),
			},
		},
	}

	snap := svc.BuildSnapshot(now, batches, prev, 8)
	if err := snap.Validate(); err != nil {
		t.Fatalf("expected valid snapshot, got error: %v", err)
	}

	byID := make(map[string]RankItem, len(snap.Items))
	for _, item := range snap.Items {
		byID[item.ID] = item
	}

	assertSignal := func(id string, wantType RankSignalType, wantLabel string) {
		t.Helper()
		item, ok := byID[id]
		if !ok {
			t.Fatalf("missing item %s", id)
		}
		if item.Signal == nil {
			t.Fatalf("item %s expected signal (%s, %q), got nil", id, wantType, wantLabel)
		}
		if item.Signal.Type != wantType || item.Signal.Label != wantLabel {
			t.Fatalf("item %s signal = (%s, %q), want (%s, %q)", id, item.Signal.Type, item.Signal.Label, wantType, wantLabel)
		}
	}

	assertSignal("rising:stay-top1", RankSignalHot, "热")
	assertSignal("rising:new-and-cross", RankSignalNew, "新")
	assertSignal("rising:jump-from-15", RankSignalRising, "12")
	if byID["rising:small-up"].Signal != nil {
		t.Fatalf("rising:small-up expected nil signal, got %+v", byID["rising:small-up"].Signal)
	}
	if byID["rising:stay-top2"].Signal != nil {
		t.Fatalf("rising:stay-top2 expected nil signal, got %+v", byID["rising:stay-top2"].Signal)
	}

	assertSignal("hot-search:new-and-cross", RankSignalHot, "热")
	assertSignal("hot-search:jump-from-15", RankSignalHot, "热")

	assertSignal("new-books:fresh-newbook", RankSignalNew, "新上榜")
	assertSignal("new-books:old-newbook", RankSignalHot, "热")
}

func TestBuildSnapshot_FallbackToPrevItemsWhenRankIndexMissing(t *testing.T) {
	svc := NewRankDomainService(nil)
	now := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)

	prev := &RankSnapshot{
		UpdatedAt:  now.Add(-4 * time.Hour),
		Categories: DefaultRankCategories(),
		Items: []RankItem{
			{ID: "rising:b1", BookID: "b1", CategoryID: RankCategoryRising, Rank: 1, Title: "第一", Author: "作者", URL: "https://weread.qq.com/1"},
			{ID: "rising:b4", BookID: "b4", CategoryID: RankCategoryRising, Rank: 4, Title: "第四", Author: "作者", URL: "https://weread.qq.com/4"},
		},
		// RankIndex 刻意为空，验证兜底读取 prev.Items
	}

	batches := []RankBatch{
		{
			CategoryID: RankCategoryRising,
			Books: []RawRankBook{
				makeRawBook(RankCategoryRising, "b4", "第四"),
				makeRawBook(RankCategoryRising, "b-new", "新书"),
			},
		},
	}

	snap := svc.BuildSnapshot(now, batches, prev, 8)
	if len(snap.Items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(snap.Items))
	}
	if snap.Items[0].Signal == nil || snap.Items[0].Signal.Type != RankSignalRising || snap.Items[0].Signal.Label != "3" {
		t.Fatalf("expected b4 rising by 3, got %+v", snap.Items[0].Signal)
	}
	if snap.Items[1].Signal == nil || snap.Items[1].Signal.Type != RankSignalNew || snap.Items[1].Signal.Label != "新" {
		t.Fatalf("expected b-new to be new, got %+v", snap.Items[1].Signal)
	}
}

func TestRankSnapshot_HasSameDisplayOrderAndValidation(t *testing.T) {
	now := time.Date(2026, 12, 14, 6, 0, 0, 0, time.UTC)
	base := &RankSnapshot{
		UpdatedAt:  now,
		Categories: DefaultRankCategories(),
		Items: []RankItem{
			{ID: "rising:1", BookID: "1", CategoryID: RankCategoryRising, Rank: 1, Title: "A", Author: "甲", URL: "https://weread.qq.com/1"},
			{ID: "hot-search:2", BookID: "2", CategoryID: RankCategoryHotSearch, Rank: 1, Title: "B", Author: "乙", URL: "https://weread.qq.com/2"},
		},
	}
	sameOrderDiffTime := &RankSnapshot{
		UpdatedAt:  now.Add(2 * time.Hour),
		Categories: DefaultRankCategories(),
		Items: []RankItem{
			{ID: "rising:1", BookID: "1", CategoryID: RankCategoryRising, Rank: 1, Title: "A(改名)", Author: "甲", URL: "https://weread.qq.com/1"},
			{ID: "hot-search:2", BookID: "2", CategoryID: RankCategoryHotSearch, Rank: 1, Title: "B", Author: "乙", URL: "https://weread.qq.com/2"},
		},
	}
	diffOrder := &RankSnapshot{
		UpdatedAt:  now.Add(2 * time.Hour),
		Categories: DefaultRankCategories(),
		Items: []RankItem{
			{ID: "rising:3", BookID: "3", CategoryID: RankCategoryRising, Rank: 1, Title: "C", Author: "丙", URL: "https://weread.qq.com/3"},
			{ID: "hot-search:2", BookID: "2", CategoryID: RankCategoryHotSearch, Rank: 1, Title: "B", Author: "乙", URL: "https://weread.qq.com/2"},
		},
	}

	if !base.HasSameDisplayOrder(sameOrderDiffTime) {
		t.Fatal("expected HasSameDisplayOrder=true when BookID sequences match")
	}
	if base.HasSameDisplayOrder(diffOrder) {
		t.Fatal("expected HasSameDisplayOrder=false when BookID differs")
	}
	if base.HasSameDisplayOrder(nil) {
		t.Fatal("expected HasSameDisplayOrder=false when other is nil")
	}

	// 验证 Validate 错误分支
	var nilSnap *RankSnapshot
	if !errors.Is(nilSnap.Validate(), ErrInvalidRankSnapshot) {
		t.Fatal("nil snapshot should fail validation")
	}

	badCover := *base
	badCover.Items = []RankItem{
		{ID: "rising:1", BookID: "1", CategoryID: RankCategoryRising, Rank: 1, Title: "A", Author: "甲", Cover: "ftp://bad.com/a.jpg", URL: "https://weread.qq.com/1"},
	}
	if !errors.Is(badCover.Validate(), ErrInvalidRankSnapshot) {
		t.Fatal("invalid cover scheme should fail validation")
	}

	badRankIndex := *base
	badRankIndex.RankIndex = map[RankCategoryID]map[string]int{
		RankCategoryRising: {"1": 0},
	}
	if !errors.Is(badRankIndex.Validate(), ErrInvalidRankSnapshot) {
		t.Fatal("non-positive rank in RankIndex should fail validation")
	}
}
