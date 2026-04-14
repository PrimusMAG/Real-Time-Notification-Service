package routes

import (
	"github.com/go-chi/chi/v5"

	"notification-service/domains/webhook/controllers"
)

func Register(r chi.Router, c *controllers.Controller) {
	r.Post("/register", c.Register)
	r.Delete("/{id}", c.Unregister)
	r.Post("/inbound", c.Inbound)
}
