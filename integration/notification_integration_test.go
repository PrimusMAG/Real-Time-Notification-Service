//go:build integration
// +build integration

package integration

import (
	"context"
	"database/sql"
	"runtime"
	"testing"
	"time"

	"notification-service/domains/notification/models"
	"notification-service/domains/notification/repositories"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/redis/go-redis/v9"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	tcredis "github.com/testcontainers/testcontainers-go/modules/redis"
)

func TestRepository_SaveAndHistory(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("integration test requires Linux Docker runtime")
	}
	ctx := context.Background()

	pg, err := tcpostgres.Run(ctx,
		"postgres:16-alpine",
		tcpostgres.WithDatabase("notifications"),
		tcpostgres.WithUsername("postgres"),
		tcpostgres.WithPassword("postgres"),
	)
	if err != nil {
		t.Fatalf("start postgres: %v", err)
	}
	defer pg.Terminate(ctx)

	redisC, err := tcredis.Run(ctx, "redis:7-alpine")
	if err != nil {
		t.Fatalf("start redis: %v", err)
	}
	defer redisC.Terminate(ctx)

	pgDSN, err := pg.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatalf("postgres dsn: %v", err)
	}
	db, err := sql.Open("pgx", pgDSN)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()

	if err := migrateForTest(ctx, db); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	redisAddr, err := redisC.ConnectionString(ctx)
	if err != nil {
		t.Fatalf("redis addr: %v", err)
	}
	rdb := redis.NewClient(&redis.Options{Addr: redisAddr})
	defer rdb.Close()

	repo := repositories.New(db, rdb)
	messageID := "e6b5f130-8f0d-4c0c-bcd2-b8f8f271ab35"

	ok, err := repo.AcquireMessageLock(ctx, messageID, time.Minute)
	if err != nil || !ok {
		t.Fatalf("acquire lock: ok=%v err=%v", ok, err)
	}
	notificationID, err := repo.SaveNotification(ctx, models.Notification{
		MessageID: messageID,
		UserID:    "user123",
		Channel:   "orders",
		Title:     "test",
		Body:      "body",
	})
	if err != nil {
		t.Fatalf("save notification: %v", err)
	}
	if err := repo.SaveDeliverySent(ctx, notificationID, messageID, "user123", "orders"); err != nil {
		t.Fatalf("save sent: %v", err)
	}
	if err := repo.MarkDelivered(ctx, messageID, "user123"); err != nil {
		t.Fatalf("mark delivered: %v", err)
	}

	history, err := repo.GetHistory(ctx, "user123", 10, 0)
	if err != nil {
		t.Fatalf("history: %v", err)
	}
	if len(history) != 1 {
		t.Fatalf("expected 1 history, got %d", len(history))
	}
	if history[0].State != "delivered" {
		t.Fatalf("expected delivered, got %s", history[0].State)
	}
}

func migrateForTest(ctx context.Context, db *sql.DB) error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS notifications (
			id UUID PRIMARY KEY,
			message_id UUID NOT NULL UNIQUE,
			user_id VARCHAR(64) NOT NULL,
			channel VARCHAR(64) NOT NULL,
			title VARCHAR(200) NOT NULL,
			body TEXT NOT NULL,
			created_at TIMESTAMP NOT NULL DEFAULT NOW(),
			deleted_at TIMESTAMP NULL
		)`,
		`CREATE TABLE IF NOT EXISTS deliveries (
			id UUID PRIMARY KEY,
			notification_id UUID NOT NULL REFERENCES notifications(id),
			message_id UUID NOT NULL,
			user_id VARCHAR(64) NOT NULL,
			channel VARCHAR(64) NOT NULL,
			state VARCHAR(32) NOT NULL,
			sent_at TIMESTAMP NULL,
			delivered_at TIMESTAMP NULL,
			created_at TIMESTAMP NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
			UNIQUE (message_id, user_id)
		)`,
		`CREATE TABLE IF NOT EXISTS failed_notifications (
			id UUID PRIMARY KEY,
			message_id UUID NOT NULL,
			user_id VARCHAR(64) NOT NULL,
			channel VARCHAR(64) NOT NULL,
			reason TEXT NOT NULL,
			retry_count INT NOT NULL DEFAULT 0,
			created_at TIMESTAMP NOT NULL DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS webhooks (
			id UUID PRIMARY KEY,
			url TEXT NOT NULL,
			secret TEXT NOT NULL,
			active BOOLEAN NOT NULL DEFAULT TRUE,
			created_at TIMESTAMP NOT NULL DEFAULT NOW(),
			deleted_at TIMESTAMP NULL
		)`,
	}
	for _, stmt := range stmts {
		if _, err := db.ExecContext(ctx, stmt); err != nil {
			return err
		}
	}
	return nil
}
