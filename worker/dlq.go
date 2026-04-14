package worker

import (
	"context"
	"encoding/json"
	"time"

	notifsvc "notification-service/domains/notification/services"
	"notification-service/websocket"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

type DLQWorker struct {
	rdb    *redis.Client
	hub    *websocket.Hub
	notify *notifsvc.Service
	logger *zap.Logger
}

func NewDLQWorker(rdb *redis.Client, hub *websocket.Hub, notify *notifsvc.Service, logger *zap.Logger) *DLQWorker {
	return &DLQWorker{rdb: rdb, hub: hub, notify: notify, logger: logger}
}

func (w *DLQWorker) Start(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		default:
			item, err := w.rdb.BRPop(ctx, 2*time.Second, "dlq:notifications").Result()
			if err != nil || len(item) < 2 {
				continue
			}
			var event queueEvent
			if err := json.Unmarshal([]byte(item[1]), &event); err != nil {
				w.logger.Warn("dlq_unmarshal_failed", zap.Error(err))
				continue
			}
			delivered := w.hub.Broadcast(event.NotificationID, event.MessageID, event.UserID, event.Channel, map[string]string{
				"title": event.Title,
				"body":  event.Body,
			})
			if delivered > 0 {
				continue
			}
			event.RetryCount++
			if event.RetryCount >= 3 {
				_ = w.notify.SaveFailed(ctx, event.MessageID, event.UserID, event.Channel, "delivery_failed", event.RetryCount)
				w.logger.Error("dlq_final_failed",
					zap.String("message_id", event.MessageID),
					zap.String("user_id", event.UserID),
					zap.Int("retry_count", event.RetryCount),
				)
				continue
			}
			backoff := time.Duration(1<<event.RetryCount) * time.Second
			time.Sleep(backoff)
			if err := w.notify.PushDLQ(ctx, event); err != nil {
				w.logger.Error("dlq_requeue_failed", zap.Error(err))
			}
		}
	}
}
