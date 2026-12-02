package tunnel

import (
	"context"
	"fmt"
	"testing"
	"time"

	"ghost7x/internal/model"
	"ghost7x/internal/wire"
)

// TestEntryProbeEchoReverse pins the 0.3.8 bug where a reverse tunnel's exit
// side reported degraded with loss 100% on a live carrier: the probe echo
// handler lived only in the exit Sink, and nothing on the entry ever drained
// carrier streams, so the exit's ProbeOnce always timed out. With the
// entry-side echo loop running, the exit's probe succeeds.
func TestEntryProbeEchoReverse(t *testing.T) {
	f := newFixture(t, model.TransportTCPMux, model.Reverse, nil)

	// Before the echo loop starts, the exit's probe must fail: nothing on
	// the entry drains the stream. (Short timeout so the test stays fast;
	// the stream is left undrained on purpose, mirroring production.)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if _, err := f.exitRT.ProbeOnce(ctx, 500*time.Millisecond); err == nil {
		t.Fatal("exit probe succeeded with no entry echo loop running")
	}

	// Start exactly what the agent starts for an entry run.
	ectx, ecancel := context.WithCancel(context.Background())
	defer ecancel()
	go RunProbeEcho(ectx, f.entryRT, func(string, ...any) {})

	// The exit's probe now succeeds through the entry echo loop.
	if _, err := f.exitRT.ProbeOnce(context.Background(), 5*time.Second); err != nil {
		t.Fatalf("exit probe through the entry echo loop: %v", err)
	}

	// And the entry's own probe still works through the exit Sink: the
	// echo loop must not have broken the exit path.
	if _, err := f.entryRT.ProbeOnce(context.Background(), 5*time.Second); err != nil {
		t.Fatalf("entry probe through the exit sink: %v", err)
	}

	// A non-probe stream arriving at the entry is closed, not answered.
	c, err := f.exitRT.Open(context.Background(), wire.Header{Kind: wire.KindTCP, Target: "127.0.0.1:1"})
	if err != nil {
		t.Fatalf("open non-probe stream: %v", err)
	}
	defer c.Close()
	_ = c.SetDeadline(time.Now().Add(3 * time.Second))
	buf := make([]byte, 1)
	if _, err := c.Read(buf); err == nil {
		t.Fatal("entry answered a non-probe stream instead of closing it")
	}
}

// TestListenerEstablishedStaysTrueWhileSessionAlive pins the 0.3.8 bug where
// a mux listener's Established() went stale 90 s after the last carrier
// accept even though the yamux session lived for hours, leaving the entry
// stuck at "connecting" while probes succeeded and traffic flowed.
func TestListenerEstablishedStaysTrueWhileSessionAlive(t *testing.T) {
	f := newFixture(t, model.TransportTCPMux, model.Reverse, nil)
	entry := f.entryRT

	if !entry.Established() {
		t.Fatal("listener Established() is false right after the session came up")
	}
	// Pretend the last carrier accept happened far longer ago than the old
	// 90 s window: Established() must still report the live session.
	entry.lastIncoming.Store(time.Now().Add(-200 * time.Second).UnixNano())
	if !entry.Established() {
		t.Fatal("listener Established() went false 200 s after the last accept with a live session")
	}
	if !entry.Ready() {
		t.Fatal("listener Ready() is false with a live session")
	}

	// A listener that never accepted anything is still not established.
	quietPort := freePort(t, "tcp")
	other, err := NewRuntime(RuntimeOptions{
		Tunnel: model.Tunnel{
			ID: "t-quiet", Transport: model.TransportTCPMux, Direction: model.Reverse,
			Entry: "entry-1", Exit: "exit-1",
			CarrierPort: quietPort,
			Token:       "0123456789abcdef0123456789abcdef",
		},
		LocalID:  "entry-1",
		PeerAddr: "127.0.0.1",
		BindAddr: fmt.Sprintf("127.0.0.1:%d", quietPort),
	})
	if err != nil {
		t.Fatalf("quiet listener runtime: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := other.Start(ctx); err != nil {
		t.Fatalf("quiet listener start: %v", err)
	}
	defer other.Close()
	if other.Established() {
		t.Fatal("listener with no session reports Established()")
	}

	// Closing the carrier tears the session down: Established() goes false.
	_ = f.exitRT.Close()
	deadline := time.Now().Add(5 * time.Second)
	for entry.Established() && time.Now().Before(deadline) {
		time.Sleep(25 * time.Millisecond)
	}
	if entry.Established() {
		t.Fatal("listener still Established() after the peer closed the session")
	}
}
