package panel

import (
	"context"
	"net/http"
	"testing"
	"time"

	"ghost7x/internal/model"
)

// TestHubHeartbeatDoesNotBumpRevision pins the 0.3.8 sync storm: every agent
// sync carries a heartbeat report, and UpdateReport used to bump the config
// revision, so each sync woke every other waiting agent — whose own report
// bumped it again — and the 25 s long poll never waited. The agents synced
// as fast as round-trips allow and the panel sat at ~60% CPU. A heartbeat or
// a log line is not a config change: only Bump() moves the revision.
func TestHubHeartbeatDoesNotBumpRevision(t *testing.T) {
	h := NewHub()
	if h.Rev() != 0 {
		t.Fatalf("fresh hub rev = %d, want 0", h.Rev())
	}
	h.UpdateReport(model.AgentReport{ServerID: "s1", Version: "test"})
	if h.Rev() != 0 {
		t.Fatalf("heartbeat bumped rev to %d, want 0", h.Rev())
	}
	h.AppendLog("t1", LogLine{At: time.Now(), Level: "info", Source: "panel", Message: "up"})
	if h.Rev() != 0 {
		t.Fatalf("log line bumped rev to %d, want 0", h.Rev())
	}
	// With no config change, a waiter must block until its context ends.
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	start := time.Now()
	h.WaitChange(ctx, 0)
	if got := time.Since(start); got < 150*time.Millisecond {
		t.Fatalf("WaitChange returned after %v with no config change, want it to wait", got)
	}
	// A real config change wakes the waiter at once.
	h.Bump()
	if h.Rev() != 1 {
		t.Fatalf("Bump rev = %d, want 1", h.Rev())
	}
	ctx2, cancel2 := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel2()
	start = time.Now()
	h.WaitChange(ctx2, 0)
	if got := time.Since(start); got > 2*time.Second {
		t.Fatalf("WaitChange took %v after a Bump, want an immediate return", got)
	}
}

// TestAgentSyncLongPollWaits pins the same storm at the HTTP level: an agent
// that already knows the current revision must long-poll until a config
// change (or its Wait), not return instantly because its own heartbeat
// bumped the revision. Before the fix the second sync returned in
// milliseconds and the agent re-synced immediately, forever.
func TestAgentSyncLongPollWaits(t *testing.T) {
	srv, app := testPanel(t)
	c := newClient(t, srv.URL)
	c.setup("correct-horse-battery")

	secret, err := app.store.CreateServer(model.Server{Name: "s1", Address: "127.0.0.1", AgentPort: 8080})
	if err != nil {
		t.Fatalf("create server: %v", err)
	}
	auth := map[string]string{"Authorization": "Bearer " + secret}
	app.hub.Bump() // rev 1: the agent's first sync learns it, the next waits.

	code, body := c.do("POST", "/api/agent/sync", map[string]any{"since": 0, "wait": 2, "report": map[string]any{}}, auth)
	if code != http.StatusOK {
		t.Fatalf("first sync: status %d (%v)", code, body)
	}
	rev, _ := body["rev"].(float64)
	if rev != 1 {
		t.Fatalf("first sync rev = %v, want 1", body["rev"])
	}

	// Second sync, already up to date: it must wait out its Wait instead
	// of answering at once.
	start := time.Now()
	code, body = c.do("POST", "/api/agent/sync", map[string]any{"since": 1, "wait": 2, "report": map[string]any{}}, auth)
	elapsed := time.Since(start)
	if code != http.StatusOK {
		t.Fatalf("second sync: status %d (%v)", code, body)
	}
	if elapsed < 1500*time.Millisecond {
		t.Fatalf("up-to-date sync returned after %v, want the ~2 s long poll", elapsed)
	}

	// A config change wakes a waiting sync promptly.
	type res struct {
		code int
		body map[string]any
		took time.Duration
	}
	ch := make(chan res, 1)
	go func() {
		s := time.Now()
		code, body := c.do("POST", "/api/agent/sync", map[string]any{"since": 1, "wait": 10, "report": map[string]any{}}, auth)
		ch <- res{code, body, time.Since(s)}
	}()
	time.Sleep(300 * time.Millisecond)
	app.hub.Bump() // rev 2: a config change.
	select {
	case r := <-ch:
		if r.code != http.StatusOK {
			t.Fatalf("woken sync: status %d (%v)", r.code, r.body)
		}
		if r.took > 5*time.Second {
			t.Fatalf("sync took %v to wake after a Bump, want < 5 s", r.took)
		}
		if r.body["rev"].(float64) != 2 {
			t.Fatalf("woken sync rev = %v, want 2", r.body["rev"])
		}
	case <-time.After(8 * time.Second):
		t.Fatal("waiting sync did not wake after a Bump")
	}
}

// TestHandleStateIgnoresUnreachableReverseAgent pins that /api/state never
// dials an agent: even with a reverse server whose agent link is a black
// hole, the state endpoint answers promptly from stored reports. (The
// 0.3.8 menu hang was blamed on the reverse link; the handler never touches
// it — this test keeps it that way.)
func TestHandleStateIgnoresUnreachableReverseAgent(t *testing.T) {
	srv, app := testPanel(t)
	c := newClient(t, srv.URL)
	c.setup("correct-horse-battery")
	if code, _ := c.do("POST", "/api/login", map[string]string{"password": "correct-horse-battery"}, nil); code != http.StatusOK {
		t.Fatalf("login: status %d", code)
	}
	if _, err := app.store.CreateServer(model.Server{
		Name: "rev", Address: "10.255.255.1", AgentPort: 8080, Reverse: true,
	}); err != nil {
		t.Fatalf("create reverse server: %v", err)
	}

	start := time.Now()
	code, body := c.do("GET", "/api/state", nil, nil)
	elapsed := time.Since(start)
	if code != http.StatusOK {
		t.Fatalf("state: status %d (%v)", code, body)
	}
	if elapsed > 2*time.Second {
		t.Fatalf("/api/state took %v with an unreachable reverse agent, want < 2 s", elapsed)
	}
}
