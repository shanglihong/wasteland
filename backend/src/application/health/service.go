package health

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	commonhealth "github.com/shanglihong/wasteland/backend/src/common/health"
)

const defaultCheckTimeout = 3 * time.Second

// Service 定义健康检查应用服务契约。
type Service interface {
	CheckReadiness(ctx context.Context) commonhealth.Report
}

type service struct {
	checkers []commonhealth.DependencyChecker
	timeout  time.Duration
	logger   *slog.Logger
}

// NewService 创建就绪健康检查应用服务，仅依赖通用的 DependencyChecker 契约。
func NewService(timeout time.Duration, logger *slog.Logger, checkers ...commonhealth.DependencyChecker) Service {
	if timeout <= 0 {
		timeout = defaultCheckTimeout
	}
	if logger == nil {
		logger = slog.Default()
	}

	filtered := make([]commonhealth.DependencyChecker, 0, len(checkers))
	for _, checker := range checkers {
		if checker != nil {
			filtered = append(filtered, checker)
		}
	}

	return &service{
		checkers: filtered,
		timeout:  timeout,
		logger:   logger,
	}
}

// CheckReadiness 并发探活所有已注册依赖，并汇总整体就绪状态。
func (s *service) CheckReadiness(ctx context.Context) commonhealth.Report {
	deps := make([]commonhealth.DependencyStatus, len(s.checkers))

	var wg sync.WaitGroup
	for i, checker := range s.checkers {
		wg.Add(1)
		go func(idx int, c commonhealth.DependencyChecker) {
			defer wg.Done()

			start := time.Now()
			name := "unknown"
			defer func() {
				if r := recover(); r != nil {
					s.logger.Error("dependency readiness check panicked",
						slog.String("dependency", name),
						slog.String("panic", fmt.Sprint(r)),
					)
					deps[idx] = commonhealth.DependencyStatus{
						Name:    name,
						Status:  commonhealth.StatusDown,
						Error:   "unavailable",
						Latency: time.Since(start).Round(time.Microsecond).String(),
					}
				}
			}()

			name = c.Name()

			checkCtx, cancel := context.WithTimeout(ctx, s.timeout)
			defer cancel()

			err := c.Ping(checkCtx)
			latency := time.Since(start).Round(time.Microsecond).String()

			if err != nil {
				s.logger.Warn("dependency readiness check failed",
					slog.String("dependency", name),
					slog.String("error", err.Error()),
				)
				deps[idx] = commonhealth.DependencyStatus{
					Name:    name,
					Status:  commonhealth.StatusDown,
					Error:   sanitizeError(err),
					Latency: latency,
				}
				return
			}

			deps[idx] = commonhealth.DependencyStatus{
				Name:    name,
				Status:  commonhealth.StatusOK,
				Latency: latency,
			}
		}(i, checker)
	}
	wg.Wait()

	overall := commonhealth.StatusOK
	for _, dep := range deps {
		if dep.Status != commonhealth.StatusOK {
			overall = commonhealth.StatusDown
			break
		}
	}

	return commonhealth.Report{
		Status:       overall,
		Dependencies: deps,
	}
}

func sanitizeError(err error) string {
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return "timeout"
	case errors.Is(err, context.Canceled):
		return "canceled"
	default:
		return "unavailable"
	}
}
