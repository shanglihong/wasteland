package health

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	commonhealth "github.com/shanglihong/wasteland/backend/src/common/health"
)

type stubChecker struct {
	name string
	fn   func(ctx context.Context) error
}

func (s stubChecker) Name() string {
	return s.name
}

func (s stubChecker) Ping(ctx context.Context) error {
	return s.fn(ctx)
}

func discardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestCheckReadinessAllHealthy(t *testing.T) {
	svc := NewService(
		time.Second,
		discardLogger(),
		stubChecker{name: "mysql", fn: func(context.Context) error { return nil }},
		stubChecker{name: "redis", fn: func(context.Context) error { return nil }},
	)

	report := svc.CheckReadiness(context.Background())
	if !report.Healthy() {
		t.Fatalf("Healthy() = false, want true; report=%+v", report)
	}
	if len(report.Dependencies) != 2 {
		t.Fatalf("len(Dependencies) = %d, want 2", len(report.Dependencies))
	}
	if report.Dependencies[0].Name != "mysql" || report.Dependencies[1].Name != "redis" {
		t.Errorf("unexpected dependency order: %+v", report.Dependencies)
	}
}

func TestCheckReadinessPartialFailureSanitizesError(t *testing.T) {
	svc := NewService(
		time.Second,
		discardLogger(),
		stubChecker{name: "mysql", fn: func(context.Context) error { return nil }},
		stubChecker{name: "redis", fn: func(context.Context) error { return errors.New("dial tcp 10.0.0.1:6379: secret refused") }},
	)

	report := svc.CheckReadiness(context.Background())
	if report.Healthy() {
		t.Fatalf("Healthy() = true, want false; report=%+v", report)
	}
	if report.Status != commonhealth.StatusDown {
		t.Errorf("Status = %q, want %q", report.Status, commonhealth.StatusDown)
	}
	if report.Dependencies[1].Error != "unavailable" {
		t.Errorf("Error = %q, want unavailable", report.Dependencies[1].Error)
	}
}

func TestCheckReadinessTimeout(t *testing.T) {
	svc := NewService(
		30*time.Millisecond,
		discardLogger(),
		stubChecker{
			name: "mysql",
			fn: func(ctx context.Context) error {
				<-ctx.Done()
				return ctx.Err()
			},
		},
	)

	report := svc.CheckReadiness(context.Background())
	if report.Healthy() {
		t.Fatalf("Healthy() = true, want false")
	}
	if report.Dependencies[0].Error != "timeout" {
		t.Errorf("Error = %q, want timeout", report.Dependencies[0].Error)
	}
}

func TestCheckReadinessRecoversPanic(t *testing.T) {
	svc := NewService(
		time.Second,
		discardLogger(),
		stubChecker{name: "mysql", fn: func(context.Context) error { return nil }},
		stubChecker{
			name: "redis",
			fn: func(context.Context) error {
				panic("unexpected driver panic")
			},
		},
	)

	report := svc.CheckReadiness(context.Background())
	if report.Healthy() {
		t.Fatalf("Healthy() = true, want false; report=%+v", report)
	}
	if report.Dependencies[1].Status != commonhealth.StatusDown {
		t.Errorf("Status = %q, want %q", report.Dependencies[1].Status, commonhealth.StatusDown)
	}
	if report.Dependencies[1].Error != "unavailable" {
		t.Errorf("Error = %q, want unavailable", report.Dependencies[1].Error)
	}
}

type panickingNameChecker struct{}

func (panickingNameChecker) Name() string {
	panic("name panic")
}

func (panickingNameChecker) Ping(context.Context) error {
	return nil
}

func TestCheckReadinessRecoversNamePanic(t *testing.T) {
	svc := NewService(time.Second, discardLogger(), panickingNameChecker{})

	report := svc.CheckReadiness(context.Background())
	if report.Healthy() {
		t.Fatalf("Healthy() = true, want false; report=%+v", report)
	}
	if report.Dependencies[0].Name != "unknown" || report.Dependencies[0].Error != "unavailable" {
		t.Errorf("unexpected dependency status: %+v", report.Dependencies[0])
	}
}
