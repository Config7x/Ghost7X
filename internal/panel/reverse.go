package panel

import (
	"bytes"
	"context"
	"encoding/json"
	"net"
	"net/http"
	"strconv"
	"time"

	"ghost7x/internal/model"
)

// reverseResponse is what a reverse agent answers to one dial.
type reverseResponse struct {
	Report  *model.AgentReport `json:"report"`
	Results []commandResult    `json:"results"`
}

// reverseLoop keeps every reverse server's link alive: the panel dials the
// agent (default port 29001), pushes the desired state and collects the report.
// A server that does not answer is left for the next round; the normal pull
// path keeps working when the agent can reach the panel.
func (a *App) reverseLoop(ctx context.Context) {
	t := time.NewTicker(3 * time.Second)
	defer t.Stop()
	a.reverseRound(ctx)
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			a.reverseRound(ctx)
		}
	}
}

func (a *App) reverseRound(ctx context.Context) {
	servers, err := a.store.ListServers()
	if err != nil {
		return
	}
	for i := range servers {
		srv := &servers[i]
		if !srv.Reverse || srv.Address == "" {
			continue
		}
		a.reverseDial(ctx, srv)
	}
}

func (a *App) reverseDial(ctx context.Context, srv *model.Server) {
	key, err := a.store.ReverseKey(srv.ID)
	if err != nil {
		return
	}
	tunnels, networks, settings := a.desiredState(srv)
	cmds, _ := a.store.PendingCommands(srv.ID)
	payload := syncResponse{
		Rev:      a.hub.Rev(),
		Tunnels:  tunnels,
		Networks: networks,
		Commands: cmds,
		Settings: settings,
		Now:      time.Now(),
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return
	}
	port := srv.AgentPort
	if port == 0 {
		port = model.DefaultAgentPort
	}
	url := "http://" + net.JoinHostPort(srv.Address, strconv.Itoa(port)) + "/api/agent/reverse"
	dialCtx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(dialCtx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+key)
	client := &http.Client{Timeout: 6 * time.Second}
	res, err := client.Do(req)
	if err != nil {
		return
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		a.log.Printf("reverse %s: agent answered %s", srv.Name, res.Status)
		return
	}
	var out reverseResponse
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
		a.log.Printf("reverse %s: bad answer: %v", srv.Name, err)
		return
	}
	for _, r := range out.Results {
		_ = a.store.CompleteCommand(r.ID, r.Output)
	}
	if out.Report != nil {
		rep := *out.Report
		rep.ServerID = srv.ID
		rep.At = time.Now()
		a.hub.UpdateReport(rep)
		if wasOffline, err := a.store.RecordReport(rep); err == nil && wasOffline {
			a.store.AddEvent(model.Event{Kind: "server", Level: "info", Subject: srv.ID, Message: srv.Name + " is online"})
			a.notifyTelegram("🟢 سرور " + srv.Name + " آنلاین شد")
		}
	}
}
