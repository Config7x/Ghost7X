package agent

import (
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync"
)

// osName reports the operating system as the panel stores it.
func osName() string { return runtime.GOOS }

// archName reports the CPU architecture as the panel stores it.
func archName() string { return runtime.GOARCH }

func itoa(n int) string { return strconv.Itoa(n) }

// hostFacts is one sample of the machine the agent runs on.
type hostFacts struct {
	cpu    float64
	ram    float64
	memMB  int64
	load1  float64
	uptime int64
}

var (
	cpuMu    sync.Mutex
	cpuPrev  uint64
	idlePrev uint64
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
			if cpuPrev != 0 && total > cpuPrev {
				dt := total - cpuPrev
				di := idle - idlePrev
				f.cpu = 100 * (1 - float64(di)/float64(dt))
			}
			cpuPrev, idlePrev = total, idle
			cpuMu.Unlock()
		}
	}
	if b, err := os.ReadFile("/proc/meminfo"); err == nil {
		var totalKB, availKB int64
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
			}
		}
		if totalKB > 0 {
			used := totalKB - availKB
			f.ram = 100 * float64(used) / float64(totalKB)
			f.memMB = used / 1024
		}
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
	return f
}

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}
