package utils

import (
	"context"
	"net/http"

	"github.com/google/uuid"
)

type traceKey string

const TraceIDKey traceKey = "trace_id"

func GetOrCreateTraceID(r *http.Request) string {
	traceID := r.Header.Get("X-Trace-ID")
	if traceID == "" {
		traceID = uuid.NewString()
	}
	return traceID
}

func InjectTraceID(ctx context.Context, traceID string) context.Context {
	return context.WithValue(ctx, TraceIDKey, traceID)
}

func TraceIDFromContext(ctx context.Context) string {
	if v, ok := ctx.Value(TraceIDKey).(string); ok {
		return v
	}
	return ""
}
