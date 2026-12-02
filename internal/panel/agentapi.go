package panel

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"runtime"
	"strings"
	"time"

	"ghost7x/internal/model"
)

// agentTunnel is what one agent receives about one tunnel: the shared record
// plus the facts only the panel knows (which side this host is, where the
// peer is).
type agentTunnel struct {
	model.Tunnel
	Role     string `json:"role"` // entry | exit
	PeerID   string `json:"peer_id"`
	PeerAddr string `json:"peer_addr"`
	BindAddr string `json:"bind_addr"`
	PeerName string `json:"peer_name"`
	// QuotaUsed is the bytes already counted toward this tunnel's quota in
	// the current quota period, so the agent can stop the tunnel at the cap
	// without waiting for the panel's one-minute quota tick.
	QuotaUsed int64 `json:"quota_used_bytes"`
}

// syncRequest is the agent heartbeat and the long-poll cursor.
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

// syncResponse is the desired state.
type syncResponse struct {
	Rev      int64               `json:"rev"`
	Tunnels  []agentTunnel       `json:"tunnels"`
	Networks []model.NetworkSpec `json:"networks,omitempty"`
	Commands []Command           `json:"commands,omitempty"`
	Settings map[string]string   `json:"settings"`
	PanelURL string              `json:"panel_url"`
	Now      time.Time           `json:"now"`
}

// authenticateAgent resolves the bearer secret to a server.
func (a *App) authenticateAgent(r *http.Request) (*model.Server, error) {
	h := r.Header.Get("Authorization")
	const p = "Bearer "
	if !strings.HasPrefix(h, p) {
		return nil, errors.New("missing agent token")
	}
	secret := strings.TrimSpace(h[len(p):])
	if secret == "" {
		return nil, errors.New("empty agent token")
	}
	srv, err := a.store.ServerByHash(HashToken(secret))
	if err != nil {
		return nil, errors.New("unknown agent token")
	}
	return srv, nil
}

// handleAgentEnroll burns a one-time install token and returns the agent's
// long-term secret.
func (a *App) handleAgentEnroll(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Token   string `json:"token"`
		Version string `json:"version"`
		OS      string `json:"os"`
		Arch    string `json:"arch"`
	}
	if err := readJSON(r, &body); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	serverID, err := a.store.ConsumeEnrollment(body.Token)
	if err != nil {
		writeErr(w, http.StatusForbidden, "install token is invalid, used or expired")
		return
	}
	secret, err := a.store.ReplaceServerSecret(serverID)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	srv, _ := a.store.GetServer(serverID)
	if body.Version != "" || body.OS != "" {
		_, _ = a.store.db.Exec(`UPDATE servers SET version=?, os=?, arch=? WHERE id=?`, body.Version, body.OS, body.Arch, serverID)
	}
	a.store.AddEvent(model.Event{Kind: "server", Level: "info", Subject: serverID, Message: "agent enrolled: " + srvName(srv)})
	a.hub.Bump()
	writeJSON(w, 200, map[string]any{
		"server_id": serverID,
		"secret":    secret,
		"panel_url": a.panelURL(r),
	})
}

func srvName(s *model.Server) string {
	if s == nil {
		return "server"
	}
	return s.Name
}

// desiredState builds the tunnel list for one agent.
func (a *App) desiredState(srv *model.Server) ([]agentTunnel, []model.NetworkSpec, map[string]string) {
	tunnels, _ := a.store.ListTunnels()
	servers, _ := a.store.ListServers()
	byID := map[string]model.Server{}
	for _, s := range servers {
		byID[s.ID] = s
	}
	var out []agentTunnel
	for _, t := range tunnels {
		if t.Entry != srv.ID && t.Exit != srv.ID {
			continue
		}
		role := "exit"
		peerID := t.Entry
		if t.Entry == srv.ID {
			role = "entry"
			peerID = t.Exit
		}
		peer := byID[peerID]
		at := agentTunnel{
			Tunnel:   t,
			Role:     role,
			PeerID:   peerID,
			PeerAddr: peer.Address,
			PeerName: peer.Name,
			BindAddr: "0.0.0.0",
		}
		// Clamp the effective MSS to the global clamp when one is set, so
		// old tunnels pick it up without being re-saved.
		if gm := a.globalMSS(); gm > 0 && at.Options.Effective().MSS > gm {
			at.Options.MSS = gm
		}
		// Quota already used in this period, for the agent-side cap check.
		if o := t.Options.Effective(); o.QuotaGB > 0 {
			tx, rx := a.store.UsagePeriod(t.ID, o.QuotaRenewalDayEff())
			switch o.QuotaDirectionEff() {
			case "upload":
				at.QuotaUsed = tx
			case "download":
				at.QuotaUsed = rx
			default:
				at.QuotaUsed = tx + rx
			}
		}
		if t.EntryListen != "" {
			at.BindAddr = t.EntryListen
		}
		out = append(out, at)
	}
	settings := map[string]string{
		"speedtest_enabled": a.store.Setting("speedtest_enabled"),
		"alerts_enabled":    a.store.Setting("alerts_enabled"),
		"update_pubkey":     a.store.Setting("update_pubkey"),
		"reverse_enabled":   "0",
	}
	if srv.Reverse {
		// The agent listens and the panel dials it: hand the agent the port to
		// bind and the secret the panel will present.
		if key, err := a.store.ReverseKey(srv.ID); err == nil {
			port := srv.AgentPort
			if port == 0 {
				port = model.DefaultAgentPort
			}
			settings["reverse_enabled"] = "1"
			settings["reverse_key"] = key
			settings["reverse_listen"] = fmt.Sprintf("0.0.0.0:%d", port)
		}
	}
	return out, a.desiredNetworks(srv, byID), settings
}

// desiredNetworks resolves the private links this server is one side of.
func (a *App) desiredNetworks(srv *model.Server, byID map[string]model.Server) []model.NetworkSpec {
	nets, err := a.store.ListNetworks()
	if err != nil {
		return nil
	}
	var out []model.NetworkSpec
	for _, n := range nets {
		if !n.Enabled || (n.A != srv.ID && n.B != srv.ID) {
			continue
		}
		selfIsA := n.A == srv.ID
		peerID := n.B
		selfAddr, peerAddr := n.AAddress, n.BAddress
		selfEnd, peerEnd := n.AEndpoint, n.BEndpoint
		if !selfIsA {
			peerID = n.A
			selfAddr, peerAddr = n.BAddress, n.AAddress
			selfEnd, peerEnd = n.BEndpoint, n.AEndpoint
		}
		if selfEnd == "" {
			selfEnd = hostOf(srv.Address)
		}
		if peerEnd == "" {
			peerEnd = hostOf(byID[peerID].Address)
		}
		out = append(out, model.NetworkSpec{
			ID: n.ID, Name: n.Name, Kind: n.Kind,
			SelfAddress: selfAddr, PeerAddress: peerAddr,
			SelfEndpoint: selfEnd, PeerEndpoint: peerEnd,
			VNI: n.VNI, MTU: n.MTU, Enabled: n.Enabled,
		})
	}
	return out
}

// hostOf strips the port from host:port and leaves bare hosts alone.
func hostOf(addr string) string {
	if h, _, err := model.SplitHostPort(addr); err == nil {
		return h
	}
	return strings.TrimSpace(addr)
}

// handleAgentSync is the agent's heartbeat and configuration long-poll.
func (a *App) handleAgentSync(w http.ResponseWriter, r *http.Request) {
	srv, err := a.authenticateAgent(r)
	if err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	var req syncRequest
	if err := readJSON(r, &req); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	for _, res := range req.Results {
		_ = a.store.CompleteCommand(res.ID, res.Output)
	}
	if req.Report != nil {
		rep := *req.Report
		rep.ServerID = srv.ID
		rep.At = time.Now()
		if len(rep.Tunnels) > 0 {
			a.hub.UpdateReport(rep)
		} else {
			a.hub.UpdateReport(rep)
		}
		wasOffline, err := a.store.RecordReport(rep)
		if err == nil {
			if wasOffline {
				a.store.AddEvent(model.Event{Kind: "server", Level: "info", Subject: srv.ID, Message: srv.Name + " is online"})
				if a.alertKindEnabled("alert_up") && !a.inQuietPeriod() {
					a.notifyTelegram("🟢 سرور " + srv.Name + " آنلاین شد")
				}
			}
		}
	}

	// Long poll: hold the request until the configuration changes.
	if req.Since != 0 && req.Since == a.hub.Rev() {
		wait := 20 * time.Second
		if req.Wait > 0 && time.Duration(req.Wait)*time.Second < wait {
			wait = time.Duration(req.Wait) * time.Second
		}
		ctx, cancel := context.WithTimeout(r.Context(), wait)
		a.hub.WaitChange(ctx, req.Since)
		cancel()
		if r.Context().Err() != nil {
			return
		}
	}

	tunnels, networks, settings := a.desiredState(srv)
	cmds, _ := a.store.PendingCommands(srv.ID)
	writeJSON(w, 200, syncResponse{
		Rev:      a.hub.Rev(),
		Tunnels:  tunnels,
		Networks: networks,
		Commands: cmds,
		Settings: settings,
		PanelURL: a.panelURL(r),
		Now:      time.Now(),
	})
}

// SystemInfo returns the panel build facts (used by the CLI status command).
func SystemInfo(a *App) map[string]any {
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	return map[string]any{
		"go":         runtime.Version(),
		"goroutines": runtime.NumGoroutine(),
		"mem_mb":     ms.Sys / (1 << 20),
		"uptime_s":   int64(time.Since(a.started).Seconds()),
		"version":    a.cfg.Version,
	}
}
