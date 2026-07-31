package api

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/joaomqc/subsonic-mpv-api/internal/config"
	"github.com/joaomqc/subsonic-mpv-api/internal/metrics"
	"github.com/joaomqc/subsonic-mpv-api/internal/player"
)

type Handler struct {
	cfg     config.Config
	player  *player.PlayerState
	logger  *slog.Logger
	metrics *metrics.Metrics
}

func NewHandler(cfg config.Config, playerState *player.PlayerState, logger *slog.Logger, metricRegistry *metrics.Metrics) *Handler {
	return &Handler{cfg: cfg, player: playerState, logger: logger, metrics: metricRegistry}
}

func (h *Handler) Play(w http.ResponseWriter, r *http.Request) {
	h.metrics.RecordRequest()
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		SongID string `json:"song_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Error("failed to parse body", "error", err)
		h.metrics.RecordError()
		h.handleError(w, err, http.StatusBadRequest)
		return
	}

	if req.SongID == "" {
		h.metrics.RecordError()
		h.handleError(w, fmt.Errorf("song_id is required"), http.StatusBadRequest)
		return
	}

	if err := h.player.Play(req.SongID); err != nil {
		h.logger.Error("failed to play song", "error", err)
		h.metrics.RecordError()
		h.handleError(w, err, http.StatusInternalServerError)
		return
	}

	h.writeJSON(w, http.StatusOK, map[string]string{"status": "playing", "song_id": req.SongID})
}

func (h *Handler) Pause(w http.ResponseWriter, r *http.Request) {
	h.metrics.RecordRequest()
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if err := h.player.Pause(); err != nil {
		h.logger.Error("failed to pause", "error", err)
		h.metrics.RecordError()
		h.handleError(w, err, http.StatusServiceUnavailable)
		return
	}

	h.writeJSON(w, http.StatusOK, map[string]string{"status": "paused"})
}

func (h *Handler) Resume(w http.ResponseWriter, r *http.Request) {
	h.metrics.RecordRequest()
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if err := h.player.Resume(); err != nil {
		h.logger.Error("failed to resume", "error", err)
		h.metrics.RecordError()
		h.handleError(w, err, http.StatusServiceUnavailable)
		return
	}

	h.writeJSON(w, http.StatusOK, map[string]string{"status": "resumed"})
}

func (h *Handler) Stop(w http.ResponseWriter, r *http.Request) {
	h.metrics.RecordRequest()
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if err := h.player.Stop(); err != nil {
		h.logger.Error("failed to stop", "error", err)
		h.metrics.RecordError()
		h.handleError(w, err, http.StatusInternalServerError)
		return
	}

	h.writeJSON(w, http.StatusOK, map[string]string{"status": "stopped"})
}

func (h *Handler) Status(w http.ResponseWriter, r *http.Request) {
	h.metrics.RecordRequest()
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	status, err := h.player.Status()
	if err != nil {
		h.logger.Error("failed to get status", "error", err)
		h.metrics.RecordError()
		h.handleError(w, err, http.StatusInternalServerError)
		return
	}

	h.writeJSON(w, http.StatusOK, status)
}

func (h *Handler) SetProperty(w http.ResponseWriter, r *http.Request) {
	h.metrics.RecordRequest()
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Property string `json:"property"`
		Value    any    `json:"value"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Error("failed to parse body", "error", err)
		h.metrics.RecordError()
		h.handleError(w, err, http.StatusBadRequest)
		return
	}

	if err := h.player.Set(req.Property, req.Value); err != nil {
		h.logger.Error("failed to set property", "error", err)
		h.metrics.RecordError()
		h.handleError(w, err, http.StatusInternalServerError)
		return
	}

	h.writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) Healthz(w http.ResponseWriter, r *http.Request) {
	h.writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "subsonic-mpv-api"})
}

func (h *Handler) Readyz(w http.ResponseWriter, r *http.Request) {
	if err := h.player.Ready(); err != nil {
		h.logger.Warn("mpv not ready", "error", err)
		h.writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "not_ready", "error": err.Error()})
		return
	}

	h.writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}

func (h *Handler) writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func (h *Handler) handleError(w http.ResponseWriter, err error, status int) {
	h.writeJSON(w, status, map[string]string{"error": err.Error()})
}
