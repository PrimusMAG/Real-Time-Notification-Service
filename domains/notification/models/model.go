package models

import "time"

type Notification struct {
	ID        string
	MessageID string
	UserID    string
	Channel   string
	Title     string
	Body      string
	CreatedAt time.Time
}

type Delivery struct {
	NotificationID string
	MessageID      string
	UserID         string
	Channel        string
	Title          string
	Body           string
	State          string
	SentAt         *time.Time
	DeliveredAt    *time.Time
	CreatedAt      time.Time
}
