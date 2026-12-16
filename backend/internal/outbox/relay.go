// Package outbox доставляет сообщения из таблицы outbox в брокер (шаблон Transactional Outbox).
package outbox

import (
	"context"
	"log/slog"
	"time"
)

type Message struct {
	ID      int64
	Queue   string
	Type    string
	Payload []byte
}

// Store отдаёт пачку неотправленных сообщений, вызывает publish для каждого
// и помечает отправленными те, что прошли. Реализация — storage/postgres.
type Store interface {
	PublishPending(ctx context.Context, limit int, publish func(Message) error) (int, error)
}

// Publisher — брокер сообщений. Реализация — rabbitmq.Publisher.
type Publisher interface {
	Publish(ctx context.Context, queue, msgType string, body []byte) error
}

type Relay struct {
	store    Store
	pub      Publisher
	interval time.Duration
	batch    int
	log      *slog.Logger
}

func NewRelay(store Store, pub Publisher, interval time.Duration, log *slog.Logger) *Relay {
	return &Relay{store: store, pub: pub, interval: interval, batch: 50, log: log}
}

// Flush отправляет одну пачку. Доставка «хотя бы один раз»: если брокер принял сообщение,
// а пометка не сохранилась, оно уйдёт повторно — получатель обязан быть идемпотентным.
func (r *Relay) Flush(ctx context.Context) (int, error) {
	return r.store.PublishPending(ctx, r.batch, func(m Message) error {
		return r.pub.Publish(ctx, m.Queue, m.Type, m.Payload)
	})
}

// Run отправляет сообщения, пока не отменён ctx.
func (r *Relay) Run(ctx context.Context) {
	ticker := time.NewTicker(r.interval)
	defer ticker.Stop()
	for {
		if n, err := r.Flush(ctx); err != nil {
			r.log.Warn("outbox: не удалось отправить", "err", err, "sent", n)
		} else if n > 0 {
			r.log.Info("outbox: отправлено", "count", n)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
