package tunnel

import (
	"context"
	"testing"
	"time"

	"ghost7x/internal/model"
)

func TestSpeedtestThroughTunnel(t *testing.T) {
	f := newFixture(t, model.TransportTCP, model.Direct, nil)
	defer f.Close()
	waitEstablished(t, f.entryRT, f.exitRT)

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	res := RunSpeedtest(ctx, f.entryRT, 2, 3, nil)
	if res.Bytes == 0 {
		t.Fatalf("no bytes crossed the tunnel: %+v", res)
	}
	if res.Mbps <= 0 {
		t.Fatalf("bad rate: %+v", res)
	}
	if len(res.Samples) == 0 {
		t.Fatalf("no samples: %+v", res)
	}
	if res.Seconds < 2.5 {
		t.Fatalf("test ended early: %+v", res)
	}
}

func TestPercentileAndFormat(t *testing.T) {
	if got := percentile([]float64{1, 2, 3, 4, 5}, 0.95); got != 5 {
		t.Fatalf("p95 = %v", got)
	}
	if got := percentile(nil, 0.5); got != 0 {
		t.Fatalf("empty p50 = %v", got)
	}
	if got := FormatMbps(12.345); got != "12.3 Mbps" {
		t.Fatalf("format = %q", got)
	}
	if got := best([]float64{1, 9, 4}); got != 9 {
		t.Fatalf("best = %v", got)
	}
}
