CREATE INDEX IF NOT EXISTS idx_notifications_user_created_active
ON notifications (user_id, created_at DESC)
WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_notifications_deleted_at
ON notifications (deleted_at);

CREATE INDEX IF NOT EXISTS idx_deliveries_user_message
ON deliveries (user_id, message_id);

CREATE INDEX IF NOT EXISTS idx_failed_notifications_created_at
ON failed_notifications (created_at DESC);

-- Soft-delete records older than 90 days.
UPDATE notifications
SET deleted_at = NOW()
WHERE deleted_at IS NULL
  AND created_at < NOW() - INTERVAL '90 day';

-- Hard-delete records older than 97 days (7-day soft-delete grace period).
DELETE FROM notifications
WHERE deleted_at IS NOT NULL
  AND deleted_at < NOW() - INTERVAL '7 day';
