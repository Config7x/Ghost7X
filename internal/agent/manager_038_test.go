package agent

import (
	"context"
	"fmt"
	"net"
	"strings"
	"sync"
	"testing"
	"time"

	"ghost7x/internal/model"
	"ghost7x/internal/tunnel"
)

// freeTCPPort returns a port that was free a moment ago.
func freeTCPPort(t *testing.T) int {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	p := l.Addr().(*net.TCPAddr).Port
	_ = l.Close()
	return p
}

// freeUDPPort returns a UDP port that was free a moment ago.
func freeUDPPort(t *testing.T) int {
	t.Helper()
	c, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	p := c.LocalAddr().(*net.UDPAddr).Port
	_ = c.Close()
	return p
}

// TestManagerEntryRunEchoesProbes pins the 0.3.8 wiring for the entry-side
// probe echo: a manager Apply of an entry (reverse, listener) tunnel must
// answer a dialer peer's ProbeOnce. Before the fix the probe timed out
// because nothing on the entry drained carrier streams.
func TestManagerEntryRunEchoesProbes(t *testing.T) {
	carrierPort := freeTCPPort(t)
	tun := model.Tunnel{
		ID: "tun-echo", Name: "echo", Transport: model.TransportTCPMux,
		Direction: model.Reverse, Entry: "srv-entry", Exit: "srv-exit",
		CarrierPort: carrierPort,
		Token:       "0123456789abcdef0123456789abcdef",
		Forwards:    []model.Forward{{ListenPort: freeTCPPort(t), Backends: []string{"127.0.0.1:1"}}},
	}
	m := NewManager("srv-entry", t.TempDir())
	m.SetLogger(func(string, ...any) {})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	defer m.Stop()

	done := make(chan struct{})
	go func() {
		defer close(done)
		m.Apply(ctx, []Desired{{
			Tunnel: tun, Role: "entry",
			PeerAddr: "127.0.0.1", BindAddr: "127.0.0.1",
		}})
	}()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("Apply deadlocked")
	}

	// A dialer peer for the same tunnel, built directly on the runtime.
	peer, err := tunnel.NewRuntime(tunnel.RuntimeOptions{
		Tunnel: tun, LocalID: "srv-exit",
		PeerAddr: fmt.Sprintf("127.0.0.1:%d", carrierPort),
		BindAddr: "",
	})
	if err != nil {
		t.Fatalf("peer runtime: %v", err)
	}
	defer peer.Close()
	if err := peer.Start(ctx); err != nil {
		t.Fatalf("peer start: %v", err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for !peer.Ready() && time.Now().Before(deadline) {
		time.Sleep(25 * time.Millisecond)
	}
	if !peer.Ready() {
		t.Fatal("peer carrier never came up")
	}
	if _, err := peer.ProbeOnce(context.Background(), 5*time.Second); err != nil {
		t.Fatalf("probe through the manager's entry run: %v", err)
	}
}

// TestManagerRebuildGroupsPartialBindDoesNotDeadlock pins the remaining
// 0.3.8 deadlock: PortGroup.Start logs a partial bind failure (here TCP
// binds but UDP is already taken) through the manager Logf, which needs
// m.mu. rebuildGroups used to run Start while holding m.mu, so Apply hung
// forever exactly when a forward port was half-occupied. Starting the groups
// outside the lock must let Apply return.
func TestManagerRebuildGroupsPartialBindDoesNotDeadlock(t *testing.T) {
	// Occupy the UDP half of the forward port.
	udpPort := freeUDPPort(t)
	uc, err := net.ListenPacket("udp", fmt.Sprintf("127.0.0.1:%d", udpPort))
	if err != nil {
		t.Fatalf("occupy udp: %v", err)
	}
	defer uc.Close()

	m := NewManager("srv-1", t.TempDir())
	var logMu sync.Mutex
	var lines []string
	m.SetLogger(func(format string, args ...any) {
		logMu.Lock()
		lines = append(lines, fmt.Sprintf(format, args...))
		logMu.Unlock()
	})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	defer m.Stop()

	d := Desired{
		Tunnel: model.Tunnel{
			ID: "tun-half", Name: "half", Transport: model.TransportTCPMux,
			Direction: model.Direct, Entry: "srv-1", Exit: "srv-2",
			CarrierPort: freeTCPPort(t),
			Token:       "0123456789abcdef0123456789abcdef",
			Forwards:    []model.Forward{{ListenPort: udpPort, Protocol: "both", Backends: []string{"127.0.0.1:1"}}},
		},
		Role: "entry", PeerAddr: "127.0.0.1", BindAddr: "127.0.0.1",
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		m.Apply(ctx, []Desired{d})
	}()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("Apply deadlocked on a half-occupied forward port (PortGroup.Start logged under m.mu)")
	}

	// The group still installed: its TCP half is bound and serving.
	m.mu.Lock()
	groups := len(m.groups)
	m.mu.Unlock()
	if groups != 1 {
		t.Fatalf("groups = %d, want 1 (TCP half should have bound)", groups)
	}
	// The partial failure was logged instead of swallowing the agent.
	// (Status consumes the run log lines, so read them exactly once.)
	st := m.Status()
	if len(st) != 1 {
		t.Fatalf("Status reported %d tunnels, want 1", len(st))
	}
	saw := false
	for _, l := range st[0].Logs {
		if strings.Contains(l.Message, "address already in use") {
			saw = true
		}
	}
	if !saw {
		logMu.Lock()
		got := strings.Join(lines, "\n")
		logMu.Unlock()
		t.Fatalf("expected a partial-bind log line, got logs %v (manager log: %s)", st[0].Logs, got)
	}
}
