package controllers

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"

	errs "notification-service/core/errors"
	"notification-service/core/middleware"
	notifdto "notification-service/domains/notification/dtos"
	notifsvc "notification-service/domains/notification/services"
	"notification-service/domains/webhook/dtos"
	"notification-service/domains/webhook/services"
	"notification-service/shared/response"
)

type Controller struct {
	service      *services.Service
	notify       *notifsvc.Service
	validate     *validator.Validate
	maxBodyBytes int64
}

func New(service *services.Service, notify *notifsvc.Service, maxBodyBytes int64) *Controller {
	return &Controller{
		service:      service,
		notify:       notify,
		validate:     validator.New(),
		maxBodyBytes: maxBodyBytes,
	}
}

func (c *Controller) Register(w http.ResponseWriter, r *http.Request) {
	traceID := middleware.TraceID(r.Context())
	var req dtos.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		errs.BadRequest(w, "invalid request body", traceID)
		return
	}
	if err := c.validate.Struct(req); err != nil {
		errs.BadRequest(w, "invalid payload", traceID)
		return
	}
	id, err := c.service.Register(r.Context(), req.URL, req.Secret)
	if err != nil {
		errs.BadRequest(w, err.Error(), traceID)
		return
	}
	response.JSON(w, http.StatusCreated, response.Envelope{Success: true, Data: map[string]string{"id": id}, TraceID: traceID})
}

func (c *Controller) Unregister(w http.ResponseWriter, r *http.Request) {
	traceID := middleware.TraceID(r.Context())
	id := chi.URLParam(r, "id")
	if id == "" {
		errs.BadRequest(w, "id is required", traceID)
		return
	}
	if err := c.service.Remove(r.Context(), id); err != nil {
		errs.Internal(w, traceID)
		return
	}
	response.JSON(w, http.StatusOK, response.Envelope{Success: true, Message: "deleted", TraceID: traceID})
}

func (c *Controller) Inbound(w http.ResponseWriter, r *http.Request) {
	traceID := middleware.TraceID(r.Context())
	idempotencyKey := strings.TrimSpace(r.Header.Get("X-Idempotency-Key"))
	signature := strings.TrimSpace(r.Header.Get("X-Signature"))
	if idempotencyKey == "" || signature == "" {
		errs.BadRequest(w, "missing idempotency key or signature", traceID)
		return
	}
	ok, err := c.service.AcquireIdempotency(r.Context(), idempotencyKey)
	if err != nil {
		errs.Internal(w, traceID)
		return
	}
	if !ok {
		errs.BadRequest(w, "duplicate idempotency key", traceID)
		return
	}

	body, err := io.ReadAll(io.LimitReader(r.Body, c.maxBodyBytes))
	if err != nil {
		errs.BadRequest(w, "invalid payload", traceID)
		return
	}
	if !c.service.VerifyInboundSignature(body, signature) {
		errs.Unauthorized(w, traceID)
		return
	}

	var req dtos.InboundPublishRequest
	if err := json.Unmarshal(body, &req); err != nil {
		errs.BadRequest(w, "invalid json", traceID)
		return
	}
	if err := c.validate.Struct(req); err != nil {
		errs.BadRequest(w, "invalid payload", traceID)
		return
	}

	_, err = c.notify.Publish(r.Context(), notifdto.PublishRequest{
		UserID:  req.UserID,
		Channel: req.Channel,
		Title:   req.Title,
		Body:    req.Body,
	}, traceID)
	if err != nil {
		errs.BadRequest(w, err.Error(), traceID)
		return
	}
	response.JSON(w, http.StatusAccepted, response.Envelope{Success: true, Message: "accepted", TraceID: traceID})
}
