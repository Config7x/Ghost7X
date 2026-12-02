package tunnel

import (
	"context"
	"fmt"
	"io"
	"net"
	"testing"
	"time"

	"ghost7x/internal/model"
	"ghost7x/internal/wire"
)

// freePort returns a port that was free a moment ago.
func freePort(t *testing.T, network string) int {
	t.Helper()
	switch network {
	case "udp":
		c, err := net.ListenPacket("udp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		p := c.LocalAddr().(*net.UDPAddr).Port
		_ = c.Close()
		return p
	default:
		l, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		p := l.Addr().(*net.TCPAddr).Port
		_ = l.Close()
		return p
	}
}

// echoServer answers TCP with the same bytes, upper-cased prefix to prove the
// backend is reached.
func echoServer(t *testing.T) (addr string, stop func()) {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				_, _ = io.Copy(c, c)
			}(c)
		}
	}()
	_ = ctx
	return l.Addr().String(), func() { cancel(); _ = l.Close() }
}

// udpEcho answers UDP with the same datagram.
func udpEcho(t *testing.T) (addr string, stop func()) {
	t.Helper()
	c, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() {
		buf := make([]byte, 65535)
		for {
			n, addr, err := c.ReadFrom(buf)
			if err != nil {
				close(done)
				return
			}
			_, _ = c.WriteTo(buf[:n], addr)
		}
	}()
	return c.LocalAddr().String(), func() { _ = c.Close(); <-done }
}

// tunnelFixture wires an entry and an exit in one process.
type tunnelFixture struct {
	entryRT *Runtime
	exitRT  *Runtime
	group   *PortGroup
	tcpPort int
	udpAddr string
	tun     model.Tunnel
	cancel  context.CancelFunc
	stop    []func()
}

func newFixture(t *testing.T, transport model.Transport, dir model.Direction, optMut func(*model.Options)) *tunnelFixture {
	t.Helper()
	backend, stopBackend := echoServer(t)
	udpBackend, stopUDP := udpEcho(t)
	carrierPort := freePort(t, "tcp")
	listenPort := freePort(t, "tcp")
	listenUDP := freePort(t, "udp")

	opts := model.Options{}
	if optMut != nil {
		optMut(&opts)
	}
	tun := model.Tunnel{
		ID:          "t-" + string(transport),
		Name:        "test " + string(transport),
		Entry:       "entry-1",
		Exit:        "exit-1",
		Transport:   transport,
		Direction:   dir,
		CarrierPort: carrierPort,
		Token:       "0123456789abcdef0123456789abcdef",
		Enabled:     true,
		Forwards: []model.Forward{
			{ListenPort: listenPort, Protocol: "tcp", Backends: []string{backend}},
			{ListenPort: listenUDP, Protocol: "udp", Backends: []string{udpBackend}},
		},
		Options: opts,
	}

	ctx, cancel := context.WithCancel(context.Background())
	f := &tunnelFixture{cancel: cancel, tcpPort: listenPort, udpAddr: fmt.Sprintf("127.0.0.1:%d", listenUDP), tun: tun}
	f.stop = append(f.stop, stopBackend, stopUDP)

	logf := func(format string, args ...any) { t.Logf(format, args...) }

	// Exit side: listens for the carrier unless the direction is reverse.
	exitBind := fmt.Sprintf("127.0.0.1:%d", carrierPort)
	exitPeer := ""
	if dir == model.Reverse {
		exitPeer = exitBind
		exitBind = ""
	}
	exitRT, err := NewRuntime(RuntimeOptions{
		Tunnel:   tun,
		LocalID:  tun.Exit,
		PeerAddr: exitPeer,
		BindAddr: exitBind,
		CertFile: "",
		Logf:     logf,
	})
	if err != nil {
		t.Fatalf("exit runtime: %v", err)
	}
	f.exitRT = exitRT
	if err := exitRT.Start(ctx); err != nil {
		t.Fatalf("exit start: %v", err)
	}
	sink := NewSink(tun, exitRT, NewStats(), logf)
	go func() { _ = sink.Run(ctx) }()

	entryBind := ""
	entryPeer := fmt.Sprintf("127.0.0.1:%d", carrierPort)
	if dir == model.Reverse {
		entryBind = entryPeer
		entryPeer = ""
	}
	entryRT, err := NewRuntime(RuntimeOptions{
		Tunnel:   tun,
		LocalID:  tun.Entry,
		PeerAddr: entryPeer,
		BindAddr: entryBind,
		Logf:     logf,
	})
	if err != nil {
		t.Fatalf("entry runtime: %v", err)
	}
	f.entryRT = entryRT
	if err := entryRT.Start(ctx); err != nil {
		t.Fatalf("entry start: %v", err)
	}
	// A dial-side runtime started before the peer was ready retries in the
	// background; wait until both ends report a live carrier.
	waitEstablished(t, exitRT, entryRT)

	st := NewStats()
	path := &Path{
		TunnelID: tun.ID,
		Forward:  tun.Forwards[1],
		Open:     entryRT.Open,
		Health:   func() (float64, float64, bool) { return 25, 0, true },
	}
	group := &PortGroup{
		BindAddr: "127.0.0.1",
		Port:     listenUDP,
		Paths:    []*Path{path},
		Stats:    st,
		MaxPerIP: 0,
		Logf:     logf,
	}
	if err := group.Start(ctx); err != nil {
		t.Fatalf("group start: %v", err)
	}
	f.group = group

	// TCP path uses the same runtime but a different port group.
	tcpPath := &Path{
		TunnelID: tun.ID,
		Forward:  tun.Forwards[0],
		Open:     entryRT.Open,
		Health:   func() (float64, float64, bool) { return 25, 0, true },
	}
	tcpGroup := &PortGroup{BindAddr: "127.0.0.1", Port: listenPort, Paths: []*Path{tcpPath}, Stats: st, Logf: logf}
	if err := tcpGroup.Start(ctx); err != nil {
		t.Fatalf("tcp group: %v", err)
	}
	f.stop = append(f.stop, func() {
		_ = tcpGroup.Close()
		_ = group.Close()
		sink.Close()
		_ = entryRT.Close()
		_ = exitRT.Close()
	})
	t.Cleanup(f.Close)
	return f
}

func (f *tunnelFixture) Close() {
	f.cancel()
	for _, s := range f.stop {
		s()
	}
}

// waitEstablished blocks until every runtime reports a live carrier, so the
// reverse-direction tests do not race the dialer's retry loop.
func waitEstablished(t *testing.T, rts ...*Runtime) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		ok := true
		for _, r := range rts {
			if !r.Ready() {
				ok = false
				break
			}
		}
		if ok {
			return
		}
		if time.Now().After(deadline) {
			detail := make([]string, 0, len(rts))
			for _, r := range rts {
				r.mu.Lock()
				detail = append(detail, fmt.Sprintf("dialer=%v mux=%v quic=%v ln=%v sessions=%d qconn=%v last=%q",
					r.isDialer, r.mux, r.quic, r.ln != nil, len(r.sessions), r.qconn != nil, r.LastError()))
				r.mu.Unlock()
			}
			t.Fatalf("carrier not established: %v", detail)
		}
		time.Sleep(25 * time.Millisecond)
	}
}

func TestTunnelTransportsTCPForwarding(t *testing.T) {
	transports := []model.Transport{
		model.TransportTCP, model.TransportTCPMux, model.TransportWS,
		model.TransportWSS, model.TransportWSMux, model.TransportWSSMux,
		model.TransportQUIC, model.TransportKCP, model.TransportUDPFEC,
		model.TransportPCK, model.TransportStealth, model.TransportAuto,
		model.TransportUDP,
	}
	for _, tr := range transports {
		t.Run(string(tr), func(t *testing.T) {
			f := newFixture(t, tr, model.Direct, nil)
			addr := fmt.Sprintf("127.0.0.1:%d", f.tcpPort)
			conn, err := net.DialTimeout("tcp", addr, 10*time.Second)
			if err != nil {
				t.Fatalf("dial %s: %v", addr, err)
			}
			defer conn.Close()
			_ = conn.SetDeadline(time.Now().Add(15 * time.Second))
			payload := []byte("hello through " + string(tr))
			if _, err := conn.Write(payload); err != nil {
				t.Fatalf("write: %v", err)
			}
			got := make([]byte, len(payload))
			if _, err := io.ReadFull(conn, got); err != nil {
				t.Fatalf("read: %v (transport %s, entry: %q, exit: %q)", err, f.entryRT.ActiveTransport(), f.entryRT.LastError(), f.exitRT.LastError())
			}
			if string(got) != string(payload) {
				t.Fatalf("payload mismatch: %q", got)
			}
			if _, err := f.entryRT.ProbeOnce(context.Background(), 5*time.Second); err != nil {
				t.Fatalf("probe: %v", err)
			}
		})
	}
}

func TestTunnelReverseDirection(t *testing.T) {
	for _, tr := range []model.Transport{model.TransportTCP, model.TransportWS, model.TransportKCP} {
		t.Run(string(tr), func(t *testing.T) {
			f := newFixture(t, tr, model.Reverse, nil)
			addr := fmt.Sprintf("127.0.0.1:%d", f.tcpPort)
			conn, err := net.DialTimeout("tcp", addr, 10*time.Second)
			if err != nil {
				t.Fatalf("dial: %v", err)
			}
			defer conn.Close()
			_ = conn.SetDeadline(time.Now().Add(15 * time.Second))
			if _, err := conn.Write([]byte("reverse")); err != nil {
				t.Fatal(err)
			}
			buf := make([]byte, 7)
			if _, err := io.ReadFull(conn, buf); err != nil {
				t.Fatalf("read: %v", err)
			}
			if string(buf) != "reverse" {
				t.Fatalf("got %q", buf)
			}
		})
	}
}

func TestUDPForwarding(t *testing.T) {
	f := newFixture(t, model.TransportTCPMux, model.Direct, nil)
	addr := f.udpAddr
	c, err := net.Dial("udp", addr)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	for i := 0; i < 3; i++ {
		msg := []byte(fmt.Sprintf("datagram-%d", i))
		if _, err := c.Write(msg); err != nil {
			t.Fatal(err)
		}
		_ = c.SetReadDeadline(time.Now().Add(5 * time.Second))
		buf := make([]byte, 64)
		n, err := c.Read(buf)
		if err != nil {
			t.Fatalf("udp read %d: %v", i, err)
		}
		if string(buf[:n]) != string(msg) {
			t.Fatalf("got %q want %q", buf[:n], msg)
		}
	}
}

func TestSmartPathSelectsBestTunnel(t *testing.T) {
	sel := NewSelector()
	now := time.Unix(1000, 0)
	sel.Now = func() time.Time { return now }
	a := CandidateInput{ID: "a", RTTms: 100, Up: true}
	b := CandidateInput{ID: "b", RTTms: 40, Up: true}
	if got := sel.Pick([]CandidateInput{a, b}); got != "b" {
		t.Fatalf("initial pick: %s", got)
	}
	// b degrades slightly; hysteresis keeps it.
	b2 := CandidateInput{ID: "b", RTTms: 45, Up: true}
	for i := 0; i < 5; i++ {
		now = now.Add(2 * time.Second)
		if got := sel.Pick([]CandidateInput{a, b2}); got != "b" {
			t.Fatalf("hysteresis moved the path too early: %s", got)
		}
	}
	// a becomes much better: switch only after the sustain window.
	a2 := CandidateInput{ID: "a", RTTms: 20, Up: true}
	now = now.Add(time.Second)
	_ = sel.Pick([]CandidateInput{a2, b2})
	now = now.Add(31 * time.Second)
	if got := sel.Pick([]CandidateInput{a2, b2}); got != "a" {
		t.Fatalf("expected sustained switch to a, got %s", got)
	}
	// a dies: immediate switch.
	now = now.Add(time.Second)
	a3 := CandidateInput{ID: "a", Up: false}
	if got := sel.Pick([]CandidateInput{a3, b2}); got != "b" {
		t.Fatalf("expected failover to b, got %s", got)
	}
}

func TestScorePenalisesLoss(t *testing.T) {
	if Score(50, 0) >= Score(50, 10) {
		t.Fatal("loss must increase the score")
	}
	if Score(0, 0) <= 0 {
		t.Fatal("score must stay positive")
	}
}

func TestFECControllerAdapts(t *testing.T) {
	c := NewFECController(FECRatio{Data: 10, Parity: 1})
	now := time.Unix(1000, 0)
	c.Now = func() time.Time { return now }
	changed, r := c.Observe(0.1)
	if changed || r.Parity != 1 {
		t.Fatalf("stable loss must not change the ratio: %v %v", changed, r)
	}
	// A jump upwards applies immediately.
	changed, r = c.Observe(12)
	if !changed || r.Parity < 3 {
		t.Fatalf("high loss must raise repair at once: %v %v", changed, r)
	}
	// Recovery needs the sustain window.
	for i := 0; i < 40; i++ {
		now = now.Add(2 * time.Second)
		c.Observe(0)
	}
	cur, _ := c.Current()
	if cur.Parity >= r.Parity {
		t.Fatalf("ratio should have relaxed, got %v", cur)
	}
}

func TestWireHeaderRoundTrip(t *testing.T) {
	var buf bytesBuffer
	h := wire.Header{Kind: wire.KindUDP, Target: "1.2.3.4:53", Src: "5.6.7.8:1234", Forward: 443, ProxyProto: "v2"}
	if err := h.WriteHeader(&buf); err != nil {
		t.Fatal(err)
	}
	got, err := wire.ReadHeader(&buf)
	if err != nil {
		t.Fatal(err)
	}
	if got != h {
		t.Fatalf("got %+v want %+v", got, h)
	}
}

type bytesBuffer struct {
	b []byte
}

func (b *bytesBuffer) Write(p []byte) (int, error) { b.b = append(b.b, p...); return len(p), nil }
func (b *bytesBuffer) Read(p []byte) (int, error) {
	if len(b.b) == 0 {
		return 0, io.EOF
	}
	n := copy(p, b.b)
	b.b = b.b[n:]
	return n, nil
}
