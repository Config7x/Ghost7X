// Package logx is the small structured logger the panel, the agent and the CLI
// share. Every line is written to the writer and kept in a ring buffer so the
// panel can show recent output without a log file.
package logx

import (
	"fmt"
	"io"
	"os"
	"sync"
	"time"
)

// Level orders messages by severity.
type Level int

const (
	Debug Level = iota
	Info
	Warn
	Error
)

func (l Level) String() string {
	switch l {
	case Debug:
		return "debug"
	case Warn:
		return "warn"
	case Error:
		return "error"
	}
	return "info"
}

// Line is one buffered log entry.
type Line struct {
	At    time.Time `json:"at"`
	Level string    `json:"level"`
	Text  string    `json:"text"`
}

const ringSize = 512

// Logger writes formatted lines and keeps the last ringSize of them.
type Logger struct {
	mu   sync.Mutex
	w    io.Writer
	min  Level
	ring []Line
	next int
	full bool
}

// New returns a logger writing to w at or above min. A nil writer discards
// output but keeps the ring.
func New(w io.Writer, min Level) *Logger {
	if w == nil {
		w = io.Discard
	}
	return &Logger{w: w, min: min, ring: make([]Line, ringSize)}
}

// Default writes to stderr at Info level.
var Default = New(os.Stderr, Info)

func (l *Logger) SetLevel(min Level) {
	l.mu.Lock()
	l.min = min
	l.mu.Unlock()
}

func (l *Logger) Enabled(lv Level) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return lv >= l.min
}

// Logf records one line.
func (l *Logger) Logf(lv Level, format string, args ...any) {
	text := fmt.Sprintf(format, args...)
	now := time.Now()
	line := Line{At: now, Level: lv.String(), Text: text}

	l.mu.Lock()
	defer l.mu.Unlock()
	l.ring[l.next] = line
	l.next = (l.next + 1) % ringSize
	if l.next == 0 {
		l.full = true
	}
	if lv >= l.min {
		fmt.Fprintf(l.w, "%s %-5s %s\n", now.Format("2006-01-02 15:04:05"), lv.String(), text)
	}
}

func (l *Logger) Debugf(format string, args ...any) { l.Logf(Debug, format, args...) }
func (l *Logger) Infof(format string, args ...any)  { l.Logf(Info, format, args...) }
func (l *Logger) Warnf(format string, args ...any)  { l.Logf(Warn, format, args...) }
func (l *Logger) Errorf(format string, args ...any) { l.Logf(Error, format, args...) }

// Recent returns up to n of the newest lines, oldest first.
func (l *Logger) Recent(n int) []Line {
	l.mu.Lock()
	defer l.mu.Unlock()
	if n <= 0 || n > ringSize {
		n = ringSize
	}
	var out []Line
	total := l.next
	if l.full {
		total = ringSize
	}
	start := total - n
	if start < 0 {
		start = 0
	}
	for i := start; i < total; i++ {
		idx := i
		if l.full {
			idx = (l.next + i) % ringSize
		}
		out = append(out, l.ring[idx])
	}
	return out
}

// ParseLevel turns a setting value into a Level.
func ParseLevel(s string) Level {
	switch s {
	case "debug":
		return Debug
	case "warn":
		return Warn
	case "error":
		return Error
	}
	return Info
}
