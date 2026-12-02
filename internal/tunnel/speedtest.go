package tunnel

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"sync"
	"sync/atomic"
	"time"

	"ghost7x/internal/wire"
)

// SpeedtestTarget is the reserved stream target that makes the exit side act
// as a sink instead of dialing a backend. It never collides with a real
// backend because target names are host:port and this has no port.
const SpeedtestTarget = "ghost7x-speedtest"

const speedtestHello = "G7X-SPEEDTEST\n"

// SpeedtestResult is what the panel shows after one run.
type SpeedtestResult struct {
	Streams  int       `json:"streams"`
	Seconds  float64   `json:"seconds"`
	Bytes    int64     `json:"bytes"`
	Mbps     float64   `json:"mbps"`
	BestMbps float64   `json:"best_mbps"`
	P95Mbps  float64   `json:"p95_mbps"`
	Samples  []float64 `json:"samples_ms"` // per-interval Mb/s, oldest first
	RTTms    float64   `json:"rtt_ms"`
	LossPct  float64   `json:"loss_pct"`
	IdleRTT  float64   `json:"idle_rtt_ms"`
	At       time.Time `json:"at"`
}

// serveSpeedtest is the exit half: it reads and discards until the client
// closes, so the measurement covers the real carrier path.
func (s *Sink) serveSpeedtest(c net.Conn) {
	defer c.Close()
	_ = c.SetDeadline(time.Now().Add(60 * time.Second))
	if _, err := io.WriteString(c, speedtestHello); err != nil {
		return
	}
	_ = c.SetDeadline(time.Time{})
	n, _ := io.Copy(io.Discard, io.LimitReader(c, 4<<30))
	s.Stats.Add(0, 0, n)
}

// runSpeedtest opens several streams through the tunnel and measures how
// fast the carrier actually moves bytes. health is the tunnel's live probe
// numbers (rtt ms, loss %, up) and may be nil.
func RunSpeedtest(ctx context.Context, rt *Runtime, streams, seconds int, health func() (float64, float64, bool)) SpeedtestResult {
	if streams < 1 {
		streams = 1
	}
	if streams > 32 {
		streams = 32
	}
	if seconds < 3 {
		seconds = 3
	}
	if seconds > 60 {
		seconds = 60
	}
	res := SpeedtestResult{Streams: streams, At: time.Now()}
	if health != nil {
		rtt, loss, _ := health()
		res.IdleRTT, res.LossPct = rtt, loss
	}
	ctx, cancel := context.WithTimeout(ctx, time.Duration(seconds)*time.Second)
	defer cancel()

	var sent atomic.Int64
	var wg sync.WaitGroup
	conns := make([]net.Conn, 0, streams)
	openErrs := 0
	for i := 0; i < streams; i++ {
		c, err := rt.Open(ctx, wire.Header{Kind: wire.KindTCP, Target: SpeedtestTarget, Src: "speedtest"})
		if err != nil {
			openErrs++
			continue
		}
		_ = c.SetReadDeadline(time.Now().Add(5 * time.Second))
		hello := make([]byte, len(speedtestHello))
		if _, err := io.ReadFull(c, hello); err != nil || string(hello) != speedtestHello {
			_ = c.Close()
			openErrs++
			continue
		}
		_ = c.SetReadDeadline(time.Time{})
		conns = append(conns, c)
	}
	if len(conns) == 0 {
		return res
	}
	defer func() {
		for _, c := range conns {
			_ = c.Close()
		}
	}()

	buf := make([]byte, 128<<10)
	for i := range buf {
		buf[i] = byte(i)
	}
	start := time.Now()
	for _, c := range conns {
		wg.Add(1)
		go func(c net.Conn) {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				default:
				}
				_ = c.SetWriteDeadline(time.Now().Add(5 * time.Second))
				n, err := c.Write(buf)
				if n > 0 {
					sent.Add(int64(n))
				}
				if err != nil {
					return
				}
			}
		}(c)
	}

	// Sample every 500 ms so the panel can draw a live chart.
	tick := time.NewTicker(500 * time.Millisecond)
	defer tick.Stop()
	var last int64
	var lastAt = start
	for {
		select {
		case <-ctx.Done():
			wg.Wait()
			res.Seconds = time.Since(start).Seconds()
			res.Bytes = sent.Load()
			if res.Seconds > 0 {
				res.Mbps = float64(res.Bytes) * 8 / res.Seconds / 1e6
			}
			res.Samples = appendBurst(res.Samples, float64(res.Bytes-last)*8/time.Since(lastAt).Seconds()/1e6)
			res.BestMbps = best(res.Samples)
			res.P95Mbps = percentile(res.Samples, 0.95)
			if health != nil {
				res.RTTms, res.LossPct, _ = health()
			}
			for _, c := range conns {
				_ = c.Close()
			}
			return res
		case <-tick.C:
			cur := sent.Load()
			el := time.Since(lastAt).Seconds()
			if el > 0 {
				res.Samples = appendBurst(res.Samples, float64(cur-last)*8/el/1e6)
			}
			last, lastAt = cur, time.Now()
		}
	}
}

func appendBurst(s []float64, v float64) []float64 {
	if len(s) >= 120 {
		s = s[1:]
	}
	return append(s, v)
}

func best(s []float64) float64 {
	var m float64
	for _, v := range s {
		if v > m {
			m = v
		}
	}
	return m
}

func percentile(s []float64, p float64) float64 {
	if len(s) == 0 {
		return 0
	}
	cp := append([]float64(nil), s...)
	for i := 1; i < len(cp); i++ {
		for j := i; j > 0 && cp[j] < cp[j-1]; j-- {
			cp[j], cp[j-1] = cp[j-1], cp[j]
		}
	}
	idx := int(math.Round(float64(len(cp)-1) * p))
	if idx >= len(cp) {
		idx = len(cp) - 1
	}
	return cp[idx]
}

// FormatMbps renders a rate the way the panel and the bot print it.
func FormatMbps(v float64) string {
	if v >= 100 {
		return fmt.Sprintf("%.0f Mbps", v)
	}
	if v >= 10 {
		return fmt.Sprintf("%.1f Mbps", v)
	}
	return fmt.Sprintf("%.2f Mbps", v)
}

// UnmarshalSpeedtest parses a stored command result.
func UnmarshalSpeedtest(s string) (SpeedtestResult, error) {
	var r SpeedtestResult
	if s == "" {
		return r, errors.New("empty result")
	}
	if err := json.Unmarshal([]byte(s), &r); err != nil {
		return r, err
	}
	return r, nil
}
