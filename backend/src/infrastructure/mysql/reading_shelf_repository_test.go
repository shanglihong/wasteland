package mysql

import (
	"errors"
	"testing"
	"time"

	domainbook "github.com/shanglihong/wasteland/backend/src/domain/reading/book"
)

func TestReadingShelfModelMapping(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC)
	tagDO := readingTagDO{
		ID:        1,
		TagID:     "tag_1001",
		UserID:    "800001",
		Name:      "经济学",
		CreatedAt: now,
		UpdatedAt: now,
	}
	tag, err := toDomainShelfTag(tagDO, 3)
	if err != nil {
		t.Fatalf("toDomainShelfTag() unexpected error: %v", err)
	}
	if tag.TagID != "tag_1001" || tag.Name != "经济学" || tag.BookCount != 3 {
		t.Fatalf("unexpected tag: %+v", tag)
	}
	if backTag := toReadingTagDO(&tag); backTag.TagID != tagDO.TagID || backTag.Name != tagDO.Name {
		t.Fatalf("unexpected toReadingTagDO roundtrip: %+v", backTag)
	}

	bookDO := readingBookDO{
		ID:           10,
		BookID:       "bk_1001",
		UserID:       "800001",
		Source:       "weread",
		SourceBookID: "3300243951",
		Title:        "置身事内",
		Author:       "兰小欢",
		Cover:        "https://cdn.weread.qq.com/cover/1.jpg",
		Genre:        "经济学",
		URL:          "https://weread.qq.com/web/reader/1",
		ReadingGoal:  "理解地方财政机制",
		Progress:     68,
		LastReadAt:   domainbook.ZeroLastReadAt,
		WeReadStatus: "reading",
		ShelfStatus:  "reading",
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	book, err := toDomainShelfBook(bookDO, []domainbook.ShelfTag{tag})
	if err != nil {
		t.Fatalf("toDomainShelfBook() unexpected error: %v", err)
	}
	if book.BookID != "bk_1001" || book.Progress != 68 || !domainbook.IsZeroLastReadAt(book.LastReadAt) || len(book.Tags) != 1 {
		t.Fatalf("unexpected book: %+v", book)
	}
	if backBook := toReadingBookDO(&book); backBook.BookID != bookDO.BookID || !backBook.LastReadAt.Equal(domainbook.ZeroLastReadAt) {
		t.Fatalf("unexpected toReadingBookDO roundtrip: %+v", backBook)
	}

	// 非法枚举应返回非哨兵内部错误
	invalidSource := bookDO
	invalidSource.Source = "kindle"
	if _, err := toDomainShelfBook(invalidSource, nil); err == nil || errors.Is(err, domainbook.ErrInvalidShelfBook) {
		t.Fatalf("invalid source error = %v, want non-sentinel internal error", err)
	}

	invalidWeReadStatus := bookDO
	invalidWeReadStatus.WeReadStatus = "archived"
	if _, err := toDomainShelfBook(invalidWeReadStatus, nil); err == nil || errors.Is(err, domainbook.ErrInvalidShelfBook) {
		t.Fatalf("invalid weread_status error = %v, want non-sentinel internal error", err)
	}

	invalidShelfStatus := bookDO
	invalidShelfStatus.ShelfStatus = "archived"
	if _, err := toDomainShelfBook(invalidShelfStatus, nil); err == nil || errors.Is(err, domainbook.ErrInvalidShelfBook) {
		t.Fatalf("invalid shelf_status error = %v, want non-sentinel internal error", err)
	}

	conceptDO := readingBookConceptDO{
		ID:          2,
		ConceptID:   "cp_1001",
		BookID:      "bk_1001",
		UserID:      "800001",
		Name:        "分税制",
		Description: "1994年财税体制改革",
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	concept, err := toDomainBookConcept(conceptDO)
	if err != nil {
		t.Fatalf("toDomainBookConcept() unexpected error: %v", err)
	}
	if concept.ConceptID != "cp_1001" || concept.Name != "分税制" || concept.Description != "1994年财税体制改革" {
		t.Fatalf("unexpected concept: %+v", concept)
	}
	if backConcept := toReadingBookConceptDO(&concept); backConcept.ConceptID != conceptDO.ConceptID || backConcept.Name != conceptDO.Name {
		t.Fatalf("unexpected toReadingBookConceptDO roundtrip: %+v", backConcept)
	}

	invalidConcept := conceptDO
	invalidConcept.Name = "   "
	if _, err := toDomainBookConcept(invalidConcept); err == nil || errors.Is(err, domainbook.ErrInvalidBookConcept) {
		t.Fatalf("invalid concept error = %v, want non-sentinel internal error", err)
	}
}

func TestReadingShelfRepositoryValidationAndLikeEscape(t *testing.T) {
	t.Parallel()

	if _, err := NewReadingShelfRepository(nil); err == nil {
		t.Fatal("NewReadingShelfRepository(nil) expected error, got nil")
	}

	got := escapeLikePattern(`100%_a\b`)
	want := `100\%\_a\\b`
	if got != want {
		t.Fatalf("escapeLikePattern() = %q, want %q", got, want)
	}
}
