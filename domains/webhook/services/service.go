package services

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"notification-service/domains/webhook/repositories"
)

type Service struct {
	repo          *repositories.Repository
	httpClient    *http.Client
	inboundSecret string
}

func New(repo *repositories.Repository, timeoutSec int, inboundSecret string) *Service {
	return &Service{
		repo:          repo,
		httpClient:    &http.Client{Timeout: time.Duration(timeoutSec) * time.Second},
		inboundSecret: inboundSecret,
	}
}

func (s *Service) Register(ctx context.Context, url, secret string) (string, error) {
	url = strings.TrimSpace(url)
	secret = strings.TrimSpace(secret)
	if url == "" || secret == "" {
		return "", errors.New("url and secret are required")
	}
	return s.repo.Register(ctx, url, secret)
}

func (s *Service) Remove(ctx context.Context, id string) error {
	return s.repo.Remove(ctx, id)
}

func (s *Service) VerifyInboundSignature(payload []byte, signature string) bool {
	expected := computeHMAC(payload, s.inboundSecret)
	return hmac.Equal([]byte(expected), []byte(signature))
}

func (s *Service) AcquireIdempotency(ctx context.Context, key string) (bool, error) {
	return s.repo.AcquireIdempotency(ctx, key, 24*time.Hour)
}

func (s *Service) Dispatch(ctx context.Context, payload interface{}, traceID string) error {
	hooks, err := s.repo.ActiveWebhooks(ctx)
	if err != nil {
		return err
	}
	b, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	for _, h := range hooks {
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, h.URL, bytes.NewBuffer(b))
		if err != nil {
			continue
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Trace-ID", traceID)
		req.Header.Set("X-Signature", computeHMAC(b, h.Secret))
		resp, err := s.httpClient.Do(req)
		if err != nil {
			continue
		}
		_ = resp.Body.Close()
	}
	return nil
}

func computeHMAC(payload []byte, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(payload)
	return hex.EncodeToString(mac.Sum(nil))
}
