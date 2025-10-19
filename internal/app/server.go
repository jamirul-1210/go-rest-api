package app

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go-rest-api/internal/config"
	"go-rest-api/internal/logger"

	"github.com/rs/zerolog/log"
)

type App struct {
	cfg  *config.Config
	mux  *http.ServeMux
	http *http.Server
}

func New(cfg *config.Config) *App {
	mux := http.NewServeMux()
	app := &App{
		cfg: cfg,
		mux: mux,
		http: &http.Server{
			Addr:    ":" + fmt.Sprint(cfg.Port),
			Handler: mux,
		},
	}
	app.routes()
	return app
}

func (a *App) Run() {
	logger.Init(a.cfg.Env)
	log.Info().Msgf("Starting server on port %d", a.cfg.Port)

	go func() {
		if err := a.http.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal().Err(err).Msg("server failed")
		}
	}()

	// Graceful shutdown
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	log.Info().Msg("Shutting down gracefully...")
	if err := a.http.Shutdown(ctx); err != nil {
		log.Error().Err(err).Msg("graceful shutdown failed")
	}
	log.Info().Msg("Server stopped")
}
