package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	BaseURL  string
	Username string
	Password string
	Salt     string
	Port     string
}

var globalConfig Config

var player = &PlayerState{}

func initPlayer() {
	tmpDir := os.TempDir()
	socketPath := filepath.Join(tmpDir, fmt.Sprintf("mpv-ipc-%d.sock", time.Now().UnixNano()))
	player.ipcSocket = socketPath
}

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatalf("Failed to read .env file: %v", err)
	}

	// Load Config from Env Vars or Hardcoded defaults
	globalConfig = Config{
		BaseURL:  getEnv("SUBSONIC_URL", ""),
		Username: getEnv("SUBSONIC_USER", ""),
		Password: getEnv("SUBSONIC_PASS", ""),
		Salt:     getEnv("SUBSONIC_SALT", ""),
		Port:     getEnv("PORT", "5644"),
	}

	initPlayer()

	// Routes
	http.HandleFunc("/api/play", handlePlay)
	http.HandleFunc("/api/pause", handlePause)
	http.HandleFunc("/api/resume", handleResume)
	http.HandleFunc("/api/stop", handleStop)
	http.HandleFunc("/api/status", handleStatus)
	http.HandleFunc("/api/set", handleSetProperty)
	http.HandleFunc("/health", handleHealth)

	log.Printf("Starting Subsonic MPV API on port %s", globalConfig.Port)
	log.Printf("Config: %s / %s", globalConfig.BaseURL, globalConfig.Username)

	if err := http.ListenAndServe(":"+globalConfig.Port, nil); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

func handlePlay(w http.ResponseWriter, r *http.Request) {
	fmt.Println("play")
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		SongID string `json:"song_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Println("failed to parse body:", err)
		handleError(w, err, http.StatusBadRequest)
		return
	}

	if req.SongID == "" {
		handleError(w, fmt.Errorf("song_id is required"), http.StatusBadRequest)
		return
	}

	if err := player.Play(req.SongID); err != nil {
		log.Println("failed to play song:", err)
		handleError(w, err, http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "playing", "song_id": req.SongID})
}

func handlePause(w http.ResponseWriter, r *http.Request) {
	fmt.Println("pause")
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if err := player.Pause(); err != nil {
		log.Println("failed to pause:", err)
		handleError(w, err, http.StatusServiceUnavailable)
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "paused"})
}

func handleResume(w http.ResponseWriter, r *http.Request) {
	fmt.Println("resume")
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if err := player.Resume(); err != nil {
		log.Println("failed to resume:", err)
		handleError(w, err, http.StatusServiceUnavailable)
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "resumed"})
}

func handleStop(w http.ResponseWriter, r *http.Request) {
	fmt.Println("stop")
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if err := player.Stop(); err != nil {
		log.Println("failed to stop:", err)
		handleError(w, err, http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "stopped"})
}

func handleStatus(w http.ResponseWriter, r *http.Request) {
	fmt.Println("status")
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	status, err := player.Status()
	if err != nil {
		log.Println("failed to get status:", err)
		handleError(w, err, http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, status)
}

func handleSetProperty(w http.ResponseWriter, r *http.Request) {
	fmt.Println("set")
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Property string `json:"property"`
		Value    any    `json:"value"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Println("failed to parse body:", err)
		handleError(w, err, http.StatusBadRequest)
		return
	}

	err := player.Set(req.Property, req.Value)
	if err != nil {
		log.Println("failed to set property:", err)
		handleError(w, err, http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func handleError(w http.ResponseWriter, err error, status int) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
