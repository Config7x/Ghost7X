package tunnel

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"sync"
	"time"

	"ghost7x/internal/model"
	"ghost7x/internal/wire"
)

// Sink is the exit side: it accepts streams from the tunnel and connects them
// to the local backends.
type Sink struct {
	Tunnel model.Tunnel
	RT     *Runtime
	Stats  *Stats
	Logf   func(format string, args ...any)

	mu       sync.Mutex
	backends map[int]*backendSet
	udpFlows sync.WaitGroup
	closed   bool
}

type backendSet struct {
	forward model.Forward
	mu      sync.Mutex
	health  map[string]bool
	rr      int
	stop    chan struct{}
}

// NewSink builds the exit-side handler.
func NewSink(t model.Tunnel, rt *Runtime, st *Stats, logf func(string, ...any)) *Sink {
	s := &Sink{Tunnel: t, RT: rt, Stats: st, Logf: logf, backends: map[int]*backendSet{}}
	return s
}

func (s *Sink) logf2(format string, args ...any) {
	if s.Logf != nil {
		s.Logf(format, args...)
	}
}

// Run accepts streams until the context ends.
func (s *Sink) Run(ctx context.Context) error {
	// Start backend health probes.
	for _, f := range s.Tunnel.Forwards {
		bs := &backendSet{forward: f, health: map[string]bool{}, stop: make(chan struct{})}
		for _, b := range f.Backends {
			bs.health[b] = true
		}
		s.mu.Lock()
		s.backends[f.ListenPort] = bs
		s.mu.Unlock()
		go s.probeBackends(ctx, bs)
	}
	for {
		c, err := s.RT.Accept(ctx)
		if err != nil {
			return err
		}
		go s.handle(ctx, c)
	}
}

// probeBackends keeps a live view of which backends answer TCP.
func (s *Sink) probeBackends(ctx context.Context, bs *backendSet) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-bs.stop:
			return
		case <-time.After(15 * time.Second):
		}
		for _, b := range bs.forward.Backends {
			if bs.forward.Proto() == "udp" {
				continue
			}
			ok := false
			for i := 0; i < 2 && !ok; i++ {
				c, err := net.DialTimeout("tcp", b, 2*time.Second)
				if err == nil {
					ok = true
					_ = c.Close()
				}
			}
			bs.mu.Lock()
			was := bs.health[b]
			bs.health[b] = ok
			bs.mu.Unlock()
			if was != ok {
				state := "down"
				if ok {
					state = "up"
				}
				s.logf2("backend %s is %s", b, state)
			}
		}
	}
}

// pickBackend chooses a live backend, rotating between them.
func (bs *backendSet) pickBackend() string {
	bs.mu.Lock()
	defer bs.mu.Unlock()
	if len(bs.forward.Backends) == 0 {
		return ""
	}
	for i := 0; i < len(bs.forward.Backends); i++ {
		idx := (bs.rr + i) % len(bs.forward.Backends)
		b := bs.forward.Backends[idx]
		if bs.health[b] {
			bs.rr = idx + 1
			return b
		}
	}
	bs.rr++
	return bs.forward.Backends[bs.rr%len(bs.forward.Backends)]
}

// LiveBackends lists healthy backends for the status view.
func (s *Sink) LiveBackends() map[int][]string {
	out := map[int][]string{}
	s.mu.Lock()
	defer s.mu.Unlock()
	for port, bs := range s.backends {
		bs.mu.Lock()
		var live []string
		for _, b := range bs.forward.Backends {
			if bs.health[b] {
				live = append(live, b)
			}
		}
		bs.mu.Unlock()
		out[port] = live
	}
	return out
}

// handle dispatches one stream by its header.
func (s *Sink) handle(ctx context.Context, c net.Conn) {
	h, err := wire.ReadHeader(c)
	if err != nil {
		s.logf2("stream header: %v", err)
		_ = c.Close()
		return
	}
	if h.Kind == wire.KindTCP && h.Target == SpeedtestTarget {
		s.serveSpeedtest(c)
		return
	}
	switch h.Kind {
	case wire.KindProbe:
		s.echoProbe(c)
	case wire.KindTCP:
		s.handleTCP(ctx, c, h)
	case wire.KindUDP:
		s.handleUDP(ctx, c, h)
	default:
		_ = c.Close()
	}
}

func (s *Sink) echoProbe(c net.Conn) {
	echoProbeConn(c)
}

// echoProbeConn echoes 8-byte probe tokens until the stream ends or errors.
// It is shared by the exit Sink and the entry-side probe echo loop below.
func echoProbeConn(c net.Conn) {
	defer c.Close()
	_ = c.SetDeadline(time.Now().Add(30 * time.Second))
	buf := make([]byte, 8)
	for {
		if _, err := io.ReadFull(c, buf); err != nil {
			return
		}
		if _, err := c.Write(buf); err != nil {
			return
		}
	}
}

// RunProbeEcho drains carrier streams on a side with no Sink (the entry
// side): probe streams are echoed, anything else is closed. Without it the
// peer's ProbeOnce can never succeed — its streams pile up undrained in the
// runtime queue and the peer reports degraded with loss 100% on a live
// tunnel — so the entry must run this for every tunnel it listens for.
func RunProbeEcho(ctx context.Context, rt *Runtime, logf func(string, ...any)) {
	for {
		c, err := rt.Accept(ctx)
		if err != nil {
			return
		}
		go func(c net.Conn) {
			h, err := wire.ReadHeader(c)
			if err != nil {
				if logf != nil {
					logf("probe echo: stream header: %v", err)
				}
				_ = c.Close()
				return
			}
			if h.Kind != wire.KindProbe {
				if logf != nil {
					logf("probe echo: unexpected stream kind %q, closing", h.Kind)
				}
				_ = c.Close()
				return
			}
			echoProbeConn(c)
		}(c)
	}
}

func (s *Sink) backendSetFor(port int) *backendSet {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.backends[port]
}

func (s *Sink) handleTCP(ctx context.Context, stream net.Conn, h wire.Header) {
	defer stream.Close()
	bs := s.backendSetFor(h.Forward)
	if bs == nil {
		s.logf2("stream for unknown forward port %d", h.Forward)
		return
	}
	backend := bs.pickBackend()
	if backend == "" {
		return
	}
	o := s.Tunnel.Options.Effective()
	dctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	conn, err := dialTCP(dctx, backend, o.MSS, 10*time.Second)
	cancel()
	if err != nil {
		s.Stats.DialError()
		s.logf2("backend %s: %v", backend, err)
		return
	}
	defer conn.Close()
	conn.SetDeadline(time.Time{})
	if h.ProxyProto != "" {
		local := ""
		if la, ok := conn.LocalAddr().(*net.TCPAddr); ok {
			local = la.String()
		}
		if err := writeProxyHeader(stream, conn, h.ProxyProto, h.Src, local); err != nil {
			return
		}
	}
	pipe(conn, stream, s.Stats, h.Forward, nil)
}

func (s *Sink) handleUDP(ctx context.Context, stream net.Conn, h wire.Header) {
	defer stream.Close()
	bs := s.backendSetFor(h.Forward)
	if bs == nil {
		return
	}
	backend := bs.pickBackend()
	if backend == "" || backend == h.Target {
		backend = h.Target
	}
	ra, err := net.ResolveUDPAddr("udp", backend)
	if err != nil {
		s.logf2("udp backend %q: %v", backend, err)
		return
	}
	uc, err := net.DialUDP("udp", nil, ra)
	if err != nil {
		s.Stats.DialError()
		return
	}
	defer uc.Close()
	s.Stats.UDPFlowOpened(h.Forward)
	defer s.Stats.UDPFlowClosed(h.Forward)

	var wg sync.WaitGroup
	wg.Add(2)
	// Stream -> backend.
	go func() {
		defer wg.Done()
		buf := make([]byte, 65535)
		for {
			_ = stream.SetReadDeadline(time.Now().Add(120 * time.Second))
			pkt, err := wire.ReadDatagram(stream, buf)
			if err != nil {
				_ = uc.Close()
				return
			}
			_, _ = uc.Write(pkt)
			s.Stats.Add(h.Forward, int64(len(pkt)), 0)
		}
	}()
	// Backend -> stream.
	go func() {
		defer wg.Done()
		buf := make([]byte, 65535)
		for {
			_ = uc.SetReadDeadline(time.Now().Add(120 * time.Second))
			n, err := uc.Read(buf)
			if err != nil {
				_ = stream.Close()
				return
			}
			if err := wire.WriteDatagram(stream, buf[:n]); err != nil {
				_ = uc.Close()
				return
			}
			s.Stats.Add(h.Forward, 0, int64(n))
		}
	}()
	wg.Wait()
}

// Close stops the backend probes.
func (s *Sink) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return
	}
	s.closed = true
	for _, bs := range s.backends {
		close(bs.stop)
	}
}

// errNoSink is used by callers that must know the exit side is absent.
var errNoSink = errors.New("no sink")

var _ = fmt.Sprintf
