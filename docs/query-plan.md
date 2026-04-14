# History Query Plan

## Query
```sql
SELECT n.id, n.message_id, n.user_id, n.channel, d.state, d.sent_at, d.delivered_at
FROM notifications n
JOIN deliveries d ON d.notification_id = n.id
WHERE n.user_id = $1 AND n.deleted_at IS NULL
ORDER BY n.created_at DESC
LIMIT $2 OFFSET $3;
```

## Index Strategy
- `idx_notifications_user_created_active (user_id, created_at DESC) WHERE deleted_at IS NULL`
  - Speeds up user history lookup with sort.
- `idx_deliveries_user_message (user_id, message_id)`
  - Speeds up ACK update and delivery lookup.
- `idx_notifications_deleted_at (deleted_at)`
  - Supports retention clean-up scans.

## Validation Steps
1. Run `EXPLAIN (ANALYZE, BUFFERS)` for the query.
2. Confirm planner uses `idx_notifications_user_created_active`.
3. Ensure join to deliveries remains index-assisted.
4. If OFFSET is large, move to keyset pagination (`created_at < $cursor`).
