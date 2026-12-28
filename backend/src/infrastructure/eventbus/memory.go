package eventbus

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"

	commonevent "github.com/shanglihong/wasteland/backend/src/common/event"
)

var (
	_ commonevent.Publisher  = (*MemoryBus)(nil)
	_ commonevent.Subscriber = (*MemoryBus)(nil)
)

// MemoryBus 提供并发安全的进程内同步事件总线，支持单订阅者故障隔离与最佳努力投递。
type MemoryBus struct {
	mu       sync.RWMutex
	handlers map[string][]commonevent.Handler
	logger   *slog.Logger
}

// NewMemoryBus 创建进程内内存事件总线实例。
func NewMemoryBus(logger *slog.Logger) *MemoryBus {
	if logger == nil {
		logger = slog.Default()
	}
	return &MemoryBus{
		handlers: make(map[string][]commonevent.Handler),
		logger:   logger,
	}
}

// Subscribe 为指定事件主题注册订阅处理函数。
func (b *MemoryBus) Subscribe(topic string, handler commonevent.Handler) {
	if b == nil || handler == nil {
		return
	}
	normalized := strings.TrimSpace(topic)
	if normalized == "" {
		return
	}
	b.mu.Lock()
	b.handlers[normalized] = append(b.handlers[normalized], handler)
	b.mu.Unlock()
}

// Publish 同步向所有订阅了对应主题的处理器投递事件；
// 单个订阅者失败仅记录告警并继续通知其余订阅者，最终返回聚合错误。
func (b *MemoryBus) Publish(ctx context.Context, events ...commonevent.Event) error {
	if b == nil || len(events) == 0 {
		return nil
	}
	if ctx == nil {
		ctx = context.Background()
	}

	var errs []error
	for _, evt := range events {
		if evt == nil {
			continue
		}
		topic := strings.TrimSpace(evt.Topic())
		if topic == "" {
			continue
		}

		b.mu.RLock()
		src := b.handlers[topic]
		snapshot := make([]commonevent.Handler, len(src))
		copy(snapshot, src)
		b.mu.RUnlock()

		for _, h := range snapshot {
			if err := h(ctx, evt); err != nil {
				b.logger.WarnContext(ctx, "event subscriber returned error",
					slog.String("topic", topic),
					slog.String("error", err.Error()),
				)
				errs = append(errs, err)
			}
		}
	}
	return errors.Join(errs...)
}
