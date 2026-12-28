package event

import (
	"context"
	"time"
)

// Event 定义跨领域内部事件的统一契约。
type Event interface {
	Topic() string
	OccurredAt() time.Time
}

// Handler 定义单个事件订阅者的处理函数签名。
type Handler func(ctx context.Context, evt Event) error

// Publisher 定义领域事件发布端口（应用层仅依赖此接口，与底层总线实现解耦）。
type Publisher interface {
	Publish(ctx context.Context, events ...Event) error
}

// Subscriber 定义领域事件订阅注册端口（供启动装配期注册各域消费者）。
type Subscriber interface {
	Subscribe(topic string, handler Handler)
}
