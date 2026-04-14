package routes

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"notification-service/domains/notification/controllers"
)

func Register(r chi.Router, c *controllers.Controller) {
	r.Post("/publish", c.Publish)
	r.Get("/history", c.History)
	r.Method(http.MethodGet, "/healthz", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))
}
