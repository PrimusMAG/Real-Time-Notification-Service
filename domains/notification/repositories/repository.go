package repositories

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"notification-service/domains/notification/models"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

type Repository struct {
	db  *sql.DB
	rdb *redis.Client
}

func New(db *sql.DB, rdb *redis.Client) *Repository {
	return &Repository{db: db, rdb: rdb}
}

func (r *Repository) SaveNotification(ctx context.Context, n models.Notification) (string, error) {
	id := uuid.NewString()
	_, err := r.db.ExecContext(
		ctx,
		`INSERT INTO notifications (id, message_id, user_id, channel, title, body, created_at)
		 VALUES ($1,$2,$3,$4,$5,$6,NOW())`,
		id, n.MessageID, n.UserID, n.Channel, n.Title, n.Body,
	)
	if err != nil {
		return "", err
	}
	return id, nil
}

func (r *Repository) SaveDeliverySent(ctx context.Context, notificationID, messageID, userID, channel string) error {
	_, err := r.db.ExecContext(
		ctx,
		`INSERT INTO deliveries (id, notification_id, message_id, user_id, channel, state, sent_at, created_at)
		 VALUES ($1,$2,$3,$4,$5,'sent',NOW(),NOW())
		 ON CONFLICT (message_id, user_id) DO UPDATE SET state='sent', sent_at=NOW()`,
		uuid.NewString(), notificationID, messageID, userID, channel,
	)
	return err
}

func (r *Repository) MarkDelivered(ctx context.Context, messageID, userID string) error {
	res, err := r.db.ExecContext(
		ctx,
		`UPDATE deliveries
		 SET state='delivered', delivered_at=NOW(), updated_at=NOW()
		 WHERE message_id=$1 AND user_id=$2`,
		messageID, userID,
	)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return errors.New("delivery not found")
	}
	return nil
}

func (r *Repository) GetHistory(ctx context.Context, userID string, limit, offset int) ([]models.Delivery, error) {
	rows, err := r.db.QueryContext(
		ctx,
		`SELECT n.id, n.message_id, n.user_id, n.channel, n.title, n.body,
		        COALESCE(d.state, 'published') as state,
		        d.sent_at, d.delivered_at, n.created_at
		 FROM notifications n
		 LEFT JOIN deliveries d ON d.notification_id=n.id
		 WHERE n.user_id=$1 AND n.deleted_at IS NULL
		 ORDER BY n.created_at DESC
		 LIMIT $2 OFFSET $3`,
		userID, limit, offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []models.Delivery
	for rows.Next() {
		var d models.Delivery
		if err := rows.Scan(&d.NotificationID, &d.MessageID, &d.UserID, &d.Channel, &d.Title, &d.Body, &d.State, &d.SentAt, &d.DeliveredAt, &d.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

func (r *Repository) AcquireMessageLock(ctx context.Context, messageID string, ttl time.Duration) (bool, error) {
	key := "idempotency:publish:" + messageID
	return r.rdb.SetNX(ctx, key, "1", ttl).Result()
}

func (r *Repository) PublishToBroker(ctx context.Context, channel string, payload interface{}) error {
	b, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	return r.rdb.Publish(ctx, "notifications:"+channel, string(b)).Err()
}

func (r *Repository) PushDLQ(ctx context.Context, payload interface{}) error {
	b, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	return r.rdb.LPush(ctx, "dlq:notifications", string(b)).Err()
}

func (r *Repository) SaveFailed(ctx context.Context, messageID, userID, channel, reason string, retryCount int) error {
	_, err := r.db.ExecContext(
		ctx,
		`INSERT INTO failed_notifications (id, message_id, user_id, channel, reason, retry_count, created_at)
		 VALUES ($1,$2,$3,$4,$5,$6,NOW())`,
		uuid.NewString(), messageID, userID, channel, reason, retryCount,
	)
	return err
}
