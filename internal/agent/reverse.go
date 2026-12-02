package agent

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"net"
	"net/http"
	"sync"
	"time"
)

// reverseLink is the listener a reverse agent exposes so the panel can dial it
// (default port 29001). It is started and stopped from the panel's settings.
type reverseLink struct {
	mu   sync.Mutex
	srv  *http.Server
	addr string
	key  string
}

// Apply starts, restarts or stops the reverse listener from the panel settings.
func (rl *reverseLink) Apply(ctx context.Context, m *Manager, settings map[string]string) {
	addr := settings["reverse_listen"]
	key := settings["reverse_key"]
	if settings["reverse_enabled"] != "1" || addr == "" || key == "" {
		rl.Stop()
		return
	}
	rl.mu.Lock()
	defer rl.mu.Unlock()
	if rl.srv != nil && rl.addr == addr && rl.key == key {
		return
	}
	rl.stopLocked()
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		logf("reverse listen %s: %v", addr, err)
		return
	}
	srv := &http.Server{
		Addr:              addr,
		Handler:           rl.handler(m, key),
		ReadHeaderTimeout: 10 * time.Second,
	}
	rl.srv, rl.addr, rl.key = srv, addr, key
	logf("reverse agent listening on %s", addr)
	go func() {
		if err := srv.Serve(ln); err != nil && err != http.ErrServerClosed {
			logf("reverse listener stopped: %v", err)
		}
	}()
}

// Stop closes the listener if one is open.
func (rl *reverseLink) Stop() {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	rl.stopLocked()
}

func (rl *reverseLink) stopLocked() {
	if rl.srv != nil {
		_ = rl.srv.Close()
		rl.srv = nil
		rl.addr = ""
		rl.key = ""
	}
}

func (rl *reverseLink) handler(m *Manager, key string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/agent/reverse", func(w http.ResponseWriter, r *http.Request) {
		got := r.Header.Get("Authorization")
		want := "Bearer " + key
		if subtle.ConstantTimeCompare([]byte(got), []byte(want)) != 1 {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		var req syncResponse
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<20)).Decode(&req); err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		m.Apply(r.Context(), req.Tunnels)
		m.ApplyNetworks(r.Context(), req.Networks)
		results := runCommands(r.Context(), m, req.Commands)
		rep := m.Report()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"report":  rep,
			"results": results,
		})
	})
	return mux
}
