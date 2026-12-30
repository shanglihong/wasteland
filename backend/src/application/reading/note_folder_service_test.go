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

type stubNoteFolderDomain struct {
	folders        []domainnote.NoteFolder
	content        *domainnote.NoteFolderContent
	created        *domainnote.NoteFolder
	renamed        *domainnote.NoteFolder
	createdHeading *domainnote.NoteHeading
	renamedHeading *domainnote.NoteHeading
	err            error
}

func (s *stubNoteFolderDomain) ListFolders(_ context.Context, _, _ string) ([]domainnote.NoteFolder, error) {
	return s.folders, s.err
}
func (s *stubNoteFolderDomain) GetFolderContent(_ context.Context, _, _, _ string) (*domainnote.NoteFolderContent, error) {
	return s.content, s.err
}
func (s *stubNoteFolderDomain) CreateFolder(_ context.Context, _, _, _ string, _ time.Time) (*domainnote.NoteFolder, error) {
	return s.created, s.err
}
func (s *stubNoteFolderDomain) RenameFolder(_ context.Context, _, _, _, _ string, _ time.Time) (*domainnote.NoteFolder, error) {
	return s.renamed, s.err
}
func (s *stubNoteFolderDomain) DeleteFolder(_ context.Context, _, _, _ string) error {
	return s.err
}
func (s *stubNoteFolderDomain) CreateHeading(_ context.Context, _, _, _ string, _ uint8, _, _ string, _ time.Time) (*domainnote.NoteHeading, error) {
	return s.createdHeading, s.err
}
func (s *stubNoteFolderDomain) RenameHeading(_ context.Context, _, _, _, _, _ string, _ time.Time) (*domainnote.NoteHeading, error) {
	return s.renamedHeading, s.err
}
func (s *stubNoteFolderDomain) DeleteHeading(_ context.Context, _, _, _, _ string) error {
	return s.err
}

func TestNoteFolderService_CRUDAndErrors(t *testing.T) {
	now := time.Date(2026, 12, 30, 8, 0, 0, 0, time.UTC)
	shelfDom := &stubNoteSyncShelfDomain{
		booksByID: map[string]*domainbook.ShelfBook{
			"u1:bk_1": {BookID: "bk_1", UserID: "u1"},
		},
	}
	folderDom := &stubNoteFolderDomain{
		folders: []domainnote.NoteFolder{
			{FolderID: "f_1", BookID: "bk_1", UserID: "u1", Name: "第一章", SortOrder: 1, NoteCount: 3, CreatedAt: now, UpdatedAt: now},
		},
		content: &domainnote.NoteFolderContent{
			Folder: domainnote.NoteFolder{FolderID: "f_1", BookID: "bk_1", UserID: "u1", Name: "第一章", SortOrder: 1, NoteCount: 1, CreatedAt: now, UpdatedAt: now},
			Headings: []domainnote.NoteHeading{
				{HeadingID: "h_1", FolderID: "f_1", BookID: "bk_1", UserID: "u1", Level: 1, Title: "小节一", SortOrder: 1, CreatedAt: now, UpdatedAt: now},
			},
			Notes: []domainnote.Note{
				{NoteID: "n_1", BookID: "bk_1", UserID: "u1", FolderID: "f_1", HeadingID: "h_1", Type: domainnote.NoteTypeInsight, Content: "核心想法", SourceQuote: "原文摘录", Source: domainnote.NoteSourceWeReadSync, SortOrder: 1, CreatedAt: now, UpdatedAt: now},
			},
		},
		created:        &domainnote.NoteFolder{FolderID: "f_2", BookID: "bk_1", UserID: "u1", Name: "读后复盘", SortOrder: 2, CreatedAt: now, UpdatedAt: now},
		renamed:        &domainnote.NoteFolder{FolderID: "f_1", BookID: "bk_1", UserID: "u1", Name: "第一章 财税", SortOrder: 1, NoteCount: 3, CreatedAt: now, UpdatedAt: now},
		createdHeading: &domainnote.NoteHeading{HeadingID: "h_2", FolderID: "f_1", BookID: "bk_1", UserID: "u1", Level: 2, ParentID: "h_1", Title: "二级标题", SortOrder: 1, CreatedAt: now, UpdatedAt: now},
		renamedHeading: &domainnote.NoteHeading{HeadingID: "h_2", FolderID: "f_1", BookID: "bk_1", UserID: "u1", Level: 2, ParentID: "h_1", Title: "二级新名", SortOrder: 1, CreatedAt: now, UpdatedAt: now},
	}

	svc, err := NewNoteFolderService(shelfDom, folderDom, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatalf("NewNoteFolderService() error: %v", err)
	}
	ctx := withMindmapSession("u1")

	listResp, err := svc.ListFolders(ctx, ListNoteFoldersRequest{BookID: "bk_1"})
	if err != nil || len(listResp.Items) != 1 || listResp.Items[0].NoteCount != 3 {
		t.Fatalf("ListFolders() = (%+v, %v)", listResp, err)
	}

	contentResp, err := svc.GetFolderContent(ctx, GetNoteFolderContentRequest{BookID: "bk_1", FolderID: "f_1"})
	if err != nil || contentResp.Folder.FolderID != "f_1" || len(contentResp.Headings) != 1 || len(contentResp.Notes) != 1 || contentResp.Notes[0].MindmapNodeIDs == nil {
		t.Fatalf("GetFolderContent() = (%+v, %v)", contentResp, err)
	}

	createResp, err := svc.CreateFolder(ctx, CreateNoteFolderRequest{BookID: "bk_1", Name: "读后复盘"})
	if err != nil || createResp.FolderID != "f_2" || createResp.SortOrder != 2 {
		t.Fatalf("CreateFolder() = (%+v, %v)", createResp, err)
	}

	renameResp, err := svc.RenameFolder(ctx, RenameNoteFolderRequest{BookID: "bk_1", FolderID: "f_1", Name: "第一章 财税"})
	if err != nil || renameResp.Name != "第一章 财税" || renameResp.NoteCount != 3 {
		t.Fatalf("RenameFolder() = (%+v, %v)", renameResp, err)
	}

	createHeadingResp, err := svc.CreateHeading(ctx, CreateNoteHeadingRequest{BookID: "bk_1", FolderID: "f_1", Level: 2, ParentID: "h_1", Title: "二级标题"})
	if err != nil || createHeadingResp.HeadingID != "h_2" || createHeadingResp.Level != 2 {
		t.Fatalf("CreateHeading() = (%+v, %v)", createHeadingResp, err)
	}

	renameHeadingResp, err := svc.RenameHeading(ctx, RenameNoteHeadingRequest{BookID: "bk_1", FolderID: "f_1", HeadingID: "h_2", Title: "二级新名"})
	if err != nil || renameHeadingResp.Title != "二级新名" {
		t.Fatalf("RenameHeading() = (%+v, %v)", renameHeadingResp, err)
	}

	delHeadingResp, err := svc.DeleteHeading(ctx, DeleteNoteHeadingRequest{BookID: "bk_1", FolderID: "f_1", HeadingID: "h_2"})
	if err != nil || delHeadingResp.HeadingID != "h_2" {
		t.Fatalf("DeleteHeading() = (%+v, %v)", delHeadingResp, err)
	}

	folderDom.err = domainnote.ErrNoteFolderNotEmpty
	if _, err := svc.DeleteFolder(ctx, DeleteNoteFolderRequest{BookID: "bk_1", FolderID: "f_1"}); !apperr.IsKind(err, apperr.KindReadingNoteFolderNotEmpty) {
		t.Fatalf("DeleteFolder non-empty err = %v, want KindReadingNoteFolderNotEmpty", err)
	}

	folderDom.err = domainnote.ErrNoteFolderAlreadyExists
	if _, err := svc.CreateFolder(ctx, CreateNoteFolderRequest{BookID: "bk_1", Name: "第一章"}); !apperr.IsKind(err, apperr.KindReadingNoteFolderAlreadyExists) {
		t.Fatalf("CreateFolder duplicate err = %v, want KindReadingNoteFolderAlreadyExists", err)
	}
}
