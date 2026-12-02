// Package agent is the Ghost7X agent: it pairs with a panel, keeps the
// desired tunnels running and reports live health.
package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"ghost7x/internal/model"
	"ghost7x/internal/version"
)

// Config is the file written by `enroll` and read by `run`.
type Config struct {
	PanelURL string          `json:"panel_url"`
	Name     string          `json:"name"`
	Link     model.Transport `json:"link"`
	StateDir string          `json:"state_dir"`
	LogDir   string          `json:"log_dir"`
}

// State is the secret half, kept 0600 next to the config.
type State struct {
	ServerID string    `json:"server_id"`
	Secret   string    `json:"secret"`
	PanelURL string    `json:"panel_url"`
	Name     string    `json:"name"`
	Enrolled time.Time `json:"enrolled_at"`
	Version  string    `json:"version"`
}

// Default paths used by the installer.
const (
	DefaultConfig   = "/etc/ghost7x/agent.json"
	DefaultStateDir = "/var/lib/ghost7x"
	DefaultLogDir   = "/var/log/ghost7x"
)

// StatePath returns the state file path for a config.
func StatePath(cfg Config) string {
	dir := cfg.StateDir
	if dir == "" {
		dir = DefaultStateDir
	}
	return filepath.Join(dir, "agent.state.json")
}

// LoadConfig reads the JSON config.
func LoadConfig(path string) (Config, error) {
	var cfg Config
	b, err := os.ReadFile(path)
	if err != nil {
		return cfg, err
	}
	if err := json.Unmarshal(b, &cfg); err != nil {
		return cfg, fmt.Errorf("config %s: %w", path, err)
	}
	if cfg.StateDir == "" {
		cfg.StateDir = DefaultStateDir
	}
	if cfg.LogDir == "" {
		cfg.LogDir = DefaultLogDir
	}
	if cfg.Link == "" {
		cfg.Link = model.TransportAuto
	}
	return cfg, nil
}

// SaveConfig writes the config 0644 (it holds no secrets).
func SaveConfig(path string, cfg Config) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	b, _ := json.MarshalIndent(cfg, "", "  ")
	return os.WriteFile(path, append(b, '\n'), 0o644)
}

// LoadState reads the enrolled secret.
func LoadState(cfg Config) (State, error) {
	var st State
	b, err := os.ReadFile(StatePath(cfg))
	if err != nil {
		return st, err
	}
	if err := json.Unmarshal(b, &st); err != nil {
		return st, err
	}
	if st.Secret == "" || st.ServerID == "" {
		return st, fmt.Errorf("state file %s is incomplete; re-enroll the agent", StatePath(cfg))
	}
	return st, nil
}

// SaveState writes the secret with owner-only permissions.
func SaveState(cfg Config, st State) error {
	path := StatePath(cfg)
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return err
	}
	b, _ := json.MarshalIndent(st, "", "  ")
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// Enroll burns an install token and stores the long-term secret.
func Enroll(panelURL, token, name string, link model.Transport, cfgPath, stateDir, logDir string) error {
	if token == "" {
		return fmt.Errorf("an install token is required (the panel shows the whole command)")
	}
	panelURL = strings.TrimRight(panelURL, "/")
	body, _ := json.Marshal(map[string]string{
		"token":   token,
		"version": version.Version,
		"os":      osName(),
		"arch":    archName(),
	})
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, panelURL+"/api/agent/enroll", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("cannot reach the panel: %w", err)
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != 200 {
		return fmt.Errorf("enrollment failed (%s): %s", resp.Status, strings.TrimSpace(string(data)))
	}
	var out struct {
		ServerID string `json:"server_id"`
		Secret   string `json:"secret"`
	}
	if err := json.Unmarshal(data, &out); err != nil {
		return fmt.Errorf("unexpected panel answer: %w", err)
	}
	cfg := Config{PanelURL: panelURL, Name: name, Link: link, StateDir: stateDir, LogDir: logDir}
	if cfg.Link == "" {
		cfg.Link = model.TransportAuto
	}
	if err := SaveConfig(cfgPath, cfg); err != nil {
		return err
	}
	return SaveState(cfg, State{
		ServerID: out.ServerID, Secret: out.Secret, PanelURL: panelURL,
		Name: name, Enrolled: time.Now(), Version: version.Version,
	})
}
