package tunnel

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/coder/websocket"
	"github.com/quic-go/quic-go"
	utls "github.com/refraction-networking/utls"
	kcp "github.com/xtaci/kcp-go/v5"

	"ghost7x/internal/model"
)

// defaultDialTimeout bounds one carrier dial attempt.
const defaultDialTimeout = 8 * time.Second

// autoAttemptTimeout is the per-transport budget of the "auto" dialer before
// it fails over to the next transport (~4 s as specified).
const autoAttemptTimeout = 4 * time.Second

// quicALPN is the ALPN the QUIC carrier advertises. "h3" keeps the flow
// unremarkable to a middlebox that only looks at the ALPN label.
const quicALPN = "h3"

// ---- TCP / PCK / Stealth -------------------------------------------------

type tcpRawListener struct {
	ln  *net.TCPListener
	cfg CarrierConfig
}

func (t *tcpRawListener) Accept(ctx context.Context) (net.Conn, error) {
	for {
		if d, ok := ctx.Deadline(); ok {
			_ = t.ln.SetDeadline(d)
		} else {
			_ = t.ln.SetDeadline(time.Time{})
		}
		c, err := t.ln.Accept()
		if err != nil {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			if ne, ok := err.(net.Error); ok && ne.Timeout() {
				return nil, err
			}
			return nil, err
		}
		tcpKeepAlive(c)
		applyMSS(c, t.cfg.Options.Effective().MSS)
		setDSCP(c, t.cfg.Options.Effective().DSCP)
		return c, nil
	}
}

func (t *tcpRawListener) Close() error { return t.ln.Close() }
func (t *tcpRawListener) Addr() net.Addr {
	return t.ln.Addr()
}

func listenTCP(cfg CarrierConfig) (rawListener, error) {
	ln, err := net.Listen("tcp", cfg.Address)
	if err != nil {
		return nil, err
	}
	return &tcpRawListener{ln: ln.(*net.TCPListener), cfg: cfg}, nil
}

func dialTCPCarrier(ctx context.Context, cfg CarrierConfig) (net.Conn, error) {
	o := cfg.Options.Effective()
	c, err := dialTCP(ctx, cfg.Address, o.MSS, defaultDialTimeout)
	if err != nil {
		return nil, err
	}
	setDSCP(c, o.DSCP)
	return c, nil
}

// ---- WebSocket / WSS -----------------------------------------------------

type wsRawListener struct {
	ln   net.Listener
	srv  *http.Server
	ch   chan net.Conn
	done chan struct{}
	once sync.Once
	cfg  CarrierConfig
}

func (w *wsRawListener) Accept(ctx context.Context) (net.Conn, error) {
	select {
	case c := <-w.ch:
		return c, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-w.done:
		return nil, net.ErrClosed
	}
}

func (w *wsRawListener) Close() error {
	w.once.Do(func() { close(w.done) })
	if w.srv != nil {
		_ = w.srv.Close()
	}
	if w.ln != nil {
		return w.ln.Close()
	}
	return nil
}

func (w *wsRawListener) Addr() net.Addr {
	if w.ln != nil {
		return w.ln.Addr()
	}
	return nil
}

func newWSListener(cfg CarrierConfig, withTLS bool) (rawListener, error) {
	ln, err := net.Listen("tcp", cfg.Address)
	if err != nil {
		return nil, err
	}
	w := &wsRawListener{ln: ln, ch: make(chan net.Conn, 64), done: make(chan struct{}), cfg: cfg}
	o := cfg.Options.Effective()
	path := o.WSPath
	if path == "" {
		path = "/"
	}
	decoy := cfg.Decoy
	if decoy == nil {
		decoy = decoyHandler(o.DecoyRoot)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(wr http.ResponseWriter, r *http.Request) {
		if r.URL.Path == path && wsRequestLooksLikeTunnel(r, path) {
			c, err := websocket.Accept(wr, r, &websocket.AcceptOptions{
				InsecureSkipVerify: true,
				CompressionMode:    websocket.CompressionDisabled,
			})
			if err != nil {
				return
			}
			nc := websocket.NetConn(context.Background(), c, websocket.MessageBinary)
			select {
			case w.ch <- nc:
			case <-w.done:
				_ = nc.Close()
			}
			return
		}
		decoy.ServeHTTP(wr, r)
	})
	w.srv = &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       120 * time.Second,
		ErrorLog:          nil,
	}
	srvLn := ln
	if withTLS {
		tc := cfg.TLS
		if tc == nil {
			var err error
			tc, err = SelfSignedTLS("", "", []string{hostOf(cfg.Address)})
			if err != nil {
				_ = ln.Close()
				return nil, err
			}
		}
		// WebSocket upgrades need HTTP/1.1; browser fingerprints offer h2
		// first, so the server must not accept h2 here.
		tc = tc.Clone()
		tc.NextProtos = []string{"http/1.1"}
		srvLn = tls.NewListener(ln, tc)
	}
	go func() { _ = w.srv.Serve(srvLn) }()
	return w, nil
}

func hostOf(addr string) string {
	h, _ := splitHostPortSafe(addr)
	if h == "" {
		return "localhost"
	}
	return h
}

// utlsClientHello picks a fingerprint that matches the mimicry preset. The
// Chrome preset is used for the "instagram" preset too because Instagram's
// Android client is a Chrome-derived stack; WhatsApp's is OkHttp.
func utlsClientHello(m model.Mimicry) utls.ClientHelloID {
	switch m {
	case model.MimicryWhatsApp:
		return utls.HelloAndroid_11_OkHttp
	case model.MimicryInstagram:
		return utls.HelloChrome_Auto
	case model.MimicryChrome:
		return utls.HelloChrome_Auto
	default:
		// Randomized curve selection includes a curve Go's TLS stack does not
		// implement, so the plain preset uses the Chrome fingerprint too.
		return utls.HelloChrome_Auto
	}
}

// tlsDialer performs a uTLS handshake so the ClientHello can carry a real
// browser fingerprint instead of Go's default.
func tlsDialer(sni string, hello utls.ClientHelloID) func(ctx context.Context, network, addr string) (net.Conn, error) {
	return func(ctx context.Context, network, addr string) (net.Conn, error) {
		d := net.Dialer{Timeout: defaultDialTimeout}
		raw, err := d.DialContext(ctx, network, addr)
		if err != nil {
			return nil, err
		}
		cfg := &utls.Config{ServerName: sni, InsecureSkipVerify: true, NextProtos: []string{"http/1.1"}}
		u := utls.UClient(raw, cfg, hello)
		if err := u.HandshakeContext(ctx); err != nil {
			_ = raw.Close()
			return nil, err
		}
		return u, nil
	}
}

func dialWS(ctx context.Context, cfg CarrierConfig, withTLS bool) (net.Conn, error) {
	o := cfg.Options.Effective()
	host := cfg.Address
	if o.WSHost != "" {
		host = o.WSHost
	}
	scheme := "ws"
	if withTLS {
		scheme = "wss"
	}
	path := o.WSPath
	if path == "" {
		path = "/"
	}
	sni := cfg.SNI
	if sni == "" {
		sni = hostOf(host)
	}
	u := url.URL{Scheme: scheme, Host: host, Path: path}
	opts := &websocket.DialOptions{CompressionMode: websocket.CompressionDisabled}
	hdr := http.Header{}
	hdr.Set("User-Agent", o.WSUserAgent)
	opts.HTTPHeader = hdr
	tr := &http.Transport{
		Proxy:             nil,
		ForceAttemptHTTP2: false,
		MaxIdleConns:      4,
		IdleConnTimeout:   90 * time.Second,
	}
	if withTLS {
		tr.DialTLSContext = tlsDialer(sni, utlsClientHello(o.Mimicry))
	}
	opts.HTTPClient = &http.Client{Transport: tr, Timeout: 0}
	dctx, cancel := context.WithTimeout(ctx, defaultDialTimeout)
	defer cancel()
	c, _, err := websocket.Dial(dctx, u.String(), opts)
	if err != nil {
		return nil, err
	}
	c.SetReadLimit(-1)
	return websocket.NetConn(context.Background(), c, websocket.MessageBinary), nil
}

// ---- QUIC ----------------------------------------------------------------

type quicStreamConn struct {
	st   *quic.Stream
	conn *quic.Conn
}

func (q *quicStreamConn) Read(b []byte) (int, error)  { return q.st.Read(b) }
func (q *quicStreamConn) Write(b []byte) (int, error) { return q.st.Write(b) }
func (q *quicStreamConn) Close() error {
	q.st.CancelRead(0)
	return q.st.Close()
}
func (q *quicStreamConn) LocalAddr() net.Addr                { return q.conn.LocalAddr() }
func (q *quicStreamConn) RemoteAddr() net.Addr               { return q.conn.RemoteAddr() }
func (q *quicStreamConn) SetDeadline(t time.Time) error      { return q.st.SetDeadline(t) }
func (q *quicStreamConn) SetReadDeadline(t time.Time) error  { return q.st.SetReadDeadline(t) }
func (q *quicStreamConn) SetWriteDeadline(t time.Time) error { return q.st.SetWriteDeadline(t) }

type quicRawListener struct {
	ln   *quic.Listener
	ch   chan net.Conn
	done chan struct{}
	once sync.Once

	mu   sync.Mutex
	last *quic.Conn
}

// latestConn returns the most recently accepted QUIC connection so the
// listening side can also open streams (needed for reverse direction).
func (q *quicRawListener) latestConn() *quic.Conn {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.last != nil && q.last.Context().Err() == nil {
		return q.last
	}
	return nil
}

func (q *quicRawListener) Accept(ctx context.Context) (net.Conn, error) {
	select {
	case c := <-q.ch:
		return c, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-q.done:
		return nil, net.ErrClosed
	}
}

func (q *quicRawListener) Close() error {
	q.once.Do(func() { close(q.done) })
	return q.ln.Close()
}

func (q *quicRawListener) Addr() net.Addr { return q.ln.Addr() }

func quicConfig() *quic.Config {
	return &quic.Config{
		HandshakeIdleTimeout:  8 * time.Second,
		MaxIdleTimeout:        90 * time.Second,
		KeepAlivePeriod:       25 * time.Second,
		MaxIncomingStreams:    4096,
		MaxIncomingUniStreams: 16,
		InitialPacketSize:     1350,
	}
}

func listenQUIC(cfg CarrierConfig) (rawListener, error) {
	tc := cfg.TLS
	if tc == nil {
		var err error
		tc, err = SelfSignedTLS("", "", []string{hostOf(cfg.Address)})
		if err != nil {
			return nil, err
		}
	}
	tc = tc.Clone()
	tc.NextProtos = []string{quicALPN}
	ln, err := quic.ListenAddr(cfg.Address, tc, quicConfig())
	if err != nil {
		return nil, err
	}
	q := &quicRawListener{ln: ln, ch: make(chan net.Conn, 64), done: make(chan struct{})}
	go func() {
		for {
			conn, err := ln.Accept(context.Background())
			if err != nil {
				return
			}
			q.mu.Lock()
			q.last = conn
			q.mu.Unlock()
			go func(conn *quic.Conn) {
				for {
					st, err := conn.AcceptStream(context.Background())
					if err != nil {
						return
					}
					select {
					case q.ch <- &quicStreamConn{st: st, conn: conn}:
					case <-q.done:
						return
					}
				}
			}(conn)
		}
	}()
	return q, nil
}

// quicPool keeps one QUIC connection per carrier so streams are cheap.
type quicPool struct {
	mu   sync.Mutex
	conn *quic.Conn
	addr string
	sni  string
}

func (p *quicPool) get(ctx context.Context) (*quic.Conn, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.conn != nil {
		select {
		case <-p.conn.Context().Done():
			p.conn = nil
		default:
			return p.conn, nil
		}
	}
	tc := &tls.Config{InsecureSkipVerify: true, ServerName: p.sni, NextProtos: []string{quicALPN}}
	dctx, cancel := context.WithTimeout(ctx, defaultDialTimeout)
	defer cancel()
	conn, err := quic.DialAddr(dctx, p.addr, tc, quicConfig())
	if err != nil {
		return nil, err
	}
	p.conn = conn
	return conn, nil
}

func (p *quicPool) close() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.conn != nil {
		_ = p.conn.CloseWithError(0, "")
		p.conn = nil
	}
}

// ---- KCP -----------------------------------------------------------------

func kcpBlock(key []byte) kcp.BlockCrypt {
	if len(key) < 16 {
		return nil
	}
	b, err := kcp.NewAESBlockCrypt(key[:32])
	if err != nil {
		return nil
	}
	return b
}

func tuneKCPSession(c net.Conn, o model.Options) {
	s, ok := c.(*kcp.UDPSession)
	if !ok {
		return
	}
	s.SetStreamMode(true)
	switch o.Profile {
	case model.ProfileGaming:
		s.SetNoDelay(1, 10, 2, 1)
	case model.ProfileUltraSpeed:
		s.SetNoDelay(1, 10, 1, 1)
	default:
		s.SetNoDelay(1, 20, 2, 1)
	}
	s.SetWindowSize(1024, 1024)
	if o.MSS >= 576 && o.MSS <= 1500 {
		s.SetMtu(o.MSS)
	}
	if o.Duplicate > 0 {
		s.SetDUP(o.Duplicate)
	}
	if o.DSCP > 0 {
		_ = s.SetDSCP(o.DSCP)
	}
	s.SetACKNoDelay(o.Profile == model.ProfileGaming)
}

type kcpRawListener struct {
	ln  *kcp.Listener
	cfg CarrierConfig
}

func (k *kcpRawListener) Accept(ctx context.Context) (net.Conn, error) {
	c, err := k.ln.AcceptKCP()
	if err != nil {
		return nil, err
	}
	tuneKCPSession(c, k.cfg.Options.Effective())
	return c, nil
}

func (k *kcpRawListener) Close() error { return k.ln.Close() }
func (k *kcpRawListener) Addr() net.Addr {
	return k.ln.Addr()
}

func listenKCP(cfg CarrierConfig) (rawListener, error) {
	o := cfg.Options.Effective()
	data, parity := 0, 0
	if o.FEC || o.AdaptiveFEC || cfg.FECData > 0 {
		data, parity = cfg.FECData, cfg.FECParity
		if data == 0 {
			data, parity = o.FECData, o.FECParity
		}
	}
	ln, err := kcp.ListenWithOptions(cfg.Address, kcpBlock(cfg.BlockKey), data, parity)
	if err != nil {
		return nil, err
	}
	_ = ln.SetReadBuffer(4 * 1024 * 1024)
	_ = ln.SetWriteBuffer(4 * 1024 * 1024)
	return &kcpRawListener{ln: ln, cfg: cfg}, nil
}

func dialKCP(ctx context.Context, cfg CarrierConfig) (net.Conn, error) {
	o := cfg.Options.Effective()
	data, parity := 0, 0
	if o.FEC || o.AdaptiveFEC || cfg.FECData > 0 {
		data, parity = cfg.FECData, cfg.FECParity
		if data == 0 {
			data, parity = o.FECData, o.FECParity
		}
	}
	s, err := kcp.DialWithOptions(cfg.Address, kcpBlock(cfg.BlockKey), data, parity)
	if err != nil {
		return nil, err
	}
	tuneKCPSession(s, o)
	return s, nil
}

// ---- plain UDP (not implemented) ----------------------------------------

func errUnimplemented(t model.Transport) error {
	return fmt.Errorf("carrier: transport %q is reserved but not implemented in this build (see README: Transport parity)", t)
}

// ---- "auto" --------------------------------------------------------------

// autoRemember holds the transport that worked last for an auto carrier. The
// agent keeps one per tunnel, so a healthy path is preferred on the next dial.
type autoRemember struct {
	mu   sync.Mutex
	last model.Transport
}

func (a *autoRemember) get() model.Transport {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.last
}

func (a *autoRemember) set(t model.Transport) {
	a.mu.Lock()
	a.last = t
	a.mu.Unlock()
}

// autoListener serves tcpmux (raw TCP), WebSocket and KCP on one address.
type autoListener struct {
	tcp   *tcpRawListener
	sniff *sniffingListener
	ws    *wsRawListener
	kcp   rawListener
	ch    chan net.Conn
	done  chan struct{}
	once  sync.Once
	addr  net.Addr
}

func newAutoInner(cfg CarrierConfig) (*autoListener, error) {
	a := &autoListener{ch: make(chan net.Conn, 64), done: make(chan struct{})}

	tln, err := net.Listen("tcp", cfg.Address)
	if err != nil {
		return nil, err
	}
	a.addr = tln.Addr()
	sniff := newSniffingListener(tln.(*net.TCPListener))
	a.sniff = sniff

	// WS shares the TCP port through the sniffer.
	a.ws = &wsRawListener{ch: make(chan net.Conn, 64), done: make(chan struct{}), cfg: cfg}
	o := cfg.Options.Effective()
	path := o.WSPath
	if path == "" {
		path = "/"
	}
	decoy := cfg.Decoy
	if decoy == nil {
		decoy = decoyHandler(o.DecoyRoot)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(wr http.ResponseWriter, r *http.Request) {
		if r.URL.Path == path && wsRequestLooksLikeTunnel(r, path) {
			c, err := websocket.Accept(wr, r, &websocket.AcceptOptions{InsecureSkipVerify: true, CompressionMode: websocket.CompressionDisabled})
			if err != nil {
				return
			}
			nc := websocket.NetConn(context.Background(), c, websocket.MessageBinary)
			select {
			case a.ws.ch <- nc:
			case <-a.ws.done:
				_ = nc.Close()
			}
			return
		}
		decoy.ServeHTTP(wr, r)
	})
	a.ws.srv = &http.Server{Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	go func() { _ = a.ws.srv.Serve(&chanListener{ch: sniff.httpCh, addr: a.addr, done: make(chan struct{})}) }()

	// Raw TCP side.
	go func() {
		for {
			select {
			case c := <-sniff.rawCh:
				applyMSS(c, o.MSS)
				select {
				case a.ch <- c:
				case <-a.done:
					_ = c.Close()
					return
				}
			case <-a.done:
				return
			}
		}
	}()

	// KCP shares the same port number on UDP.
	kcfg := cfg
	host := hostOf(cfg.Address)
	kcfg.Address = net.JoinHostPort(host, portOf(cfg.Address))
	kl, err := listenKCP(kcfg)
	if err != nil {
		a.sniff.Close()
		return nil, err
	}
	a.kcp = kl
	go func() {
		for {
			c, err := kl.Accept(context.Background())
			if err != nil {
				return
			}
			select {
			case a.ch <- c:
			case <-a.done:
				_ = c.Close()
				return
			}
		}
	}()
	return a, nil
}

func portOf(addr string) string {
	_, p := splitHostPortSafe(addr)
	return p
}

func (a *autoListener) Accept(ctx context.Context) (net.Conn, error) {
	select {
	case c := <-a.ch:
		return c, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-a.done:
		return nil, net.ErrClosed
	}
}

func (a *autoListener) Close() error {
	a.once.Do(func() { close(a.done) })
	_ = a.sniff.Close()
	if a.ws != nil && a.ws.srv != nil {
		_ = a.ws.srv.Close()
	}
	if a.kcp != nil {
		_ = a.kcp.Close()
	}
	return nil
}

func (a *autoListener) Addr() net.Addr { return a.addr }

// autoDial tries tcpmux, kcp and ws in the remembered order and returns the
// first that connects within autoAttemptTimeout.
func autoDial(ctx context.Context, cfg CarrierConfig, mem *autoRemember) (net.Conn, error) {
	candidates := []model.Transport{model.TransportTCPMux, model.TransportKCP, model.TransportWS}
	if last := mem.get(); last != "" {
		ordered := []model.Transport{last}
		for _, c := range candidates {
			if c != last {
				ordered = append(ordered, c)
			}
		}
		candidates = ordered
	}
	var errs []string
	for _, t := range candidates {
		c := cfg
		c.Transport = t
		actx, cancel := context.WithTimeout(ctx, autoAttemptTimeout)
		conn, err := dialRawCarrier(actx, c, nil)
		cancel()
		if err == nil {
			mem.set(t)
			return &namedConn{Conn: conn, name: "auto/" + string(t)}, nil
		}
		errs = append(errs, string(t)+": "+err.Error())
	}
	return nil, fmt.Errorf("auto: no transport worked (%v)", errs)
}

// namedConn remembers which concrete transport an auto dial used.
type namedConn struct {
	net.Conn
	name string
}

func (n *namedConn) TransportName() string { return n.name }

// TransportOf extracts the active transport name from a carrier conn.
func TransportOf(c net.Conn) string {
	if n, ok := c.(interface{ TransportName() string }); ok {
		return n.TransportName()
	}
	return ""
}

// ---- dispatch ------------------------------------------------------------

// carrierState is the per-tunnel extra state a carrier needs (quic pool, auto
// memory). The session layer owns one and reuses it across reconnects.
type carrierState struct {
	quic quicPool
	auto autoRemember
}

func newCarrierState(cfg CarrierConfig) *carrierState {
	st := &carrierState{}
	st.quic.addr = cfg.Address
	st.quic.sni = firstNonEmpty(cfg.SNI, hostOf(cfg.Options.WSHost))
	return st
}

// dialRawCarrier opens one un-handshaken carrier connection.
func dialRawCarrier(ctx context.Context, cfg CarrierConfig, st *carrierState) (net.Conn, error) {
	if err := validateCarrierConfig(cfg); err != nil {
		return nil, err
	}
	switch cfg.Transport {
	case model.TransportTCP, model.TransportTCPMux, model.TransportPCK, model.TransportStealth:
		return dialTCPCarrier(ctx, cfg)
	case model.TransportWS, model.TransportWSMux:
		return dialWS(ctx, cfg, false)
	case model.TransportWSS, model.TransportWSSMux:
		return dialWS(ctx, cfg, true)
	case model.TransportQUIC:
		if st == nil {
			return nil, errors.New("quic: carrier state missing")
		}
		conn, err := st.quic.get(ctx)
		if err != nil {
			return nil, err
		}
		stream, err := conn.OpenStreamSync(ctx)
		if err != nil {
			return nil, err
		}
		return &quicStreamConn{st: stream, conn: conn}, nil
	case model.TransportKCP, model.TransportUDPFEC:
		return dialKCP(ctx, cfg)
	case model.TransportUDP:
		return dialUDP(ctx, cfg)
	case model.TransportXDI:
		return dialXDI(ctx, cfg)
	case model.TransportPaqet:
		return dialPaqet(ctx, cfg)
	case model.TransportIPSpoof:
		return dialIPSpoof(ctx, cfg)
	case model.TransportAuto:
		if st == nil {
			return nil, errors.New("auto: carrier state missing")
		}
		return autoDial(ctx, cfg, &st.auto)
	}
	return nil, errUnimplemented(cfg.Transport)
}

// listenRawCarrier starts a listener for one carrier.
func listenRawCarrier(cfg CarrierConfig) (rawListener, error) {
	if err := validateCarrierConfig(cfg); err != nil {
		return nil, err
	}
	switch cfg.Transport {
	case model.TransportTCP, model.TransportTCPMux, model.TransportPCK, model.TransportStealth:
		return listenTCP(cfg)
	case model.TransportWS, model.TransportWSMux:
		return newWSListener(cfg, false)
	case model.TransportWSS, model.TransportWSSMux:
		return newWSListener(cfg, true)
	case model.TransportQUIC:
		return listenQUIC(cfg)
	case model.TransportKCP, model.TransportUDPFEC:
		return listenKCP(cfg)
	case model.TransportUDP:
		return listenUDP(cfg)
	case model.TransportXDI:
		return listenXDI(cfg)
	case model.TransportPaqet:
		return listenPaqet(cfg)
	case model.TransportIPSpoof:
		return listenIPSpoof(cfg)
	case model.TransportAuto:
		return newAutoInner(cfg)
	}
	return nil, errUnimplemented(cfg.Transport)
}
