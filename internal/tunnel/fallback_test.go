package tunnel

import (
	"context"
	"testing"
	"time"

	"ghost7x/internal/model"
)

// TestTransportChainBuilding proves the chain is primary + fallbacks,
// de-duplicated and limited to implemented transports.
func TestTransportChainBuilding(t *testing.T) {
	tun := model.Tunnel{
		Transport: model.TransportTCPMux,
		Fallbacks: []model.Transport{model.TransportKCP, model.TransportTCPMux, "carrier-pigeon", model.TransportQUIC},
	}
	chain := transportChain(tun)
	want := []model.Transport{model.TransportTCPMux, model.TransportKCP, model.TransportQUIC}
	if len(chain) != len(want) {
		t.Fatalf("chain = %v, want %v", chain, want)
	}
	for i, tr := range want {
		if chain[i] != tr {
			t.Fatalf("chain = %v, want %v", chain, want)
		}
	}
	if len(transportChain(model.Tunnel{})) != 1 {
		t.Fatalf("empty tunnel must still get a one-transport chain")
	}
}

// TestFallbackRotationOnRepeatedFailure proves the dialer rotates to the
// next transport in the chain after three consecutive dial failures,
// instead of retrying the same dead transport forever.
func TestFallbackRotationOnRepeatedFailure(t *testing.T) {
	tun := model.Tunnel{
		ID: "tf1", Name: "fb", Entry: "local", Exit: "peer",
		Transport: model.TransportTCPMux, Fallbacks: []model.Transport{model.TransportKCP},
		CarrierPort: 39131, Token: "test-token",
	}
	rt, err := NewRuntime(RuntimeOptions{
		Tunnel: tun, LocalID: "local",
		PeerAddr: "127.0.0.1:1", // nothing listens: every dial fails fast
		BindAddr: "127.0.0.1:0",
	})
	if err != nil {
		t.Fatalf("NewRuntime: %v", err)
	}
	if got := rt.CurrentTransport(); got != model.TransportTCPMux {
		t.Fatalf("current transport = %s, want tcpmux", got)
	}
	ctx := context.Background()
	for i := 0; i < 3; i++ {
		if err := rt.reconnect(ctx); err == nil {
			t.Fatalf("reconnect %d to a dead peer succeeded", i)
		}
	}
	if got := rt.CurrentTransport(); got != model.TransportKCP {
		t.Fatalf("after 3 failures current transport = %s, want kcp", got)
	}
	if chain := rt.TransportChain(); len(chain) != 2 {
		t.Fatalf("chain = %v", chain)
	}
	// Three more failures rotate back to the primary. (Called directly:
	// a KCP dial would block on the 10s handshake deadline instead of
	// failing fast, which is a property of the datagram carrier, not of
	// the rotation logic.)
	for i := 0; i < 3; i++ {
		rt.noteDialFailure()
	}
	if got := rt.CurrentTransport(); got != model.TransportTCPMux {
		t.Fatalf("after 3 more failures current transport = %s, want tcpmux", got)
	}
}

// TestFallbackListenerExtraBind proves a listener binds one extra listener
// for the opposite-family fallback on the same carrier port.
func TestFallbackListenerExtraBind(t *testing.T) {
	tun := model.Tunnel{
		ID: "tf2", Name: "fb-listen", Entry: "local", Exit: "peer",
		Transport: model.TransportTCPMux, Fallbacks: []model.Transport{model.TransportKCP},
		CarrierPort: 0, Token: "test-token",
	}
	rt, err := NewRuntime(RuntimeOptions{
		Tunnel: tun, LocalID: "peer", // listener side (exit, direct)
		PeerAddr: "127.0.0.1:39132", BindAddr: "127.0.0.1:0",
	})
	if err != nil {
		t.Fatalf("NewRuntime: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := rt.Start(ctx); err != nil {
		t.Fatalf("Start: %v", err)
	}
	defer rt.Close()
	// Give the listener a moment to bind.
	deadline := time.Now().Add(2 * time.Second)
	for rt.ListenerCount() < 2 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if got := rt.ListenerCount(); got != 2 {
		t.Fatalf("listener count = %d, want 2 (primary tcpmux + kcp fallback)", got)
	}
}

// TestFallbackListenerNoChain proves a tunnel without fallbacks binds only
// its primary listener.
func TestFallbackListenerNoChain(t *testing.T) {
	tun := model.Tunnel{
		ID: "tf3", Name: "no-fb", Entry: "local", Exit: "peer",
		Transport: model.TransportTCPMux, CarrierPort: 0, Token: "test-token",
	}
	rt, err := NewRuntime(RuntimeOptions{
		Tunnel: tun, LocalID: "peer",
		PeerAddr: "127.0.0.1:39133", BindAddr: "127.0.0.1:0",
	})
	if err != nil {
		t.Fatalf("NewRuntime: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := rt.Start(ctx); err != nil {
		t.Fatalf("Start: %v", err)
	}
	defer rt.Close()
	if got := rt.ListenerCount(); got != 1 {
		t.Fatalf("listener count = %d, want 1", got)
	}
}
