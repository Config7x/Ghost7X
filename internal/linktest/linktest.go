// Package linktest measures the path between two hosts over TCP and ICMP and
// turns the numbers into a transport recommendation.
package linktest

import (
	"context"
	"encoding/binary"
	"fmt"
	"math"
	"math/rand"
	"net"
	"sort"
	"time"
)

// Result is one link measurement.
type Result struct {
	Host       string    `json:"host"`
	Port       int       `json:"port,omitempty"`
	TCPRTT     float64   `json:"tcp_rtt_ms"`
	TCPJitter  float64   `json:"tcp_jitter_ms"`
	TCPLoss    float64   `json:"tcp_loss_pct"`
	ICMPRTT    float64   `json:"icmp_rtt_ms"`
	ICMPJitter float64   `json:"icmp_jitter_ms"`
	ICMPLoss   float64   `json:"icmp_loss_pct"`
	ICMPOK     bool      `json:"icmp_ok"`
	Recommend  string    `json:"recommend"`
	Reason     string    `json:"reason"`
	At         time.Time `json:"at"`
}

// Run probes host count times over TCP (when port > 0) and ICMP, then ranks
// the carriers that can survive this path.
func Run(ctx context.Context, host string, port int, count int) Result {
	if count < 3 {
		count = 3
	}
	if count > 30 {
		count = 30
	}
	res := Result{Host: host, Port: port, At: time.Now()}
	if port > 0 {
		samples, ok := tcpSamples(ctx, host, port, count)
		if len(samples) > 0 {
			res.TCPRTT, res.TCPJitter = summarize(samples)
			res.TCPLoss = float64(count-len(samples)) / float64(count) * 100
		} else if !ok {
			res.TCPLoss = 100
		}
	}
	icmp, ok := icmpSamples(ctx, host, count)
	res.ICMPOK = ok && len(icmp) > 0
	if len(icmp) > 0 {
		res.ICMPRTT, res.ICMPJitter = summarize(icmp)
		res.ICMPLoss = float64(count-len(icmp)) / float64(count) * 100
	}
	res.Recommend, res.Reason = recommend(res)
	return res
}

// recommend picks the carrier family that fits what the path actually allows.
func recommend(r Result) (string, string) {
	tcpOK := r.TCPLoss < 100 || r.Port == 0
	icmpOK := r.ICMPOK && r.ICMPLoss < 90
	switch {
	case tcpOK && r.TCPLoss <= 5 && (!icmpOK || r.TCPRTT <= r.ICMPRTT*2):
		if r.TCPJitter > 25 {
			return "kcp", "TCP works but jitter is high; KCP with FEC smooths it"
		}
		return "tcp", "TCP reaches the peer with low loss; simplest and fastest carrier"
	case tcpOK && r.TCPLoss <= 20:
		return "kcp", "TCP has noticeable loss; KCP with FEC recovers better than plain TCP"
	case icmpOK:
		if r.ICMPJitter > 30 {
			return "xdi", "TCP is blocked; ICMP works but is jittery, so XDI needs a larger buffer"
		}
		return "xdi", "TCP is blocked but ICMP answers; the ICMP carrier is the way through"
	case r.TCPLoss < 100:
		return "ws", "plain TCP is degraded; a WebSocket carrier over 443 has the best chance"
	default:
		return "auto", "neither TCP nor ICMP answered; let auto fail over between carriers"
	}
}

func tcpSamples(ctx context.Context, host string, port int, count int) ([]float64, bool) {
	var out []float64
	d := net.Dialer{Timeout: 2 * time.Second}
	for i := 0; i < count; i++ {
		start := time.Now()
		c, err := d.DialContext(ctx, "tcp", net.JoinHostPort(host, fmt.Sprint(port)))
		if err == nil {
			out = append(out, float64(time.Since(start).Microseconds())/1000)
			_ = c.Close()
		}
		select {
		case <-ctx.Done():
			return out, true
		case <-time.After(150 * time.Millisecond):
		}
	}
	return out, true
}

func summarize(v []float64) (avg, jitter float64) {
	if len(v) == 0 {
		return 0, 0
	}
	var sum float64
	for _, x := range v {
		sum += x
	}
	avg = sum / float64(len(v))
	cp := append([]float64(nil), v...)
	sort.Float64s(cp)
	return avg, math.Round((cp[len(cp)-1]-cp[0])*10) / 10
}

// icmpSamples sends echo requests over a raw socket; it needs CAP_NET_RAW.
func icmpSamples(ctx context.Context, host string, count int) ([]float64, bool) {
	dst := net.ParseIP(host)
	if dst == nil || dst.To4() == nil {
		return nil, false
	}
	c, err := net.ListenPacket("ip4:icmp", "0.0.0.0")
	if err != nil {
		return nil, false
	}
	defer c.Close()
	id := rand.Intn(0xffff)
	var out []float64
	buf := make([]byte, 1500)
	for i := 0; i < count; i++ {
		seq := i + 1
		pkt := echoRequest(id, seq)
		start := time.Now()
		if _, err := c.WriteTo(pkt, &net.IPAddr{IP: dst}); err != nil {
			continue
		}
		_ = c.SetReadDeadline(time.Now().Add(1500 * time.Millisecond))
		for {
			n, _, err := c.ReadFrom(buf)
			if err != nil {
				break
			}
			if n < 20+8 || buf[0] != 0 { // IPv4 header + ICMP echo reply
				continue
			}
			body := buf[20:n]
			if len(body) < 8 || binary.BigEndian.Uint16(body[4:6]) != uint16(id) {
				continue
			}
			if int(binary.BigEndian.Uint16(body[6:8])) != seq {
				continue
			}
			out = append(out, float64(time.Since(start).Microseconds())/1000)
			break
		}
		select {
		case <-ctx.Done():
			return out, true
		case <-time.After(120 * time.Millisecond):
		}
	}
	return out, true
}

func echoRequest(id, seq int) []byte {
	pkt := make([]byte, 8+16)
	pkt[0] = 8
	pkt[1] = 0
	binary.BigEndian.PutUint16(pkt[4:6], uint16(id))
	binary.BigEndian.PutUint16(pkt[6:8], uint16(seq))
	ts := time.Now().UnixNano()
	binary.BigEndian.PutUint64(pkt[8:16], uint64(ts))
	binary.BigEndian.PutUint16(pkt[2:4], checksum(pkt))
	return pkt
}

func checksum(b []byte) uint16 {
	var sum uint32
	for i := 0; i+1 < len(b); i += 2 {
		sum += uint32(b[i])<<8 | uint32(b[i+1])
	}
	if len(b)%2 == 1 {
		sum += uint32(b[len(b)-1]) << 8
	}
	for sum>>16 != 0 {
		sum = (sum & 0xffff) + sum>>16
	}
	return ^uint16(sum)
}
