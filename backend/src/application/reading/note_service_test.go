package reading

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/shanglihong/wasteland/backend/src/common/apperr"
	domainbook "github.com/shanglihong/wasteland/backend/src/domain/reading/book"
	domainnote "github.com/shanglihong/wasteland/backend/src/domain/reading/note"
)

type stubNoteDomain struct {
	listRes  domainnote.NoteListResult
	created  *domainnote.Note
	updated  *domainnote.Note
	moved    *domainnote.Note
	linked   *domainnote.Note
	unlinked *domainnote.Note
	err      error
}

func (s *stubNoteDomain) ListNotes(_ context.Context, _ domainnote.NoteListFilter) (domainnote.NoteListResult, error) {
	return s.listRes, s.err
}
func (s *stubNoteDomain) CreateNote(_ context.Context, _, _ string, _ domainnote.CreateNoteInput, _ time.Time) (*domainnote.Note, error) {
	return s.created, s.err
}
func (s *stubNoteDomain) UpdateNote(_ context.Context, _, _, _ string, _ domainnote.UpdateNotePatch, _ time.Time) (*domainnote.Note, error) {
	return s.updated, s.err
}
func (s *stubNoteDomain) DeleteNote(_ context.Context, _, _, _ string, _ time.Time) error {
	return s.err
}
func (s *stubNoteDomain) MoveNote(_ context.Context, _, _, _ string, _ domainnote.MoveNoteInput, _ time.Time) (*domainnote.Note, error) {
	return s.moved, s.err
}
func (s *stubNoteDomain) LinkMindmapNode(_ context.Context, _, _, _, _ string, _ time.Time) (*domainnote.Note, error) {
	return s.linked, s.err
}
func (s *stubNoteDomain) UnlinkMindmapNode(_ context.Context, _, _, _, _ string) (*domainnote.Note, error) {
	return s.unlinked, s.err
}

func TestNoteService_CRUDMoveAndErrors(t *testing.T) {
	now := time.Date(2026, 12, 30, 8, 0, 0, 0, time.UTC)
	shelfDom := &stubNoteSyncShelfDomain{
		booksByID: map[string]*domainbook.ShelfBook{
			"u1:bk_1": {BookID: "bk_1", UserID: "u1"},
		},
	}
	noteDom := &stubNoteDomain{
		listRes: domainnote.NoteListResult{
			Total: 1,
			Items: []domainnote.Note{{NoteID: "n_1", BookID: "bk_1", UserID: "u1", FolderID: "f_1", Type: domainnote.NoteTypeInsight, Content: "想法", MindmapNodeIDs: []string{"mm_1"}, CreatedAt: now, UpdatedAt: now}},
		},
		created:  &domainnote.Note{NoteID: "n_1", BookID: "bk_1", UserID: "u1", FolderID: "f_1", Type: domainnote.NoteTypeInsight, Content: "想法", Source: domainnote.NoteSourceManual, SortOrder: 1, CreatedAt: now, UpdatedAt: now},
		updated:  &domainnote.Note{NoteID: "n_1", BookID: "bk_1", UserID: "u1", FolderID: "f_1", Type: domainnote.NoteTypeQuote, Content: "金句", Starred: true, Source: domainnote.NoteSourceManual, SortOrder: 1, CreatedAt: now, UpdatedAt: now},
		moved:    &domainnote.Note{NoteID: "n_1", BookID: "bk_1", UserID: "u1", FolderID: "f_1", HeadingID: "h_1", Type: domainnote.NoteTypeQuote, Content: "金句", SortOrder: 2, CreatedAt: now, UpdatedAt: now},
		linked:   &domainnote.Note{NoteID: "n_1", BookID: "bk_1", UserID: "u1", FolderID: "f_1", Type: domainnote.NoteTypeQuote, Content: "金句", MindmapNodeIDs: []string{"mm_1"}, CreatedAt: now, UpdatedAt: now},
		unlinked: &domainnote.Note{NoteID: "n_1", BookID: "bk_1", UserID: "u1", FolderID: "f_1", Type: domainnote.NoteTypeQuote, Content: "金句", MindmapNodeIDs: []string{}, CreatedAt: now, UpdatedAt: now},
	}

	svc, err := NewNoteService(shelfDom, noteDom, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatalf("NewNoteService() error: %v", err)
	}
	ctx := withMindmapSession("u1")

	listResp, err := svc.ListNotes(ctx, ListNotesRequest{BookID: "bk_1", Types: []string{"insight"}, Keyword: "想法"})
	if err != nil || listResp.Total != 1 || len(listResp.Items) != 1 || listResp.Items[0].BookID != "bk_1" {
		t.Fatalf("ListNotes() = (%+v, %v)", listResp, err)
	}

	linked, err := svc.LinkMindmapNode(ctx, NoteMindmapLinkRequest{BookID: "bk_1", NoteID: "n_1", NodeID: "mm_1"})
	if err != nil || len(linked.MindmapNodeIDs) != 1 || linked.MindmapNodeIDs[0] != "mm_1" {
		t.Fatalf("LinkMindmapNode() = (%+v, %v)", linked, err)
	}

	unlinked, err := svc.UnlinkMindmapNode(ctx, NoteMindmapLinkRequest{BookID: "bk_1", NoteID: "n_1", NodeID: "mm_1"})
	if err != nil || len(unlinked.MindmapNodeIDs) != 0 {
		t.Fatalf("UnlinkMindmapNode() = (%+v, %v)", unlinked, err)
	}

	created, err := svc.CreateNote(ctx, CreateNoteRequest{BookID: "bk_1", FolderID: "f_1", Type: "insight", Content: "想法"})
	if err != nil || created.NoteID != "n_1" || created.MindmapNodeIDs == nil {
		t.Fatalf("CreateNote() = (%+v, %v)", created, err)
	}

	starred := true
	updated, err := svc.UpdateNote(ctx, UpdateNoteRequest{BookID: "bk_1", NoteID: "n_1", Starred: &starred})
	if err != nil || !updated.Starred {
		t.Fatalf("UpdateNote() = (%+v, %v)", updated, err)
	}

	moved, err := svc.MoveNote(ctx, MoveNoteRequest{BookID: "bk_1", NoteID: "n_1", HeadingID: "h_1", TargetNoteID: "n_2", Position: "after"})
	if err != nil || moved.HeadingID != "h_1" || moved.SortOrder != 2 {
		t.Fatalf("MoveNote() = (%+v, %v)", moved, err)
	}

	deleted, err := svc.DeleteNote(ctx, DeleteNoteRequest{BookID: "bk_1", NoteID: "n_1"})
	if err != nil || deleted.NoteID != "n_1" {
		t.Fatalf("DeleteNote() = (%+v, %v)", deleted, err)
	}

	noteDom.err = domainnote.ErrNoteNotFound
	if _, err := svc.UpdateNote(ctx, UpdateNoteRequest{BookID: "bk_1", NoteID: "n_missing"}); !apperr.IsKind(err, apperr.KindReadingNoteNotFound) {
		t.Fatalf("UpdateNote missing err = %v, want KindReadingNoteNotFound", err)
	}
}
