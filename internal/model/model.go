// Package model holds the data types that the panel, the agent and the CLI
// share: servers, tunnels, forwarding rules, tuning options and live status.
//
// Nothing in this package talks to a database or a socket; it is pure data
// plus the validation rules that the API and the `check` command apply.
package model

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Transport names a carrier. The carrier only carries bytes; everything else
// (authentication, records, forwarding) sits on top exactly once.
type Transport string

const (
	TransportTCP     Transport = "tcp"         // plain TCP, one carrier per forwarded flow
	TransportTCPMux  Transport = "tcpmux"      // TCP with yamux multiplexing
	TransportWS      Transport = "ws"          // WebSocket, one carrier per forwarded flow
	TransportWSS     Transport = "wss"         // WebSocket over TLS
	TransportWSMux   Transport = "ws-mux"      // WebSocket multiplexed
	TransportWSSMux  Transport = "wss-mux"     // WebSocket over TLS, multiplexed
	TransportQUIC    Transport = "quic"        // QUIC over UDP
	TransportKCP     Transport = "kcp"         // KCP over UDP
	TransportUDPFEC  Transport = "udp-kcp-fec" // KCP over UDP with explicit FEC naming
	TransportAuto    Transport = "auto"        // tcpmux + kcp + ws at once
	TransportPCK     Transport = "pck"         // TCP with an obfuscated record layer
	TransportStealth Transport = "stealth"     // PCK plus timing/size shaping
	TransportPaqet   Transport = "paqet"       // KCP inside raw TCP segments
	TransportXDI     Transport = "xdi"         // ICMP echo carrier
	TransportUDP     Transport = "udp"         // plain UDP datagrams with minimal ARQ
	TransportIPSpoof Transport = "ip-spoof"    // raw IPv4 carrier with a forged source
)

// DefaultAgentPort is the port a reverse agent listens on for the panel.
const DefaultAgentPort = 29001

// AllTransports lists every transport name that can appear in a config,
// in the order the panel offers them.
var AllTransports = []Transport{
	TransportAuto, TransportTCP, TransportTCPMux, TransportWS, TransportWSS,
	TransportWSMux, TransportWSSMux, TransportQUIC, TransportKCP, TransportUDPFEC,
	TransportPCK, TransportStealth, TransportPaqet, TransportXDI, TransportUDP,
	TransportIPSpoof,
}

// ImplementedTransports are the carriers this build can actually run.
var ImplementedTransports = []Transport{
	TransportAuto, TransportTCP, TransportTCPMux, TransportWS, TransportWSS,
	TransportWSMux, TransportWSSMux, TransportQUIC, TransportKCP, TransportUDPFEC,
	TransportPCK, TransportStealth, TransportPaqet, TransportXDI, TransportUDP,
	TransportIPSpoof,
}

// IsImplemented reports whether the carrier exists in this build. Unimplemented
// names are still valid config values (they are rejected at start with a clear
// error) so an older agent can be told about a newer transport and say so.
func (t Transport) IsImplemented() bool {
	for _, x := range ImplementedTransports {
		if x == t {
			return true
		}
	}
	return false
}

// NeedsTLS reports whether the carrier itself speaks TLS (wss family).
func (t Transport) NeedsTLS() bool { return t == TransportWSS || t == TransportWSSMux }

// IsMux reports whether the carrier always multiplexes streams.
func (t Transport) IsMux() bool {
	switch t {
	case TransportTCPMux, TransportWSMux, TransportWSSMux, TransportQUIC, TransportKCP, TransportUDPFEC, TransportAuto, TransportPaqet, TransportXDI, TransportIPSpoof, TransportUDP:
		return true
	}
	return false
}

// IsRaw reports whether the carrier needs CAP_NET_RAW (root) to run.
func (t Transport) IsRaw() bool {
	switch t {
	case TransportPaqet, TransportXDI, TransportIPSpoof:
		return true
	}
	return false
}

// DirectOnly reports whether the carrier only works in the direct direction.
func (t Transport) DirectOnly() bool { return t == TransportIPSpoof }

// IsUDP reports whether the carrier runs over UDP.
func (t Transport) IsUDP() bool {
	switch t {
	case TransportQUIC, TransportKCP, TransportUDPFEC, TransportAuto, TransportUDP:
		return true
	}
	return false
}

// Label returns a human name for the transport in the given language.
func (t Transport) Label(lang string) string {
	fa := lang == "fa"
	switch t {
	case TransportTCP:
		if fa {
			return "TCP ساده"
		}
		return "Plain TCP"
	case TransportTCPMux:
		if fa {
			return "TCP چندگانه (yamux)"
		}
		return "TCP multiplexed"
	case TransportWS:
		if fa {
			return "WebSocket"
		}
		return "WebSocket"
	case TransportWSS:
		if fa {
			return "WebSocket روی TLS"
		}
		return "WebSocket over TLS"
	case TransportWSMux:
		if fa {
			return "WebSocket چندگانه"
		}
		return "WebSocket multiplexed"
	case TransportWSSMux:
		if fa {
			return "WebSocket روی TLS چندگانه"
		}
		return "WSS multiplexed"
	case TransportQUIC:
		if fa {
			return "QUIC (UDP)"
		}
		return "QUIC"
	case TransportKCP:
		if fa {
			return "KCP (UDP)"
		}
		return "KCP"
	case TransportUDPFEC:
		if fa {
			return "KCP + FEC"
		}
		return "KCP with FEC"
	case TransportAuto:
		if fa {
			return "خودکار (TCP/KCP/WS)"
		}
		return "Auto"
	case TransportPCK:
		if fa {
			return "PCK (TCP مبدل)"
		}
		return "PCK"
	case TransportStealth:
		if fa {
			return "Stealth"
		}
		return "Stealth"
	case TransportPaqet:
		if fa {
			return "Paqet (KCP در سگمنت‌های TCP خام)"
		}
		return "Paqet (KCP in raw TCP)"
	case TransportXDI:
		if fa {
			return "XDI (حامل ICMP)"
		}
		return "XDI (ICMP)"
	case TransportUDP:
		if fa {
			return "UDP خام"
		}
		return "Plain UDP"
	case TransportIPSpoof:
		if fa {
			return "IP Spoofing (منبع جعلی)"
		}
		return "IP Spoofing"
	}
	return string(t)
}

// Direction decides which side opens the carrier connection.
//   - direct: the entry dials the exit (the exit listens on the carrier port)
//   - reverse: the exit dials the entry (the entry listens on the carrier port)
//
// Reverse exists for entries that have no reachable inbound port.
type Direction string

const (
	Direct  Direction = "direct"
	Reverse Direction = "reverse"
)

// EncryptionMode selects the record cipher.
type EncryptionMode string

const (
	EncryptionAuto   EncryptionMode = "auto"
	EncryptionAES    EncryptionMode = "aes-256-gcm"
	EncryptionChaCha EncryptionMode = "chacha20-poly1305"
	EncryptionNone   EncryptionMode = "none" // red-flagged, needs confirmation
)

// Profile is a named tuning profile (Kariz parity).
type Profile string

const (
	ProfileBalanced   Profile = "balanced"
	ProfileUltraSpeed Profile = "ultraspeed"
	ProfileGaming     Profile = "gaming"
)

// Mimicry names a disguise preset for the handshake fingerprint.
type Mimicry string

const (
	MimicryNone      Mimicry = "none"
	MimicryChrome    Mimicry = "chrome"
	MimicryInstagram Mimicry = "instagram"
	MimicryWhatsApp  Mimicry = "whatsapp"
)

// Options tunes one tunnel. Every field has a working default, so the panel
// can omit the object entirely.
type Options struct {
	// Cipher and key exchange.
	Encryption EncryptionMode `json:"encryption,omitempty"`
	// Profile picks the tuning table applied to the carriers.
	Profile Profile `json:"profile,omitempty"`
	// Mimicry is the initial disguise profile; Chameleon rotation can change it.
	Mimicry Mimicry `json:"mimicry,omitempty"`
	// RotateSeconds > 0 makes the disguise profile rotate on this period.
	RotateSeconds int `json:"rotate_seconds,omitempty"`
	// TimeKeySeconds > 0 re-keys the record layer from the clock on this period.
	TimeKeySeconds int `json:"time_key_seconds,omitempty"`
	// SealedQUIC hides the Ghost7X stream inside the QUIC payload.
	SealedQUIC *bool `json:"sealed_quic,omitempty"`

	// FEC and duplication.
	FEC       bool `json:"fec,omitempty"`
	FECData   int  `json:"fec_data,omitempty"`
	FECParity int  `json:"fec_parity,omitempty"`
	// Duplicate sends small packets 1..3 times over the carrier.
	Duplicate    int `json:"duplicate,omitempty"`
	DuplicateGap int `json:"duplicate_gap_ms,omitempty"`
	// AdaptiveFEC lets the FEC controller change the ratio with measured loss.
	AdaptiveFEC bool `json:"adaptive_fec,omitempty"`

	// WebSocket details.
	WSPath      string `json:"ws_path,omitempty"`
	WSHost      string `json:"ws_host,omitempty"`
	WSUserAgent string `json:"ws_user_agent,omitempty"`
	EarlyData   bool   `json:"early_data,omitempty"`
	CDN         bool   `json:"cdn,omitempty"`

	// TLS for wss.
	TLSMode  string `json:"tls_mode,omitempty"` // self-signed | letsencrypt | own
	CertFile string `json:"cert_file,omitempty"`
	KeyFile  string `json:"key_file,omitempty"`
	SNI      string `json:"sni,omitempty"`
	// DecoyRoot, when set, is a directory served to non-tunnel HTTP probes.
	DecoyRoot string `json:"decoy_root,omitempty"`

	// Network tuning.
	MSS  int `json:"mss,omitempty"`
	DSCP int `json:"dscp,omitempty"`
	// SpoofSource is the forged source address the ip-spoof carrier uses.
	SpoofSource string `json:"spoof_source,omitempty"`

	// Product switches.
	SmartPath     bool    `json:"smart_path,omitempty"`
	HealthProbe   *bool   `json:"health_probe,omitempty"`
	Speedtest     *bool   `json:"speedtest,omitempty"`
	RateLimitMbps float64 `json:"rate_limit_mbps,omitempty"`
	QuotaGB       float64 `json:"quota_gb,omitempty"`
	// QuotaDirection selects which bytes count toward QuotaGB: "both"
	// (tx+rx, the default), "upload" (tx only) or "download" (rx only).
	QuotaDirection string `json:"quota_direction,omitempty"`
	// QuotaRenewalDay is the day of the month the quota period restarts
	// (1..28); 0 means the 1st, i.e. the plain calendar month.
	QuotaRenewalDay     int `json:"quota_renewal_day,omitempty"`
	RestartEveryMinutes int `json:"restart_every_minutes,omitempty"`
}

// QuotaDirectionEff returns the effective quota direction.
func (o Options) QuotaDirectionEff() string {
	switch o.QuotaDirection {
	case "upload", "download":
		return o.QuotaDirection
	default:
		return "both"
	}
}

// QuotaRenewalDayEff returns the effective renewal day (1..28).
func (o Options) QuotaRenewalDayEff() int {
	if o.QuotaRenewalDay < 1 || o.QuotaRenewalDay > 28 {
		return 1
	}
	return o.QuotaRenewalDay
}

// Bool returns v or the default when the pointer is nil.
func BoolPtr(p *bool, def bool) bool {
	if p == nil {
		return def
	}
	return *p
}

// Effective fills every unset field with the default for the profile and
// returns the resulting options. The receiver is not modified.
func (o Options) Effective() Options {
	out := o
	if out.Encryption == "" {
		out.Encryption = EncryptionAuto
	}
	if out.Profile == "" {
		out.Profile = ProfileBalanced
	}
	if out.Mimicry == "" {
		out.Mimicry = MimicryNone
	}
	if out.WSPath == "" {
		out.WSPath = "/"
	}
	if out.WSUserAgent == "" {
		out.WSUserAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"
	}
	if out.TLSMode == "" {
		out.TLSMode = "self-signed"
	}
	if out.MSS == 0 {
		out.MSS = 1360
	}
	if out.DuplicateGap == 0 {
		out.DuplicateGap = 5
	}
	if out.FECData == 0 {
		out.FECData, out.FECParity = 10, 3
	}
	if out.SealedQUIC == nil {
		v := true
		out.SealedQUIC = &v
	}
	// Profile tuning table: the numbers live here so the panel, the agent and
	// the checker all reason from one place.
	switch out.Profile {
	case ProfileUltraSpeed:
		if !o.FEC && !o.AdaptiveFEC {
			out.FEC = true
			out.FECData, out.FECParity = 10, 2
		}
		if out.Duplicate == 0 {
			out.Duplicate = 1
		}
		if out.MSS == 0 || o.MSS == 0 {
			out.MSS = 1400
		}
	case ProfileGaming:
		if !o.FEC && !o.AdaptiveFEC {
			out.FEC = true
			out.FECData, out.FECParity = 10, 3
		}
		if out.Duplicate == 0 {
			out.Duplicate = 2
		}
		if o.MSS == 0 {
			out.MSS = 1280
		}
		if out.DSCP == 0 {
			out.DSCP = 46 // EF
		}
	}
	return out
}

// ProfileTable renders the tuning table for documentation and the panel help.
func ProfileTable() map[Profile]map[string]string {
	return map[Profile]map[string]string{
		ProfileBalanced:   {"mss": "1360", "fec": "off", "duplicate": "0", "dscp": "0"},
		ProfileUltraSpeed: {"mss": "1400", "fec": "10/2", "duplicate": "1", "dscp": "0"},
		ProfileGaming:     {"mss": "1280", "fec": "10/3", "duplicate": "2", "dscp": "46 (EF)"},
	}
}

// Forward is one listening port on the entry and where its traffic goes.
type Forward struct {
	// ID is stable inside the tunnel so edits can be matched.
	ID string `json:"id,omitempty"`
	// ListenPort is opened on the entry for users.
	ListenPort int `json:"listen_port"`
	// ListenRule is an optional port rule the panel expands before the
	// forward reaches an agent: a comma-separated list of ports and ranges,
	// e.g. "443, 8080-8090", with an optional "=port" suffix that rewrites
	// the backend port ("2053=53" listens on 2053 and forwards to backend
	// port 53). At most 1,000 ports per rule. The agent only ever sees the
	// expanded single-port forwards; ListenRule is kept so the panel can
	// show the rule the operator wrote.
	ListenRule string `json:"listen_rule,omitempty"`
	// Protocol is "tcp", "udp" or "both".
	Protocol string `json:"protocol,omitempty"`
	// Backends are host:port on the exit. Several backends are health-checked
	// and balanced over the live ones only.
	Backends []string `json:"backends"`
	// ProxyProto is "", "v1" or "v2" and is spoken to the backend so it sees
	// the real user address.
	ProxyProto string `json:"proxy_proto,omitempty"`
	// MaxPerIP caps concurrent connections per client IP (0 = unlimited).
	MaxPerIP int `json:"max_per_ip,omitempty"`
	// Label is shown in the panel.
	Label string `json:"label,omitempty"`
}

// Proto resolves the forward protocol with its default.
func (f Forward) Proto() string {
	switch strings.ToLower(f.Protocol) {
	case "udp":
		return "udp"
	case "both", "tcp+udp":
		return "both"
	default:
		return "tcp"
	}
}

// MaxRulePorts caps how many ports one listen rule may expand to.
const MaxRulePorts = 1000

// ParseListenRule parses a rule like "443, 8080-8090, 2053=53" into the
// listen ports it opens and, for entries with "=port", the backend port each
// listen port maps to (0 = keep the backend ports as written). Ranges are
// inclusive; the total is capped at MaxRulePorts.
func ParseListenRule(rule string) (ports []int, backendPort map[int]int, err error) {
	backendPort = map[int]int{}
	seen := map[int]bool{}
	for _, part := range strings.Split(rule, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		mapped := 0
		if i := strings.Index(part, "="); i >= 0 {
			mapped, err = strconv.Atoi(strings.TrimSpace(part[i+1:]))
			if err != nil || mapped < 1 || mapped > 65535 {
				return nil, nil, fmt.Errorf("bad backend port in %q", part)
			}
			part = strings.TrimSpace(part[:i])
		}
		var lo, hi int
		if i := strings.Index(part, "-"); i >= 0 {
			lo, err = strconv.Atoi(strings.TrimSpace(part[:i]))
			if err != nil {
				return nil, nil, fmt.Errorf("bad port in %q", part)
			}
			hi, err = strconv.Atoi(strings.TrimSpace(part[i+1:]))
			if err != nil {
				return nil, nil, fmt.Errorf("bad port in %q", part)
			}
		} else {
			lo, err = strconv.Atoi(part)
			if err != nil {
				return nil, nil, fmt.Errorf("bad port %q", part)
			}
			hi = lo
		}
		if lo < 1 || hi > 65535 || lo > hi {
			return nil, nil, fmt.Errorf("port range %q is out of 1..65535", part)
		}
		for p := lo; p <= hi; p++ {
			if len(ports) >= MaxRulePorts {
				return nil, nil, fmt.Errorf("rule expands to more than %d ports", MaxRulePorts)
			}
			if seen[p] {
				continue
			}
			seen[p] = true
			ports = append(ports, p)
			if mapped != 0 {
				backendPort[p] = mapped
			}
		}
	}
	if len(ports) == 0 {
		return nil, nil, fmt.Errorf("rule %q opens no ports", rule)
	}
	sort.Ints(ports)
	return ports, backendPort, nil
}

// ExpandForwards expands every forward that carries a ListenRule into one
// ordinary single-port forward per port (rewriting backend ports where the
// rule maps them), and returns the plain forwards unchanged. The expanded
// copies keep the rule text so the panel can show what the operator wrote.
func ExpandForwards(in []Forward) ([]Forward, error) {
	var out []Forward
	for _, f := range in {
		if strings.TrimSpace(f.ListenRule) == "" {
			out = append(out, f)
			continue
		}
		ports, mapped, err := ParseListenRule(f.ListenRule)
		if err != nil {
			return nil, err
		}
		for _, p := range ports {
			nf := f
			nf.ListenPort = p
			if bp, ok := mapped[p]; ok {
				nf.Backends = rewriteBackendPorts(f.Backends, bp)
			}
			out = append(out, nf)
		}
	}
	return out, nil
}

func rewriteBackendPorts(backends []string, port int) []string {
	out := make([]string, 0, len(backends))
	for _, b := range backends {
		if h, _, err := SplitHostPort(b); err == nil {
			out = append(out, h+":"+strconv.Itoa(port))
		} else {
			out = append(out, b)
		}
	}
	return out
}

// Tunnel is one carrier between an entry and an exit plus its forward rules.
type Tunnel struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Order     int       `json:"order"`
	Entry     string    `json:"entry"` // server ID
	Exit      string    `json:"exit"`  // server ID
	Transport Transport `json:"transport"`
	// Fallbacks are tried in order when the primary transport cannot establish.
	Fallbacks []Transport `json:"fallbacks,omitempty"`
	Direction Direction   `json:"direction,omitempty"`
	// EntryListen is the address the entry binds for its routed ports.
	EntryListen string `json:"entry_listen,omitempty"`
	// CarrierPort is the port of the carrier on the listening side.
	CarrierPort int `json:"carrier_port"`
	// Token authenticates the two sides; generated at create time.
	Token string `json:"-"`
	// TokenHash is what the panel stores.
	TokenHash string    `json:"-"`
	Forwards  []Forward `json:"forwards"`
	Options   Options   `json:"options,omitempty"`
	// Enabled is the operator's wish; the panel pushes it to the agents.
	Enabled bool `json:"enabled"`
	// SmartGroup links tunnels that forward the same ports between the same
	// pair so Smart Path Selection can steer between them.
	SmartGroup string    `json:"smart_group,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// EffDirection returns the direction with its default.
func (t Tunnel) EffDirection() Direction {
	if t.Direction == "" {
		return Direct
	}
	return t.Direction
}

// CarrierListenerSide returns the server ID that listens for the carrier.
func (t Tunnel) CarrierListenerSide() string {
	if t.EffDirection() == Reverse {
		return t.Entry
	}
	return t.Exit
}

// CarrierDialerSide returns the server ID that dials the carrier.
func (t Tunnel) CarrierDialerSide() string {
	if t.EffDirection() == Reverse {
		return t.Exit
	}
	return t.Entry
}

// SSHPort is unused; CarrierPort is the single knob.

// ListenPorts returns every distinct TCP/UDP port the entry opens.
func (t Tunnel) ListenPorts() []int {
	seen := map[int]bool{}
	var out []int
	for _, f := range t.Forwards {
		if f.ListenPort <= 0 || seen[f.ListenPort] {
			continue
		}
		seen[f.ListenPort] = true
		out = append(out, f.ListenPort)
	}
	sort.Ints(out)
	return out
}

// Validate checks the tunnel for the mistakes a checker can catch offline.
func (t Tunnel) Validate() []string {
	var problems []string
	if strings.TrimSpace(t.Name) == "" {
		problems = append(problems, "tunnel has no name")
	}
	if t.Entry == "" || t.Exit == "" {
		problems = append(problems, "tunnel needs both an entry and an exit server")
	}
	if t.Entry != "" && t.Entry == t.Exit {
		problems = append(problems, "entry and exit are the same server")
	}
	if !t.Transport.IsImplemented() {
		problems = append(problems, fmt.Sprintf("transport %q is not implemented in this build", t.Transport))
	}
	if t.Transport.DirectOnly() && t.EffDirection() != Direct {
		problems = append(problems, fmt.Sprintf("transport %q only works in the direct direction", t.Transport))
	}
	if t.CarrierPort < 1 || t.CarrierPort > 65535 {
		problems = append(problems, "carrier port must be between 1 and 65535")
	}
	if len(t.Forwards) == 0 {
		problems = append(problems, "tunnel has no forwarded ports")
	}
	used := map[int]string{}
	for i, f := range t.Forwards {
		// An expanded forward carries both ListenPort (the single port it
		// serves) and the rule text it came from. The rule is only the
		// source when no ListenPort is set; otherwise re-checking it would
		// count every port of the rule once per expanded forward.
		if strings.TrimSpace(f.ListenRule) != "" && f.ListenPort == 0 {
			ports, _, err := ParseListenRule(f.ListenRule)
			if err != nil {
				problems = append(problems, fmt.Sprintf("forward %d: %v", i+1, err))
				continue
			}
			for _, p := range ports {
				if p == t.CarrierPort {
					problems = append(problems, fmt.Sprintf("forward %d uses the carrier port %d", i+1, t.CarrierPort))
				}
				if prev, ok := used[p]; ok {
					problems = append(problems, fmt.Sprintf("forward %d repeats port %d already used by forward %s", i+1, p, prev))
				} else {
					used[p] = strconv.Itoa(i + 1)
				}
			}
			if len(f.Backends) == 0 {
				problems = append(problems, fmt.Sprintf("forward %d has no backend", i+1))
			}
			for _, b := range f.Backends {
				if _, _, err := SplitHostPort(b); err != nil {
					problems = append(problems, fmt.Sprintf("forward %d backend %q is not host:port", i+1, b))
				}
			}
			if f.ProxyProto != "" && f.ProxyProto != "v1" && f.ProxyProto != "v2" {
				problems = append(problems, fmt.Sprintf("forward %d proxy protocol must be v1, v2 or empty", i+1))
			}
			switch f.Proto() {
			case "tcp", "udp", "both":
			default:
				problems = append(problems, fmt.Sprintf("forward %d protocol %q is not tcp/udp/both", i+1, f.Protocol))
			}
			continue
		}
		if f.ListenPort < 1 || f.ListenPort > 65535 {
			problems = append(problems, fmt.Sprintf("forward %d: listen port out of range", i+1))
		}
		if f.ListenPort == t.CarrierPort {
			problems = append(problems, fmt.Sprintf("forward %d uses the carrier port %d", i+1, t.CarrierPort))
		}
		if prev, ok := used[f.ListenPort]; ok {
			problems = append(problems, fmt.Sprintf("forward %d repeats port %d already used by forward %s", i+1, f.ListenPort, prev))
		} else {
			used[f.ListenPort] = strconv.Itoa(i + 1)
		}
		if len(f.Backends) == 0 {
			problems = append(problems, fmt.Sprintf("forward %d has no backend", i+1))
		}
		for _, b := range f.Backends {
			if _, _, err := SplitHostPort(b); err != nil {
				problems = append(problems, fmt.Sprintf("forward %d backend %q is not host:port", i+1, b))
			}
		}
		if f.ProxyProto != "" && f.ProxyProto != "v1" && f.ProxyProto != "v2" {
			problems = append(problems, fmt.Sprintf("forward %d proxy protocol must be v1, v2 or empty", i+1))
		}
		switch f.Proto() {
		case "tcp", "udp", "both":
		default:
			problems = append(problems, fmt.Sprintf("forward %d protocol %q is not tcp/udp/both", i+1, f.Protocol))
		}
	}
	o := t.Options.Effective()
	if o.Encryption == EncryptionNone {
		problems = append(problems, "encryption is disabled (red flag: traffic is readable on the path)")
	}
	if t.Options.QuotaDirection != "" && t.Options.QuotaDirection != "both" &&
		t.Options.QuotaDirection != "upload" && t.Options.QuotaDirection != "download" {
		problems = append(problems, "quota_direction must be both, upload or download")
	}
	if t.Options.QuotaRenewalDay < 0 || t.Options.QuotaRenewalDay > 28 {
		problems = append(problems, "quota_renewal_day must be 1..28")
	}
	if t.Options.QuotaGB < 0 {
		problems = append(problems, "quota_gb must not be negative")
	}
	// DSCP and duplicate are checked on the options as the operator wrote
	// them, NOT on the profile table: a profile's DSCP/duplicate apply
	// where the transport allows them and are ignored where they cannot,
	// so Gaming and Ultra speed must save on every transport. Only an
	// explicit value the transport cannot use is still rejected.
	if t.Options.DSCP != 0 && t.Transport.IsUDP() {
		problems = append(problems, "DSCP marking is not applied to UDP/QUIC carriers")
	}
	if t.Options.Duplicate > 0 && !t.Transport.IsUDP() {
		problems = append(problems, "duplication has no effect on reliably-streamed TCP carriers")
	}
	return problems
}

// SplitHostPort is a small helper shared by validation and forwarding.
func SplitHostPort(s string) (host, port string, err error) {
	i := strings.LastIndex(s, ":")
	if i <= 0 || i == len(s)-1 {
		return "", "", fmt.Errorf("not host:port")
	}
	host, port = s[:i], s[i+1:]
	host = strings.Trim(host, "[]")
	if host == "" {
		return "", "", fmt.Errorf("empty host")
	}
	n, err := strconv.Atoi(port)
	if err != nil || n < 1 || n > 65535 {
		return "", "", fmt.Errorf("bad port")
	}
	return host, port, nil
}

// TunnelState is the operator-facing state of a tunnel on one side.
type TunnelState string

const (
	StateUp         TunnelState = "up"
	StateDown       TunnelState = "down"
	StateConnecting TunnelState = "connecting"
	StateStopped    TunnelState = "stopped"
	StateDegraded   TunnelState = "degraded"
	StatePaused     TunnelState = "paused"
)

// TunnelStatus is what an agent reports about one tunnel.
type TunnelStatus struct {
	ID         string          `json:"id"`
	Name       string          `json:"name,omitempty"`
	State      TunnelState     `json:"state"`
	Transport  string          `json:"transport,omitempty"`
	Active     string          `json:"active_transport,omitempty"`
	Since      time.Time       `json:"since"`
	RTTms      float64         `json:"rtt_ms"`
	JitterMs   float64         `json:"jitter_ms"`
	LossPct    float64         `json:"loss_pct"`
	TxBytes    int64           `json:"tx_bytes"`
	RxBytes    int64           `json:"rx_bytes"`
	TxRate     float64         `json:"tx_rate"`
	RxRate     float64         `json:"rx_rate"`
	Conns      int             `json:"conns"`
	UDPFlows   int             `json:"udp_flows"`
	Streams    int             `json:"streams"`
	StreamsMax int             `json:"streams_max"`
	Full       bool            `json:"full"`
	ProbeOK    bool            `json:"probe_ok"`
	ProbeAt    time.Time       `json:"probe_at"`
	LastError  string          `json:"last_error,omitempty"`
	DownReason string          `json:"down_reason,omitempty"`
	Logs       []LogLine       `json:"logs,omitempty"`
	Forwards   []ForwardStatus `json:"forwards,omitempty"`
	Smart      *SmartStatus    `json:"smart,omitempty"`
}

// LogLine is one line of a tunnel log, shown live in the panel.
type LogLine struct {
	At      time.Time `json:"at"`
	Level   string    `json:"level"`
	Source  string    `json:"source"`
	Message string    `json:"message"`
}

// ForwardStatus is the live per-port view.
type ForwardStatus struct {
	ListenPort   int      `json:"listen_port"`
	Proto        string   `json:"proto"`
	Conns        int      `json:"conns"`
	UDPFlows     int      `json:"udp_flows"`
	TxRate       float64  `json:"tx_rate"`
	RxRate       float64  `json:"rx_rate"`
	Backends     []string `json:"backends,omitempty"`
	LiveBackends []string `json:"live_backends,omitempty"`
}

// SmartStatus is the Smart Path Selection view: every candidate with its score.
type SmartStatus struct {
	Enabled      bool        `json:"enabled"`
	Active       string      `json:"active"` // tunnel ID currently used
	Candidates   []Candidate `json:"candidates"`
	LastSwitch   time.Time   `json:"last_switch"`
	SwitchReason string      `json:"switch_reason,omitempty"`
}

// Candidate is one scored path in a smart group.
type Candidate struct {
	TunnelID string  `json:"tunnel_id"`
	Score    float64 `json:"score"`
	RTTms    float64 `json:"rtt_ms"`
	LossPct  float64 `json:"loss_pct"`
	Up       bool    `json:"up"`
}

// AgentReport is the heartbeat an agent sends to the panel.
type AgentReport struct {
	ServerID    string          `json:"server_id"`
	Version     string          `json:"version"`
	Channel     string          `json:"channel"`
	OS          string          `json:"os"`
	Arch        string          `json:"arch"`
	CPUPct      float64         `json:"cpu_pct"`
	RAMPct      float64         `json:"ram_pct"`
	MemUsedMB   int64           `json:"mem_used_mb"`
	MemTotalMB  int64           `json:"mem_total_mb"`
	DiskPct     float64         `json:"disk_pct"`
	DiskTotalGB float64         `json:"disk_total_gb"`
	SwapPct     float64         `json:"swap_pct"`
	SwapTotalMB int64           `json:"swap_total_mb"`
	Load1       float64         `json:"load1"`
	UptimeSec   int64           `json:"uptime_sec"`
	At          time.Time       `json:"at"`
	Tunnels     []TunnelStatus  `json:"tunnels"`
	NetTxBytes  int64           `json:"net_tx_bytes"`
	NetRxBytes  int64           `json:"net_rx_bytes"`
	AgentRSSMB  int64           `json:"agent_rss_mb,omitempty"` // agent process resident memory
	AgentLink   string          `json:"agent_link,omitempty"`
	Networks    []NetworkStatus `json:"networks,omitempty"`
}

// NetworkKind is the private link technology between two servers.
type NetworkKind string

const (
	NetworkGRE   NetworkKind = "gre"
	NetworkVXLAN NetworkKind = "vxlan"
)

// Network is a private link (GRE or VXLAN) between two enrolled servers.
// Addresses are the /32 tunnel addresses each side gets; endpoints are the
// public addresses used to reach the peer.
type Network struct {
	ID        string      `json:"id"`
	Name      string      `json:"name"`
	Kind      NetworkKind `json:"kind"`
	A         string      `json:"a"` // server ID
	B         string      `json:"b"` // server ID
	AAddress  string      `json:"a_address"`
	BAddress  string      `json:"b_address"`
	AEndpoint string      `json:"a_endpoint,omitempty"`
	BEndpoint string      `json:"b_endpoint,omitempty"`
	VNI       int         `json:"vni,omitempty"`
	MTU       int         `json:"mtu,omitempty"`
	Enabled   bool        `json:"enabled"`
	CreatedAt time.Time   `json:"created_at"`
}

// NetworkSpec is one side of a Network as an agent applies it.
type NetworkSpec struct {
	ID           string      `json:"id"`
	Name         string      `json:"name"`
	Kind         NetworkKind `json:"kind"`
	SelfAddress  string      `json:"self_address"`
	PeerAddress  string      `json:"peer_address"`
	SelfEndpoint string      `json:"self_endpoint"`
	PeerEndpoint string      `json:"peer_endpoint"`
	VNI          int         `json:"vni,omitempty"`
	MTU          int         `json:"mtu,omitempty"`
	Enabled      bool        `json:"enabled"`
}

// NetworkStatus is what one agent reports about a private link.
type NetworkStatus struct {
	ID    string    `json:"id"`
	State string    `json:"state"` // up | down | error
	Error string    `json:"error,omitempty"`
	At    time.Time `json:"at"`
}

// Server is one enrolled machine.
type Server struct {
	ID            string    `json:"id"`
	Name          string    `json:"name"`
	Role          string    `json:"role"`    // entry | exit | both
	Address       string    `json:"address"` // public address the panel/agent dials
	AgentPort     int       `json:"agent_port"`
	LinkTransport Transport `json:"link_transport"` // auto | tcp | kcp | wss | quic
	Reverse       bool      `json:"reverse"`        // panel dials the agent instead
	Version       string    `json:"version"`
	OS            string    `json:"os"`
	Arch          string    `json:"arch"`
	TokenHash     string    `json:"-"`
	KeyHash       string    `json:"-"` // previous key, revoked after reconnect
	ReverseKey    string    `json:"-"` // secret the panel presents when it dials a reverse agent
	Online        bool      `json:"online"`
	LastSeen      time.Time `json:"last_seen"`
	CreatedAt     time.Time `json:"created_at"`
	Notes         string    `json:"notes,omitempty"`
	// Reported live numbers.
	CPUPct      float64 `json:"cpu_pct"`
	RAMPct      float64 `json:"ram_pct"`
	MemTotalMB  int64   `json:"mem_total_mb,omitempty"`
	DiskPct     float64 `json:"disk_pct,omitempty"`
	DiskTotalGB float64 `json:"disk_total_gb,omitempty"`
	SwapPct     float64 `json:"swap_pct,omitempty"`
	SwapTotalMB int64   `json:"swap_total_mb,omitempty"`
	Load1       float64 `json:"load1"`
	UptimeSec   int64   `json:"uptime_sec"`
	AgentLink   string  `json:"agent_link,omitempty"`
	PublicIP    string  `json:"public_ip,omitempty"`
	// AgentRSSMB is the agent process resident memory in MB, from the last
	// report; it is not stored in the database.
	AgentRSSMB int64 `json:"agent_rss_mb,omitempty"`
}

// RoleLabel translates a role.
func RoleLabel(role, lang string) string {
	switch role {
	case "entry":
		if lang == "fa" {
			return "ورودی"
		}
		return "Entry"
	case "exit":
		if lang == "fa" {
			return "خروجی"
		}
		return "Exit"
	case "both":
		if lang == "fa" {
			return "هردو"
		}
		return "Both"
	}
	return role
}

// Event is one entry of the events / audit log.
type Event struct {
	ID      int64     `json:"id"`
	At      time.Time `json:"at"`
	Kind    string    `json:"kind"`    // server | tunnel | panel | auth | update
	Level   string    `json:"level"`   // info | warn | error
	Subject string    `json:"subject"` // tunnel or server ID/name
	Message string    `json:"message"`
	Detail  string    `json:"detail,omitempty"`
}

// UserAgent identifies an operator session.
type UserAgent struct {
	ID        string    `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	LastSeen  time.Time `json:"last_seen"`
	IP        string    `json:"ip"`
	UA        string    `json:"ua"`
	Current   bool      `json:"current"`
}
