# Notification Service Runbook

## SLO Targets
- Concurrent WS connection target: 10,000
- Publish-to-delivery p95 latency: <= 150ms
- Reconnect storm target: 2,000 reconnects/minute with no crash

## Incident Handling
1. Check `/health` for DB/Redis status.
2. Check `/metrics`:
   - `ws_active_connections`
   - `notification_published_total`
   - `notification_delivery_latency_seconds`
   - `dlq_messages_total`
3. Inspect logs for `trace_id` and event names:
   - `ws_connected`, `ws_disconnected`
   - `notification_published`
   - `dlq_final_failed`
   - `ack_update_failed`

## DLQ Spike
1. If `dlq_messages_total` increases rapidly, inspect Redis key `dlq:notifications`.
2. Validate websocket fanout path and user subscriptions.
3. Check offline-user ratio and Redis consumer lag.
4. If retries keep failing, review `failed_notifications` table.

## Redis Down
1. Health endpoint should show `redis=down`.
2. Block publish endpoint with fail-fast mode (503) if needed.
3. Recover Redis and restart worker consumers.
4. Verify `PSubscribe` is reconnected and DLQ queue drains.

## DB Slow Query
1. Run `EXPLAIN ANALYZE` on history query:
```sql
EXPLAIN ANALYZE
SELECT n.id, n.message_id, n.user_id, n.channel, d.state, d.sent_at, d.delivered_at
FROM notifications n
JOIN deliveries d ON d.notification_id = n.id
WHERE n.user_id = $1 AND n.deleted_at IS NULL
ORDER BY n.created_at DESC
LIMIT $2 OFFSET $3;
```
2. Ensure index `idx_notifications_user_created_active` is used.
3. Reindex and vacuum if bloat is high.
4. Tune pagination limit or move to keyset pagination if needed.
