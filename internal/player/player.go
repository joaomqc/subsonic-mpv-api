package player

import (
	"crypto/md5"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/dexterlb/mpvipc"
	"github.com/joaomqc/subsonic-mpv-api/internal/config"
)

type PlayerState struct {
	mu        sync.RWMutex
	mpv       *mpvipc.Connection
	cmd       *exec.Cmd
	isRunning bool
	ipcSocket string
	currentID string
	cfg       *config.Config
}

func New(cfg *config.Config) *PlayerState {
	return &PlayerState{cfg: cfg}
}

func (p *PlayerState) InitSocket() {
	tmpDir := os.TempDir()
	p.ipcSocket = filepath.Join(tmpDir, fmt.Sprintf("mpv-ipc-%d.sock", time.Now().UnixNano()))
}

func (p *PlayerState) Ready() error {
	if _, err := exec.LookPath("mpv"); err != nil {
		return fmt.Errorf("mpv executable not found: %w", err)
	}
	return nil
}

func (p *PlayerState) getStreamURL(songID string) (string, error) {
	if p.cfg == nil {
		return "", errors.New("player config not set")
	}

	var authString string
	if p.cfg.Salt != "" {
		authString = p.cfg.Password + p.cfg.Salt
	} else {
		authString = p.cfg.Password
	}
	hash := md5.Sum([]byte(authString))
	authToken := hex.EncodeToString(hash[:])

	params := url.Values{}
	params.Set("u", p.cfg.Username)
	params.Set("t", authToken)
	params.Set("v", "1.16.1")
	params.Set("c", "GoHttpApi")
	params.Set("f", "json")
	params.Set("id", songID)

	baseURL, err := url.Parse(p.cfg.BaseURL)
	if err != nil {
		return "", err
	}

	endpoint := "/rest/stream.view"
	if !strings.HasSuffix(baseURL.Path, "/") {
		baseURL.Path += "/"
	}
	baseURL.Path = strings.TrimSuffix(baseURL.Path, "/") + endpoint
	baseURL.RawQuery = params.Encode()

	return baseURL.String(), nil
}

func (p *PlayerState) Play(songID string) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.mpv != nil {
		p.Close()
	}

	streamURL, err := p.getStreamURL(songID)
	if err != nil {
		return fmt.Errorf("url gen: %w", err)
	}

	cmd := exec.Command("mpv",
		"--no-video",
		"--really-quiet",
		"--cache-secs=10",
		fmt.Sprintf("--input-ipc-server=%s", p.ipcSocket),
		streamURL)

	err = cmd.Start()
	if err != nil {
		return fmt.Errorf("failed to start mpv: %w", err)
	}

	if cmd.ProcessState != nil && cmd.ProcessState.Exited() {
		return fmt.Errorf("mpv exited early with code: %d", cmd.ProcessState.ExitCode())
	}

	p.cmd = cmd

	time.Sleep(time.Second)

	mpvConn := mpvipc.NewConnection(p.ipcSocket)
	err = mpvConn.Open()
	if err != nil {
		return fmt.Errorf("failed to init mpv: %w", err)
	}
	p.mpv = mpvConn

	p.isRunning = true
	p.currentID = songID
	log.Printf("Now playing: %s", songID)
	return nil
}

func (p *PlayerState) Pause() error {
	p.mu.RLock()
	defer p.mu.RUnlock()
	if !p.isRunning || p.mpv == nil {
		return fmt.Errorf("not running")
	}
	return p.mpv.Set("pause", true)
}

func (p *PlayerState) Resume() error {
	p.mu.RLock()
	defer p.mu.RUnlock()
	if !p.isRunning || p.mpv == nil {
		return fmt.Errorf("not running")
	}
	return p.mpv.Set("pause", false)
}

func (p *PlayerState) Stop() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.mpv != nil {
		p.Close()
	}
	p.isRunning = false
	p.currentID = ""
	if p.ipcSocket != "" {
		_ = os.Remove(p.ipcSocket)
	}
	log.Println("Playback stopped")
	return nil
}

func (p *PlayerState) Set(property string, value any) error {
	p.mu.RLock()
	defer p.mu.RUnlock()
	if !p.isRunning || p.mpv == nil {
		return fmt.Errorf("not running")
	}
	return p.mpv.Set(property, value)
}

func (p *PlayerState) Status() (map[string]interface{}, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()

	if !p.isRunning || p.mpv == nil {
		return nil, errors.New("mpv is not playing")
	}

	pause, err := p.mpv.Get("pause")
	if err != nil {
		return nil, fmt.Errorf("failed to get mpv property 'pause': %w", err)
	}
	pos, err := p.mpv.Get("time-pos")
	if err != nil {
		return nil, fmt.Errorf("failed to get mpv property 'time-pos': %w", err)
	}
	dur, err := p.mpv.Get("duration")
	if err != nil {
		return nil, fmt.Errorf("failed to get mpv property 'duration': %w", err)
	}
	vol, err := p.mpv.Get("volume")
	if err != nil {
		return nil, fmt.Errorf("failed to get mpv property 'volume': %w", err)
	}

	return map[string]any{
		"playing":  !(pause.(bool)),
		"song_id":  p.currentID,
		"position": pos,
		"duration": dur,
		"volume":   vol,
	}, nil
}

func (p *PlayerState) Close() {
	if p.mpv != nil {
		_, _ = p.mpv.Call("stop")
		p.mpv.Close()
		p.mpv = nil
	}
	if p.cmd != nil {
		if p.cmd.Process != nil {
			_ = p.cmd.Process.Kill()
		}
		p.cmd = nil
	}
	p.isRunning = false
	p.currentID = ""
}
