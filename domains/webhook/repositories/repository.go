package repositories

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

type Repository struct {
	db  *sql.DB
	rdb *redis.Client
}

type Webhook struct {
	ID     string
	URL    string
	Secret string
}

func New(db *sql.DB, rdb *redis.Client) *Repository {
	return &Repository{db: db, rdb: rdb}
}

func (r *Repository) Register(ctx context.Context, url, secret string) (string, error) {
	id := uuid.NewString()
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO webhooks (id, url, secret, active, created_at) VALUES ($1,$2,$3,TRUE,NOW())`,
		id, url, secret,
	)
	return id, err
}

func (r *Repository) Remove(ctx context.Context, id string) error {
	_, err := r.db.ExecContext(ctx, `UPDATE webhooks SET active=FALSE, deleted_at=NOW() WHERE id=$1`, id)
	return err
}

func (r *Repository) ActiveWebhooks(ctx context.Context) ([]Webhook, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id,url,secret FROM webhooks WHERE active=TRUE AND deleted_at IS NULL`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var hooks []Webhook
	for rows.Next() {
		var h Webhook
		if err := rows.Scan(&h.ID, &h.URL, &h.Secret); err != nil {
			return nil, err
		}
		hooks = append(hooks, h)
	}
	return hooks, rows.Err()
}

func (r *Repository) AcquireIdempotency(ctx context.Context, key string, ttl time.Duration) (bool, error) {
	return r.rdb.SetNX(ctx, "idempotency:webhook:"+key, "1", ttl).Result()
}
