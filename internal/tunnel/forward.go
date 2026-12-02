package tunnel

import (
	"context"
	"errors"
	"io"
	"net"
	"sync"
	"sync/atomic"
	"time"

	"ghost7x/internal/model"
	"ghost7x/internal/wire"
)

// Stats holds the counters one tunnel reports to the panel.
type Stats struct {
	tx      atomic.Int64
	rx      atomic.Int64
	conns   atomic.Int64
	udp     atomic.Int64
	dialErr atomic.Int64
	openTCP atomic.Int64

	mu      sync.Mutex
	perPort map[int]*portCounters
}

// PortCounters is the per-forward live view.
type PortCounters struct {
	TxBytes  int64
	RxBytes  int64
	Conns    int64
	UDPFlows int64
}

// portCounters holds the atomics behind one port's live numbers.
type portCounters struct {
	tx    atomic.Int64
	rx    atomic.Int64
	conns atomic.Int64
	udp   atomic.Int64
}

// NewStats returns empty counters.
func NewStats() *Stats { return &Stats{perPort: map[int]*portCounters{}} }

func (s *Stats) port(p int) *portCounters {
	s.mu.Lock()
	defer s.mu.Unlock()
	pc, ok := s.perPort[p]
	if !ok {
		pc = &portCounters{}
		s.perPort[p] = pc
	}
	return pc
}

// Add traffic to the tunnel totals and to one port.
func (s *Stats) Add(port int, txBytes, rxBytes int64) {
	if txBytes > 0 {
		s.tx.Add(txBytes)
		s.port(port).tx.Add(txBytes)
	}
	if rxBytes > 0 {
		s.rx.Add(rxBytes)
		s.port(port).rx.Add(rxBytes)
	}
}

// ConnOpened / ConnClosed update the concurrency gauges.
func (s *Stats) ConnOpened(port int) {
	s.conns.Add(1)
	s.openTCP.Add(1)
	s.port(port).conns.Add(1)
}

func (s *Stats) ConnClosed(port int) {
	s.conns.Add(-1)
	s.openTCP.Add(-1)
	s.port(port).conns.Add(-1)
}

// UDPFlowOpened / Closed update the UDP flow gauge.
func (s *Stats) UDPFlowOpened(port int) {
	s.udp.Add(1)
	s.port(port).udp.Add(1)
}

func (s *Stats) UDPFlowClosed(port int) {
	s.udp.Add(-1)
	s.port(port).udp.Add(-1)
}

// DialError records a failed outbound dial.
func (s *Stats) DialError() { s.dialErr.Add(1) }

// Snapshot returns totals for the status document.
func (s *Stats) Snapshot() (tx, rx, conns, udp, dialErr int64) {
	return s.tx.Load(), s.rx.Load(), s.openTCP.Load(), s.udp.Load(), s.dialErr.Load()
}

// PortSnapshot returns the per-port numbers.
func (s *Stats) PortSnapshot() map[int]PortCounters {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := map[int]PortCounters{}
	for k, v := range s.perPort {
		out[k] = PortCounters{
			TxBytes:  v.tx.Load(),
			RxBytes:  v.rx.Load(),
			Conns:    v.conns.Load(),
			UDPFlows: v.udp.Load(),
		}
	}
	return out
}

// Path is one candidate route for new connections: a tunnel's stream opener
// plus the health numbers the selector scores.
type Path struct {
	TunnelID string
	Forward  model.Forward
	Open     func(ctx context.Context, h wire.Header) (net.Conn, error)
	Health   func() (rttMs, lossPct float64, up bool)
}

// FirstBackend returns the primary backend or "" when none is set.
func (p *Path) FirstBackend() string {
	if len(p.Forward.Backends) == 0 {
		return ""
	}
	return p.Forward.Backends[0]
}

// PortGroup binds one port on the entry and routes each new connection over
// the selected path. A group with a single path is a plain tunnel; with
// several it is a Smart Path Selection group.
type PortGroup struct {
	BindAddr string
	Port     int
	Smart    bool
	Paths    []*Path
	Selector *Selector
	Stats    *Stats
	Limit    *RateLimiter
	MaxPerIP int
	Logf     func(format string, args ...any)

	mu        sync.Mutex
	perIP     map[string]int
	tcpLn     net.Listener
	udpConn   *net.UDPConn
	flows     map[string]*udpFlow
	closed    atomic.Bool
	wg        sync.WaitGroup
	signature string
}

// CandidateView is one measured smart-path candidate as the agent reports it.
type CandidateView struct {
	TunnelID string
	Score    float64
	RTTms    float64
	LossPct  float64
	Up       bool
}

// SetSignature stores the configuration fingerprint the manager uses to
// decide whether the bound socket can be kept.
func (g *PortGroup) SetSignature(sig string) {
	g.mu.Lock()
	g.signature = sig
	g.mu.Unlock()
}

// Signature returns the stored configuration fingerprint.
func (g *PortGroup) Signature() string {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.signature
}

// Candidates scores every path of a smart group for the status report.
func (g *PortGroup) Candidates() []CandidateView {
	var scores map[string]float64
	if g.Selector != nil {
		scores = g.Selector.CandidateScores()
	}
	out := make([]CandidateView, 0, len(g.Paths))
	for _, p := range g.Paths {
		rtt, loss, up := 0.0, 100.0, false
		if p.Health != nil {
			rtt, loss, up = p.Health()
		}
		c := CandidateView{TunnelID: p.TunnelID, RTTms: rtt, LossPct: loss, Up: up, Score: Score(rtt, loss)}
		if s, ok := scores[p.TunnelID]; ok {
			c.Score = s
		}
		out = append(out, c)
	}
	return out
}

// SelectorState reports the chosen path, why it was chosen and when.
func (g *PortGroup) SelectorState() (string, string, time.Time) {
	if g.Selector == nil {
		return "", "", time.Time{}
	}
	return g.Selector.State()
}

type udpFlow struct {
	// ch queues client datagrams until the tunnel stream is open, so the
	// first packets of a flow are not lost while the carrier dials.
	ch     chan []byte
	client *net.UDPAddr
	last   atomic.Int64 // unix nano
	port   int
	// conn is written once by runUDPFlow under g.mu and read by closeFlow.
	conn net.Conn
}

func (g *PortGroup) logf2(format string, args ...any) {
	if g.Logf != nil {
		g.Logf(format, args...)
	}
}

// Proto reports tcp/udp/both from the first path's forward rule.
func (g *PortGroup) Proto() string {
	if len(g.Paths) == 0 {
		return "tcp"
	}
	return g.Paths[0].Forward.Proto()
}

// Start opens the listeners for this group.
func (g *PortGroup) Start(ctx context.Context) error {
	g.perIP = map[string]int{}
	g.flows = map[string]*udpFlow{}
	addr := net.JoinHostPort(g.BindAddr, itoa(g.Port))
	proto := g.Proto()
	var firstErr error
	if proto == "tcp" || proto == "both" {
		ln, err := net.Listen("tcp", addr)
		if err != nil {
			firstErr = err
		} else {
			g.tcpLn = ln
			g.wg.Add(1)
			go g.acceptTCP(ctx)
		}
	}
	if proto == "udp" || proto == "both" {
		ua, err := net.ResolveUDPAddr("udp", addr)
		if err == nil {
			uc, err2 := net.ListenUDP("udp", ua)
			if err2 != nil {
				if firstErr == nil {
					firstErr = err2
				}
			} else {
				g.udpConn = uc
				g.wg.Add(1)
				go g.readUDP(ctx)
			}
		}
	}
	if g.tcpLn == nil && g.udpConn == nil {
		if firstErr == nil {
			firstErr = errors.New("no listener started")
		}
		return firstErr
	}
	if firstErr != nil {
		g.logf2("port %d: %v", g.Port, firstErr)
	}
	return nil
}

// Close stops the listeners.
func (g *PortGroup) Close() error {
	if g.closed.Swap(true) {
		return nil
	}
	if g.tcpLn != nil {
		_ = g.tcpLn.Close()
	}
	if g.udpConn != nil {
		_ = g.udpConn.Close()
	}
	g.mu.Lock()
	for _, f := range g.flows {
		_ = f.conn.Close()
	}
	g.flows = map[string]*udpFlow{}
	g.mu.Unlock()
	return nil
}

// choose picks the path for a new connection.
func (g *PortGroup) choose() *Path {
	if len(g.Paths) == 0 {
		return nil
	}
	if g.Smart && len(g.Paths) > 1 && g.Selector != nil {
		cands := make([]CandidateInput, 0, len(g.Paths))
		for _, p := range g.Paths {
			rtt, loss, up := p.Health()
			cands = append(cands, CandidateInput{ID: p.TunnelID, RTTms: rtt, LossPct: loss, Up: up})
		}
		id := g.Selector.Pick(cands)
		for _, p := range g.Paths {
			if p.TunnelID == id {
				return p
			}
		}
	}
	// No smart selection: use the first path that reports up, else the first.
	for _, p := range g.Paths {
		if _, _, up := p.Health(); up {
			return p
		}
	}
	return g.Paths[0]
}

func (g *PortGroup) acceptTCP(ctx context.Context) {
	defer g.wg.Done()
	for {
		c, err := g.tcpLn.Accept()
		if err != nil {
			if g.closed.Load() {
				return
			}
			time.Sleep(50 * time.Millisecond)
			continue
		}
		if tc, ok := c.(*net.TCPConn); ok {
			_ = tc.SetKeepAlive(true)
			_ = tc.SetKeepAlivePeriod(30 * time.Second)
		}
		go g.handleTCP(ctx, c)
	}
}

// allowIP enforces MaxPerIP.
func (g *PortGroup) allowIP(addr string) bool {
	if g.MaxPerIP <= 0 {
		return true
	}
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		host = addr
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.perIP[host] >= g.MaxPerIP {
		return false
	}
	g.perIP[host]++
	return true
}

func (g *PortGroup) releaseIP(addr string) {
	if g.MaxPerIP <= 0 {
		return
	}
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		host = addr
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if n := g.perIP[host]; n <= 1 {
		delete(g.perIP, host)
	} else {
		g.perIP[host] = n - 1
	}
}

func (g *PortGroup) handleTCP(ctx context.Context, client net.Conn) {
	clientAddr := client.RemoteAddr().String()
	if !g.allowIP(clientAddr) {
		_ = client.Close()
		g.logf2("port %d: connection limit reached for %s", g.Port, clientAddr)
		return
	}
	defer g.releaseIP(clientAddr)
	p := g.choose()
	if p == nil {
		_ = client.Close()
		return
	}
	h := wire.Header{
		Kind:       wire.KindTCP,
		Target:     p.FirstBackend(),
		Src:        clientAddr,
		ProxyProto: p.Forward.ProxyProto,
		Forward:    g.Port,
	}
	g.Stats.ConnOpened(g.Port)
	defer g.Stats.ConnClosed(g.Port)
	dctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	stream, err := p.Open(dctx, h)
	cancel()
	if err != nil {
		g.Stats.DialError()
		g.logf2("port %d: tunnel %s: cannot open stream: %v", g.Port, p.TunnelID, err)
		_ = client.Close()
		return
	}
	defer stream.Close()
	pipe(client, stream, g.Stats, g.Port, g.Limit)
}

// pipe copies both ways until either side ends, counting bytes.
func pipe(client, stream net.Conn, st *Stats, port int, lim *RateLimiter) {
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		r := io.Reader(client)
		if lim != nil {
			r = lim.WrapReader(r)
		}
		n, _ := io.Copy(stream, r)
		st.Add(port, n, 0)
		closeWrite(stream)
	}()
	go func() {
		defer wg.Done()
		r := io.Reader(stream)
		if lim != nil {
			r = lim.WrapReader(r)
		}
		n, _ := io.Copy(client, r)
		st.Add(port, 0, n)
		closeWrite(client)
	}()
	wg.Wait()
}

func closeWrite(c net.Conn) {
	if cw, ok := c.(interface{ CloseWrite() error }); ok {
		_ = cw.CloseWrite()
		return
	}
	_ = c.Close()
}

// readUDP reads client datagrams and routes them over tunnel streams.
func (g *PortGroup) readUDP(ctx context.Context) {
	defer g.wg.Done()
	buf := make([]byte, 65535)
	for {
		n, addr, err := g.udpConn.ReadFromUDP(buf)
		if err != nil {
			if g.closed.Load() {
				return
			}
			continue
		}
		key := addr.String()
		g.mu.Lock()
		f := g.flows[key]
		if f == nil {
			f = &udpFlow{client: addr, port: g.Port, ch: make(chan []byte, 64)}
			g.flows[key] = f
			go g.runUDPFlow(ctx, f, key)
		}
		g.mu.Unlock()
		f.last.Store(time.Now().UnixNano())
		pkt := append([]byte(nil), buf[:n]...)
		select {
		case f.ch <- pkt:
			g.Stats.Add(g.Port, int64(n), 0)
		default:
			// Queue full: the path is slower than the client. Dropping is the
			// correct UDP behaviour here.
		}
	}
}

// runUDPFlow opens the stream for one client and pumps both directions.
func (g *PortGroup) runUDPFlow(ctx context.Context, f *udpFlow, key string) {
	p := g.choose()
	if p == nil {
		g.closeFlow(key)
		return
	}
	h := wire.Header{Kind: wire.KindUDP, Target: p.FirstBackend(), Src: f.client.String(), Forward: g.Port}
	dctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	stream, err := p.Open(dctx, h)
	cancel()
	if err != nil {
		g.Stats.DialError()
		g.logf2("port %d: udp flow %s: %v", g.Port, key, err)
		g.closeFlow(key)
		return
	}
	g.mu.Lock()
	if _, still := g.flows[key]; !still {
		g.mu.Unlock()
		_ = stream.Close()
		return
	}
	f.conn = stream
	g.mu.Unlock()
	g.Stats.UDPFlowOpened(g.Port)
	defer g.Stats.UDPFlowClosed(g.Port)
	defer g.closeFlow(key)
	defer stream.Close()

	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for {
			select {
			case pkt, ok := <-f.ch:
				if !ok {
					_ = stream.Close()
					return
				}
				_ = stream.SetWriteDeadline(time.Now().Add(10 * time.Second))
				if err := wire.WriteDatagram(stream, pkt); err != nil {
					_ = stream.Close()
					return
				}
			case <-ctx.Done():
				return
			}
		}
	}()
	go func() {
		defer wg.Done()
		rbuf := make([]byte, 65535)
		for {
			_ = stream.SetReadDeadline(time.Now().Add(60 * time.Second))
			pkt, err := wire.ReadDatagram(stream, rbuf)
			if err != nil {
				_ = stream.Close()
				return
			}
			if _, err := g.udpConn.WriteToUDP(pkt, f.client); err != nil {
				_ = stream.Close()
				return
			}
			g.Stats.Add(g.Port, 0, int64(len(pkt)))
		}
	}()
	wg.Wait()
}

func (g *PortGroup) closeFlow(key string) {
	g.mu.Lock()
	f := g.flows[key]
	delete(g.flows, key)
	g.mu.Unlock()
	if f != nil {
		close(f.ch)
		if f.conn != nil {
			_ = f.conn.Close()
		}
	}
}

// ReapUDP drops flows idle for longer than maxIdle.
func (g *PortGroup) ReapUDP(maxIdle time.Duration) {
	cut := time.Now().Add(-maxIdle).UnixNano()
	g.mu.Lock()
	var dead []string
	for k, f := range g.flows {
		if f.last.Load() < cut {
			dead = append(dead, k)
		}
	}
	g.mu.Unlock()
	for _, k := range dead {
		g.closeFlow(k)
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [8]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
