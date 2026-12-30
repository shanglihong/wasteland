package reading

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/shanglihong/wasteland/backend/src/common/apperr"
	commonauth "github.com/shanglihong/wasteland/backend/src/common/auth"
	domainbook "github.com/shanglihong/wasteland/backend/src/domain/reading/book"
	domainnote "github.com/shanglihong/wasteland/backend/src/domain/reading/note"
	domainuser "github.com/shanglihong/wasteland/backend/src/domain/user"
)

type stubNoteSyncUserDomain struct {
	users       map[string]*domainuser.User
	enabledIDs  []string
	configs     map[string]*domainuser.Config
	credentials []domainuser.Credential
}

func (s *stubNoteSyncUserDomain) GetByUserID(_ context.Context, id string) (*domainuser.User, error) {
	if u, ok := s.users[id]; ok {
		return u, nil
	}
	return nil, domainuser.ErrUserNotFound
}
func (s *stubNoteSyncUserDomain) GetActiveByUserID(_ context.Context, id string) (*domainuser.User, error) {
	if u, ok := s.users[id]; ok {
		return u, nil
	}
	return nil, domainuser.ErrUserNotFound
}
func (s *stubNoteSyncUserDomain) GetByIdentity(_ context.Context, _ commonauth.Provider, _ string) (*domainuser.User, error) {
	return nil, domainuser.ErrUserNotFound
}
func (s *stubNoteSyncUserDomain) CreateUser(_ context.Context, _ domainuser.CreateUserInput, _ time.Time) (*domainuser.User, error) {
	return nil, nil
}
func (s *stubNoteSyncUserDomain) IsCredentialCipherConfigured() bool { return true }
func (s *stubNoteSyncUserDomain) BindCredential(_ context.Context, _ string, _ domainuser.CredentialProvider, _ string, _ time.Time) (domainuser.Credential, error) {
	return domainuser.Credential{}, nil
}
func (s *stubNoteSyncUserDomain) UnbindCredential(_ context.Context, _ string, _ domainuser.CredentialProvider) error {
	return nil
}
func (s *stubNoteSyncUserDomain) ListActiveCredentialsByProvider(_ context.Context, _ domainuser.CredentialProvider) ([]domainuser.Credential, error) {
	return s.credentials, nil
}
func (s *stubNoteSyncUserDomain) SaveQuickLinks(_ context.Context, _ string, _ []domainuser.QuickLink, _ time.Time) ([]domainuser.QuickLink, error) {
	return nil, nil
}
func (s *stubNoteSyncUserDomain) ResetQuickLinks(_ context.Context, _ string, _ time.Time) error {
	return nil
}
func (s *stubNoteSyncUserDomain) SaveSearchEngines(_ context.Context, _ string, _ []domainuser.SearchEngine, _ time.Time) ([]domainuser.SearchEngine, error) {
	return nil, nil
}
func (s *stubNoteSyncUserDomain) ResetSearchEngines(_ context.Context, _ string, _ time.Time) error {
	return nil
}
func (s *stubNoteSyncUserDomain) GetUserConfig(_ context.Context, userID, configKey string) (*domainuser.Config, error) {
	if s.configs != nil {
		return s.configs[userID+":"+configKey], nil
	}
	return nil, nil
}
func (s *stubNoteSyncUserDomain) SaveUserConfig(_ context.Context, _, _ string, _ bool, _ json.RawMessage, _ time.Time) (*domainuser.Config, error) {
	return nil, nil
}
func (s *stubNoteSyncUserDomain) ListActiveUserIDsByEnabledConfig(_ context.Context, _ string) ([]string, error) {
	return s.enabledIDs, nil
}

type stubNoteSyncShelfDomain struct {
	domainbook.ShelfDomainService
	booksByID     map[string]*domainbook.ShelfBook
	readingByUser map[string][]domainbook.ShelfBook
}

func (s *stubNoteSyncShelfDomain) ListReadingBooksForProgress(_ context.Context, userID string, _ int) ([]domainbook.ShelfBook, error) {
	return s.readingByUser[userID], nil
}
func (s *stubNoteSyncShelfDomain) GetBook(_ context.Context, userID, bookID string) (*domainbook.ShelfBook, error) {
	b, ok := s.booksByID[userID+":"+bookID]
	if !ok {
		return nil, domainbook.ErrBookNotFound
	}
	return b, nil
}

type stubExternalFetcher struct {
	source domainnote.NoteSource
	fn     func(ctx context.Context, secret, sourceBookID string) ([]domainnote.RawExternalNote, error)
}

func (f *stubExternalFetcher) Source() domainnote.NoteSource { return f.source }
func (f *stubExternalFetcher) FetchBookNotes(ctx context.Context, secret, sourceBookID string) ([]domainnote.RawExternalNote, error) {
	return f.fn(ctx, secret, sourceBookID)
}

type stubNoteSyncDomain struct {
	res domainnote.NoteSyncResult
	err error
}

func (d *stubNoteSyncDomain) SyncBookNotes(_ context.Context, _, _, _ string, _ domainnote.NoteSource, _ []domainnote.RawExternalNote, now time.Time) (domainnote.NoteSyncResult, error) {
	r := d.res
	if r.SyncedAt.IsZero() {
		r.SyncedAt = now
	}
	return r, d.err
}
func (d *stubNoteSyncDomain) LatestSyncedNoteTime(_ context.Context, _, _ string, _ domainnote.NoteSource) (time.Time, error) {
	return time.Time{}, nil
}

func TestNoteSyncService_ManualSyncAndLock(t *testing.T) {
	userDom := &stubNoteSyncUserDomain{
		users: map[string]*domainuser.User{
			"u1": {
				UserID: "u1",
				Status: domainuser.StatusActive,
				Credentials: []domainuser.Credential{
					{UserID: "u1", Provider: domainuser.CredentialProviderWeRead, Secret: "wrk-secret-123"},
				},
			},
		},
	}
	shelfDom := &stubNoteSyncShelfDomain{
		booksByID: map[string]*domainbook.ShelfBook{
			"u1:bk1": {
				BookID:       "bk1",
				UserID:       "u1",
				Source:       domainbook.BookSourceWeRead,
				SourceBookID: "wr_100",
				ShelfStatus:  domainbook.BookStatusFinished, // 已完成书籍也允许手动同步
			},
		},
	}

	started := make(chan struct{})
	unblock := make(chan struct{})
	fetcher := &stubExternalFetcher{
		source: domainnote.NoteSourceWeReadSync,
		fn: func(_ context.Context, _, _ string) ([]domainnote.RawExternalNote, error) {
			select {
			case <-started:
			default:
				close(started)
			}
			<-unblock
			return []domainnote.RawExternalNote{{SourceRefID: "bookmark:1"}}, nil
		},
	}
	noteDom := &stubNoteSyncDomain{
		res: domainnote.NoteSyncResult{CreatedCount: 2, SkippedCount: 1, FolderCreatedCount: 1},
	}

	svc, err := NewNoteSyncService(userDom, shelfDom, noteDom, NoteSyncOptions{}, slog.New(slog.NewTextHandler(io.Discard, nil)), fetcher)
	if err != nil {
		t.Fatalf("NewNoteSyncService() error: %v", err)
	}

	ctx := withMindmapSession("u1")
	done := make(chan error, 1)
	go func() {
		resp, syncErr := svc.SyncBookNotes(ctx, SyncBookNotesRequest{BookID: "bk1"})
		if syncErr == nil && (resp.CreatedCount != 2 || resp.Source != "weread") {
			syncErr = errors.New("unexpected sync response")
		}
		done <- syncErr
	}()

	select {
	case <-started:
	case syncErr := <-done:
		t.Fatalf("first manual sync exited before fetcher started: %v", syncErr)
	}
	// 并发重入应返回 409 READING_NOTES_SYNC_IN_PROGRESS
	_, busyErr := svc.SyncBookNotes(ctx, SyncBookNotesRequest{BookID: "bk1"})
	if !apperr.IsKind(busyErr, apperr.KindReadingNotesSyncInProgress) {
		t.Fatalf("concurrent manual sync err = %v, want KindReadingNotesSyncInProgress", busyErr)
	}

	close(unblock)
	if err := <-done; err != nil {
		t.Fatalf("first manual sync failed: %v", err)
	}
}

func TestNoteSyncService_ScheduledSyncFilteringAndCircuitBreaker(t *testing.T) {
	userDom := &stubNoteSyncUserDomain{
		enabledIDs: []string{"u_ok", "u_invalid", "u_empty"},
		credentials: []domainuser.Credential{
			{UserID: "u_ok", Provider: domainuser.CredentialProviderWeRead, Secret: "wrk-ok"},
			{UserID: "u_invalid", Provider: domainuser.CredentialProviderWeRead, Secret: "wrk-bad"},
			{UserID: "u_empty", Provider: domainuser.CredentialProviderWeRead, Secret: "wrk-empty"},
			{UserID: "u_disabled", Provider: domainuser.CredentialProviderWeRead, Secret: "wrk-disabled"}, // 未开开关，应跳过
		},
	}
	shelfDom := &stubNoteSyncShelfDomain{
		readingByUser: map[string][]domainbook.ShelfBook{
			"u_ok":      {{BookID: "bk_ok", UserID: "u_ok", Source: domainbook.BookSourceWeRead, SourceBookID: "wr_1", ShelfStatus: domainbook.BookStatusReading}},
			"u_invalid": {{BookID: "bk_bad", UserID: "u_invalid", Source: domainbook.BookSourceWeRead, SourceBookID: "wr_2", ShelfStatus: domainbook.BookStatusReading}},
			"u_empty":   nil,
		},
	}
	fetcher := &stubExternalFetcher{
		source: domainnote.NoteSourceWeReadSync,
		fn: func(_ context.Context, secret, _ string) ([]domainnote.RawExternalNote, error) {
			if secret == "wrk-bad" {
				return nil, domainnote.ErrExternalNoteCredentialRejected
			}
			return []domainnote.RawExternalNote{{SourceRefID: "bookmark:1"}}, nil
		},
	}
	noteDom := &stubNoteSyncDomain{res: domainnote.NoteSyncResult{CreatedCount: 3}}

	svc, err := NewNoteSyncService(userDom, shelfDom, noteDom, NoteSyncOptions{UserConcurrency: 2, BookConcurrency: 2}, slog.New(slog.NewTextHandler(io.Discard, nil)), fetcher)
	if err != nil {
		t.Fatalf("NewNoteSyncService() error: %v", err)
	}

	resp, err := svc.ScheduledSyncNotes(context.Background(), ScheduledSyncNotesRequest{})
	if err != nil {
		t.Fatalf("ScheduledSyncNotes() error = %v", err)
	}
	if resp.TotalUsers != 3 || resp.SyncedUsers != 1 || resp.SkippedUsers != 1 || resp.KeyInvalidUsers != 1 || resp.TotalCreatedNotes != 3 {
		t.Fatalf("ScheduledSyncNotes() resp = %+v, want total=3 synced=1 skipped=1 keyInvalid=1 created=3", resp)
	}
}

func TestNoteSyncService_ScheduledSyncSingleUserRespectsSwitch(t *testing.T) {
	userDom := &stubNoteSyncUserDomain{
		users: map[string]*domainuser.User{
			"u_off": {
				UserID:      "u_off",
				Credentials: []domainuser.Credential{{UserID: "u_off", Provider: domainuser.CredentialProviderWeRead, Secret: "wrk-off"}},
			},
			"u_on": {
				UserID:      "u_on",
				Credentials: []domainuser.Credential{{UserID: "u_on", Provider: domainuser.CredentialProviderWeRead, Secret: "wrk-on"}},
			},
		},
		configs: map[string]*domainuser.Config{
			"u_off:" + configKeyWeReadImport: {UserID: "u_off", ConfigKey: configKeyWeReadImport, Enabled: false},
			"u_on:" + configKeyWeReadImport:  {UserID: "u_on", ConfigKey: configKeyWeReadImport, Enabled: true},
		},
	}
	shelfDom := &stubNoteSyncShelfDomain{
		readingByUser: map[string][]domainbook.ShelfBook{
			"u_off": {{BookID: "bk_1", UserID: "u_off", Source: domainbook.BookSourceWeRead, SourceBookID: "wr_1", ShelfStatus: domainbook.BookStatusReading}},
			"u_on":  {{BookID: "bk_2", UserID: "u_on", Source: domainbook.BookSourceWeRead, SourceBookID: "wr_2", ShelfStatus: domainbook.BookStatusReading}},
		},
	}
	fetched := 0
	fetcher := &stubExternalFetcher{
		source: domainnote.NoteSourceWeReadSync,
		fn: func(_ context.Context, _, _ string) ([]domainnote.RawExternalNote, error) {
			fetched++
			return []domainnote.RawExternalNote{{SourceRefID: "bookmark:1"}}, nil
		},
	}
	noteDom := &stubNoteSyncDomain{res: domainnote.NoteSyncResult{CreatedCount: 2}}

	svc, err := NewNoteSyncService(userDom, shelfDom, noteDom, NoteSyncOptions{}, slog.New(slog.NewTextHandler(io.Discard, nil)), fetcher)
	if err != nil {
		t.Fatalf("NewNoteSyncService() error: %v", err)
	}

	// 关闭开关的用户定向触发应跳过且不请求上游
	respOff, err := svc.ScheduledSyncNotes(context.Background(), ScheduledSyncNotesRequest{UserID: "u_off"})
	if err != nil {
		t.Fatalf("ScheduledSyncNotes(u_off) error = %v", err)
	}
	if respOff.TotalUsers != 1 || respOff.SkippedUsers != 1 || respOff.SyncedUsers != 0 || fetched != 0 {
		t.Fatalf("ScheduledSyncNotes(u_off) = (%+v, fetched=%d), want skipped=1 fetched=0", respOff, fetched)
	}

	// 开启开关的用户定向触发正常同步
	respOn, err := svc.ScheduledSyncNotes(context.Background(), ScheduledSyncNotesRequest{UserID: "u_on"})
	if err != nil {
		t.Fatalf("ScheduledSyncNotes(u_on) error = %v", err)
	}
	if respOn.TotalUsers != 1 || respOn.SyncedUsers != 1 || respOn.TotalCreatedNotes != 2 || fetched != 1 {
		t.Fatalf("ScheduledSyncNotes(u_on) = (%+v, fetched=%d), want synced=1 created=2 fetched=1", respOn, fetched)
	}
}
