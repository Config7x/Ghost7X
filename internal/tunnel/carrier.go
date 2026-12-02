package tunnel

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"fmt"
	"math/big"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"ghost7x/internal/model"
)

// rawListener yields carrier connections that have not been handshaken yet.
type rawListener interface {
	Accept(ctx context.Context) (net.Conn, error)
	Close() error
	Addr() net.Addr
}

// CarrierConfig is everything a carrier needs. The panel fills it from the
// tunnel record; the agent adds the local side's addresses.
type CarrierConfig struct {
	Transport model.Transport // concrete, never "auto" here unless the transport is auto
	Address   string          // dial target or listen address
	Options   model.Options
	// TLS is the server certificate for wss. When nil, a self-signed one is
	// generated in memory and its fingerprint changes every restart.
	TLS *tls.Config
	// SNI is the name used by the dialer for wss.
	SNI string
	// Decoy is served to HTTP requests that are not tunnels. When nil a small
	// built-in page is used.
	Decoy http.Handler
	// BlockKey obfuscates UDP payloads of the KCP carrier before the record
	// layer runs; derived from the tunnel token.
	BlockKey []byte
	// FEC settings for KCP.
	FECData, FECParity int
	// Spoof is the forged source address of the ip-spoof carrier. The peer
	// learns the real address from the packets and answers there.
	Spoof string
	// Logf receives carrier-level messages (nil discards).
	Logf func(format string, args ...any)
}

func (c *CarrierConfig) logf(format string, args ...any) {
	if c.Logf != nil {
		c.Logf(format, args...)
	}
}

// SelfSignedTLS builds a certificate for hosts and returns it with its PEM
// files written to certPath/keyPath (when non-empty) so restarts keep the
// same fingerprint.
func SelfSignedTLS(certPath, keyPath string, hosts []string) (*tls.Config, error) {
	if certPath != "" && keyPath != "" {
		if crt, err := tls.LoadX509KeyPair(certPath, keyPath); err == nil {
			return &tls.Config{Certificates: []tls.Certificate{crt}, MinVersion: tls.VersionTLS12, NextProtos: []string{"h2", "http/1.1"}}, nil
		}
	}
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}
	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 120))
	if err != nil {
		return nil, err
	}
	tmpl := &x509.Certificate{
		SerialNumber: serial,
		Subject:      pkix.Name{CommonName: firstNonEmpty(hosts...)},
		NotBefore:    time.Now().Add(-24 * time.Hour),
		NotAfter:     time.Now().AddDate(10, 0, 0),
		KeyUsage:     x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		DNSNames:     hosts,
	}
	for _, h := range hosts {
		if ip := net.ParseIP(h); ip != nil {
			tmpl.IPAddresses = append(tmpl.IPAddresses, ip)
		}
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &priv.PublicKey, priv)
	if err != nil {
		return nil, err
	}
	keyDER, err := x509.MarshalECPrivateKey(priv)
	if err != nil {
		return nil, err
	}
	crtPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER})
	if certPath != "" && keyPath != "" {
		if err := os.WriteFile(certPath, crtPEM, 0o600); err != nil {
			return nil, err
		}
		if err := os.WriteFile(keyPath, keyPEM, 0o600); err != nil {
			return nil, err
		}
	}
	crt, err := tls.X509KeyPair(crtPEM, keyPEM)
	if err != nil {
		return nil, err
	}
	return &tls.Config{Certificates: []tls.Certificate{crt}, MinVersion: tls.VersionTLS12, NextProtos: []string{"h2", "http/1.1"}}, nil
}

func firstNonEmpty(s ...string) string {
	for _, x := range s {
		if x != "" {
			return x
		}
	}
	return "localhost"
}

// splitHostPortSafe splits "host:port" and returns host, port.
func splitHostPortSafe(addr string) (string, string) {
	h, p, err := net.SplitHostPort(addr)
	if err != nil {
		return addr, ""
	}
	return h, p
}

// tcpKeepAlive enables keepalive probes on a TCP carrier.
func tcpKeepAlive(c net.Conn) {
	if tc, ok := c.(*net.TCPConn); ok {
		_ = tc.SetKeepAlive(true)
		_ = tc.SetKeepAlivePeriod(30 * time.Second)
	}
}

// dialTCP dials with a bounded timeout and optional MSS clamp via Control.
func dialTCP(ctx context.Context, addr string, mss int, timeout time.Duration) (net.Conn, error) {
	d := &net.Dialer{Timeout: timeout, KeepAlive: 30 * time.Second}
	if mss > 0 {
		d.Control = mssControl(mss)
	}
	c, err := d.DialContext(ctx, "tcp", addr)
	if err != nil {
		return nil, err
	}
	tcpKeepAlive(c)
	return c, nil
}

// waitFirstByte probes a listener address for reachability before the panel
// declares a tunnel up.
func waitFirstByte(ctx context.Context, addr string, timeout time.Duration) error {
	d := net.Dialer{Timeout: timeout}
	c, err := d.DialContext(ctx, "tcp", addr)
	if err != nil {
		return err
	}
	return c.Close()
}

// sniffingListener peeks at the first bytes of an accepted connection and
// routes it either to the HTTP/WebSocket listener or to the raw carrier,
// which is how "auto" serves TCP and WS on one port.
type sniffingListener struct {
	raw    *net.TCPListener
	httpCh chan net.Conn
	rawCh  chan net.Conn
	done   chan struct{}
	once   sync.Once
}

func newSniffingListener(l *net.TCPListener) *sniffingListener {
	s := &sniffingListener{raw: l, httpCh: make(chan net.Conn), rawCh: make(chan net.Conn), done: make(chan struct{})}
	go s.loop()
	return s
}

func (s *sniffingListener) loop() {
	for {
		c, err := s.raw.Accept()
		if err != nil {
			return
		}
		tc := c.(*net.TCPConn)
		_ = tc.SetDeadline(time.Now().Add(5 * time.Second))
		buf := make([]byte, 4)
		n, err := tc.Read(buf)
		_ = tc.SetDeadline(time.Time{})
		if err != nil {
			_ = tc.Close()
			continue
		}
		pc := &prefixConn{Conn: tc, prefix: buf[:n]}
		isHTTP := n >= 3 && (string(buf[:3]) == "GET" || string(buf[:3]) == "POS" || string(buf[:3]) == "PUT" || string(buf[:3]) == "HEA" || string(buf[:3]) == "OPT")
		var ch chan net.Conn
		if isHTTP {
			ch = s.httpCh
		} else {
			ch = s.rawCh
		}
		select {
		case ch <- pc:
		case <-s.done:
			_ = pc.Close()
			return
		}
	}
}

func (s *sniffingListener) Close() error {
	s.once.Do(func() { close(s.done) })
	return s.raw.Close()
}
func (s *sniffingListener) Addr() net.Addr { return s.raw.Addr() }

// prefixConn replays the peeked bytes before the real stream.
type prefixConn struct {
	net.Conn
	prefix []byte
}

func (p *prefixConn) Read(b []byte) (int, error) {
	if len(p.prefix) > 0 {
		n := copy(b, p.prefix)
		p.prefix = p.prefix[n:]
		return n, nil
	}
	return p.Conn.Read(b)
}

// chanListener adapts a channel of connections to net.Listener for http.Server.
type chanListener struct {
	ch   <-chan net.Conn
	addr net.Addr
	done chan struct{}
	once sync.Once
}

func (l *chanListener) Accept() (net.Conn, error) {
	select {
	case c := <-l.ch:
		return c, nil
	case <-l.done:
		return nil, net.ErrClosed
	}
}

func (l *chanListener) Close() error {
	l.once.Do(func() { close(l.done) })
	return nil
}

func (l *chanListener) Addr() net.Addr { return l.addr }

// validateCarrierConfig rejects impossible combinations early with a message
// an operator can act on.
func validateCarrierConfig(c CarrierConfig) error {
	if c.Address == "" {
		return errors.New("carrier: empty address")
	}
	switch c.Transport {
	case model.TransportTCP, model.TransportTCPMux, model.TransportWS, model.TransportWSS,
		model.TransportWSMux, model.TransportWSSMux, model.TransportQUIC, model.TransportKCP,
		model.TransportUDPFEC, model.TransportPCK, model.TransportStealth, model.TransportAuto,
		model.TransportUDP, model.TransportXDI, model.TransportPaqet, model.TransportIPSpoof:
		return nil
	}
	return fmt.Errorf("carrier: transport %q is not implemented in this build", c.Transport)
}

// wsRequestLooksLikeTunnel is used by the decoy handler to tell a WebSocket
// upgrade from an ordinary browser probe.
func wsRequestLooksLikeTunnel(r *http.Request, path string) bool {
	if path != "" && r.URL.Path != path {
		return false
	}
	return strings.EqualFold(r.Header.Get("Upgrade"), "websocket")
}

// defaultDecoy is the small page served to plain HTTP probes. It can be
// replaced with a real site through Options.DecoyRoot.
const defaultDecoyHTML = `<!doctype html><html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>Welcome</title><style>
body{margin:0;font:16px/1.6 system-ui,sans-serif;background:#0b1220;color:#cbd5e1;display:grid;place-items:center;height:100vh}
main{max-width:560px;padding:40px;text-align:center}h1{color:#e2e8f0;font-weight:600}
p{color:#94a3b8}footer{position:fixed;bottom:16px;font-size:12px;color:#475569}</style></head>
<body><main><h1>It works</h1><p>This server is ready.</p></main>
<footer>nginx</footer></body></html>`

// decoyHandler returns the handler that answers non-tunnel probes.
func decoyHandler(root string) http.Handler {
	if root != "" {
		if st, err := os.Stat(root); err == nil && st.IsDir() {
			fs := http.FileServer(http.Dir(root))
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Server", "nginx")
				fs.ServeHTTP(w, r)
			})
		}
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Server", "nginx")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(defaultDecoyHTML))
	})
}
