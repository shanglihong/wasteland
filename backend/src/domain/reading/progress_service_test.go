package reading

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
)

func TestProgressDomainService_SelectCandidatesAndBuildSnapshot(t *testing.T) {
	t.Parallel()

	svc := NewProgressDomainService(nil)
	now := time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)

	books := RawShelfBooks{
		// 私密书籍应被过滤
		{BookID: "b_secret", Title: "私密书", ReadUpdateTime: now.Add(-1 * time.Hour), Secret: true, URL: "https://weread.qq.com/web/reader/s"},
		// 已读完书籍应被过滤
		{BookID: "b_done", Title: "已读完", ReadUpdateTime: now.Add(-2 * time.Hour), FinishReading: true, URL: "https://weread.qq.com/web/reader/d"},
		// 超出 30 天窗口应被过滤
		{BookID: "b_old", Title: "陈年老书", ReadUpdateTime: now.Add(-31 * 24 * time.Hour), URL: "https://weread.qq.com/web/reader/o"},
		// 无阅读记录应被过滤
		{BookID: "b_unread", Title: "未翻开", ReadUpdateTime: time.Time{}, URL: "https://weread.qq.com/web/reader/u"},
	}

	// 构造 7 本近 30 天内的有效候选电子书
	for i := 1; i <= 7; i++ {
		books = append(books, RawShelfBook{
			BookID:         fmt.Sprintf("b_%d", i),
			Title:          fmt.Sprintf("在读书 %d", i),
			Author:         "",
			ReadUpdateTime: now.Add(-time.Duration(i) * 24 * time.Hour),
			URL:            fmt.Sprintf("https://weread.qq.com/web/reader/%d", i),
		})
	}

	candidates := books.SelectCandidates(now, 30, 10)
	if len(candidates) != 7 {
		t.Fatalf("RawShelfBooks.SelectCandidates() len = %d, want 7", len(candidates))
	}
	if candidates[0].BookID != "b_1" || candidates[6].BookID != "b_7" {
		t.Fatalf("unexpected candidate ordering: first=%q last=%q", candidates[0].BookID, candidates[6].BookID)
	}

	// b_1 进度为 100（已读完应剔除），b_2 进度为 0（未读应剔除），其余 5 本有效，且 b_7 的 progress.UpdateTime 更新到最新
	progressMap := map[string]RawBookProgress{
		"b_1": {BookID: "b_1", Progress: 100, UpdateTime: now.Add(-1 * time.Hour)},
		"b_2": {BookID: "b_2", Progress: 0, UpdateTime: now.Add(-2 * time.Hour)},
		"b_3": {BookID: "b_3", Progress: 30, UpdateTime: now.Add(-3 * 24 * time.Hour)},
		"b_4": {BookID: "b_4", Progress: 40, UpdateTime: now.Add(-4 * 24 * time.Hour)},
		"b_5": {BookID: "b_5", Progress: 50, UpdateTime: now.Add(-5 * 24 * time.Hour)},
		"b_6": {BookID: "b_6", Progress: 60, UpdateTime: now.Add(-6 * 24 * time.Hour)},
		"b_7": {BookID: "b_7", Progress: 70, UpdateTime: now.Add(-30 * time.Minute)},
	}

	snap := svc.BuildSnapshot("800001", now, candidates, progressMap, 30, 5)
	if err := snap.Validate(); err != nil {
		t.Fatalf("BuildSnapshot().Validate() unexpected error: %v", err)
	}
	if snap.Status != ProgressStatusOK || len(snap.Items) != 5 {
		t.Fatalf("unexpected snapshot status=%q len=%d", snap.Status, len(snap.Items))
	}
	// b_7 因为 progress.UpdateTime 最新，应排第一，且空作者兜底为“佚名”
	if snap.Items[0].BookID != "b_7" || snap.Items[0].Progress != 70 || snap.Items[0].Author != "佚名" {
		t.Fatalf("unexpected first item: %+v", snap.Items[0])
	}

	// 测试截取上限 maxItems = 3
	snapTop3 := svc.BuildSnapshot("800001", now, candidates, progressMap, 30, 3)
	if len(snapTop3.Items) != 3 {
		t.Fatalf("expected 3 items, got %d", len(snapTop3.Items))
	}

	// 测试 key_invalid 实体工厂与状态方法
	invalidSnap := NewKeyInvalidProgressSnapshot("800001", now)
	if err := invalidSnap.Validate(); err != nil {
		t.Fatalf("NewKeyInvalidProgressSnapshot().Validate() error: %v", err)
	}
	if !invalidSnap.IsKeyInvalid() || len(invalidSnap.Items) != 0 {
		t.Fatalf("unexpected key_invalid snapshot: %+v", invalidSnap)
	}
}

func TestProgressEntityCohesiveBehaviors(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)
	cutoff := now.Add(-30 * 24 * time.Hour)

	book := RawShelfBook{
		BookID:         "  b1  ",
		Title:          "  置身事内  ",
		Author:         "   ",
		ReadUpdateTime: now.Add(-2 * time.Hour),
		URL:            "  https://weread.qq.com/web/reader/b1  ",
	}
	if !book.IsActiveCandidate(cutoff) {
		t.Fatal("expected valid shelf book to be active candidate")
	}

	prog := RawBookProgress{BookID: "b1", Progress: 55, UpdateTime: now.Add(-30 * time.Minute)}
	if !prog.IsInProgress() {
		t.Fatal("expected progress 55 to be in progress")
	}
	if !prog.LatestReadAt(book.ReadUpdateTime).Equal(prog.UpdateTime) {
		t.Fatalf("LatestReadAt() = %v, want %v", prog.LatestReadAt(book.ReadUpdateTime), prog.UpdateTime)
	}

	item, ok := NewProgressItem(book, prog, cutoff)
	if !ok || item.BookID != "b1" || item.Title != "置身事内" || item.Author != defaultProgressAuthor || item.Progress != 55 {
		t.Fatalf("unexpected NewProgressItem(): (%+v, ok=%v)", item, ok)
	}

	if _, ok := NewProgressItem(book, RawBookProgress{BookID: "b1", Progress: 100, UpdateTime: now}, cutoff); ok {
		t.Fatal("expected finished book (progress=100) rejected by NewProgressItem")
	}
}

type stubProgressSnapshotStore struct {
	deletedUserID string
	deleteErr     error
}

func (s *stubProgressSnapshotStore) GetByUserID(_ context.Context, _ string) (*ProgressSnapshot, error) {
	return nil, ErrProgressSnapshotNotFound
}

func (s *stubProgressSnapshotStore) Save(_ context.Context, _ *ProgressSnapshot, _ time.Duration) error {
	return nil
}

func (s *stubProgressSnapshotStore) DeleteByUserID(_ context.Context, userID string) error {
	s.deletedUserID = userID
	return s.deleteErr
}

func TestProgressDomainService_DeleteSnapshot(t *testing.T) {
	t.Parallel()

	uninitSvc := NewProgressDomainService(nil)
	if err := uninitSvc.DeleteSnapshot(context.Background(), "800001"); err == nil {
		t.Fatal("DeleteSnapshot() with nil store expected error, got nil")
	}

	store := &stubProgressSnapshotStore{}
	svc := NewProgressDomainService(store)

	if err := svc.DeleteSnapshot(context.Background(), "  "); !errors.Is(err, ErrInvalidProgressSnapshot) {
		t.Fatalf("DeleteSnapshot(blank) err = %v, want ErrInvalidProgressSnapshot", err)
	}
	if err := svc.DeleteSnapshot(context.Background(), "bad user"); !errors.Is(err, ErrInvalidProgressSnapshot) {
		t.Fatalf("DeleteSnapshot(whitespace) err = %v, want ErrInvalidProgressSnapshot", err)
	}
	if err := svc.DeleteSnapshot(context.Background(), " 800001 "); err != nil {
		t.Fatalf("DeleteSnapshot(valid) unexpected error: %v", err)
	}
	if store.deletedUserID != "800001" {
		t.Fatalf("deletedUserID = %q, want 800001", store.deletedUserID)
	}
}
