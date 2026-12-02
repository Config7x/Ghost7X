package tunnel

import (
	"sync"
	"time"
)

// CandidateInput is one measured path for the selector.
type CandidateInput struct {
	ID      string
	RTTms   float64
	LossPct float64
	Up      bool
}

// Selector scores paths and switches between them with hysteresis so the
// active path does not flap on noise. A path must be at least 20% better for
// 30 seconds before it takes over; a path that goes down is replaced at once.
type Selector struct {
	mu           sync.Mutex
	current      string
	pending      string
	pendingSince time.Time
	lastSwitch   time.Time
	reason       string
	scores       map[string]float64

	// Tuning, set at construction.
	Hysteresis float64
	Sustain    time.Duration
	Now        func() time.Time
}

// NewSelector returns a selector with the specified defaults.
func NewSelector() *Selector {
	return &Selector{
		Hysteresis: 0.8,
		Sustain:    30 * time.Second,
		Now:        time.Now,
		scores:     map[string]float64{},
	}
}

// Score turns latency and loss into a single smaller-is-better number.
func Score(rttMs, lossPct float64) float64 {
	if rttMs <= 0 {
		rttMs = 1
	}
	if lossPct < 0 {
		lossPct = 0
	}
	if lossPct > 100 {
		lossPct = 100
	}
	return rttMs * (1 + 4*lossPct/100)
}

// Pick returns the tunnel ID to use for the next connection.
func (s *Selector) Pick(cands []CandidateInput) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.Now()
	var best CandidateInput
	bestScore := 0.0
	found := false
	for _, c := range cands {
		if !c.Up || c.RTTms <= 0 {
			continue
		}
		sc := Score(c.RTTms, c.LossPct)
		s.scores[c.ID] = sc
		if !found || sc < bestScore {
			best, bestScore, found = c, sc, true
		}
	}
	if !found {
		// Nothing healthy: keep the last choice; the caller's dial will fail
		// and report it, which is more useful than silently moving traffic.
		if s.current != "" {
			return s.current
		}
		if len(cands) > 0 {
			return cands[0].ID
		}
		return ""
	}
	if s.current == "" {
		s.current = best.ID
		s.lastSwitch = now
		s.reason = "initial pick"
		s.pending = ""
		return s.current
	}
	curScore, ok := s.scores[s.current]
	curUp := false
	for _, c := range cands {
		if c.ID == s.current {
			curUp = c.Up && c.RTTms > 0
			break
		}
	}
	if !ok || !curUp {
		for _, c := range cands {
			if c.ID == s.current {
				curUp = c.Up && c.RTTms > 0
				break
			}
		}
		if !curUp {
			s.switchTo(best.ID, now, "active path went down")
			return s.current
		}
	}
	if best.ID == s.current {
		s.pending = ""
		return s.current
	}
	if bestScore < curScore*s.Hysteresis {
		if s.pending != best.ID {
			s.pending = best.ID
			s.pendingSince = now
		}
		if now.Sub(s.pendingSince) >= s.Sustain {
			s.switchTo(best.ID, now, "better path sustained")
		}
	} else {
		s.pending = ""
	}
	return s.current
}

func (s *Selector) switchTo(id string, now time.Time, reason string) {
	s.current = id
	s.lastSwitch = now
	s.reason = reason
	s.pending = ""
}

// State reports the current path, why it changed and when.
func (s *Selector) State() (current, reason string, lastSwitch time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.current, s.reason, s.lastSwitch
}

// CandidateScores returns the last measured scores for the status view.
func (s *Selector) CandidateScores() map[string]float64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make(map[string]float64, len(s.scores))
	for k, v := range s.scores {
		out[k] = v
	}
	return out
}
