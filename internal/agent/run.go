package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"ghost7x/internal/model"
	"ghost7x/internal/update"
	"ghost7x/internal/version"
)

// syncRequest mirrors the panel's sync contract (internal/panel/agentapi.go).
type syncRequest struct {
	Since   int64              `json:"since"`
	Wait    int                `json:"wait"`
	Report  *model.AgentReport `json:"report,omitempty"`
	Results []commandResult    `json:"results,omitempty"`
}

type commandResult struct {
	ID     string `json:"id"`
	Output string `json:"output"`
}

type command struct {
	ID      string          `json:"id"`
	Kind    string          `json:"kind"`
	Payload json.RawMessage `json:"payload"`
	Done    bool            `json:"done"`
}

type syncResponse struct {
	Rev      int64               `json:"rev"`
	Tunnels  []Desired           `json:"tunnels"`
	Networks []model.NetworkSpec `json:"networks,omitempty"`
	Commands []command           `json:"commands"`
	Settings map[string]string   `json:"settings"`
	PanelURL string              `json:"panel_url"`
	Now      time.Time           `json:"now"`
}

// Run keeps one agent connected to its panel until ctx is cancelled: it
// applies the desired tunnels, reports health and runs panel commands.
func Run(ctx context.Context, cfgPath string) error {
	cfg, err := LoadConfig(cfgPath)
	if err != nil {
		return err
	}
	st, err := LoadState(cfg)
	if err != nil {
		return err
	}
	if st.Secret == "" || st.ServerID == "" {
		return errors.New("agent is not enrolled: run `ghost7x-agent enroll` first")
	}
	m := NewManager(st.ServerID, cfg.StateDir)
	m.SetLink(cfg.Link)
	m.SetLogger(logf)
	defer m.Stop()
	// Bring up links saved by an earlier run before the first sync: a panel
	// reachable only via GRE cannot be reached to learn about the GRE link.
	m.ApplyPersistedNetworks(ctx)
	go func() {
		if err := ServeControl(ctx, m, ControlPath(cfg.StateDir)); err != nil {
			logf("control socket: %v", err)
		}
	}()

	panelURL := strings.TrimRight(cfg.PanelURL, "/")
	if panelURL == "" {
		panelURL = strings.TrimRight(st.PanelURL, "/")
	}
	client := &http.Client{Timeout: 60 * time.Second}
	backoff := time.Second
	var since int64
	var results []commandResult
	rl := &reverseLink{}
	defer rl.Stop()

	for {
		if ctx.Err() != nil {
			return nil
		}
		resp, err := syncOnce(ctx, client, panelURL, st.Secret, since, m, results)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			logf("sync failed: %v (retrying in %s)", err, backoff)
			if !sleepCtx(ctx, backoff) {
				return nil
			}
			if backoff < 30*time.Second {
				backoff *= 2
			}
			continue
		}
		backoff = time.Second
		since = resp.Rev
		m.SetUpdatePubkey(resp.Settings["update_pubkey"])
		m.Apply(ctx, resp.Tunnels)
		m.ApplyNetworks(ctx, resp.Networks)
		results = runCommands(ctx, m, resp.Commands)
		rl.Apply(ctx, m, resp.Settings)
	}
}

// syncOnce performs one heartbeat and returns the desired state.
func syncOnce(ctx context.Context, c *http.Client, panelURL, secret string, since int64, m *Manager, results []commandResult) (*syncResponse, error) {
	rep := m.Report()
	req := syncRequest{Since: since, Wait: 25, Report: &rep, Results: results}
	body, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, panelURL+"/api/agent/sync", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+secret)
	res, err := c.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(res.Body, 8<<20))
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("panel answered %s: %s", res.Status, strings.TrimSpace(string(data)))
	}
	var out syncResponse
	if err := json.Unmarshal(data, &out); err != nil {
		return nil, fmt.Errorf("bad sync answer: %w", err)
	}
	return &out, nil
}

// runCommands executes the panel's queued commands and returns their output.
func runCommands(ctx context.Context, m *Manager, cmds []command) []commandResult {
	if len(cmds) == 0 {
		return nil
	}
	out := make([]commandResult, 0, len(cmds))
	for _, c := range cmds {
		var payload struct {
			TunnelID  string `json:"tunnel_id"`
			Streams   int    `json:"streams"`
			Seconds   int    `json:"seconds"`
			Host      string `json:"host"`
			Port      int    `json:"port"`
			Count     int    `json:"count"`
			Transport string `json:"transport"`
			URL       string `json:"url"`
			SHA256    string `json:"sha256"`
			Version   string `json:"version"`
			Manifest  string `json:"manifest"`
			Sig       string `json:"sig"`
		}
		_ = json.Unmarshal(c.Payload, &payload)
		var text string
		switch c.Kind {
		case "restart_tunnel":
			if err := m.Restart(payload.TunnelID); err != nil {
				text = "restart failed: " + err.Error()
			} else {
				text = "restarted"
			}
		case "diagnose":
			text = m.Diagnose(payload.TunnelID)
		case "speedtest":
			out, err := m.SpeedTest(ctx, payload.TunnelID, payload.Streams, payload.Seconds)
			if err != nil {
				text = "speedtest failed: " + err.Error()
			} else {
				text = out
			}
		case "linktest":
			out, err := m.LinkTest(ctx, payload.Host, payload.Port, payload.Count, payload.Transport)
			if err != nil {
				text = "linktest failed: " + err.Error()
			} else {
				text = out
			}
		case "update":
			text = applyAgentUpdate(ctx, m, payload.URL, payload.SHA256, payload.Version, payload.Manifest, payload.Sig)
		default:
			text = "unknown command: " + c.Kind
		}
		out = append(out, commandResult{ID: c.ID, Output: text})
	}
	_ = ctx
	return out
}

// applyAgentUpdate downloads and verifies a new agent build, swaps it in and
// restarts the service when running under systemd. The previous binary stays
// beside it as .previous for a manual rollback. When the panel distributed a
// release public key and a signed manifest came with the command, the
// signature is re-verified here before anything is installed; without a key
// the SHA-256 checksum is the only check, as before.
func applyAgentUpdate(ctx context.Context, m *Manager, url, sha, ver, manifest, sig string) string {
	if url == "" || sha == "" {
		return "update failed: manifest carried no url or checksum"
	}
	if pubkey := m.UpdatePubkey(); pubkey != "" {
		if manifest == "" || sig == "" {
			return "update failed: signed manifest required but not provided"
		}
		if err := update.VerifySignature(pubkey, []byte(manifest), sig); err != nil {
			return "update failed: manifest signature does not verify: " + err.Error()
		}
	}
	bin, err := os.Executable()
	if err != nil {
		return "update failed: " + err.Error()
	}
	newBin, err := update.Download(ctx, update.Artifact{URL: url, SHA256: sha}, filepath.Join(m.stateDir, "updates"))
	if err != nil {
		return "update failed: " + err.Error()
	}
	if err := update.Swap(bin, newBin); err != nil {
		return "update failed: " + err.Error()
	}
	logf("updated to %s; previous binary kept as %s.previous", ver, bin)
	if os.Getenv("INVOCATION_ID") != "" {
		go func() {
			time.Sleep(3 * time.Second)
			os.Exit(0)
		}()
		return "updated to " + ver + ", restarting under systemd"
	}
	return "updated to " + ver + "; restart the agent service to use it"
}

func sleepCtx(ctx context.Context, d time.Duration) bool {
	select {
	case <-ctx.Done():
		return false
	case <-time.After(d):
		return true
	}
}

func logf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "[agent] "+format+"\n", args...)
}

// Report collects the host facts and tunnel status for one heartbeat.
func (m *Manager) Report() model.AgentReport {
	h := hostStats()
	return model.AgentReport{
		Version:     version.Version,
		Channel:     "stable",
		OS:          osName(),
		Arch:        archName(),
		CPUPct:      h.cpu,
		RAMPct:      h.ram,
		MemUsedMB:   h.memMB,
		MemTotalMB:  h.memTotalMB,
		DiskPct:     h.diskPct,
		DiskTotalGB: h.diskTotalGB,
		SwapPct:     h.swapPct,
		SwapTotalMB: h.swapTotalMB,
		Load1:       h.load1,
		UptimeSec:   h.uptime,
		AgentRSSMB:  h.rssMB,
		AgentLink:   string(m.link),
		Tunnels:     m.Status(),
		Networks:    m.NetworkStatuses(),
	}
}
