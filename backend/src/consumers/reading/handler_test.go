package reading

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	appreading "github.com/shanglihong/wasteland/backend/src/application/reading"
	commonevent "github.com/shanglihong/wasteland/backend/src/common/event"
	infraeventbus "github.com/shanglihong/wasteland/backend/src/infrastructure/eventbus"
)

type stubShelfApp struct {
	invalidatedUserID string
	err               error
}

func (s *stubShelfApp) SearchWeReadBooks(_ context.Context, _ appreading.SearchWeReadBooksRequest) (appreading.SearchWeReadBooksResponse, error) {
	return appreading.SearchWeReadBooksResponse{}, nil
}
func (s *stubShelfApp) ListBooks(_ context.Context, _ appreading.ListShelfBooksRequest) (appreading.ListShelfBooksResponse, error) {
	return appreading.ListShelfBooksResponse{}, nil
}
func (s *stubShelfApp) AddBook(_ context.Context, _ appreading.AddShelfBookRequest) (appreading.ShelfBookDTO, error) {
	return appreading.ShelfBookDTO{}, nil
}
func (s *stubShelfApp) UpdateBookStatus(_ context.Context, _ appreading.UpdateShelfBookStatusRequest) (appreading.ShelfBookDTO, error) {
	return appreading.ShelfBookDTO{}, nil
}
func (s *stubShelfApp) ReplaceBookTags(_ context.Context, _ appreading.ReplaceShelfBookTagsRequest) (appreading.ShelfBookDTO, error) {
	return appreading.ShelfBookDTO{}, nil
}
func (s *stubShelfApp) DeleteBook(_ context.Context, _ appreading.DeleteShelfBookRequest) (appreading.DeleteShelfBookResponse, error) {
	return appreading.DeleteShelfBookResponse{}, nil
}
func (s *stubShelfApp) GetBook(_ context.Context, _ appreading.GetShelfBookRequest) (appreading.ShelfBookDetailDTO, error) {
	return appreading.ShelfBookDetailDTO{}, nil
}
func (s *stubShelfApp) UpdateBookGoal(_ context.Context, _ appreading.UpdateShelfBookGoalRequest) (appreading.ShelfBookDTO, error) {
	return appreading.ShelfBookDTO{}, nil
}
func (s *stubShelfApp) CreateConcept(_ context.Context, _ appreading.CreateBookConceptRequest) (appreading.BookConceptDTO, error) {
	return appreading.BookConceptDTO{}, nil
}
func (s *stubShelfApp) UpdateConcept(_ context.Context, _ appreading.UpdateBookConceptRequest) (appreading.BookConceptDTO, error) {
	return appreading.BookConceptDTO{}, nil
}
func (s *stubShelfApp) DeleteConcept(_ context.Context, _ appreading.DeleteBookConceptRequest) (appreading.DeleteBookConceptResponse, error) {
	return appreading.DeleteBookConceptResponse{}, nil
}
func (s *stubShelfApp) ListTags(_ context.Context, _ appreading.ListShelfTagsRequest) (appreading.ListShelfTagsResponse, error) {
	return appreading.ListShelfTagsResponse{}, nil
}
func (s *stubShelfApp) CreateTag(_ context.Context, _ appreading.CreateShelfTagRequest) (appreading.ShelfTagDTO, error) {
	return appreading.ShelfTagDTO{}, nil
}
func (s *stubShelfApp) RenameTag(_ context.Context, _ appreading.RenameShelfTagRequest) (appreading.ShelfTagDTO, error) {
	return appreading.ShelfTagDTO{}, nil
}
func (s *stubShelfApp) DeleteTag(_ context.Context, _ appreading.DeleteShelfTagRequest) (appreading.DeleteShelfTagResponse, error) {
	return appreading.DeleteShelfTagResponse{}, nil
}
func (s *stubShelfApp) GetConnectors(_ context.Context, _ appreading.GetReadingConnectorsRequest) (appreading.ReadingConnectorsResponse, error) {
	return appreading.ReadingConnectorsResponse{}, nil
}
func (s *stubShelfApp) UpdateWeReadImportConnector(_ context.Context, _ appreading.UpdateWeReadImportConnectorRequest) (appreading.ReadingConnectorsResponse, error) {
	return appreading.ReadingConnectorsResponse{}, nil
}
func (s *stubShelfApp) InvalidateUserWeReadShelf(_ context.Context, userID string) error {
	s.invalidatedUserID = userID
	return s.err
}

func TestWeReadCredentialChangedConsumer(t *testing.T) {
	t.Parallel()

	if _, err := NewWeReadCredentialChangedConsumer(nil); err == nil {
		t.Fatal("expected error for nil shelfService")
	}

	shelf := &stubShelfApp{}
	consumer, err := NewWeReadCredentialChangedConsumer(shelf)
	if err != nil {
		t.Fatalf("NewWeReadCredentialChangedConsumer() error: %v", err)
	}

	bus := infraeventbus.NewMemoryBus(slog.New(slog.NewTextHandler(io.Discard, nil)))
	consumer.Register(bus)

	evt := commonevent.UserWeReadCredentialChanged{
		UserID: "800001",
		Action: commonevent.WeReadCredentialActionUnbound,
		At:     time.Now().UTC(),
	}
	if err := bus.Publish(context.Background(), evt); err != nil {
		t.Fatalf("Publish() unexpected error: %v", err)
	}
	if shelf.invalidatedUserID != "800001" {
		t.Fatalf("expected shelf invalidated for 800001, got %q", shelf.invalidatedUserID)
	}

	shelf.err = errors.New("redis down")
	if err := bus.Publish(context.Background(), evt); err == nil {
		t.Fatal("expected error when InvalidateUserWeReadShelf fails")
	}
}
