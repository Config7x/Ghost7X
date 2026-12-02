package tunnel

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"net"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/xtaci/kcp-go/v5"
	"golang.org/x/net/icmp"
	"golang.org/x/net/ipv4"

	"ghost7x/internal/model"
)

// This file holds the carriers that do not look like ordinary TCP/UDP
// connections: plain UDP (udp), ICMP echo (xdi) and, in raw_packet_linux.go,
// hand-built TCP segments (paqet) and forged-source IPv4 (ip-spoof).
//
// All of them give kcp a net.PacketConn, so the session layer, the FEC and the
// record encryption above them are exactly the ones the kcp carrier uses. What
// changes is only the wire the datagrams travel on.

// rawTag is the 8-byte marker every raw carrier puts in front of a datagram:
// four bytes of magic, one byte for the carriage protocol and three bytes
// derived from the tunnel key, so two tunnels on one host never read each
// other's packets.
func rawTag(proto byte, key []byte) [8]byte {
	var t [8]byte
	copy(t[:4], "G7XR")
	t[4] = proto
	sum := sha256.Sum256(append([]byte("ghost7x/raw/"), key...))
	copy(t[5:], sum[:3])
	return t
}

// rawBody wraps a kcp datagram for the wire: tag, side and payload.
func rawBody(tag [8]byte, side byte, p []byte) []byte {
	b := make([]byte, 9+len(p))
	copy(b, tag[:])
	b[8] = side
	copy(b[9:], p)
	return b
}

// splitRawBody checks the marker and returns the payload with the sender side.
func splitRawBody(tag [8]byte, b []byte) (side byte, payload []byte, ok bool) {
	if len(b) < 9 || string(b[:8]) != string(tag[:]) {
		return 0, nil, false
	}
	return b[8], b[9:], true
}

// rawDeadline stores the read/write deadline a kcp session sets on its
// PacketConn.
type rawDeadline struct{ v atomic.Pointer[time.Time] }

func (d *rawDeadline) set(t time.Time) { d.v.Store(&t) }

func (d *rawDeadline) get() (time.Time, bool) {
	p := d.v.Load()
	if p == nil || p.IsZero() {
		return time.Time{}, false
	}
	return *p, true
}

type rawDatagram struct {
	data []byte
	from net.Addr
}

// dgramConn adapts a packet carrier to the net.PacketConn interface kcp wants.
// When the queue is full new packets are dropped, the way a datagram network
// drops them.
type dgramConn struct {
	local  net.Addr
	recv   chan rawDatagram
	send   func(p []byte, to net.Addr) error
	closed chan struct{}
	once   sync.Once
	rd     rawDeadline
	wd     rawDeadline
}

func newDgramConn(local net.Addr, send func(p []byte, to net.Addr) error) *dgramConn {
	return &dgramConn{local: local, recv: make(chan rawDatagram, 512), send: send, closed: make(chan struct{})}
}

func (c *dgramConn) deliver(b []byte, from net.Addr) {
	select {
	case c.recv <- rawDatagram{data: b, from: asUDPAddr(from)}:
	case <-c.closed:
	default:
	}
}

// asUDPAddr is what kcp expects from a PacketConn: it only accepts
// *net.UDPAddr, whatever the carrier underneath reports.
func asUDPAddr(a net.Addr) net.Addr {
	switch v := a.(type) {
	case *net.UDPAddr:
		return v
	case *net.IPAddr:
		return &net.UDPAddr{IP: v.IP}
	case *net.TCPAddr:
		return &net.UDPAddr{IP: v.IP, Port: v.Port}
	}
	return a
}

func (c *dgramConn) ReadFrom(p []byte) (int, net.Addr, error) {
	for {
		var timeout <-chan time.Time
		var timer *time.Timer
		if at, ok := c.rd.get(); ok {
			d := time.Until(at)
			if d <= 0 {
				return 0, nil, os.ErrDeadlineExceeded
			}
			timer = time.NewTimer(d)
			timeout = timer.C
		}
		select {
		case m := <-c.recv:
			if timer != nil {
				timer.Stop()
			}
			return copy(p, m.data), m.from, nil
		case <-c.closed:
			if timer != nil {
				timer.Stop()
			}
			return 0, nil, net.ErrClosed
		case <-timeout:
			return 0, nil, os.ErrDeadlineExceeded
		}
	}
}

func (c *dgramConn) WriteTo(p []byte, to net.Addr) (int, error) {
	select {
	case <-c.closed:
		return 0, net.ErrClosed
	default:
	}
	if err := c.send(p, to); err != nil {
		return 0, err
	}
	return len(p), nil
}

func (c *dgramConn) Close() error {
	c.once.Do(func() { close(c.closed) })
	return nil
}

func (c *dgramConn) LocalAddr() net.Addr                { return c.local }
func (c *dgramConn) SetDeadline(t time.Time) error      { c.rd.set(t); c.wd.set(t); return nil }
func (c *dgramConn) SetReadDeadline(t time.Time) error  { c.rd.set(t); return nil }
func (c *dgramConn) SetWriteDeadline(t time.Time) error { c.wd.set(t); return nil }

// rawKCPListener wraps a kcp listener so every accepted session gets the
// conservative MTU the raw carriers need.
type rawKCPListener struct {
	ln  *kcp.Listener
	mtu int
}

func (r *rawKCPListener) Accept(ctx context.Context) (net.Conn, error) {
	c, err := r.ln.AcceptKCP()
	if err != nil {
		return nil, err
	}
	configureRawKCP(c, r.mtu)
	return c, nil
}

func (r *rawKCPListener) Close() error { return r.ln.Close() }
func (r *rawKCPListener) Addr() net.Addr {
	return r.ln.Addr()
}

func configureRawKCP(c *kcp.UDPSession, mtu int) {
	if mtu <= 0 || mtu > 1400 {
		mtu = 1200
	}
	c.SetStreamMode(true)
	c.SetNoDelay(1, 10, 2, 1)
	c.SetWindowSize(1024, 1024)
	c.SetMtu(mtu)
}

// ---- plain UDP -----------------------------------------------------------

func listenUDP(cfg CarrierConfig) (rawListener, error) {
	pc, err := net.ListenPacket("udp", cfg.Address)
	if err != nil {
		return nil, err
	}
	ln, err := kcp.ServeConn(kcpBlock(cfg.BlockKey), 0, 0, pc)
	if err != nil {
		_ = pc.Close()
		return nil, err
	}
	_ = ln.SetReadBuffer(4 * 1024 * 1024)
	_ = ln.SetWriteBuffer(4 * 1024 * 1024)
	return &rawKCPListener{ln: ln, mtu: 1400}, nil
}

func dialUDP(ctx context.Context, cfg CarrierConfig) (net.Conn, error) {
	pc, err := net.Dial("udp", cfg.Address)
	if err != nil {
		return nil, err
	}
	uc, ok := pc.(*net.UDPConn)
	if !ok {
		_ = pc.Close()
		return nil, fmt.Errorf("udp: unexpected conn type %T", pc)
	}
	s, err := kcp.NewConn2(uc.RemoteAddr(), kcpBlock(cfg.BlockKey), 0, 0, uc)
	if err != nil {
		_ = pc.Close()
		return nil, err
	}
	configureRawKCP(s, 1400)
	return s, nil
}

// ---- xdi: ICMP echo ------------------------------------------------------

const (
	icmpNum     = 1 // ICMP protocol number for ParseMessage
	icmpMaxData = 1300
)

// icmpCarrier carries kcp datagrams inside ICMP echo requests. Both sides send
// echo requests and read them back through a raw socket; the kernel's own echo
// reply is ignored. The side byte keeps a host from reading its own packets.
type icmpCarrier struct {
	pc   *icmp.PacketConn
	conn *dgramConn
	tag  [8]byte
	side byte
	seq  atomic.Uint32
	done chan struct{}
	once sync.Once
}

func newICMPCarrier(cfg CarrierConfig, side byte) (*icmpCarrier, error) {
	pc, err := icmp.ListenPacket("ip4:icmp", "0.0.0.0")
	if err != nil {
		if errors.Is(err, os.ErrPermission) {
			return nil, fmt.Errorf("xdi: ICMP needs root (CAP_NET_RAW): %w", err)
		}
		return nil, err
	}
	x := &icmpCarrier{
		pc:   pc,
		tag:  rawTag(1, cfg.BlockKey),
		side: side,
		done: make(chan struct{}),
	}
	x.conn = newDgramConn(pc.LocalAddr(), x.send)
	go x.readLoop()
	return x, nil
}

func (x *icmpCarrier) send(p []byte, to net.Addr) error {
	if len(p) > icmpMaxData {
		return fmt.Errorf("xdi: datagram of %d bytes is too large", len(p))
	}
	m := icmp.Message{
		Type: ipv4.ICMPTypeEcho,
		Code: 0,
		Body: &icmp.Echo{
			ID:   os.Getpid() & 0xffff,
			Seq:  int(x.seq.Add(1) & 0xffff),
			Data: rawBody(x.tag, x.side, p),
		},
	}
	b, err := m.Marshal(nil)
	if err != nil {
		return err
	}
	// x/net/icmp writes to an IP address only; kcp hands us a UDPAddr.
	var dst *net.IPAddr
	switch v := to.(type) {
	case *net.IPAddr:
		dst = v
	case *net.UDPAddr:
		dst = &net.IPAddr{IP: v.IP, Zone: v.Zone}
	case *net.TCPAddr:
		dst = &net.IPAddr{IP: v.IP, Zone: v.Zone}
	default:
		return fmt.Errorf("xdi: unsupported destination %T", to)
	}
	_, err = x.pc.WriteTo(b, dst)
	return err
}

func (x *icmpCarrier) readLoop() {
	buf := make([]byte, 1<<16)
	for {
		n, from, err := x.pc.ReadFrom(buf)
		if err != nil {
			return
		}
		m, err := icmp.ParseMessage(icmpNum, buf[:n])
		if err != nil || m.Type != ipv4.ICMPTypeEcho {
			continue
		}
		e, ok := m.Body.(*icmp.Echo)
		if !ok {
			continue
		}
		side, payload, ok := splitRawBody(x.tag, e.Data)
		if !ok || side == x.side {
			continue
		}
		ip, ok := from.(*net.IPAddr)
		if !ok {
			continue
		}
		x.conn.deliver(append([]byte(nil), payload...), &net.IPAddr{IP: ip.IP})
	}
}

func (x *icmpCarrier) close() {
	x.once.Do(func() {
		close(x.done)
		_ = x.pc.Close()
		_ = x.conn.Close()
	})
}

func listenXDI(cfg CarrierConfig) (rawListener, error) {
	x, err := newICMPCarrier(cfg, 1)
	if err != nil {
		return nil, err
	}
	ln, err := kcp.ServeConn(kcpBlock(cfg.BlockKey), 0, 0, x.conn)
	if err != nil {
		x.close()
		return nil, err
	}
	return &icmpRawListener{ln: ln, c: x}, nil
}

func dialXDI(ctx context.Context, cfg CarrierConfig) (net.Conn, error) {
	host, _, err := model.SplitHostPort(cfg.Address)
	if err != nil {
		return nil, err
	}
	addr, err := net.ResolveIPAddr("ip4", host)
	if err != nil {
		return nil, err
	}
	x, err := newICMPCarrier(cfg, 0)
	if err != nil {
		return nil, err
	}
	s, err := kcp.NewConn2(&net.UDPAddr{IP: addr.IP}, kcpBlock(cfg.BlockKey), 0, 0, x.conn)
	if err != nil {
		x.close()
		return nil, err
	}
	configureRawKCP(s, 1200)
	return &icmpSession{UDPSession: s, c: x}, nil
}

// icmpSession closes the carrier sockets when the session closes.
type icmpSession struct {
	*kcp.UDPSession
	c    *icmpCarrier
	once sync.Once
}

func (s *icmpSession) Close() error {
	err := s.UDPSession.Close()
	s.once.Do(s.c.close)
	return err
}

type icmpRawListener struct {
	ln *kcp.Listener
	c  *icmpCarrier
}

func (l *icmpRawListener) Accept(ctx context.Context) (net.Conn, error) {
	c, err := l.ln.AcceptKCP()
	if err != nil {
		return nil, err
	}
	configureRawKCP(c, 1200)
	return c, nil
}

func (l *icmpRawListener) Close() error {
	err := l.ln.Close()
	l.c.close()
	return err
}

func (l *icmpRawListener) Addr() net.Addr { return l.ln.Addr() }
