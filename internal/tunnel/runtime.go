package tunnel

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"sync"
	"sync/atomic"
	"time"

	"github.com/hashicorp/yamux"
	"github.com/quic-go/quic-go"

	"ghost7x/internal/model"
	"ghost7x/internal/wire"
)

// Runtime is one tunnel's carrier engine on this host. It owns the carrier
// side (dialer or listener), the record layer and the multiplexing, and hands
// out authenticated streams.
type Runtime struct {
	cfg      model.Tunnel
	ccfg     CarrierConfig
	sec      SecureOptions
	isDialer bool
	mux      bool
	quic     bool
	state    *carrierState

	// chain is the primary transport followed by the fallbacks, in the
	// order the operator configured them. The dialer rotates through the
	// rotatable members when the current one keeps failing; the listener
	// additionally binds one opposite-family member so a rotated dialer
	// has something to reach.
	chain      []model.Transport
	chainIdx   int
	failStreak int
	cfgMu      sync.Mutex

	ln       rawListener
	extraLns []rawListener
	qln      *quicRawListener

	mu       sync.Mutex
	sessions []*yamux.Session
	last     *yamux.Session
	qconn    *quic.Conn

	streams chan net.Conn
	ctx     context.Context
	cancel  context.CancelFunc
	closed  atomic.Bool

	logf func(format string, args ...any)

	active       atomic.Value // string: transport that last carried a stream successfully
	lastErr      atomic.Value // string
	lastIncoming atomic.Int64 // unix nano of the last accepted carrier stream
}

// RuntimeOptions collects what the agent knows about the local side.
type RuntimeOptions struct {
	Tunnel   model.Tunnel
	LocalID  string // server ID of this host
	PeerAddr string // address of the peer for the carrier (host:port)
	BindAddr string // address to bind on this host
	CertFile string
	KeyFile  string
	SNI      string
	Logf     func(format string, args ...any)
}

// NewRuntime builds the carrier engine for one tunnel. Nothing listens or
// dials until Start is called.
func NewRuntime(o RuntimeOptions) (*Runtime, error) {
	t := o.Tunnel
	if !t.Transport.IsImplemented() {
		return nil, fmt.Errorf("transport %q is not implemented in this build", t.Transport)
	}
	o2 := t.Options.Effective()
	cfg := CarrierConfig{
		Transport: t.Transport,
		Address:   o.BindAddr,
		Options:   o2,
		SNI:       o.SNI,
		BlockKey:  deriveHKDF([]byte(t.Token), "ghost7x/kcp-block", nil, 32),
		Spoof:     o2.SpoofSource,
		Logf:      o.Logf,
	}
	isDialer := t.CarrierDialerSide() == o.LocalID
	if isDialer {
		cfg.Address = o.PeerAddr
	}
	if t.Transport.NeedsTLS() || t.Transport == model.TransportQUIC {
		tc, err := SelfSignedTLS(o.CertFile, o.KeyFile, []string{hostOf(cfg.Address), o.SNI, "localhost"})
		if err != nil {
			return nil, err
		}
		cfg.TLS = tc
	}
	r := &Runtime{
		cfg:      t,
		ccfg:     cfg,
		sec:      SecureOptionsFor(t, o2),
		isDialer: isDialer,
		quic:     t.Transport == model.TransportQUIC,
		state:    newCarrierState(cfg),
		streams:  make(chan net.Conn, 128),
		logf:     o.Logf,
		chain:    transportChain(t),
	}
	r.mux = !r.quic && (t.Transport.IsMux() || t.EffDirection() == model.Reverse)
	if t.Transport == model.TransportAuto {
		r.mux = true
	}
	r.active.Store(string(t.Transport))
	r.lastErr.Store("")
	return r, nil
}

// transportChain is the primary transport followed by the configured
// fallbacks, de-duplicated and limited to transports this build implements.
func transportChain(t model.Tunnel) []model.Transport {
	seen := map[model.Transport]bool{}
	var out []model.Transport
	for _, tr := range append([]model.Transport{t.Transport}, t.Fallbacks...) {
		if tr == "" || seen[tr] || !tr.IsImplemented() {
			continue
		}
		seen[tr] = true
		out = append(out, tr)
	}
	if len(out) == 0 {
		out = []model.Transport{model.TransportTCPMux}
	}
	return out
}

// rotatableTransport reports whether a transport can take part in fallback
// rotation: a multiplexed, non-QUIC, non-raw carrier whose dial and listen
// paths share the runtime's mux machinery. QUIC has its own connection
// handling, raw carriers need privileges, and "auto" already rotates
// internally — none of them can be swapped in by rebuilding the carrier
// state.
func rotatableTransport(tr model.Transport) bool {
	switch tr {
	case model.TransportTCPMux, model.TransportWSMux, model.TransportWSSMux,
		model.TransportKCP, model.TransportUDPFEC, model.TransportUDP:
		return true
	}
	return false
}

// TransportChain returns the fallback chain this runtime was built with.
func (r *Runtime) TransportChain() []model.Transport {
	r.cfgMu.Lock()
	defer r.cfgMu.Unlock()
	return append([]model.Transport(nil), r.chain...)
}

// CurrentTransport returns the transport the dialer is currently trying.
func (r *Runtime) CurrentTransport() model.Transport {
	r.cfgMu.Lock()
	defer r.cfgMu.Unlock()
	if r.chainIdx >= 0 && r.chainIdx < len(r.chain) {
		return r.chain[r.chainIdx]
	}
	return r.cfg.Transport
}

// ListenerCount is the number of carrier listeners bound (primary + extras).
func (r *Runtime) ListenerCount() int {
	return 1 + len(r.extraLns)
}

// currentConfig snapshots the carrier config and state for one dial.
func (r *Runtime) currentConfig() (CarrierConfig, *carrierState) {
	r.cfgMu.Lock()
	defer r.cfgMu.Unlock()
	return r.ccfg, r.state
}

// noteDialSuccess resets the failure streak after a working dial.
func (r *Runtime) noteDialSuccess() {
	r.cfgMu.Lock()
	r.failStreak = 0
	r.cfgMu.Unlock()
}

// noteDialFailure counts a failed dial and rotates to the next rotatable
// transport in the chain once the streak reaches three, so a dead transport
// is not retried forever. It returns true when a rotation happened.
func (r *Runtime) noteDialFailure() bool {
	r.cfgMu.Lock()
	defer r.cfgMu.Unlock()
	r.failStreak++
	if r.failStreak < 3 {
		return false
	}
	for i := 1; i <= len(r.chain); i++ {
		next := (r.chainIdx + i) % len(r.chain)
		if next == r.chainIdx {
			break
		}
		if !rotatableTransport(r.chain[next]) {
			continue
		}
		r.chainIdx = next
		r.failStreak = 0
		r.ccfg.Transport = r.chain[next]
		r.state = newCarrierState(r.ccfg)
		return true
	}
	return false
}

// SecureOptionsFor maps tunnel options to record-layer options.
func SecureOptionsFor(t model.Tunnel, o model.Options) SecureOptions {
	return SecureOptions{
		Token:          []byte(t.Token),
		Encryption:     o.Encryption,
		TimeKeySeconds: o.TimeKeySeconds,
		Stealth:        t.Transport == model.TransportStealth,
		DupCount:       o.Duplicate,
		DupGapMs:       o.DuplicateGap,
	}
}

func (r *Runtime) logDebug(format string, args ...any) {
	if r.logf != nil {
		r.logf(format, args...)
	}
}

// ActiveTransport reports the transport that last worked.
func (r *Runtime) ActiveTransport() string {
	v, _ := r.active.Load().(string)
	return v
}

// LastError reports the last carrier error, trimmed for the status document.
func (r *Runtime) LastError() string {
	v, _ := r.lastErr.Load().(string)
	return v
}

func (r *Runtime) setErr(err error) {
	if err == nil {
		r.lastErr.Store("")
		return
	}
	msg := err.Error()
	if len(msg) > 300 {
		msg = msg[:300]
	}
	r.lastErr.Store(msg)
}

func yamuxConfig() *yamux.Config {
	c := yamux.DefaultConfig()
	c.EnableKeepAlive = true
	c.KeepAliveInterval = 10 * time.Second
	c.ConnectionWriteTimeout = 30 * time.Second
	c.MaxStreamWindowSize = 8 * 1024 * 1024
	c.StreamCloseTimeout = time.Minute
	c.LogOutput = io.Discard
	c.AcceptBacklog = 1024
	return c
}

// Start binds or dials, depending on which side this host is, and begins
// accepting streams. It returns once the listener is ready (or the first dial
// was attempted), not when the carrier is established.
func (r *Runtime) Start(ctx context.Context) error {
	r.ctx, r.cancel = context.WithCancel(ctx)
	if !r.isDialer {
		ln, err := listenRawCarrier(r.ccfg)
		if err != nil {
			r.setErr(err)
			return err
		}
		r.ln = ln
		if q, ok := ln.(*quicRawListener); ok {
			r.qln = q
		}
		go r.acceptLoopOn(ln)
		r.bindFallbackListener()
		go r.superviseListener()
		if r.mux || r.quic {
			return nil
		}
		return nil
	}
	if r.mux {
		// Try the first session right away so a bad config shows up in the
		// status immediately, but never fail: the peer may still be booting
		// (this is the normal case in reverse direction). The keeper retries.
		if _, err := r.ensureSession(r.ctx); err != nil {
			r.setErr(err)
			r.logDebug("first carrier attempt failed: %v", err)
		}
		go r.keeper()
		return nil
	}
	if r.quic {
		if conn, err := r.state.quic.get(r.ctx); err != nil {
			r.setErr(err)
			r.logDebug("first QUIC attempt failed: %v", err)
		} else {
			r.mu.Lock()
			r.qconn = conn
			r.mu.Unlock()
			go r.pumpQUIC(conn)
		}
		go r.keeper()
		return nil
	}
	// Single-stream dialer: nothing to start; each Open dials.
	return nil
}

// bindFallbackListener binds one extra listener for the first chain member
// of the opposite address family (UDP when the primary is TCP and vice
// versa), so a dialer that rotated to it has something to reach. Two TCP
// carriers cannot share one port and neither can two UDP ones, so at most
// one extra listener is possible without demultiplexing by first bytes —
// that is the documented limit of fallback listening in this version.
func (r *Runtime) bindFallbackListener() {
	primaryUDP := r.cfg.Transport.IsUDP()
	for _, tr := range r.chain[1:] {
		if !rotatableTransport(tr) {
			continue
		}
		if tr.IsUDP() == primaryUDP {
			continue // same family cannot share the carrier port
		}
		cfg := r.ccfg
		cfg.Transport = tr
		ln, err := listenRawCarrier(cfg)
		if err != nil {
			r.logDebug("fallback listener %s: %v", tr, err)
			continue
		}
		r.extraLns = append(r.extraLns, ln)
		r.logDebug("fallback listener %s bound", tr)
		go r.acceptLoopOn(ln)
		return
	}
}

// superviseListener logs listener death and allows a later restart.
func (r *Runtime) superviseListener() {
	<-r.ctx.Done()
	if r.ln != nil {
		_ = r.ln.Close()
	}
	for _, ln := range r.extraLns {
		_ = ln.Close()
	}
}

// acceptLoopOn accepts carrier connections on one listener.
func (r *Runtime) acceptLoopOn(ln rawListener) {
	for {
		c, err := ln.Accept(r.ctx)
		if err != nil {
			if r.ctx.Err() != nil || errors.Is(err, net.ErrClosed) {
				return
			}
			time.Sleep(100 * time.Millisecond)
			continue
		}
		go r.handleIncoming(c)
	}
}

// handleIncoming handshakes one raw carrier connection and routes it to the
// multiplexer or straight into the stream queue.
func (r *Runtime) handleIncoming(raw net.Conn) {
	raw.SetDeadline(time.Now().Add(20 * time.Second))
	sc, err := ServerHandshake(raw, r.sec)
	if err != nil {
		_ = raw.Close()
		r.setErr(err)
		r.logDebug("carrier handshake failed: %v", err)
		return
	}
	sc.SetDeadline(time.Time{})
	if r.mux {
		sess, err := yamux.Server(sc, yamuxConfig())
		if err != nil {
			_ = sc.Close()
			r.setErr(err)
			return
		}
		r.addSession(sess)
		r.lastIncoming.Store(time.Now().UnixNano())
		go r.pumpMux(sess)
		r.setErr(nil)
		return
	}
	r.setErr(nil)
	r.lastIncoming.Store(time.Now().UnixNano())
	r.deliver(sc)
}

// keeper keeps a dial-side session alive with backoff.
func (r *Runtime) keeper() {
	backoff := 250 * time.Millisecond
	for {
		select {
		case <-r.ctx.Done():
			return
		case <-time.After(backoff):
		}
		if r.healthy() {
			backoff = time.Second
			continue
		}
		if err := r.reconnect(r.ctx); err != nil {
			r.setErr(err)
			if backoff < 20*time.Second {
				backoff *= 2
			}
			continue
		}
		backoff = time.Second
	}
}

// Kick forces a dial-side reconnect when the carrier is unhealthy. It is a
// no-op on the listening side, which waits for the peer to dial instead.
func (r *Runtime) Kick(ctx context.Context) error {
	if !r.isDialer || r.healthy() {
		return nil
	}
	err := r.reconnect(ctx)
	r.setErr(err)
	return err
}

// reconnect opens a fresh dial-side carrier for the configured transport.
func (r *Runtime) reconnect(ctx context.Context) error {
	if !r.isDialer {
		return nil
	}
	if r.quic {
		r.state.quic.close()
		conn, err := r.state.quic.get(ctx)
		if err != nil {
			return err
		}
		r.mu.Lock()
		old := r.qconn
		r.qconn = conn
		r.mu.Unlock()
		if old != nil && old != conn {
			_ = old.CloseWithError(0, "")
		}
		go r.pumpQUIC(conn)
		return nil
	}
	if r.mux {
		_, err := r.ensureSession(ctx)
		return err
	}
	return nil
}

// Established reports whether a carrier is currently usable.
func (r *Runtime) Established() bool {
	if r.isDialer {
		return r.healthy()
	}
	if r.mux || r.quic {
		// A mux/QUIC session lives for hours after a single accept, so
		// the last-accept timestamp goes stale 90 s later even though the
		// session is alive (0.3.8: a reverse listener sat at "connecting"
		// forever while probes succeeded and traffic flowed). Session
		// liveness is the established signal, as in Ready().
		return r.healthy()
	}
	// Single-stream listener: streams are short-lived, so a recent stream is
	// the only evidence. Fall back to listener health.
	return r.ln != nil
}

// Ready reports whether this host holds a live carrier link to its peer,
// counting an accepted (or established) carrier as well as traffic.
func (r *Runtime) Ready() bool {
	if r.isDialer {
		if r.mux || r.quic {
			return r.healthy()
		}
		// Single-stream dialer: there is no long-lived carrier, every Open
		// dials the peer afresh, so the side is ready as soon as it is set up.
		return true
	}
	if r.mux || r.quic {
		return r.healthy()
	}
	return r.ln != nil
}

// StreamCount is the number of live multiplexed streams, for the status view.
func (r *Runtime) StreamCount() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.quic {
		return 0
	}
	n := 0
	for _, s := range r.sessions {
		if !s.IsClosed() {
			n += s.NumStreams()
		}
	}
	return n
}

// StreamLimit is the configured maximum (yamux accepts up to its backlog).
func (r *Runtime) StreamLimit() int { return 1024 }

func (r *Runtime) healthy() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.quic {
		if r.isDialer {
			return r.qconn != nil && r.qconn.Context().Err() == nil
		}
		// A QUIC listener holds no single connection; it is healthy while
		// its listener is open.
		return r.qln != nil
	}
	for _, s := range r.sessions {
		if !s.IsClosed() {
			return true
		}
	}
	return false
}

func (r *Runtime) addSession(s *yamux.Session) {
	r.mu.Lock()
	defer r.mu.Unlock()
	// Drop sessions that have been closed.
	live := r.sessions[:0]
	for _, x := range r.sessions {
		if !x.IsClosed() {
			live = append(live, x)
		}
	}
	r.sessions = append(live, s)
	r.last = s
}

func (r *Runtime) newestSession() *yamux.Session {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i := len(r.sessions) - 1; i >= 0; i-- {
		if !r.sessions[i].IsClosed() {
			return r.sessions[i]
		}
	}
	return nil
}

// ensureSession returns a live dial-side yamux session, dialing if needed.
// Only the dialer side may call this. Consecutive dial failures rotate the
// carrier to the next transport in the fallback chain (see noteDialFailure).
func (r *Runtime) ensureSession(ctx context.Context) (*yamux.Session, error) {
	if s := r.newestSession(); s != nil {
		return s, nil
	}
	ccfg, state := r.currentConfig()
	raw, err := dialRawCarrier(ctx, ccfg, state)
	if err != nil {
		if r.noteDialFailure() {
			r.logDebug("primary carrier failing, trying fallback %s", r.CurrentTransport())
		}
		return nil, err
	}
	// A datagram carrier (KCP) connects without a peer, so the handshake
	// needs its own deadline or the first dial would block forever.
	_ = raw.SetDeadline(time.Now().Add(10 * time.Second))
	sc, err := ClientHandshake(raw, r.sec)
	if err != nil {
		_ = raw.Close()
		if r.noteDialFailure() {
			r.logDebug("primary carrier failing, trying fallback %s", r.CurrentTransport())
		}
		return nil, err
	}
	_ = sc.SetDeadline(time.Time{})
	sess, err := yamux.Client(sc, yamuxConfig())
	if err != nil {
		_ = sc.Close()
		return nil, err
	}
	r.addSession(sess)
	go r.pumpMux(sess)
	if name := TransportOf(raw); name != "" {
		r.active.Store(name)
	}
	r.setErr(nil)
	r.noteDialSuccess()
	return sess, nil
}

// pumpMux feeds accepted streams from one mux session into the queue.
func (r *Runtime) pumpMux(s *yamux.Session) {
	for {
		st, err := s.AcceptStream()
		if err != nil {
			return
		}
		r.deliver(st)
	}
}

// pumpQUIC accepts streams the listening side opened (reverse direction).
// Every QUIC stream carries its own token handshake, like every other
// carrier, so a stream from anyone without the token is rejected.
func (r *Runtime) pumpQUIC(conn *quic.Conn) {
	for {
		st, err := conn.AcceptStream(r.ctx)
		if err != nil {
			return
		}
		go r.handleIncoming(&quicStreamConn{st: st, conn: conn})
	}
}

func (r *Runtime) deliver(c net.Conn) {
	select {
	case r.streams <- c:
	case <-r.ctx.Done():
		_ = c.Close()
	}
}

// Open opens an authenticated stream and writes the header.
func (r *Runtime) Open(ctx context.Context, h wire.Header) (net.Conn, error) {
	c, err := r.openRawStream(ctx)
	if err != nil {
		r.setErr(err)
		return nil, err
	}
	c.SetWriteDeadline(time.Now().Add(15 * time.Second))
	if err := h.WriteHeader(c); err != nil {
		_ = c.Close()
		return nil, err
	}
	c.SetWriteDeadline(time.Time{})
	return c, nil
}

// openRawStream returns a stream or carrier connection without a header.
func (r *Runtime) openRawStream(ctx context.Context) (net.Conn, error) {
	switch {
	case r.mux:
		var sess *yamux.Session
		var err error
		if r.isDialer {
			sess, err = r.ensureSession(ctx)
		} else {
			sess = r.newestSession()
			if sess == nil {
				return nil, errors.New("no carrier session yet")
			}
		}
		if err != nil {
			return nil, err
		}
		st, err := sess.OpenStream()
		if err != nil {
			return nil, err
		}
		return st, nil
	case r.quic:
		var conn *quic.Conn
		if r.isDialer {
			c, err := r.state.quic.get(ctx)
			if err != nil {
				return nil, err
			}
			conn = c
		} else {
			if r.qln != nil {
				conn = r.qln.latestConn()
			}
			if conn == nil {
				r.mu.Lock()
				conn = r.qconn
				r.mu.Unlock()
			}
			if conn == nil {
				return nil, errors.New("no QUIC carrier yet")
			}
		}
		st, err := conn.OpenStreamSync(ctx)
		if err != nil {
			return nil, err
		}
		qc := &quicStreamConn{st: st, conn: conn}
		_ = qc.SetDeadline(time.Now().Add(20 * time.Second))
		sc, err := ClientHandshake(qc, r.sec)
		if err != nil {
			_ = qc.Close()
			return nil, err
		}
		_ = sc.SetDeadline(time.Time{})
		return sc, nil
	default:
		raw, err := dialRawCarrier(ctx, r.ccfg, r.state)
		if err != nil {
			return nil, err
		}
		raw.SetDeadline(time.Now().Add(20 * time.Second))
		sc, err := ClientHandshake(raw, r.sec)
		if err != nil {
			_ = raw.Close()
			return nil, err
		}
		sc.SetDeadline(time.Time{})
		if name := TransportOf(raw); name != "" {
			r.active.Store(name)
		}
		return sc, nil
	}
}

// Accept returns the next authenticated stream opened by the peer.
func (r *Runtime) Accept(ctx context.Context) (net.Conn, error) {
	select {
	case c := <-r.streams:
		return c, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-r.ctx.Done():
		return nil, net.ErrClosed
	}
}

// Close tears down the carrier.
func (r *Runtime) Close() error {
	if r.closed.Swap(true) {
		return nil
	}
	if r.cancel != nil {
		r.cancel()
	}
	if r.ln != nil {
		_ = r.ln.Close()
	}
	for _, ln := range r.extraLns {
		_ = ln.Close()
	}
	r.mu.Lock()
	for _, s := range r.sessions {
		_ = s.Close()
	}
	r.sessions = nil
	if r.qconn != nil {
		_ = r.qconn.CloseWithError(0, "")
		r.qconn = nil
	}
	r.mu.Unlock()
	r.state.quic.close()
	return nil
}

// ProbeOnce measures one round trip through the tunnel. The peer echoes an
// 8-byte token on a probe stream.
func (r *Runtime) ProbeOnce(ctx context.Context, timeout time.Duration) (time.Duration, error) {
	cctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	c, err := r.Open(cctx, wire.Header{Kind: wire.KindProbe, Target: "probe"})
	if err != nil {
		return 0, err
	}
	defer c.Close()
	deadline := time.Now().Add(timeout)
	_ = c.SetDeadline(deadline)
	token := make([]byte, 8)
	for i := range token {
		token[i] = byte(time.Now().UnixNano() >> (8 * (i % 8)))
	}
	start := time.Now()
	if _, err := c.Write(token); err != nil {
		return 0, err
	}
	back := make([]byte, 8)
	if _, err := io.ReadFull(c, back); err != nil {
		return 0, err
	}
	if string(back) != string(token) {
		return 0, errors.New("probe echo mismatch")
	}
	return time.Since(start), nil
}
