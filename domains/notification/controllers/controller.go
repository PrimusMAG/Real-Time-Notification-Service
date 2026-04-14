package controllers

import (
	"encoding/json"
	"net/http"
	"time"

	errs "notification-service/core/errors"
	"notification-service/core/middleware"
	"notification-service/domains/notification/dtos"
	"notification-service/domains/notification/services"
	"notification-service/shared/pagination"
	"notification-service/shared/response"
)

type Controller struct {
	service *services.Service
}

func New(service *services.Service) *Controller {
	return &Controller{service: service}
}

func (c *Controller) Publish(w http.ResponseWriter, r *http.Request) {
	traceID := middleware.TraceID(r.Context())

	var req dtos.PublishRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		errs.BadRequest(w, "invalid request body", traceID)
		return
	}

	event, err := c.service.Publish(r.Context(), req, traceID)
	if err != nil {
		errs.BadRequest(w, err.Error(), traceID)
		return
	}
	response.JSON(w, http.StatusAccepted, response.Envelope{
		Success: true,
		Message: "published",
		Data:    event,
		TraceID: traceID,
	})
}

func (c *Controller) History(w http.ResponseWriter, r *http.Request) {
	traceID := middleware.TraceID(r.Context())
	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		userID = middleware.UserID(r.Context())
	}
	if userID == "" {
		errs.BadRequest(w, "user_id is required", traceID)
		return
	}
	page, limit, offset := pagination.Parse(r.URL.Query().Get("page"), r.URL.Query().Get("limit"))
	rows, err := c.service.History(r.Context(), userID, limit, offset)
	if err != nil {
		errs.Internal(w, traceID)
		return
	}

	data := make([]dtos.HistoryResponse, 0, len(rows))
	for _, row := range rows {
		createdAt := row.CreatedAt.Format(time.RFC3339)
		if row.SentAt != nil {
			createdAt = row.SentAt.Format(time.RFC3339)
		}
		data = append(data, dtos.HistoryResponse{
			MessageID: row.MessageID,
			UserID:    row.UserID,
			Channel:   row.Channel,
			Title:     row.Title,
			Body:      row.Body,
			State:     row.State,
			CreatedAt: createdAt,
		})
	}

	response.JSON(w, http.StatusOK, response.Envelope{
		Success: true,
		Data: map[string]interface{}{
			"items": data,
			"page":  page,
			"limit": limit,
		},
		TraceID: traceID,
	})
}
