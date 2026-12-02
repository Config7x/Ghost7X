package agent

import (
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

// osName reports the operating system as the panel stores it.
func osName() string { return runtime.GOOS }

// archName reports the CPU architecture as the panel stores it.
func archName() string { return runtime.GOARCH }

func itoa(n int) string { return strconv.Itoa(n) }

// hostFacts is one sample of the machine the agent runs on.
type hostFacts struct {
	cpu         float64
	ram         float64
	memMB       int64
	memTotalMB  int64
	diskPct     float64
	diskTotalGB float64
	swapPct     float64
	swapTotalMB int64
	load1       float64
	uptime      int64
	rssMB       int64 // this agent process's resident memory
}

var (
	cpuMu    sync.Mutex
	cpuPrev  uint64
	idlePrev uint64
	// cpuLast is the last CPU% computed over a real window, and cpuWhen
	// is when that window ended. The agent's sync is a long-poll that the
	// panel ends early on every state bump, so during churn Report() can
	// run many times per second; measuring CPU over a few-millisecond
	// window then yields only 0% or 100% (quantisation noise) and the
	// panel bar flickers full/empty. Recompute only once the window is
	// at least a second long and return the cached value in between.
	cpuLast float64
	cpuWhen time.Time
)

// hostStats samples CPU, memory, load and uptime from /proc. On other systems
// it returns zeros rather than inventing numbers.
func hostStats() hostFacts {
	if runtime.GOOS != "linux" {
		return hostFacts{}
	}
	var f hostFacts
	if b, err := os.ReadFile("/proc/stat"); err == nil {
		fields := strings.Fields(firstLine(string(b)))
		if len(fields) >= 5 {
			var total, idle uint64
			for i, v := range fields[1:] {
				n, err := strconv.ParseUint(v, 10, 64)
				if err != nil {
					continue
				}
				total += n
				if i == 3 || i == 4 {
					idle += n
				}
			}
			cpuMu.Lock()
			now := time.Now()
			if cpuPrev == 0 {
				// First sample: establish the baseline, report 0.
				cpuPrev, idlePrev = total, idle
				cpuWhen = now
			} else if total > cpuPrev && now.Sub(cpuWhen) >= time.Second {
				dt := total - cpuPrev
				di := idle - idlePrev
				v := 100 * (1 - float64(di)/float64(dt))
				if v < 0 {
					v = 0
				}
				if v > 100 {
					v = 100
				}
				cpuLast = v
				cpuPrev, idlePrev = total, idle
				cpuWhen = now
			}
			f.cpu = cpuLast
			cpuMu.Unlock()
		}
	}
	if b, err := os.ReadFile("/proc/meminfo"); err == nil {
		var totalKB, availKB, swapTotalKB, swapFreeKB int64
		for _, line := range strings.Split(string(b), "\n") {
			fields := strings.Fields(line)
			if len(fields) < 2 {
				continue
			}
			n, _ := strconv.ParseInt(fields[1], 10, 64)
			switch fields[0] {
			case "MemTotal:":
				totalKB = n
			case "MemAvailable:":
				availKB = n
			case "SwapTotal:":
				swapTotalKB = n
			case "SwapFree:":
				swapFreeKB = n
			}
		}
		if totalKB > 0 {
			used := totalKB - availKB
			f.ram = 100 * float64(used) / float64(totalKB)
			f.memMB = used / 1024
			f.memTotalMB = totalKB / 1024
		}
		if swapTotalKB > 0 {
			f.swapPct = 100 * float64(swapTotalKB-swapFreeKB) / float64(swapTotalKB)
			f.swapTotalMB = swapTotalKB / 1024
		}
	}
	// Disk usage of the root filesystem (0.3.6: the panel's Disk card).
	var st syscall.Statfs_t
	if err := syscall.Statfs("/", &st); err == nil && st.Blocks > 0 {
		total := float64(st.Blocks) * float64(st.Bsize)
		used := total - float64(st.Bfree)*float64(st.Bsize)
		f.diskPct = 100 * used / total
		f.diskTotalGB = total / 1e9
	}
	if b, err := os.ReadFile("/proc/loadavg"); err == nil {
		fields := strings.Fields(string(b))
		if len(fields) > 0 {
			f.load1, _ = strconv.ParseFloat(fields[0], 64)
		}
	}
	if b, err := os.ReadFile("/proc/uptime"); err == nil {
		fields := strings.Fields(string(b))
		if len(fields) > 0 {
			up, _ := strconv.ParseFloat(fields[0], 64)
			f.uptime = int64(up)
		}
	}
	// Resident memory of this agent process (VmRSS), so the panel can watch
	// the agent itself, not just the host.
	if b, err := os.ReadFile("/proc/self/status"); err == nil {
		for _, line := range strings.Split(string(b), "\n") {
			if strings.HasPrefix(line, "VmRSS:") {
				fields := strings.Fields(line)
				if len(fields) >= 2 {
					if kb, err := strconv.ParseInt(fields[1], 10, 64); err == nil {
						f.rssMB = kb / 1024
					}
				}
				break
			}
		}
	}
	return f
}

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}
