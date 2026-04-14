package services

import (
	"context"
	"errors"
	"strings"
	"time"

	"notification-service/domains/notification/dtos"
	"notification-service/domains/notification/models"
	"notification-service/domains/notification/repositories"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
)

type Service struct {
	repo      *repositories.Repository
	validator *validator.Validate
}

type PublishedEvent struct {
	NotificationID string `json:"notification_id"`
	MessageID      string `json:"message_id"`
	UserID         string `json:"user_id"`
	Channel        string `json:"channel"`
	Title          string `json:"title"`
	Body           string `json:"body"`
	TraceID        string `json:"trace_id"`
}

func New(repo *repositories.Repository) *Service {
	return &Service{repo: repo, validator: validator.New()}
}

func (s *Service) Publish(ctx context.Context, req dtos.PublishRequest, traceID string) (*PublishedEvent, error) {
	req.UserID = strings.TrimSpace(req.UserID)
	req.Channel = strings.TrimSpace(req.Channel)
	req.Title = strings.TrimSpace(req.Title)
	req.Body = strings.TrimSpace(req.Body)
	if err := s.validator.Struct(req); err != nil {
		return nil, err
	}
	if len(req.Body) > 65536 {
		return nil, errors.New("payload too large")
	}

	msgID := req.MessageID
	if msgID == "" {
		msgID = uuid.NewString()
	}
	if _, err := uuid.Parse(msgID); err != nil {
		return nil, errors.New("invalid message_id")
	}
	ok, err := s.repo.AcquireMessageLock(ctx, msgID, 10*time.Minute)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errors.New("duplicate message_id")
	}

	model := models.Notification{
		MessageID: msgID,
		UserID:    req.UserID,
		Channel:   req.Channel,
		Title:     req.Title,
		Body:      req.Body,
	}
	notificationID, err := s.repo.SaveNotification(ctx, model)
	if err != nil {
		return nil, err
	}

	event := &PublishedEvent{
		NotificationID: notificationID,
		MessageID:      msgID,
		UserID:         req.UserID,
		Channel:        req.Channel,
		Title:          req.Title,
		Body:           req.Body,
		TraceID:        traceID,
	}
	if err := s.repo.PublishToBroker(ctx, req.Channel, event); err != nil {
		return nil, err
	}
	return event, nil
}

func (s *Service) MarkDelivered(ctx context.Context, messageID, userID string) error {
	return s.repo.MarkDelivered(ctx, messageID, userID)
}

func (s *Service) SaveSent(ctx context.Context, notificationID, messageID, userID, channel string) error {
	return s.repo.SaveDeliverySent(ctx, notificationID, messageID, userID, channel)
}

func (s *Service) History(ctx context.Context, userID string, limit, offset int) ([]models.Delivery, error) {
	return s.repo.GetHistory(ctx, userID, limit, offset)
}

func (s *Service) PushDLQ(ctx context.Context, payload interface{}) error {
	return s.repo.PushDLQ(ctx, payload)
}

func (s *Service) SaveFailed(ctx context.Context, messageID, userID, channel, reason string, retryCount int) error {
	return s.repo.SaveFailed(ctx, messageID, userID, channel, reason, retryCount)
}
