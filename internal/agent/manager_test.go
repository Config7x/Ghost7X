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
