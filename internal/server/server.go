package server

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joaomqc/subsonic-mpv-api/internal/api"
	"github.com/joaomqc/subsonic-mpv-api/internal/config"
	"github.com/joaomqc/subsonic-mpv-api/internal/metrics"
	"github.com/joaomqc/subsonic-mpv-api/internal/player"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type Server struct {
	cfg        config.Config
	player     *player.PlayerState
	logger     *slog.Logger
	metrics    *metrics.Metrics
	registry   *prometheus.Registry
	httpServer *http.Server
}

func New(cfg config.Config, playerState *player.PlayerState, logger *slog.Logger, metricRegistry *metrics.Metrics, reg *prometheus.Registry) *http.Server {
	return &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           NewHandler(cfg, playerState, logger, metricRegistry, reg),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
}

func Run(server *http.Server, logger *slog.Logger, playerState *player.PlayerState) {
	go func() {
		logger.Info("starting server", "port", server.Addr)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server exited", "error", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	logger.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown failed", "error", err)
	}

	if err := playerState.Stop(); err != nil {
		logger.Warn("failed to stop player during shutdown", "error", err)
	}
}

func NewHandler(cfg config.Config, playerState *player.PlayerState, logger *slog.Logger, metricRegistry *metrics.Metrics, reg *prometheus.Registry) http.Handler {
	handler := api.NewHandler(cfg, playerState, logger, metricRegistry)
	mux := http.NewServeMux()
	mux.HandleFunc("/api/play", handler.Play)
	mux.HandleFunc("/api/pause", handler.Pause)
	mux.HandleFunc("/api/resume", handler.Resume)
	mux.HandleFunc("/api/stop", handler.Stop)
	mux.HandleFunc("/api/status", handler.Status)
	mux.HandleFunc("/api/set", handler.SetProperty)
	mux.HandleFunc("/healthz", handler.Healthz)
	mux.HandleFunc("/readyz", handler.Readyz)
	mux.Handle("/metrics", promhttp.HandlerFor(reg, promhttp.HandlerOpts{}))

	return wrap(logger, cfg, mux)
}

func wrap(logger *slog.Logger, cfg config.Config, next http.Handler) http.Handler {
	return recoveryMiddleware(logger)(
		loggingMiddleware(logger)(
			timeoutMiddleware(
				authMiddleware(cfg)(next),
			),
		),
	)
}

func recoveryMiddleware(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if rec := recover(); rec != nil {
					logger.Error("panic recovered", "error", rec)
					http.Error(w, "internal server error", http.StatusInternalServerError)
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}

func loggingMiddleware(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			statusRecorder := &statusRecorder{ResponseWriter: w, statusCode: http.StatusOK}
			next.ServeHTTP(statusRecorder, r)
			logger.Info("request", "method", r.Method, "path", r.URL.Path, "status", statusRecorder.statusCode, "duration_ms", time.Since(start).Milliseconds())
		})
	}
}

type statusRecorder struct {
	http.ResponseWriter
	statusCode int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.statusCode = code
	r.ResponseWriter.WriteHeader(code)
}

func timeoutMiddleware(next http.Handler) http.Handler {
	return http.TimeoutHandler(next, 10*time.Second, "request timed out")
}

func authMiddleware(cfg config.Config) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if cfg.APIKey == "" || isPublicRoute(r.URL.Path) {
				next.ServeHTTP(w, r)
				return
			}
			if r.Header.Get("X-API-Key") != cfg.APIKey {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func isPublicRoute(path string) bool {
	switch path {
	case "/healthz", "/readyz", "/metrics":
		return true
	default:
		return false
	}
}
