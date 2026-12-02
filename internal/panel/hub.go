package panel

import (
	"context"
	"sync"
	"sync/atomic"

	"ghost7x/internal/model"
)

// LogLine is one line of a tunnel or agent log as shown in the panel.
type LogLine = model.LogLine

// Hub keeps the newest agent reports and fans events out to the browser.
type Hub struct {
	mu      sync.RWMutex
	reports map[string]model.AgentReport
	logs    map[string][]LogLine // tunnel ID -> ring buffer
	rev     atomic.Int64
	waiters []chan struct{}

	subsMu sync.Mutex
	subs   map[chan []byte]struct{}
}

// NewHub returns an empty hub.
func NewHub() *Hub {
	return &Hub{
		reports: map[string]model.AgentReport{},
		logs:    map[string][]LogLine{},
		subs:    map[chan []byte]struct{}{},
	}
}

// UpdateReport stores a heartbeat and wakes long-pollers. A heartbeat is NOT
// a configuration change, so it must not bump the revision or wake the
// long-poll waiters: every sync carries a report, so a bump here wakes every
// other waiting agent, whose own report bumps it again — the long poll never
// waits and the agents sync as fast as round-trips allow, hammering the
// panel's single SQLite connection and CPU (0.3.8: the panel sat at ~60% CPU
// with two agents online). Only Bump (a real config change) moves the
// revision. The SSE tick is still published so browsers see fresh reports.
func (h *Hub) UpdateReport(r model.AgentReport) {
	h.mu.Lock()
	h.reports[r.ServerID] = r
	for _, t := range r.Tunnels {
		if len(t.Logs) > 0 {
			buf := append(h.logs[t.ID], t.Logs...)
			if len(buf) > 300 {
				buf = buf[len(buf)-300:]
			}
			h.logs[t.ID] = buf
		}
	}
	h.mu.Unlock()
	h.publish(nil)
}

// Report returns the newest report for a server.
func (h *Hub) Report(serverID string) (model.AgentReport, bool) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	r, ok := h.reports[serverID]
	return r, ok
}

// Reports copies every report.
func (h *Hub) Reports() map[string]model.AgentReport {
	h.mu.RLock()
	defer h.mu.RUnlock()
	out := make(map[string]model.AgentReport, len(h.reports))
	for k, v := range h.reports {
		out[k] = v
	}
	return out
}

// TunnelLogs returns the buffered lines for one tunnel.
func (h *Hub) TunnelLogs(id string) []LogLine {
	h.mu.RLock()
	defer h.mu.RUnlock()
	src := h.logs[id]
	out := make([]LogLine, len(src))
	copy(out, src)
	return out
}

// AppendLog adds a panel-generated line to a tunnel log. Like UpdateReport
// it is not a configuration change: it publishes the SSE tick but does not
// bump the revision or wake long-polling agents.
func (h *Hub) AppendLog(tunnelID string, line LogLine) {
	h.mu.Lock()
	buf := append(h.logs[tunnelID], line)
	if len(buf) > 300 {
		buf = buf[len(buf)-300:]
	}
	h.logs[tunnelID] = buf
	h.mu.Unlock()
	h.publish(nil)
}

// Rev is the configuration/state revision agents long-poll on.
func (h *Hub) Rev() int64 { return h.rev.Load() }

// Bump signals a configuration change to every waiting agent.
func (h *Hub) Bump() { h.bump() }

func (h *Hub) bump() {
	h.rev.Add(1)
	h.mu.Lock()
	waiters := h.waiters
	h.waiters = nil
	h.mu.Unlock()
	for _, w := range waiters {
		close(w)
	}
	h.publish(nil)
}

// WaitChange blocks until the revision leaves since or ctx ends.
func (h *Hub) WaitChange(ctx context.Context, since int64) {
	if h.Rev() != since {
		return
	}
	ch := make(chan struct{})
	h.mu.Lock()
	if h.Rev() != since {
		h.mu.Unlock()
		return
	}
	h.waiters = append(h.waiters, ch)
	h.mu.Unlock()
	select {
	case <-ch:
	case <-ctx.Done():
	}
}

// Subscribe returns a channel of SSE payloads and an unsubscribe func.
func (h *Hub) Subscribe() (chan []byte, func()) {
	ch := make(chan []byte, 8)
	h.subsMu.Lock()
	h.subs[ch] = struct{}{}
	h.subsMu.Unlock()
	return ch, func() {
		h.subsMu.Lock()
		delete(h.subs, ch)
		close(ch)
		h.subsMu.Unlock()
	}
}

// Publish sends a named event with a JSON payload to every browser.
func (h *Hub) Publish(event string, payload any) {
	h.publish(&event, payload)
}

func (h *Hub) publish(event *string, payload ...any) {
	var msg []byte
	if event == nil {
		msg = []byte("event: tick\ndata: {}\n\n")
	} else {
		data := []byte("{}")
		if len(payload) > 0 {
			if b, ok := marshalJSON(payload[0]); ok {
				data = b
			}
		}
		msg = append([]byte("event: "+*event+"\ndata: "), data...)
		msg = append(msg, '\n', '\n')
	}
	h.subsMu.Lock()
	defer h.subsMu.Unlock()
	for ch := range h.subs {
		select {
		case ch <- msg:
		default:
			// Slow browser: drop this frame rather than blocking the panel.
		}
	}
}
