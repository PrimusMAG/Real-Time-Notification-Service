package websocket

import (
	"time"

	"github.com/gorilla/websocket"
)

const (
	writeWait  = 10 * time.Second
	pongWait   = 60 * time.Second
	pingPeriod = (pongWait * 9) / 10
)

type Client struct {
	userID   string
	conn     *websocket.Conn
	send     chan []byte
	channels map[string]struct{}
}

func newClient(userID string, conn *websocket.Conn) *Client {
	return &Client{
		userID:   userID,
		conn:     conn,
		send:     make(chan []byte, 256),
		channels: map[string]struct{}{"default": {}},
	}
}
