package reading

import (
	"context"
	"errors"

	appreading "github.com/shanglihong/wasteland/backend/src/application/reading"
	commonevent "github.com/shanglihong/wasteland/backend/src/common/event"
)

// WeReadCredentialChangedConsumer 监听用户微信读书凭据变更事件，
// 严格通过阅读应用层服务失效对应用户的微信读书书架短缓存。
type WeReadCredentialChangedConsumer struct {
	shelfService appreading.ShelfService
}

// NewWeReadCredentialChangedConsumer 创建阅读域微信读书凭据变更事件消费者。
func NewWeReadCredentialChangedConsumer(shelfService appreading.ShelfService) (*WeReadCredentialChangedConsumer, error) {
	if shelfService == nil {
		return nil, errors.New("reading shelf application service must not be nil")
	}
	return &WeReadCredentialChangedConsumer{
		shelfService: shelfService,
	}, nil
}

// Register 向事件总线注册订阅关系。
func (c *WeReadCredentialChangedConsumer) Register(sub commonevent.Subscriber) {
	if c == nil || sub == nil {
		return
	}
	sub.Subscribe(commonevent.TopicUserWeReadCredentialChanged, c.handle)
}

func (c *WeReadCredentialChangedConsumer) handle(ctx context.Context, evt commonevent.Event) error {
	changed, ok := evt.(commonevent.UserWeReadCredentialChanged)
	if !ok || changed.UserID == "" {
		return nil
	}
	return c.shelfService.InvalidateUserWeReadShelf(ctx, changed.UserID)
}
