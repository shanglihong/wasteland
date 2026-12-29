package mysql

import (
	"errors"
	"testing"
	"time"

	domainnote "github.com/shanglihong/wasteland/backend/src/domain/reading/note"
)

func TestReadingMindmapModelMapping(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 29, 15, 0, 0, 0, time.UTC)
	row := readingBookMindmapDO{
		ID:        1,
		BookID:    "bk_1001",
		UserID:    "800001",
		Version:   2,
		NodeCount: 5,
		DataJSON:  `{"nodeData":{"id":"root","topic":"置身事内"}}`,
		CreatedAt: now,
		UpdatedAt: now,
	}

	m, err := toDomainBookMindmap(row)
	if err != nil {
		t.Fatalf("toDomainBookMindmap() unexpected error: %v", err)
	}
	if m.BookID != "bk_1001" || m.Version != 2 || m.NodeCount != 5 {
		t.Fatalf("unexpected mindmap: %+v", m)
	}

	invalid := row
	invalid.DataJSON = `{invalid`
	if _, err := toDomainBookMindmap(invalid); err == nil || errors.Is(err, domainnote.ErrInvalidBookMindmap) {
		t.Fatalf("invalid json error = %v, want non-sentinel internal error", err)
	}

	if _, err := NewReadingMindmapRepository(nil); err == nil {
		t.Fatal("NewReadingMindmapRepository(nil) expected error, got nil")
	}
}
