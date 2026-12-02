package agent

import (
	"runtime"
	"testing"
)

// hostStats must not recompute CPU over a sub-second window: during sync
// churn Report() can run many times per second, and a delta over a few
// milliseconds yields only 0% or 100%. Two back-to-back samples must
// return the same cached value, and every value must stay in [0, 100].
func TestHostStatsCPUStableWithinOneSecond(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("hostStats reads /proc (linux only)")
	}
	a := hostStats()
	b := hostStats()
	if a.cpu != b.cpu {
		t.Fatalf("back-to-back hostStats CPU changed: %v -> %v (must be cached within 1s)", a.cpu, b.cpu)
	}
	if a.cpu < 0 || a.cpu > 100 {
		t.Fatalf("CPU out of range: %v", a.cpu)
	}
	if b.cpu < 0 || b.cpu > 100 {
		t.Fatalf("CPU out of range: %v", b.cpu)
	}
}

// The panel's SERVER strip (0.3.6) shows Disk/Swap/memory-total cards from
// these fields, so they must be real numbers: a root disk with a size, a
// memory total, and percentages inside [0, 100]. Swap may be 0 (the panel
// then shows "not configured").
func TestHostStatsDiskSwapMem(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("hostStats reads /proc (linux only)")
	}
	f := hostStats()
	if f.memTotalMB <= 0 {
		t.Fatalf("mem total not reported: %d MB", f.memTotalMB)
	}
	if f.memMB < 0 || f.memMB > f.memTotalMB {
		t.Fatalf("mem used out of range: %d of %d MB", f.memMB, f.memTotalMB)
	}
	if f.diskTotalGB <= 0 {
		t.Fatalf("disk total not reported: %v GB", f.diskTotalGB)
	}
	if f.diskPct < 0 || f.diskPct > 100 {
		t.Fatalf("disk pct out of range: %v", f.diskPct)
	}
	if f.swapTotalMB < 0 {
		t.Fatalf("swap total negative: %d MB", f.swapTotalMB)
	}
	if f.swapPct < 0 || f.swapPct > 100 {
		t.Fatalf("swap pct out of range: %v", f.swapPct)
	}
}
