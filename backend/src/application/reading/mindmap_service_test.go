package reading

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/shanglihong/wasteland/backend/src/common/apperr"
	commonauth "github.com/shanglihong/wasteland/backend/src/common/auth"
	domainbook "github.com/shanglihong/wasteland/backend/src/domain/reading/book"
	domainnote "github.com/shanglihong/wasteland/backend/src/domain/reading/note"
)

type stubMindmapShelfDomain struct {
	domainbook.ShelfDomainService
	book *domainbook.ShelfBook
	err  error
}

func (s *stubMindmapShelfDomain) GetBook(_ context.Context, _ string, _ string) (*domainbook.ShelfBook, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.book, nil
}

type stubMindmapDomain struct {
	getResult  *domainnote.BookMindmap
	getErr     error
	saveResult *domainnote.BookMindmap
	saveErr    error
	gotVersion uint32
	gotForce   bool
}

func (s *stubMindmapDomain) GetMindmap(_ context.Context, _ string, _ string) (*domainnote.BookMindmap, error) {
	if s.getErr != nil {
		return nil, s.getErr
	}
	return s.getResult, nil
}

func (s *stubMindmapDomain) SaveMindmap(_ context.Context, _ string, _ string, expectedVersion uint32, force bool, _ json.RawMessage, _ time.Time) (*domainnote.BookMindmap, error) {
	s.gotVersion = expectedVersion
	s.gotForce = force
	if s.saveErr != nil {
		return nil, s.saveErr
	}
	return s.saveResult, nil
}

func withMindmapSession(userID string) context.Context {
	return commonauth.WithSession(context.Background(), commonauth.SessionContext{
		SessionID: "sess_1",
		UserID:    userID,
		Provider:  commonauth.ProviderFeishu,
	})
}

func TestMindmapService_GetAndSave(t *testing.T) {
	now := time.Date(2026, 4, 21, 10, 0, 0, 0, time.UTC)

	if _, err := NewMindmapService(nil, &stubMindmapDomain{}, nil); err == nil {
		t.Fatal("expected error for nil shelfDomain")
	}
	if _, err := NewMindmapService(&stubMindmapShelfDomain{}, nil, nil); err == nil {
		t.Fatal("expected error for nil mindmapDomain")
	}

	shelfDom := &stubMindmapShelfDomain{book: &domainbook.ShelfBook{BookID: "bk_1", UserID: "u1"}}
	mindmapDom := &stubMindmapDomain{}
	svc, err := NewMindmapService(shelfDom, mindmapDom, nil)
	if err != nil {
		t.Fatalf("NewMindmapService() error: %v", err)
	}

	// 1. 尚无导图记录 -> version=0, data=null
	emptyResp, err := svc.GetMindmap(withMindmapSession("u1"), GetBookMindmapRequest{BookID: "bk_1"})
	if err != nil {
		t.Fatalf("GetMindmap() empty error: %v", err)
	}
	if emptyResp.BookID != "bk_1" || emptyResp.Version != 0 || string(emptyResp.Data) != "null" || emptyResp.UpdatedAt != "" {
		t.Fatalf("unexpected empty response: %+v", emptyResp)
	}

	// 2. 正常保存与返回 DTO
	mindmapDom.saveResult = &domainnote.BookMindmap{
		BookID:    "bk_1",
		UserID:    "u1",
		Version:   1,
		NodeCount: 2,
		DataJSON:  json.RawMessage(`{"nodeData":{"id":"root","topic":"置身事内"}}`),
		UpdatedAt: now,
	}
	savedResp, err := svc.SaveMindmap(withMindmapSession("u1"), SaveBookMindmapRequest{
		BookID:  "bk_1",
		Version: 0,
		Force:   false,
		Data:    json.RawMessage(`{"nodeData":{"id":"root","topic":"置身事内"}}`),
	})
	if err != nil {
		t.Fatalf("SaveMindmap() error: %v", err)
	}
	if savedResp.Version != 1 || savedResp.NodeCount != 2 || savedResp.UpdatedAt != "2026-04-21T10:00:00Z" {
		t.Fatalf("unexpected saved response: %+v", savedResp)
	}

	// 3. 乐观锁冲突映射为 KindReadingMindmapVersionConflict
	mindmapDom.saveErr = domainnote.ErrMindmapVersionConflict
	_, err = svc.SaveMindmap(withMindmapSession("u1"), SaveBookMindmapRequest{
		BookID:  "bk_1",
		Version: 1,
		Data:    json.RawMessage(`{"nodeData":{"id":"root","topic":"旧版本"}}`),
	})
	var appErr *apperr.Error
	if !errors.As(err, &appErr) || appErr.Kind != apperr.KindReadingMindmapVersionConflict {
		t.Fatalf("conflict err = %v, want KindReadingMindmapVersionConflict", err)
	}

	// 4. 非法导图数据映射为 KindInvalidParams
	mindmapDom.saveErr = domainnote.ErrInvalidBookMindmap
	_, err = svc.SaveMindmap(withMindmapSession("u1"), SaveBookMindmapRequest{
		BookID: "bk_1",
		Data:   json.RawMessage(`{}`),
	})
	if !errors.As(err, &appErr) || appErr.Kind != apperr.KindInvalidParams {
		t.Fatalf("invalid err = %v, want KindInvalidParams", err)
	}

	// 5. 书籍不存在或无权访问 -> KindReadingBookNotFound
	shelfDom.err = domainbook.ErrBookNotFound
	_, err = svc.GetMindmap(withMindmapSession("u1"), GetBookMindmapRequest{BookID: "bk_missing"})
	if !errors.As(err, &appErr) || appErr.Kind != apperr.KindReadingBookNotFound {
		t.Fatalf("missing book err = %v, want KindReadingBookNotFound", err)
	}
}
