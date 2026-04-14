package websocket

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"notification-service/domains/auth"

	gws "github.com/gorilla/websocket"
	"go.uber.org/zap"
)

type Handler struct {
	authSvc           *auth.Service
	manager           *Manager
	maxPayloadBytes   int64
	connectionLimiter func(userID string) bool
	logger            *zap.Logger
}

type inboundMessage struct {
	Type      string `json:"type"`
	Channel   string `json:"channel,omitempty"`
	MessageID string `json:"message_id,omitempty"`
}

func NewHandler(authSvc *auth.Service, manager *Manager, maxPayloadBytes int64, logger *zap.Logger) *Handler {
	return &Handler{
		authSvc:         authSvc,
		manager:         manager,
		maxPayloadBytes: maxPayloadBytes,
		logger:          logger,
	}
}

var upgrader = gws.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

func (h *Handler) ServeWS(w http.ResponseWriter, r *http.Request) {
	token := r.URL.Query().Get("token")
	if token == "" {
		token = bearerToken(r.Header.Get("Authorization"))
	}
	claims, err := h.authSvc.ValidateToken(token)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	conn.SetReadLimit(h.maxPayloadBytes)
	client := newClient(claims.UserID, conn)
	if err := h.manager.Register(client); err != nil {
		_ = conn.WriteMessage(gws.CloseMessage, gws.FormatCloseMessage(gws.ClosePolicyViolation, err.Error()))
		_ = conn.Close()
		return
	}
	h.logger.Info("ws_connected", zap.String("user_id", claims.UserID))

	go h.writePump(client)
	h.readPump(client)
}

func (h *Handler) readPump(c *Client) {
	defer func() {
		h.manager.Unregister(c)
		_ = c.conn.Close()
		h.logger.Info("ws_disconnected", zap.String("user_id", c.userID))
	}()
	c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		_, message, err := c.conn.ReadMessage()
		if err != nil {
			break
		}
		var req inboundMessage
		if err := json.Unmarshal(message, &req); err != nil {
			continue
		}
		switch req.Type {
		case "subscribe":
			ch := strings.TrimSpace(req.Channel)
			if ch != "" {
				h.manager.HandleSubscribe(c, ch)
			}
		case "unsubscribe":
			ch := strings.TrimSpace(req.Channel)
			if ch != "" {
				h.manager.HandleUnsubscribe(c, ch)
			}
		case "ack":
			if req.MessageID != "" {
				h.manager.HandleACK(c.userID, req.MessageID)
			}
		}
	}
}

func (h *Handler) writePump(c *Client) {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		_ = c.conn.Close()
	}()
	for {
		select {
		case msg, ok := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				_ = c.conn.WriteMessage(gws.CloseMessage, []byte{})
				return
			}
			if err := c.conn.WriteMessage(gws.TextMessage, msg); err != nil {
				return
			}
		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(gws.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

func bearerToken(header string) string {
	if header == "" {
		return ""
	}
	const prefix = "Bearer "
	if !strings.HasPrefix(header, prefix) {
		return ""
	}
	return strings.TrimSpace(strings.TrimPrefix(header, prefix))
}
