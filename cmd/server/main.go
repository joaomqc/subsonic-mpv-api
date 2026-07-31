package main

import (
	"log"
	"log/slog"
	"os"

	"github.com/joaomqc/subsonic-mpv-api/internal/config"
	"github.com/joaomqc/subsonic-mpv-api/internal/metrics"
	"github.com/joaomqc/subsonic-mpv-api/internal/player"
	"github.com/joaomqc/subsonic-mpv-api/internal/server"
	"github.com/joho/godotenv"
	"github.com/prometheus/client_golang/prometheus"
)

func main() {
	_ = godotenv.Load()

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("invalid configuration: %v", err)
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	reg := prometheus.NewRegistry()
	playerState := player.New(&cfg)
	playerState.InitSocket()

	serverInstance := server.New(cfg, playerState, logger, metrics.New(reg), reg)
	server.Run(serverInstance, logger, playerState)
}
