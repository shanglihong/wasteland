package eventbus

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	commonevent "github.com/shanglihong/wasteland/backend/src/common/event"
)

func TestMemoryBus_PublishDispatchesAndIsolatesErrors(t *testing.T) {
	t.Parallel()

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	bus := NewMemoryBus(logger)

	var called []string
	bus.Subscribe(commonevent.TopicUserWeReadCredentialChanged, func(_ context.Context, evt commonevent.Event) error {
		called = append(called, "first:"+evt.(commonevent.UserWeReadCredentialChanged).UserID)
		return errors.New("subscriber 1 failed")
	})
	bus.Subscribe(commonevent.TopicUserWeReadCredentialChanged, func(_ context.Context, evt commonevent.Event) error {
		called = append(called, "second:"+evt.(commonevent.UserWeReadCredentialChanged).UserID)
		return nil
	})

	evt := commonevent.UserWeReadCredentialChanged{
		UserID: "800001",
		Action: commonevent.WeReadCredentialActionBound,
		At:     time.Date(2026, 12, 28, 14, 0, 0, 0, time.UTC),
	}
	err := bus.Publish(context.Background(), evt)
	if err == nil {
		t.Fatal("expected aggregated error when first subscriber fails")
	}
	if len(called) != 2 || called[0] != "first:800001" || called[1] != "second:800001" {
		t.Fatalf("expected both subscribers invoked despite first failure, got %v", called)
	}
}
