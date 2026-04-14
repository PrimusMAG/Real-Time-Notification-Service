package worker

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"notification-service/core/metrics"
	notifsvc "notification-service/domains/notification/services"
	"notification-service/websocket"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

type Consumer struct {
	rdb    *redis.Client
	hub    *websocket.Hub
	notify *notifsvc.Service
	logger *zap.Logger
}

type queueEvent struct {
	NotificationID string `json:"notification_id"`
	MessageID      string `json:"message_id"`
	UserID         string `json:"user_id"`
	Channel        string `json:"channel"`
	Title          string `json:"title"`
	Body           string `json:"body"`
	TraceID        string `json:"trace_id"`
	RetryCount     int    `json:"retry_count,omitempty"`
}

func NewConsumer(rdb *redis.Client, hub *websocket.Hub, notify *notifsvc.Service, logger *zap.Logger) *Consumer {
	return &Consumer{rdb: rdb, hub: hub, notify: notify, logger: logger}
}

func (c *Consumer) Start(ctx context.Context) {
	pubsub := c.rdb.PSubscribe(ctx, "notifications:*")
	ch := pubsub.Channel()
	for {
		select {
		case <-ctx.Done():
			_ = pubsub.Close()
			return
		case msg := <-ch:
			if msg == nil {
				continue
			}
			var event queueEvent
			if err := json.Unmarshal([]byte(msg.Payload), &event); err != nil {
				c.logger.Warn("consume_unmarshal_failed", zap.Error(err))
				continue
			}
			start := time.Now()
			delivered := c.hub.Broadcast(event.NotificationID, event.MessageID, event.UserID, strings.TrimPrefix(msg.Channel, "notifications:"), map[string]string{
				"title": event.Title,
				"body":  event.Body,
			})
			metrics.NotificationPublishedTotal.Inc()
			metrics.NotificationDeliveryLatency.Observe(time.Since(start).Seconds())
			c.logger.Info("notification_published",
				zap.String("trace_id", event.TraceID),
				zap.String("channel", event.Channel),
				zap.String("recipient", event.UserID),
				zap.Int("recipients", delivered),
			)
			if delivered == 0 {
				event.RetryCount = 0
				if err := c.notify.PushDLQ(ctx, event); err != nil {
					c.logger.Error("dlq_push_failed", zap.Error(err))
				}
				metrics.DLQMessagesTotal.Inc()
			}
		}
	}
}
