package main

import (
	"os"
	"os/signal"
	"syscall"

	"github.com/rs/zerolog/log"
	"github.com/scentra/scentra-server/internal/api"
	"github.com/scentra/scentra-server/internal/config"
	"github.com/scentra/scentra-server/internal/logger"
)

func main() {
	cfg := config.Load()

	logger.Setup(cfg.LogLevel, cfg.LogPretty)

	log.Info().
		Str("env", cfg.AppEnv).
		Str("version", cfg.AppVersion).
		Msg("Starting Scentra API")

	// Create and setup server
	server := api.NewServer(cfg)
	server.SetupRoutes()

	// Graceful shutdown
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
		<-sigChan

		log.Info().Msg("Shutting down server...")
		if err := server.App.Shutdown(); err != nil {
			log.Error().Err(err).Msg("Error during shutdown")
		}
	}()

	// Start server
	log.Info().Str("port", cfg.AppPort).Msg("Server listening")
	if err := server.Start(); err != nil {
		log.Fatal().Err(err).Msg("Failed to start server")
	}
}
