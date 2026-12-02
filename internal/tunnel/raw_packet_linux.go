//go:build linux

package tunnel

import (
	"context"
	"encoding/binary"
	"fmt"
	"math/rand"
	"net"
	"sync"
	"time"

	"github.com/xtaci/kcp-go/v5"
	"golang.org/x/sys/unix"

	"ghost7x/internal/model"
)

// Hand-built packets: paqet (protocol 6, TCP segments) and ip-spoof (protocol
// 253, raw IPv4 with a forged source). Both read with an AF_INET SOCK_RAW
// socket and write with IP_HDRINCL, so neither side needs a kernel socket on
// the carrier port and no handshake ever happens. kcp runs on top exactly as
// it does for the udp carrier.

const (
	ipSpoofProto  = 253
	tcpProto      = 6
	rawRecvPoll   = 500 * time.Millisecond
	rawMaxPayload = 1200
)

type packetCarrier struct {
	proto    byte
	tag      [8]byte
	side     byte
	port     int
	sport    int
	peerPort int
	spoof    net.IP
	rfd      int
	wfd      int
	conn     *dgramConn
	done     chan struct{}
	once     sync.Once
	mu       sync.Mutex
	seqs     map[string]uint32
	replyTo  map[byte]net.IP
	peerIP   net.IP // dialled peer address, used as the session identity
}

func newPacketCarrier(cfg CarrierConfig, proto byte, side byte) (*packetCarrier, error) {
	_, portStr, err := model.SplitHostPort(cfg.Address)
	if err != nil && proto == tcpProto {
		return nil, err
	}
	port := 0
	if portStr != "" {
		fmt.Sscanf(portStr, "%d", &port)
	}
	rfd, err := unix.Socket(unix.AF_INET, unix.SOCK_RAW, int(proto))
	if err != nil {
		if err == unix.EPERM || err == unix.EACCES {
			return nil, fmt.Errorf("%s: raw sockets need root (CAP_NET_RAW)", transportName(proto))
		}
		return nil, err
	}
	_ = unix.SetsockoptInt(rfd, unix.SOL_SOCKET, unix.SO_RCVBUF, 4<<20)
	tv := unix.Timeval{Sec: int64(rawRecvPoll / time.Second), Usec: int64((rawRecvPoll % time.Second) / time.Microsecond)}
	_ = unix.SetsockoptTimeval(rfd, unix.SOL_SOCKET, unix.SO_RCVTIMEO, &tv)
	if err := unix.Bind(rfd, &unix.SockaddrInet4{}); err != nil {
		_ = unix.Close(rfd)
		return nil, err
	}
	wfd, err := unix.Socket(unix.AF_INET, unix.SOCK_RAW, unix.IPPROTO_RAW)
	if err != nil {
		_ = unix.Close(rfd)
		return nil, err
	}
	if err := unix.SetsockoptInt(wfd, unix.IPPROTO_IP, unix.IP_HDRINCL, 1); err != nil {
		_ = unix.Close(rfd)
		_ = unix.Close(wfd)
		return nil, err
	}
	p := &packetCarrier{
		proto:   proto,
		tag:     rawTag(proto, cfg.BlockKey),
		side:    side,
		port:    port,
		spoof:   net.ParseIP(cfg.Spoof).To4(),
		rfd:     rfd,
		wfd:     wfd,
		done:    make(chan struct{}),
		seqs:    map[string]uint32{},
		replyTo: map[byte]net.IP{},
	}
	// The listener owns the carrier port; a dialer picks an ephemeral source
	// port so the two directions never look like one loopback self-connection.
	p.sport = port
	if side == 0 {
		p.sport = 20000 + rand.Intn(30000)
	}
	p.conn = newDgramConn(&net.IPAddr{IP: net.IPv4zero}, p.send)
	go p.readLoop()
	return p, nil
}

func transportName(proto byte) string {
	if proto == tcpProto {
		return "paqet"
	}
	return "ip-spoof"
}

func (p *packetCarrier) send(b []byte, to net.Addr) error {
	dst := addrIPOf(to)
	if dst == nil {
		return fmt.Errorf("%s: no destination address", transportName(p.proto))
	}
	dport := p.port
	if ua, ok := to.(*net.UDPAddr); ok && ua.Port != 0 {
		dport = ua.Port
	}
	body := rawBody(p.tag, p.side, b)
	src := p.spoof
	if p.proto == ipSpoofProto {
		if p.spoof == nil {
			return fmt.Errorf("ip-spoof: no spoof source address configured")
		}
		// Tell the peer where to send its replies; it cannot answer a forged
		// source address.
		if real := localIPFor(dst); real != nil {
			body = append(append([]byte(nil), real.To4()...), body...)
		}
		dst = p.peerRealIP(dst)
	} else {
		src = localIPFor(dst)
	}
	seq := p.nextSeq(dst.String(), len(body))
	var pkt []byte
	if p.proto == tcpProto {
		pkt = buildTCPPacket(src, dst, p.sport, dport, seq, body)
	} else {
		pkt = buildIPPacket(src, dst, p.proto, body, uint16(rand.Intn(65535)))
	}
	return rawSend(p.wfd, pkt, dst)
}

// peerRealIP returns the address the peer asked us to answer on, falling back
// to the address kcp handed us.
func (p *packetCarrier) peerRealIP(fallback net.IP) net.IP {
	p.mu.Lock()
	defer p.mu.Unlock()
	if ip, ok := p.replyTo[1-p.side]; ok && ip != nil {
		return ip
	}
	return fallback
}

func (p *packetCarrier) nextSeq(key string, n int) uint32 {
	p.mu.Lock()
	defer p.mu.Unlock()
	s, ok := p.seqs[key]
	if !ok {
		s = rand.Uint32()
	}
	s += uint32(n)
	p.seqs[key] = s
	return s
}

func (p *packetCarrier) readLoop() {
	buf := make([]byte, 1<<16)
	for {
		select {
		case <-p.done:
			return
		default:
		}
		n, _, err := unix.Recvfrom(p.rfd, buf, 0)
		if err != nil {
			if err == unix.EAGAIN || err == unix.EWOULDBLOCK || err == unix.EINTR {
				continue
			}
			return
		}
		p.handle(buf[:n])
	}
}

func (p *packetCarrier) handle(raw []byte) {
	src, _, proto, payload, ok := ipSplit(raw)
	if !ok || proto != p.proto {
		return
	}
	if p.proto == tcpProto {
		sport, dport, seg, ok := tcpSplit(payload)
		if !ok {
			return
		}
		if dport != p.sport {
			return
		}
		payload = seg
		p.peerPort = sport
	} else if len(payload) >= 4 {
		real := net.IP(append([]byte(nil), payload[:4]...))
		payload = payload[4:]
		side, _, ok := splitRawBody(p.tag, payload)
		if ok && side != p.side {
			p.mu.Lock()
			p.replyTo[side] = real
			p.mu.Unlock()
		}
	}
	side, data, ok := splitRawBody(p.tag, payload)
	if !ok || side == p.side {
		return
	}
	// kcp matches packets to a session by the address they arrive from, so the
	// port must be the carrier port on both sides. An ip-spoof reply comes from
	// the peer's real address rather than the forged one we dialled, so the
	// dialled address stays the session identity.
	if p.peerIP != nil {
		src = p.peerIP
	}
	port := 0
	if p.proto == tcpProto {
		port = p.peerPort
	}
	p.conn.deliver(append([]byte(nil), data...), &net.UDPAddr{IP: src, Port: port})
}

func (p *packetCarrier) close() {
	p.once.Do(func() {
		close(p.done)
		_ = unix.Close(p.rfd)
		_ = unix.Close(p.wfd)
		_ = p.conn.Close()
	})
}

func listenPaqet(cfg CarrierConfig) (rawListener, error) {
	p, err := newPacketCarrier(cfg, tcpProto, 1)
	if err != nil {
		return nil, err
	}
	ln, err := kcp.ServeConn(kcpBlock(cfg.BlockKey), 0, 0, p.conn)
	if err != nil {
		p.close()
		return nil, err
	}
	return &packetRawListener{ln: ln, c: p}, nil
}

func dialPaqet(ctx context.Context, cfg CarrierConfig) (net.Conn, error) {
	host, _, err := model.SplitHostPort(cfg.Address)
	if err != nil {
		return nil, err
	}
	addr, err := net.ResolveIPAddr("ip4", host)
	if err != nil {
		return nil, err
	}
	p, err := newPacketCarrier(cfg, tcpProto, 0)
	if err != nil {
		return nil, err
	}
	s, err := kcp.NewConn2(&net.UDPAddr{IP: addr.IP, Port: p.port}, kcpBlock(cfg.BlockKey), 0, 0, p.conn)
	if err != nil {
		p.close()
		return nil, err
	}
	configureRawKCP(s, 1200)
	return &packetSession{UDPSession: s, c: p}, nil
}

func listenIPSpoof(cfg CarrierConfig) (rawListener, error) {
	p, err := newPacketCarrier(cfg, ipSpoofProto, 1)
	if err != nil {
		return nil, err
	}
	ln, err := kcp.ServeConn(kcpBlock(cfg.BlockKey), 0, 0, p.conn)
	if err != nil {
		p.close()
		return nil, err
	}
	return &packetRawListener{ln: ln, c: p}, nil
}

func dialIPSpoof(ctx context.Context, cfg CarrierConfig) (net.Conn, error) {
	host, _, err := model.SplitHostPort(cfg.Address)
	if err != nil {
		return nil, err
	}
	addr, err := net.ResolveIPAddr("ip4", host)
	if err != nil {
		return nil, err
	}
	p, err := newPacketCarrier(cfg, ipSpoofProto, 0)
	if err != nil {
		return nil, err
	}
	p.peerIP = addr.IP.To4()
	s, err := kcp.NewConn2(&net.UDPAddr{IP: addr.IP}, kcpBlock(cfg.BlockKey), 0, 0, p.conn)
	if err != nil {
		p.close()
		return nil, err
	}
	configureRawKCP(s, 1200)
	return &packetSession{UDPSession: s, c: p}, nil
}

type packetSession struct {
	*kcp.UDPSession
	c    *packetCarrier
	once sync.Once
}

func (s *packetSession) Close() error {
	err := s.UDPSession.Close()
	s.once.Do(s.c.close)
	return err
}

type packetRawListener struct {
	ln *kcp.Listener
	c  *packetCarrier
}

func (l *packetRawListener) Accept(ctx context.Context) (net.Conn, error) {
	c, err := l.ln.AcceptKCP()
	if err != nil {
		return nil, err
	}
	configureRawKCP(c, 1200)
	return c, nil
}

func (l *packetRawListener) Close() error {
	err := l.ln.Close()
	l.c.close()
	return err
}

func (l *packetRawListener) Addr() net.Addr { return l.ln.Addr() }

// ---- packet building -----------------------------------------------------

func addrIPOf(a net.Addr) net.IP {
	switch v := a.(type) {
	case *net.IPAddr:
		return v.IP.To4()
	case *net.TCPAddr:
		return v.IP.To4()
	case *net.UDPAddr:
		return v.IP.To4()
	}
	return nil
}

// localIPFor finds the address the kernel would use to reach dst.
func localIPFor(dst net.IP) net.IP {
	c, err := net.Dial("udp4", net.JoinHostPort(dst.String(), "9"))
	if err != nil {
		return net.IPv4zero
	}
	defer c.Close()
	if ua, ok := c.LocalAddr().(*net.UDPAddr); ok && ua.IP.To4() != nil {
		return ua.IP.To4()
	}
	return net.IPv4zero
}

func checksum(b []byte) uint16 {
	var sum uint32
	for i := 0; i+1 < len(b); i += 2 {
		sum += uint32(binary.BigEndian.Uint16(b[i:]))
	}
	if len(b)%2 == 1 {
		sum += uint32(b[len(b)-1]) << 8
	}
	for sum>>16 != 0 {
		sum = (sum & 0xffff) + (sum >> 16)
	}
	return ^uint16(sum)
}

func tcpChecksum(src, dst net.IP, tcp []byte) uint16 {
	pseudo := make([]byte, 12+len(tcp))
	copy(pseudo[0:4], src.To4())
	copy(pseudo[4:8], dst.To4())
	pseudo[9] = tcpProto
	binary.BigEndian.PutUint16(pseudo[10:12], uint16(len(tcp)))
	copy(pseudo[12:], tcp)
	return checksum(pseudo)
}

func buildIPPacket(src, dst net.IP, proto byte, payload []byte, id uint16) []byte {
	total := 20 + len(payload)
	b := make([]byte, total)
	b[0] = 0x45
	binary.BigEndian.PutUint16(b[2:4], uint16(total))
	binary.BigEndian.PutUint16(b[4:6], id)
	b[8] = 64
	b[9] = proto
	copy(b[12:16], src.To4())
	copy(b[16:20], dst.To4())
	binary.BigEndian.PutUint16(b[10:12], checksum(b[:20]))
	copy(b[20:], payload)
	return b
}

func buildTCPPacket(src, dst net.IP, sport, dport int, seq uint32, payload []byte) []byte {
	total := 20 + 20 + len(payload)
	b := make([]byte, total)
	b[0] = 0x45
	binary.BigEndian.PutUint16(b[2:4], uint16(total))
	binary.BigEndian.PutUint16(b[4:6], uint16(rand.Intn(65535)))
	b[8] = 64
	b[9] = tcpProto
	copy(b[12:16], src.To4())
	copy(b[16:20], dst.To4())
	binary.BigEndian.PutUint16(b[10:12], checksum(b[:20]))
	t := b[20:]
	binary.BigEndian.PutUint16(t[0:2], uint16(sport))
	binary.BigEndian.PutUint16(t[2:4], uint16(dport))
	binary.BigEndian.PutUint32(t[4:8], seq)
	t[12] = 5 << 4
	t[13] = 0x18 // PSH|ACK
	binary.BigEndian.PutUint16(t[14:16], 65535)
	copy(t[20:], payload)
	binary.BigEndian.PutUint16(t[16:18], tcpChecksum(src, dst, t))
	return b
}

// ipSplit returns the addresses, protocol and payload of an IPv4 packet.
func ipSplit(b []byte) (src, dst net.IP, proto byte, payload []byte, ok bool) {
	if len(b) < 20 || b[0]>>4 != 4 {
		return nil, nil, 0, nil, false
	}
	ihl := int(b[0]&0x0f) * 4
	if ihl < 20 || len(b) < ihl {
		return nil, nil, 0, nil, false
	}
	total := int(binary.BigEndian.Uint16(b[2:4]))
	if total < ihl || total > len(b) {
		total = len(b)
	}
	return net.IP(append([]byte(nil), b[12:16]...)),
		net.IP(append([]byte(nil), b[16:20]...)),
		b[9], b[ihl:total], true
}

// tcpSplit returns the ports and payload of a TCP segment.
func tcpSplit(seg []byte) (sport, dport int, payload []byte, ok bool) {
	if len(seg) < 20 {
		return 0, 0, nil, false
	}
	doff := int(seg[12]>>4) * 4
	if doff < 20 || len(seg) < doff {
		return 0, 0, nil, false
	}
	return int(binary.BigEndian.Uint16(seg[0:2])),
		int(binary.BigEndian.Uint16(seg[2:4])),
		seg[doff:], true
}

func rawSend(fd int, pkt []byte, dst net.IP) error {
	sa := &unix.SockaddrInet4{}
	copy(sa.Addr[:], dst.To4())
	if err := unix.Sendto(fd, pkt, 0, sa); err != nil {
		return fmt.Errorf("raw send: %w", err)
	}
	return nil
}
