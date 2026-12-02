package tunnel

import (
	"sync"
	"time"
)

// FECRatio is one data/parity shard pair for the KCP forward error correction.
type FECRatio struct {
	Data   int
	Parity int
}

// FECController adapts the KCP FEC ratio to the loss actually measured on the
// path. The ratio table is a function, not a lookup of magic numbers hidden in
// the transport: it is the single place the product decides how much repair
// bandwidth to spend.
type FECController struct {
	mu      sync.Mutex
	ewma    float64
	started bool

	current      FECRatio
	pending      FECRatio
	pendingSince time.Time
	lastChange   time.Time

	// Sustain is how long a new ratio must be justified before it is applied.
	Sustain time.Duration
	// Alpha is the EWMA weight for a new loss sample (0.2 = 20%).
	Alpha float64
	Now   func() time.Time
}

// NewFECController starts at the balanced ratio for the given loss.
func NewFECController(initial FECRatio) *FECController {
	if initial.Data == 0 {
		initial = FECRatio{Data: 10, Parity: 2}
	}
	return &FECController{
		current: initial,
		Sustain: 30 * time.Second,
		Alpha:   0.2,
		Now:     time.Now,
	}
}

// RatioFor maps a loss percentage to a repair ratio.
func RatioFor(lossPct float64) FECRatio {
	switch {
	case lossPct < 0.5:
		return FECRatio{Data: 10, Parity: 1}
	case lossPct < 2:
		return FECRatio{Data: 10, Parity: 2}
	case lossPct < 5:
		return FECRatio{Data: 10, Parity: 3}
	case lossPct < 10:
		return FECRatio{Data: 8, Parity: 3}
	case lossPct < 20:
		return FECRatio{Data: 6, Parity: 3}
	default:
		return FECRatio{Data: 4, Parity: 3}
	}
}

// Observe feeds one loss sample and reports whether the ratio changed.
func (c *FECController) Observe(lossPct float64) (bool, FECRatio) {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := c.Now()
	if !c.started {
		c.ewma = lossPct
		c.started = true
	} else {
		c.ewma = c.Alpha*lossPct + (1-c.Alpha)*c.ewma
	}
	want := RatioFor(c.ewma)
	if want == c.current {
		c.pending = FECRatio{}
		return false, c.current
	}
	// Going up in repair is urgent; going down waits for the sustain window.
	if want.Parity > c.current.Parity {
		c.current = want
		c.lastChange = now
		c.pending = FECRatio{}
		return true, c.current
	}
	if c.pending != want {
		c.pending = want
		c.pendingSince = now
		return false, c.current
	}
	if now.Sub(c.pendingSince) >= c.Sustain {
		c.current = want
		c.lastChange = now
		c.pending = FECRatio{}
		return true, c.current
	}
	return false, c.current
}

// Current returns the ratio in force and the smoothed loss.
func (c *FECController) Current() (FECRatio, float64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.current, c.ewma
}

// Loss returns the smoothed loss percentage.
func (c *FECController) Loss() float64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.ewma
}

// RateLimiter is a byte-rate token bucket shared by all streams of one
// tunnel. A limit of 0 means unlimited.
type RateLimiter struct {
	mu       sync.Mutex
	rate     float64 // bytes per second
	capacity float64
	tokens   float64
	last     time.Time
	now      func() time.Time
}

// NewRateLimiter builds a limiter for the given megabits per second.
func NewRateLimiter(mbps float64) *RateLimiter {
	if mbps <= 0 {
		return nil
	}
	rate := mbps * 1e6 / 8
	return &RateLimiter{rate: rate, capacity: rate, tokens: rate, last: time.Now(), now: time.Now}
}

// Wait blocks until n bytes may pass.
func (l *RateLimiter) Wait(n int) {
	if l == nil || n <= 0 {
		return
	}
	need := float64(n)
	for {
		l.mu.Lock()
		now := l.now()
		l.tokens += now.Sub(l.last).Seconds() * l.rate
		if l.tokens > l.capacity {
			l.tokens = l.capacity
		}
		l.last = now
		if l.tokens >= need {
			l.tokens -= need
			l.mu.Unlock()
			return
		}
		missing := need - l.tokens
		l.mu.Unlock()
		delay := time.Duration(missing / l.rate * float64(time.Second))
		if delay < time.Millisecond {
			delay = time.Millisecond
		}
		if delay > 200*time.Millisecond {
			delay = 200 * time.Millisecond
		}
		time.Sleep(delay)
	}
}

// WrapReader returns a reader that spends tokens as it reads.
func (l *RateLimiter) WrapReader(r interface{ Read([]byte) (int, error) }) readerLimiter {
	if l == nil {
		return readerLimiter{r: r}
	}
	return readerLimiter{r: r, l: l}
}

type readerLimiter struct {
	r interface{ Read([]byte) (int, error) }
	l *RateLimiter
}

func (rl readerLimiter) Read(p []byte) (int, error) {
	n, err := rl.r.Read(p)
	if n > 0 && rl.l != nil {
		rl.l.Wait(n)
	}
	return n, err
}
