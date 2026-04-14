package websocket

import (
	"encoding/json"
	"errors"
	"sync"
	"time"

	"notification-service/core/metrics"

	"go.uber.org/zap"
)

type OutboundMessage struct {
	Type      string      `json:"type"`
	MessageID string      `json:"message_id,omitempty"`
	Channel   string      `json:"channel,omitempty"`
	Payload   interface{} `json:"payload,omitempty"`
	ServerTS  string      `json:"server_ts,omitempty"`
}

type Manager struct {
	mu           sync.RWMutex
	maxPerUser   int
	userClients  map[string]map[*Client]struct{}
	deliveryAck  func(messageID, userID string) error
	deliverySent func(notificationID, messageID, userID, channel string) error
	logger       *zap.Logger
}

func NewManager(maxPerUser int, logger *zap.Logger) *Manager {
	return &Manager{
		maxPerUser:  maxPerUser,
		userClients: make(map[string]map[*Client]struct{}),
		logger:      logger,
	}
}

func (m *Manager) SetCallbacks(sent func(notificationID, messageID, userID, channel string) error, ack func(messageID, userID string) error) {
	m.deliverySent = sent
	m.deliveryAck = ack
}

func (m *Manager) Register(c *Client) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	group, ok := m.userClients[c.userID]
	if !ok {
		group = map[*Client]struct{}{}
		m.userClients[c.userID] = group
	}
	if len(group) >= m.maxPerUser {
		return errors.New("max websocket connections reached")
	}
	group[c] = struct{}{}
	metrics.WSActiveConnections.Inc()
	return nil
}

func (m *Manager) Unregister(c *Client) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if group, ok := m.userClients[c.userID]; ok {
		if _, exists := group[c]; exists {
			delete(group, c)
			close(c.send)
			metrics.WSActiveConnections.Dec()
		}
		if len(group) == 0 {
			delete(m.userClients, c.userID)
		}
	}
}

func (m *Manager) HandleSubscribe(c *Client, channel string) {
	m.mu.Lock()
	c.channels[channel] = struct{}{}
	m.mu.Unlock()
}

func (m *Manager) HandleUnsubscribe(c *Client, channel string) {
	m.mu.Lock()
	delete(c.channels, channel)
	m.mu.Unlock()
}

func (m *Manager) HandleACK(userID, messageID string) {
	if m.deliveryAck != nil {
		if err := m.deliveryAck(messageID, userID); err != nil {
			m.logger.Warn("ack_update_failed", zap.String("user_id", userID), zap.String("message_id", messageID), zap.Error(err))
		}
	}
}

func (m *Manager) Deliver(notificationID, messageID, userID, channel string, payload interface{}) int {
	m.mu.RLock()
	group := m.userClients[userID]
	m.mu.RUnlock()
	if len(group) == 0 {
		return 0
	}

	msg, _ := json.Marshal(OutboundMessage{
		Type:      "notification",
		MessageID: messageID,
		Channel:   channel,
		Payload:   payload,
		ServerTS:  time.Now().UTC().Format(time.RFC3339Nano),
	})
	delivered := 0
	for c := range group {
		if _, ok := c.channels[channel]; !ok {
			continue
		}
		select {
		case c.send <- msg:
			delivered++
		default:
		}
	}
	if delivered > 0 && m.deliverySent != nil {
		_ = m.deliverySent(notificationID, messageID, userID, channel)
	}
	return delivered
}

func (m *Manager) ShutdownBroadcast() {
	m.mu.RLock()
	defer m.mu.RUnlock()
	msg, _ := json.Marshal(OutboundMessage{
		Type:     "system",
		Payload:  map[string]string{"message": "server_closing"},
		ServerTS: time.Now().UTC().Format(time.RFC3339Nano),
	})
	for _, group := range m.userClients {
		for c := range group {
			select {
			case c.send <- msg:
			default:
			}
		}
	}
}
