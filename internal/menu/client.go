// Package menu is the on-server terminal menu (`ghost7x menu`): it reads the
// panel's state through its local admin API and drives the same operations the
// web panel offers, over SSH instead of a browser.
package menu

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Client talks to the panel's local API.
type Client struct {
	// Base is the panel origin, for example http://127.0.0.1:8443.
	Base string
	// Token is the local admin token from <data-dir>/menu.token.
	Token string
	// HTTP is the underlying client; Timeout is short so a dead panel fails fast.
	HTTP *http.Client
}

// NewClient returns a client with a five second timeout.
func NewClient(base, token string) *Client {
	return &Client{Base: strings.TrimRight(base, "/"), Token: token, HTTP: &http.Client{Timeout: 5 * time.Second}}
}

// EndpointFor turns a panel listen address such as ":8443" or "0.0.0.0:8443"
// into the local URL the menu dials.
func EndpointFor(listen string) (string, error) {
	listen = strings.TrimSpace(listen)
	host, port, err := net.SplitHostPort(listen)
	if err != nil {
		return "", fmt.Errorf("آدرس شنود پنل معتبر نیست (%q)", listen)
	}
	if host == "" || host == "0.0.0.0" || host == "::" {
		host = "127.0.0.1"
	}
	return "http://" + net.JoinHostPort(host, port), nil
}

// State reads /api/state.
func (c *Client) State() (*State, error) {
	var st State
	if err := c.Get("/api/state", &st); err != nil {
		return nil, err
	}
	return &st, nil
}

// APIError is a non-2xx answer from the panel.
type APIError struct {
	Status   int
	Message  string
	Problems []string
}

func (e *APIError) Error() string {
	if len(e.Problems) > 0 {
		return e.Message + ": " + strings.Join(e.Problems, "; ")
	}
	return e.Message
}

// Get decodes a GET answer into out.
func (c *Client) Get(path string, out any) error { return c.do(http.MethodGet, path, nil, out) }

// Post sends a JSON body and decodes the answer into out.
func (c *Client) Post(path string, body, out any) error {
	return c.do(http.MethodPost, path, body, out)
}

// Put sends a JSON body with PUT and decodes the answer into out.
func (c *Client) Put(path string, body, out any) error {
	return c.do(http.MethodPut, path, body, out)
}

// Delete sends a DELETE and decodes the answer into out.
func (c *Client) Delete(path string, out any) error {
	return c.do(http.MethodDelete, path, nil, out)
}

// PostRaw sends a JSON body and returns the raw response bytes plus headers,
// for endpoints whose answer is a document to save (backup export).
func (c *Client) PostRaw(path string, body any) ([]byte, http.Header, error) {
	var rdr io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, nil, err
		}
		rdr = bytes.NewReader(b)
	}
	req, err := http.NewRequest(http.MethodPost, c.Base+path, rdr)
	if err != nil {
		return nil, nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.Token)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, nil, fmt.Errorf("پنل پاسخ نداد (%s): %w", c.Base, err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 1<<24))
	if err != nil {
		return nil, nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		apiErr := &APIError{Status: resp.StatusCode, Message: strings.TrimSpace(string(data))}
		var shape struct {
			Error    string   `json:"error"`
			Problems []string `json:"problems"`
		}
		if json.Unmarshal(data, &shape) == nil && shape.Error != "" {
			apiErr.Message, apiErr.Problems = shape.Error, shape.Problems
		}
		return nil, nil, apiErr
	}
	return data, resp.Header, nil
}

// GetLong is Get without the short timeout, for commands that wait on agents.
func (c *Client) GetLong(path string, out any) error {
	fresh := &Client{Base: c.Base, Token: c.Token, HTTP: &http.Client{Timeout: 40 * time.Second}}
	return fresh.do(http.MethodGet, path, nil, out)
}

func (c *Client) do(method, path string, body, out any) error {
	var rdr io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		rdr = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, c.Base+path, rdr)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.Token)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return fmt.Errorf("پنل پاسخ نداد (%s): %w", c.Base, err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		apiErr := &APIError{Status: resp.StatusCode, Message: strings.TrimSpace(string(data))}
		var shape struct {
			Error    string   `json:"error"`
			Problems []string `json:"problems"`
		}
		if json.Unmarshal(data, &shape) == nil && shape.Error != "" {
			apiErr.Message, apiErr.Problems = shape.Error, shape.Problems
		}
		return apiErr
	}
	if out == nil {
		return nil
	}
	return json.Unmarshal(data, out)
}

// Escape path segments such as IDs.
func esc(s string) string { return url.PathEscape(s) }

// ---- panel state --------------------------------------------------------

// State is the subset of /api/state the menu shows.
type State struct {
	Servers []Server `json:"servers"`
	Tunnels []Tunnel `json:"tunnels"`
	Events  []Event  `json:"events"`
	Info    struct {
		Version   string   `json:"version"`
		UptimeSec int64    `json:"uptime_sec"`
		Modules   []string `json:"modules"`
		PanelTLS  bool     `json:"panel_tls"`
	} `json:"info"`
}

// Server is one managed machine.
type Server struct {
	ID            string    `json:"id"`
	Name          string    `json:"name"`
	Role          string    `json:"role"`
	Address       string    `json:"address"`
	AgentPort     int       `json:"agent_port"`
	Online        bool      `json:"online"`
	Reverse       bool      `json:"reverse"`
	Version       string    `json:"version"`
	OS            string    `json:"os"`
	Arch          string    `json:"arch"`
	CPUPct        float64   `json:"cpu_pct"`
	RAMPct        float64   `json:"ram_pct"`
	Load1         float64   `json:"load1"`
	UptimeSec     int64     `json:"uptime_sec"`
	LastSeen      time.Time `json:"last_seen"`
	LinkTransport string    `json:"link_transport"`
}

// Tunnel is one tunnel with its live status and health.
type Tunnel struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Entry       string    `json:"entry"`
	Exit        string    `json:"exit"`
	Transport   string    `json:"transport"`
	Direction   string    `json:"direction"`
	Enabled     bool      `json:"enabled"`
	CarrierPort int       `json:"carrier_port"`
	SmartGroup  string    `json:"smart_group"`
	Forwards    []Forward `json:"forwards"`
	Status      Status    `json:"status"`
	Health      Health    `json:"health"`
	TodayTx     int64     `json:"today_tx"`
	TodayRx     int64     `json:"today_rx"`
	Problems    []string  `json:"problems"`
}

// Forward is one published port.
type Forward struct {
	ListenPort int      `json:"listen_port"`
	Protocol   string   `json:"protocol"`
	Backends   []string `json:"backends"`
}

// Status is the live state the panel derived for a tunnel.
type Status struct {
	State      string    `json:"state"`
	Transport  string    `json:"transport"`
	Active     string    `json:"active_transport"`
	Since      time.Time `json:"since"`
	RTTms      float64   `json:"rtt_ms"`
	JitterMs   float64   `json:"jitter_ms"`
	LossPct    float64   `json:"loss_pct"`
	TxRate     float64   `json:"tx_rate"`
	RxRate     float64   `json:"rx_rate"`
	Conns      int       `json:"conns"`
	ProbeOK    bool      `json:"probe_ok"`
	LastError  string    `json:"last_error"`
	DownReason string    `json:"down_reason"`
	Smart      *Smart    `json:"smart"`
}

// Smart is the Smart Path Selection state of a tunnel.
type Smart struct {
	Enabled      bool        `json:"enabled"`
	Active       string      `json:"active"`
	Candidates   []Candidate `json:"candidates"`
	LastSwitch   time.Time   `json:"last_switch"`
	SwitchReason string      `json:"switch_reason"`
}

// Candidate is one scored path in a smart group.
type Candidate struct {
	TunnelID string  `json:"tunnel_id"`
	Score    float64 `json:"score"`
	RTTms    float64 `json:"rtt_ms"`
	LossPct  float64 `json:"loss_pct"`
	Up       bool    `json:"up"`
}

// Health is the derived health of a tunnel with its checks.
type Health struct {
	State   string   `json:"state"`
	Checks  []Check  `json:"checks"`
	Reasons []string `json:"reasons"`
	RTTms   float64  `json:"rtt_ms"`
	LossPct float64  `json:"loss_pct"`
}

// Check is one line of a health report.
type Check struct {
	Name   string `json:"name"`
	OK     bool   `json:"ok"`
	Level  string `json:"level"`
	Detail string `json:"detail"`
}

// Event is one panel event.
type Event struct {
	ID      int64     `json:"id"`
	At      time.Time `json:"at"`
	Kind    string    `json:"kind"`
	Level   string    `json:"level"`
	Subject string    `json:"subject"`
	Message string    `json:"message"`
	Detail  string    `json:"detail"`
}

// LogLine is one captured log line.
type LogLine struct {
	At      time.Time `json:"at"`
	Level   string    `json:"level"`
	Source  string    `json:"source"`
	Message string    `json:"message"`
}

// Command is a queued agent command; Result holds a JSON document once Done.
type Command struct {
	ID     string `json:"id"`
	Kind   string `json:"kind"`
	Done   bool   `json:"done"`
	Result string `json:"result"`
}

// SpeedResult is what a speed test reports back.
type SpeedResult struct {
	Mbps    float64 `json:"mbps"`
	Streams int     `json:"streams"`
	RTTms   float64 `json:"rtt_ms"`
}
