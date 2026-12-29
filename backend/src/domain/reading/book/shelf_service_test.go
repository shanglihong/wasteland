package book

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestShelfBook_DualStatusRuleAAndProgress(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC)
	raw := RawShelfBook{
		BookID:         "3300243951",
		Title:          "置身事内",
		Author:         "兰小欢",
		Cover:          "https://cdn.weread.qq.com/cover/1.jpg",
		Genre:          "经济学",
		ReadUpdateTime: now.Add(-2 * time.Hour),
		FinishReading:  false,
		Secret:         false,
		URL:            "https://weread.qq.com/web/reader/1",
	}

	b, err := NewShelfBookFromWeRead("bk_1", "u_1", raw, "  理解地方财政机制  ", nil, now)
	if err != nil {
		t.Fatalf("NewShelfBookFromWeRead() unexpected error: %v", err)
	}
	if b.ShelfStatus != BookStatusReading || b.WeReadStatus != BookStatusReading || b.Progress != 0 || b.ReadingGoal != "理解地方财政机制" {
		t.Fatalf("unexpected initial book: %+v", b)
	}

	// 允许在 Wasteland 独立将书架状态切为已完成，不受微信读书侧进度硬拦截
	if err := b.ChangeShelfStatus(BookStatusFinished, now.Add(time.Minute)); err != nil {
		t.Fatalf("ChangeShelfStatus(finished) unexpected error: %v", err)
	}
	if b.ShelfStatus != BookStatusFinished || b.WeReadStatus != BookStatusReading {
		t.Fatalf("expected shelfStatus=finished wereadStatus=reading, got shelf=%q weread=%q", b.ShelfStatus, b.WeReadStatus)
	}
	if err := b.ChangeShelfStatus(BookStatusReading, now.Add(2*time.Minute)); err != nil {
		t.Fatalf("ChangeShelfStatus(reading) unexpected error: %v", err)
	}

	// 微信读书返回空进度记录（如移出微信读书书架并清空记录）时应跳过更新，不覆写已有进度
	b.Progress = 68
	if _, ok := b.ApplyWeReadProgress(RawBookProgress{BookID: raw.BookID, Progress: 0}, now.Add(5*time.Minute)); ok {
		t.Fatal("expected empty weread progress skipped to prevent zeroing existing progress")
	}
	if b.Progress != 68 {
		t.Fatalf("expected existing progress 68 preserved, got %d", b.Progress)
	}
	// 即使携带 UpdateTime，上游返回 0 也不应将已有非零进度倒退清零
	if upd, ok := b.ApplyWeReadProgress(RawBookProgress{BookID: raw.BookID, Progress: 0, UpdateTime: now.Add(6 * time.Minute)}, now.Add(6*time.Minute)); !ok || upd.Progress != 68 || b.Progress != 68 {
		t.Fatalf("expected progress 68 preserved when update has progress=0 with timestamp, got ok=%v upd=%+v", ok, upd)
	}

	// 定时同步拉到进度 100%：只更新 progress/lastReadAt/wereadStatus，绝不自动改 shelfStatus
	syncTime := now.Add(10 * time.Minute)
	upd, ok := b.ApplyWeReadProgress(RawBookProgress{
		BookID:     raw.BookID,
		Progress:   100,
		UpdateTime: syncTime,
	}, syncTime)
	if !ok || upd.Progress != 100 || upd.WeReadStatus != BookStatusFinished || !upd.LastReadAt.Equal(syncTime) {
		t.Fatalf("unexpected progress update: ok=%v upd=%+v", ok, upd)
	}
	if b.ShelfStatus != BookStatusReading || b.WeReadStatus != BookStatusFinished {
		t.Fatalf("ApplyWeReadProgress must not alter ShelfStatus: shelf=%q weread=%q", b.ShelfStatus, b.WeReadStatus)
	}

	// 未翻开书籍默认 last_read_at 为 Unix 零点
	unreadRaw := raw
	unreadRaw.ReadUpdateTime = time.Time{}
	unreadBook, err := NewShelfBookFromWeRead("bk_2", "u_1", unreadRaw, "目标", nil, now)
	if err != nil {
		t.Fatalf("NewShelfBookFromWeRead(unread) error: %v", err)
	}
	if !IsZeroLastReadAt(unreadBook.LastReadAt) || !unreadBook.LastReadAt.Equal(ZeroLastReadAt) {
		t.Fatalf("expected ZeroLastReadAt, got %v", unreadBook.LastReadAt)
	}

	// 阅读目标必填且上限 500 字符
	if _, err := NewShelfBookFromWeRead("bk_3", "u_1", raw, "   ", nil, now); !errors.Is(err, ErrInvalidShelfBook) {
		t.Fatalf("blank readingGoal err = %v, want ErrInvalidShelfBook", err)
	}
	if _, err := NewShelfBookFromWeRead("bk_4", "u_1", raw, strings.Repeat("读", MaxReadingGoalRunes+1), nil, now); !errors.Is(err, ErrInvalidShelfBook) {
		t.Fatalf("too long readingGoal err = %v, want ErrInvalidShelfBook", err)
	}
}

func TestRawShelfBooks_BuildCandidatesAndFilter(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC)
	books := RawShelfBooks{
		{BookID: "1", Title: "置身事内", Author: "兰小欢", Genre: "经济学", ReadUpdateTime: now.Add(-2 * time.Hour), FinishReading: false, URL: "https://weread.qq.com/web/reader/1"},
		{BookID: "2", Title: "私密笔记", Author: "佚名", ReadUpdateTime: now.Add(-1 * time.Hour), Secret: true, URL: "https://weread.qq.com/web/reader/2"},
		{BookID: "3", Title: "思考，快与慢", Author: "卡尼曼", Genre: "心理学", ReadUpdateTime: now.Add(-30 * time.Minute), FinishReading: true, URL: "https://weread.qq.com/web/reader/3"},
		// 同 BookID 重复时保留较新时间
		{BookID: "1", Title: "置身事内", Author: "兰小欢", Genre: "经济学", ReadUpdateTime: now.Add(-10 * time.Minute), FinishReading: false, URL: "https://weread.qq.com/web/reader/1"},
	}

	inShelf := map[string]struct{}{"1": {}}
	all := books.BuildCandidates("", inShelf)
	if len(all) != 2 {
		t.Fatalf("BuildCandidates(all) len = %d, want 2", len(all))
	}
	// BookID=1 的较新时间排在前面，且 inShelf=true，进度为 0
	if all[0].SourceBookID != "1" || !all[0].InShelf || all[0].Progress != 0 {
		t.Fatalf("unexpected candidate[0]: %+v", all[0])
	}
	// BookID=3 已读完，进度为 100，inShelf=false
	if all[1].SourceBookID != "3" || all[1].InShelf || all[1].Progress != 100 || !all[1].FinishReading {
		t.Fatalf("unexpected candidate[1]: %+v", all[1])
	}

	// 按题材关键词过滤
	byGenre := books.BuildCandidates("心理", inShelf)
	if len(byGenre) != 1 || byGenre[0].SourceBookID != "3" {
		t.Fatalf("BuildCandidates(心理) = %+v, want only book 3", byGenre)
	}

	// 私密书不可通过 FindVisibleByBookID 找到
	if _, ok := books.FindVisibleByBookID("2"); ok {
		t.Fatal("expected secret book not visible")
	}
	if found, ok := books.FindVisibleByBookID("1"); !ok || !found.ReadUpdateTime.Equal(now.Add(-10*time.Minute)) {
		t.Fatalf("FindVisibleByBookID(1) = (%+v, %v)", found, ok)
	}
}

func TestShelfTagValidation(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC)

	tag, err := NewShelfTag("tag_1", "u_1", "  经济学  ", now)
	if err != nil || tag.Name != "经济学" {
		t.Fatalf("NewShelfTag() = (%+v, %v)", tag, err)
	}
	if err := tag.Rename("  ", now); !errors.Is(err, ErrInvalidShelfTag) {
		t.Fatalf("Rename(blank) err = %v, want ErrInvalidShelfTag", err)
	}
	if err := tag.Rename("宏观\n经济", now); !errors.Is(err, ErrInvalidShelfTag) {
		t.Fatalf("Rename(control char) err = %v, want ErrInvalidShelfTag", err)
	}
	if err := tag.Rename(strings.Repeat("标", MaxShelfTagNameRunes+1), now); !errors.Is(err, ErrInvalidShelfTag) {
		t.Fatalf("Rename(too long) err = %v, want ErrInvalidShelfTag", err)
	}
}

type stubShelfRepo struct {
	bookByID     map[string]*ShelfBook
	readingCount int
	tags         []ShelfTag
	concepts     []BookConcept
	updated      bool
	lastStatus   BookStatus
}

func (r *stubShelfRepo) ListBooks(_ context.Context, _ ShelfBookFilter) ([]ShelfBook, error) {
	return nil, nil
}
func (r *stubShelfRepo) CountBooksByStatus(_ context.Context, _ string) (ShelfStatusCounts, error) {
	return ShelfStatusCounts{All: r.readingCount, Reading: r.readingCount}, nil
}
func (r *stubShelfRepo) ListInShelfSourceBookIDs(_ context.Context, _ string, _ BookSource) (map[string]struct{}, error) {
	return nil, nil
}
func (r *stubShelfRepo) ListReadingBooksForProgress(_ context.Context, _ string, _ int) ([]ShelfBook, error) {
	return nil, nil
}
func (r *stubShelfRepo) GetBookByID(_ context.Context, _ string, bookID string) (*ShelfBook, error) {
	b, ok := r.bookByID[bookID]
	if !ok {
		return nil, ErrBookNotFound
	}
	cp := *b
	return &cp, nil
}
func (r *stubShelfRepo) CreateBook(_ context.Context, _ *ShelfBook) error { return nil }
func (r *stubShelfRepo) UpdateShelfStatus(_ context.Context, _ string, _ string, status BookStatus, _ time.Time) error {
	r.updated = true
	r.lastStatus = status
	return nil
}
func (r *stubShelfRepo) UpdateReadingGoal(_ context.Context, _ string, _ string, _ string, _ time.Time) error {
	return nil
}
func (r *stubShelfRepo) ListConcepts(_ context.Context, _ string, _ string) ([]BookConcept, error) {
	return append([]BookConcept(nil), r.concepts...), nil
}
func (r *stubShelfRepo) CreateConcept(_ context.Context, concept *BookConcept) error {
	r.concepts = append(r.concepts, *concept)
	return nil
}
func (r *stubShelfRepo) UpdateConcept(_ context.Context, _ string, _ string, _ string, _ string, _ string, _ time.Time) (*BookConcept, error) {
	return &BookConcept{}, nil
}
func (r *stubShelfRepo) DeleteConcept(_ context.Context, _ string, _ string, _ string) error {
	return nil
}
func (r *stubShelfRepo) ReplaceBookTags(_ context.Context, _ string, _ string, _ []string, _ time.Time) error {
	return nil
}
func (r *stubShelfRepo) DeleteBook(_ context.Context, _ string, _ string) error { return nil }
func (r *stubShelfRepo) BatchUpdateWeReadProgress(_ context.Context, _ string, _ []ShelfBookProgressUpdate) error {
	return nil
}
func (r *stubShelfRepo) ListTags(_ context.Context, _ string) ([]ShelfTag, error) {
	return append([]ShelfTag(nil), r.tags...), nil
}
func (r *stubShelfRepo) CreateTag(_ context.Context, tag *ShelfTag) error {
	r.tags = append(r.tags, *tag)
	return nil
}
func (r *stubShelfRepo) RenameTag(_ context.Context, _ string, _ string, _ string, _ time.Time) (*ShelfTag, error) {
	return nil, nil
}
func (r *stubShelfRepo) DeleteTag(_ context.Context, _ string, _ string) error { return nil }

func TestShelfDomainService_UpdateShelfStatusEnforcesRuleA(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC)
	repo := &stubShelfRepo{
		bookByID: map[string]*ShelfBook{
			"bk_reading": {
				BookID: "bk_reading", UserID: "u_1", Source: BookSourceWeRead, SourceBookID: "1",
				Title: "书1", URL: "https://weread.qq.com/1", ReadingGoal: "目标",
				WeReadStatus: BookStatusReading, ShelfStatus: BookStatusReading,
				LastReadAt: ZeroLastReadAt, CreatedAt: now, UpdatedAt: now,
			},
			"bk_done": {
				BookID: "bk_done", UserID: "u_1", Source: BookSourceWeRead, SourceBookID: "2",
				Title: "书2", URL: "https://weread.qq.com/2", ReadingGoal: "目标",
				WeReadStatus: BookStatusFinished, ShelfStatus: BookStatusReading,
				LastReadAt: now, CreatedAt: now, UpdatedAt: now,
			},
		},
	}

	svc := NewShelfDomainService(repo, nil, 3, 7, 50)
	updated, err := svc.UpdateShelfStatus(context.Background(), "u_1", "bk_reading", BookStatusFinished, now)
	if err != nil || updated.ShelfStatus != BookStatusFinished || !repo.updated || repo.lastStatus != BookStatusFinished {
		t.Fatalf("UpdateShelfStatus(independent finish) = (%+v, %v, updated=%v)", updated, err, repo.updated)
	}

	// 已达在读上限（3 本）时：禁止新增在读书，且禁止将已完成书切回在读
	repo.readingCount = 3
	repo.bookByID["bk_finished"] = &ShelfBook{
		BookID: "bk_finished", UserID: "u_1", Source: BookSourceWeRead, SourceBookID: "3",
		Title: "书3", URL: "https://weread.qq.com/3", ReadingGoal: "目标",
		WeReadStatus: BookStatusReading, ShelfStatus: BookStatusFinished,
		LastReadAt: now, CreatedAt: now, UpdatedAt: now,
	}
	if err := svc.CreateBook(context.Background(), repo.bookByID["bk_reading"]); !errors.Is(err, ErrReadingBooksLimitExceeded) {
		t.Fatalf("CreateBook(at limit) err = %v, want ErrReadingBooksLimitExceeded", err)
	}
	if _, err := svc.UpdateShelfStatus(context.Background(), "u_1", "bk_finished", BookStatusReading, now); !errors.Is(err, ErrReadingBooksLimitExceeded) {
		t.Fatalf("UpdateShelfStatus(finished -> reading at limit) err = %v, want ErrReadingBooksLimitExceeded", err)
	}
}

func TestShelfBook_OversizedExternalFieldsAndTagLimit(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 28, 15, 0, 0, 0, time.UTC)
	raw := RawShelfBook{
		BookID: "w_long",
		Title:  strings.Repeat("书", MaxBookTitleRunes+20),
		Author: strings.Repeat("作", MaxBookAuthorRunes+20),
		Genre:  strings.Repeat("类", MaxBookGenreRunes+10),
		Cover:  "https://cdn.weread.qq.com/" + strings.Repeat("a", MaxBookURLRunes),
		URL:    "https://weread.qq.com/web/reader/" + strings.Repeat("b", MaxBookURLRunes),
	}

	b, err := NewShelfBookFromWeRead("bk_long", "u_1", raw, "阅读目标", nil, now)
	if err != nil {
		t.Fatalf("NewShelfBookFromWeRead(oversized) unexpected error: %v", err)
	}
	if len([]rune(b.Title)) != MaxBookTitleRunes || len([]rune(b.Author)) != MaxBookAuthorRunes || len([]rune(b.Genre)) != MaxBookGenreRunes {
		t.Fatalf("expected truncated title/author/genre, got lens=%d/%d/%d", len([]rune(b.Title)), len([]rune(b.Author)), len([]rune(b.Genre)))
	}
	if b.Cover != "" || b.URL != "https://weread.qq.com/" {
		t.Fatalf("expected oversized cover cleared and url degraded, got cover=%q url=%q", b.Cover, b.URL)
	}

	svc := NewShelfDomainService(&stubShelfRepo{}, nil, 3, 7, 50)
	tooManyTags := make([]string, MaxBookTagIDs+1)
	for i := range tooManyTags {
		tooManyTags[i] = strings.Repeat("t", i+1)
	}
	if _, _, err := svc.ListBooks(context.Background(), ShelfBookFilter{UserID: "u_1", TagIDs: tooManyTags}); !errors.Is(err, ErrInvalidShelfBook) {
		t.Fatalf("ListBooks(too many tags) err = %v, want ErrInvalidShelfBook", err)
	}
	if _, err := svc.ReplaceBookTags(context.Background(), "u_1", "bk_long", tooManyTags, now); !errors.Is(err, ErrInvalidShelfBook) {
		t.Fatalf("ReplaceBookTags(too many tags) err = %v, want ErrInvalidShelfBook", err)
	}
}

func TestShelfDomainService_CreateTagEnforcesMaxTags(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 28, 16, 0, 0, 0, time.UTC)
	repo := &stubShelfRepo{}
	svc := NewShelfDomainService(repo, nil, 3, 2, 50)

	tag1, err := NewShelfTag("t1", "u_1", "经济学", now)
	if err != nil {
		t.Fatalf("NewShelfTag(1) error: %v", err)
	}
	tag2, err := NewShelfTag("t2", "u_1", "心理学", now)
	if err != nil {
		t.Fatalf("NewShelfTag(2) error: %v", err)
	}
	tag3, err := NewShelfTag("t3", "u_1", "历史", now)
	if err != nil {
		t.Fatalf("NewShelfTag(3) error: %v", err)
	}

	if err := svc.CreateTag(context.Background(), tag1); err != nil {
		t.Fatalf("CreateTag(1) unexpected error: %v", err)
	}
	if err := svc.CreateTag(context.Background(), tag2); err != nil {
		t.Fatalf("CreateTag(2) unexpected error: %v", err)
	}
	if err := svc.CreateTag(context.Background(), tag3); !errors.Is(err, ErrTagsLimitExceeded) {
		t.Fatalf("CreateTag(over limit) err = %v, want ErrTagsLimitExceeded", err)
	}
}

func TestShelfDomainService_ConceptValidationAndMaxLimit(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC)

	if _, err := NewBookConcept("c1", "bk_1", "u_1", "  ", "", now); !errors.Is(err, ErrInvalidBookConcept) {
		t.Fatalf("NewBookConcept(blank name) err = %v, want ErrInvalidBookConcept", err)
	}
	if _, err := NewBookConcept("c1", "bk_1", "u_1", "分税\n制", "", now); !errors.Is(err, ErrInvalidBookConcept) {
		t.Fatalf("NewBookConcept(control char) err = %v, want ErrInvalidBookConcept", err)
	}
	if _, err := NewBookConcept("c1", "bk_1", "u_1", strings.Repeat("概", MaxConceptNameRunes+1), "", now); !errors.Is(err, ErrInvalidBookConcept) {
		t.Fatalf("NewBookConcept(name too long) err = %v, want ErrInvalidBookConcept", err)
	}
	if _, err := NewBookConcept("c1", "bk_1", "u_1", "分税制", strings.Repeat("说", MaxConceptDescriptionRunes+1), now); !errors.Is(err, ErrInvalidBookConcept) {
		t.Fatalf("NewBookConcept(desc too long) err = %v, want ErrInvalidBookConcept", err)
	}

	repo := &stubShelfRepo{
		bookByID: map[string]*ShelfBook{
			"bk_1": {BookID: "bk_1", UserID: "u_1", ReadingGoal: "初始目标", ShelfStatus: BookStatusReading},
		},
	}
	svc := NewShelfDomainService(repo, nil, 3, 7, 2)

	c1, err := NewBookConcept("c1", "bk_1", "u_1", "分税制", "说明1", now)
	if err != nil {
		t.Fatalf("NewBookConcept(1) error: %v", err)
	}
	c2, err := NewBookConcept("c2", "bk_1", "u_1", "土地财政", "说明2", now)
	if err != nil {
		t.Fatalf("NewBookConcept(2) error: %v", err)
	}
	c3, err := NewBookConcept("c3", "bk_1", "u_1", "地方债", "", now)
	if err != nil {
		t.Fatalf("NewBookConcept(3) error: %v", err)
	}

	if err := svc.CreateConcept(context.Background(), c1); err != nil {
		t.Fatalf("CreateConcept(1) unexpected error: %v", err)
	}
	if err := svc.CreateConcept(context.Background(), c2); err != nil {
		t.Fatalf("CreateConcept(2) unexpected error: %v", err)
	}
	if err := svc.CreateConcept(context.Background(), c3); !errors.Is(err, ErrConceptsLimitExceeded) {
		t.Fatalf("CreateConcept(over limit) err = %v, want ErrConceptsLimitExceeded", err)
	}

	// 书籍不存在时创建/编辑/删除均应返回 ErrBookNotFound
	cMissing, _ := NewBookConcept("c4", "bk_missing", "u_1", "未知", "", now)
	if err := svc.CreateConcept(context.Background(), cMissing); !errors.Is(err, ErrBookNotFound) {
		t.Fatalf("CreateConcept(missing book) err = %v, want ErrBookNotFound", err)
	}
	if _, err := svc.UpdateConcept(context.Background(), "u_1", "bk_missing", "c1", "新名", "", now); !errors.Is(err, ErrBookNotFound) {
		t.Fatalf("UpdateConcept(missing book) err = %v, want ErrBookNotFound", err)
	}
	if err := svc.DeleteConcept(context.Background(), "u_1", "bk_missing", "c1"); !errors.Is(err, ErrBookNotFound) {
		t.Fatalf("DeleteConcept(missing book) err = %v, want ErrBookNotFound", err)
	}
}
