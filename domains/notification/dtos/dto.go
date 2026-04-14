package dtos

type PublishRequest struct {
	MessageID string `json:"message_id" validate:"omitempty,uuid4"`
	UserID    string `json:"user_id" validate:"required,max=64,alphanum"`
	Channel   string `json:"channel" validate:"required,max=64,alphanum"`
	Title     string `json:"title" validate:"required,max=200"`
	Body      string `json:"body" validate:"required,max=2000"`
}

type HistoryResponse struct {
	MessageID string `json:"message_id"`
	UserID    string `json:"user_id"`
	Channel   string `json:"channel"`
	Title     string `json:"title"`
	Body      string `json:"body"`
	State     string `json:"state"`
	CreatedAt string `json:"created_at"`
}
