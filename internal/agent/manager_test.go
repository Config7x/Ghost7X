package agent

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"ghost7x/internal/model"
)

// TestManagerStatusSmartGroupDoesNotDeadlock pins the 0.3.6 regression that
// killed the entry agent in production: Status() holds the manager lock while
// it scores Smart-group candidates, and each candidate's Health callback
// locked the SAME mutex again to look the run up by ID. The agent synced
// exactly once after every restart (the first sync, before any run existed)
// and then hung forever in syncOnce -> Report -> Status -> Candidates ->
// Health -> m.mu.Lock, so the panel saw the entry server go offline and the
// tunnel stuck at "one side is not established yet".
func TestManagerStatusSmartGroupDoesNotDeadlock(t *testing.T) {
	m := NewManager("srv-1", t.TempDir())
	m.SetLogger(func(string, ...any) {})

	d := Desired{
		Tunnel: model.Tunnel{
			ID:          "tun-smart",
			Name:        "smart",
			Transport:   model.TransportTCP,
			CarrierPort: 39113,
			SmartGroup:  "g1",
			Options:     model.Options{SmartPath: true},
			Forwards:    []model.Forward{{ListenPort: 39112, Backends: []string{"127.0.0.1:1"}}},
		},
		Role:     "entry",
		PeerAddr: "127.0.0.1",
		BindAddr: "127.0.0.1",
	}

	done := make(chan struct{})
	go func() {
		defer close(done)
		m.Apply(context.Background(), []Desired{d})
	}()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("Apply deadlocked with a Smart entry tunnel")
	}

	// Status must return: it scores the Smart candidates while holding the
	// manager lock, and the Health callback must not re-lock it.
	for i := 0; i < 3; i++ {
		status := make(chan int, 1)
		go func() { status <- len(m.Status()) }()
		select {
		case n := <-status:
			if n != 1 {
				t.Fatalf("Status call %d reported %d tunnels, want 1", i, n)
			}
		case <-time.After(5 * time.Second):
			t.Fatalf("Status call %d deadlocked (Smart Health callback re-locked m.mu)", i)
		}
	}
	m.Stop()
}

// TestManagerApplyDoesNotDeadlock pins the regression where Apply held the
// manager lock while the carrier logged through logTo, which needs the same
// lock: the agent froze right after binding its listening port and stopped
// heartbeating to the panel.
func TestManagerApplyDoesNotDeadlock(t *testing.T) {
	m := NewManager("srv-1", t.TempDir())
	var mu sync.Mutex
	var lines []string
	m.SetLogger(func(format string, args ...any) {
		mu.Lock()
		lines = append(lines, fmt.Sprintf(format, args...))
		mu.Unlock()
	})

	d := Desired{
		Tunnel: model.Tunnel{
			ID:          "tun-1",
			Name:        "e2e",
			Transport:   model.TransportTCP,
			CarrierPort: 39111,
			Forwards:    []model.Forward{{ListenPort: 0, Backends: []string{"127.0.0.1:1"}}},
		},
		Role:     "entry",
		PeerAddr: "127.0.0.1",
		BindAddr: "127.0.0.1",
	}

	done := make(chan struct{})
	go func() {
		defer close(done)
		m.Apply(context.Background(), []Desired{d})
	}()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("Apply deadlocked (manager lock held across carrier logging)")
	}

	// Anything that takes the same lock must still work.
	status := make(chan int, 1)
	go func() { status <- len(m.Status()) }()
	select {
	case n := <-status:
		if n != 1 {
			t.Fatalf("Status reported %d tunnels, want 1", n)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Status blocked: manager lock still held")
	}

	mu.Lock()
	sawListen := false
	for _, l := range lines {
		if strings.Contains(l, "listening on") {
			sawListen = true
		}
	}
	mu.Unlock()
	if !sawListen {
		t.Fatalf("expected a listening log line, got %v", lines)
	}

	// Removing the tunnel must also complete without blocking.
	done = make(chan struct{})
	go func() {
		defer close(done)
		m.Apply(context.Background(), nil)
	}()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("Apply(nil) deadlocked while tearing the tunnel down")
	}
	if n := len(m.Status()); n != 0 {
		t.Fatalf("Status reported %d tunnels after removal, want 0", n)
	}
	m.Stop()
}
