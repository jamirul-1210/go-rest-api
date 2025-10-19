package app

import (
	"go-rest-api/internal/handlers"
	"go-rest-api/internal/middleware"
	"net/http"
)

func (a *App) routes() {
	a.mux.Handle("/health", middleware.Logging(http.HandlerFunc(handlers.HealthHandler)))
}
