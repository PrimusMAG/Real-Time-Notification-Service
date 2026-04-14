# Real-Time Notification Service

Standalone notification service for any system integration with WebSocket real-time delivery, Redis Pub/Sub fanout, and PostgreSQL history.

## Core Stack
- Go
- gorilla/websocket
- Redis Pub/Sub
- PostgreSQL
- Docker

## Run
```bash
docker compose -f docker/docker-compose.yml up --build
```

## Main Endpoints
- `POST /api/v1/notifications/publish`
- `GET /api/v1/notifications/history`
- `POST /api/v1/webhooks/register`
- `DELETE /api/v1/webhooks/{id}`
- `POST /api/v1/webhooks/inbound` (HMAC + idempotency)
- `GET /health`
- `GET /metrics`
- `WS /ws?token={jwt}`

## Security
- JWT auth for REST and WS handshake
- HMAC signature for inbound/outbound webhook
- Idempotency key for inbound webhook and publish dedupe
- Rate limiting per IP
- Security headers + CORS whitelist

## Reliability
- ACK protocol (`ack` message from client) updates delivery state
- DLQ retry (3x exponential backoff), final failure stored in PostgreSQL
- Graceful shutdown with WS broadcast `server_closing`
- Soft delete and retention migration for history

## Load Test
- k6 scenario: `tests/load/k6-notification.js`
- Targets:
  - 1,000 concurrent WS
  - p95 delivery latency < 150ms
  - reconnect storm simulation

## Docs
- API spec: `docs/openapi.yaml`
- Runbook: `docs/runbook.md`
- Query plan: `docs/query-plan.md`
