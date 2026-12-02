//go:build linux

package tunnel

import (
	"fmt"
	"io"
	"net"
	"strings"
	"testing"
	"time"

	"ghost7x/internal/model"
)

func TestRawBodyRoundTrip(t *testing.T) {
	tag := rawTag(1, []byte("key-one"))
	side, payload, ok := splitRawBody(tag, rawBody(tag, 3, []byte("hello")))
	if !ok || side != 3 || string(payload) != "hello" {
		t.Fatalf("round trip: ok=%v side=%d payload=%q", ok, side, payload)
	}
	if _, _, ok := splitRawBody(rawTag(1, []byte("key-two")), rawBody(tag, 3, []byte("hello"))); ok {
		t.Fatal("a different tunnel key must not match")
	}
}

func TestChecksumVerifies(t *testing.T) {
	// An IPv4 header whose checksum field is filled must sum to zero.
	pkt := buildTCPPacket(net.IPv4(10, 0, 0, 1), net.IPv4(10, 0, 0, 2), 443, 443, 1, []byte("x"))
	if checksum(pkt[:20]) != 0 {
		t.Fatalf("ip checksum does not verify: %04x", checksum(pkt[:20]))
	}
}

func TestBuildTCPPacketParses(t *testing.T) {
	pkt := buildTCPPacket(net.IPv4(10, 1, 2, 3), net.IPv4(10, 9, 8, 7), 1234, 443, 99, []byte("payload"))
	src, dst, proto, seg, ok := ipSplit(pkt)
	if !ok || proto != tcpProto || !src.Equal(net.IPv4(10, 1, 2, 3)) || !dst.Equal(net.IPv4(10, 9, 8, 7)) {
		t.Fatalf("ip parse: ok=%v proto=%d src=%v dst=%v", ok, proto, src, dst)
	}
	sport, dport, body, ok := tcpSplit(seg)
	if !ok || sport != 1234 || dport != 443 || string(body) != "payload" {
		t.Fatalf("tcp parse: ok=%v sport=%d dport=%d body=%q", ok, sport, dport, body)
	}
}

func TestBuildIPPacketRoundTrip(t *testing.T) {
	pkt := buildIPPacket(net.IPv4(192, 0, 2, 1), net.IPv4(192, 0, 2, 2), ipSpoofProto, []byte("spoofed"), 7)
	src, dst, proto, body, ok := ipSplit(pkt)
	if !ok || proto != ipSpoofProto || !src.Equal(net.IPv4(192, 0, 2, 1)) || !dst.Equal(net.IPv4(192, 0, 2, 2)) || string(body) != "spoofed" {
		t.Fatalf("round trip: ok=%v proto=%d body=%q", ok, proto, body)
	}
}

// TestRawCarriersReportPrivileges checks that a host without CAP_NET_RAW is
// told so in plain words instead of failing with EPERM somewhere deep.
func TestRawCarriersReportPrivileges(t *testing.T) {
	cfg := CarrierConfig{Address: "127.0.0.1:9", BlockKey: []byte("probe")}
	cases := []struct {
		name string
		open func() error
	}{
		{"paqet", func() error {
			l, err := listenPaqet(cfg)
			if l != nil {
				l.Close()
			}
			return err
		}},
		{"ip-spoof", func() error {
			l, err := listenIPSpoof(cfg)
			if l != nil {
				l.Close()
			}
			return err
		}},
		{"xdi", func() error {
			l, err := listenXDI(cfg)
			if l != nil {
				l.Close()
			}
			return err
		}},
	}
	for _, tc := range cases {
		if err := tc.open(); err != nil {
			if !strings.Contains(err.Error(), "root") && !strings.Contains(err.Error(), "CAP_NET_RAW") && !strings.Contains(err.Error(), "permission") {
				t.Fatalf("%s error does not mention privileges: %v", tc.name, err)
			}
		}
	}
}

// TestPacketCarrierAcceptsOnlyOwnTag feeds the receive path synthetic packets.
func TestPacketCarrierAcceptsOnlyOwnTag(t *testing.T) {
	p := &packetCarrier{proto: tcpProto, tag: rawTag(tcpProto, []byte("k")), side: 0, port: 443, sport: 443, seqs: map[string]uint32{}, replyTo: map[byte]net.IP{}}
	p.conn = newDgramConn(&net.IPAddr{IP: net.IPv4zero}, func([]byte, net.Addr) error { return nil })
	body := rawBody(p.tag, 1, []byte("data"))
	pkt := buildTCPPacket(net.IPv4(127, 0, 0, 2), net.IPv4(127, 0, 0, 1), 443, 443, 1, body)
	p.handle(pkt)
	select {
	case d := <-p.conn.recv:
		if string(d.data) != "data" {
			t.Fatalf("payload %q", d.data)
		}
	default:
		t.Fatal("own-tag packet was not delivered")
	}

	other := &packetCarrier{proto: tcpProto, tag: rawTag(tcpProto, []byte("other")), side: 0, port: 443, sport: 443, seqs: map[string]uint32{}, replyTo: map[byte]net.IP{}}
	other.conn = newDgramConn(&net.IPAddr{IP: net.IPv4zero}, func([]byte, net.Addr) error { return nil })
	other.handle(pkt)
	select {
	case <-other.conn.recv:
		t.Fatal("a packet from another tunnel was delivered")
	default:
	}

	wrongSide := &packetCarrier{proto: tcpProto, tag: p.tag, side: 1, port: 443, sport: 443, seqs: map[string]uint32{}, replyTo: map[byte]net.IP{}}
	wrongSide.conn = newDgramConn(&net.IPAddr{IP: net.IPv4zero}, func([]byte, net.Addr) error { return nil })
	wrongSide.handle(pkt)
	select {
	case <-wrongSide.conn.recv:
		t.Fatal("our own side's packet was delivered back")
	default:
	}
}

func TestRawTransportFlags(t *testing.T) {
	for _, tr := range []model.Transport{model.TransportPaqet, model.TransportXDI, model.TransportUDP, model.TransportIPSpoof} {
		if !tr.IsImplemented() {
			t.Fatalf("%s is not in ImplementedTransports", tr)
		}
	}
	if !model.TransportXDI.IsRaw() || !model.TransportPaqet.IsRaw() || model.TransportUDP.IsRaw() {
		t.Fatal("IsRaw flags are wrong")
	}
	tun := model.Tunnel{Name: "s", Transport: model.TransportIPSpoof, Direction: model.Reverse}
	if len(tun.Validate()) == 0 {
		t.Fatal("ip-spoof in the reverse direction must be rejected")
	}
}

// TestRawCarrierTransports drives xdi, paqet and ip-spoof end to end over the
// loopback interface.
func TestRawCarrierTransports(t *testing.T) {
	cases := []struct {
		tr  model.Transport
		mut func(*model.Options)
	}{
		{model.TransportXDI, nil},
		{model.TransportPaqet, nil},
		{model.TransportIPSpoof, func(o *model.Options) { o.SpoofSource = "127.0.0.2" }},
	}
	for _, tc := range cases {
		t.Run(string(tc.tr), func(t *testing.T) {
			f := newFixture(t, tc.tr, model.Direct, tc.mut)
			addr := fmt.Sprintf("127.0.0.1:%d", f.tcpPort)
			conn, err := net.DialTimeout("tcp", addr, 10*time.Second)
			if err != nil {
				t.Fatalf("dial %s: %v", addr, err)
			}
			defer conn.Close()
			_ = conn.SetDeadline(time.Now().Add(20 * time.Second))
			payload := []byte("hello through " + string(tc.tr))
			if _, err := conn.Write(payload); err != nil {
				t.Fatalf("write: %v", err)
			}
			got := make([]byte, len(payload))
			if _, err := io.ReadFull(conn, got); err != nil {
				t.Fatalf("read: %v (entry: %q, exit: %q)", err, f.entryRT.LastError(), f.exitRT.LastError())
			}
			if string(got) != string(payload) {
				t.Fatalf("payload mismatch: %q", got)
			}
		})
	}
}
