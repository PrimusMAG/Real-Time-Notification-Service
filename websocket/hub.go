package websocket

type Hub struct {
	manager *Manager
}

func NewHub(manager *Manager) *Hub {
	return &Hub{manager: manager}
}

func (h *Hub) Broadcast(notificationID, messageID, userID, channel string, payload interface{}) int {
	return h.manager.Deliver(notificationID, messageID, userID, channel, payload)
}
