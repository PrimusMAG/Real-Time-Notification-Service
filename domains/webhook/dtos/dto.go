package dtos

type RegisterRequest struct {
	URL    string `json:"url" validate:"required,url"`
	Secret string `json:"secret" validate:"required,min=16,max=128"`
}

type InboundPublishRequest struct {
	UserID  string `json:"user_id" validate:"required,max=64,alphanum"`
	Channel string `json:"channel" validate:"required,max=64,alphanum"`
	Title   string `json:"title" validate:"required,max=200"`
	Body    string `json:"body" validate:"required,max=2000"`
}
