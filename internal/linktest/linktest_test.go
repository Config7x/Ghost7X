package linktest

import (
	"context"
	"net"
	"testing"
	"time"
)

func TestRecommend(t *testing.T) {
	cases := []struct {
		name string
		r    Result
		want string
	}{
		{"healthy tcp", Result{Port: 443, TCPLoss: 0, TCPRTT: 20, TCPJitter: 3, ICMPOK: true, ICMPRTT: 21}, "tcp"},
		{"jittery tcp", Result{Port: 443, TCPLoss: 0, TCPRTT: 20, TCPJitter: 40, ICMPOK: true, ICMPRTT: 40}, "kcp"},
		{"lossy tcp", Result{Port: 443, TCPLoss: 12, TCPRTT: 90, TCPJitter: 10}, "kcp"},
		{"tcp blocked, icmp open", Result{Port: 443, TCPLoss: 100, ICMPOK: true, ICMPRTT: 30, ICMPLoss: 0}, "xdi"},
		{"everything blocked", Result{Port: 443, TCPLoss: 100}, "auto"},
	}
	for _, c := range cases {
		got, why := recommend(c.r)
		if got != c.want {
			t.Fatalf("%s: got %s (%s), want %s", c.name, got, why, c.want)
		}
	}
}

func TestSummarize(t *testing.T) {
	avg, jitter := summarize([]float64{10, 20, 30})
	if avg != 20 || jitter != 20 {
		t.Fatalf("avg=%v jitter=%v", avg, jitter)
	}
	if a, j := summarize(nil); a != 0 || j != 0 {
		t.Fatalf("empty summarize = %v %v", a, j)
	}
}

func TestTCPSamplesAgainstLocalListener(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer ln.Close()
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			_ = c.Close()
		}
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	port := ln.Addr().(*net.TCPAddr).Port
	samples, ok := tcpSamples(ctx, "127.0.0.1", port, 3)
	if !ok || len(samples) != 3 {
		t.Fatalf("samples=%v ok=%v", samples, ok)
	}
	for _, s := range samples {
		if s < 0 || s > 1000 {
			t.Fatalf("unrealistic RTT %v ms", s)
		}
	}
}

func TestChecksumRoundTrip(t *testing.T) {
	pkt := echoRequest(7, 3)
	if got := checksum(pkt); got != 0 {
		t.Fatalf("checksum over a complete packet should verify to 0, got %#x", got)
	}
}
