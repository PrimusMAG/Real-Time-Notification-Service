package errors

import (
	"net/http"

	"notification-service/shared/response"
)

func BadRequest(w http.ResponseWriter, msg, traceID string) {
	response.JSON(w, http.StatusBadRequest, response.Envelope{Success: false, Error: msg, TraceID: traceID})
}

func Unauthorized(w http.ResponseWriter, traceID string) {
	response.JSON(w, http.StatusUnauthorized, response.Envelope{Success: false, Error: "unauthorized", TraceID: traceID})
}

func TooManyRequests(w http.ResponseWriter, traceID string) {
	response.JSON(w, http.StatusTooManyRequests, response.Envelope{Success: false, Error: "rate limit exceeded", TraceID: traceID})
}

func Internal(w http.ResponseWriter, traceID string) {
	response.JSON(w, http.StatusInternalServerError, response.Envelope{Success: false, Error: "internal server error", TraceID: traceID})
}
