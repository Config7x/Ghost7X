package agent

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"ghost7x/internal/linktest"
	"ghost7x/internal/model"
	"ghost7x/internal/tunnel"
)

// Desired is one tunnel as the panel wants it on this host.
type Desired struct {
	model.Tunnel
	Role     string `json:"role"`
	PeerID   string `json:"peer_id"`
	PeerAddr string `json:"peer_addr"`
	BindAddr string `json:"bind_addr"`
	PeerName string `json:"peer_name"`
	// QuotaUsed is the bytes already counted toward this tunnel's quota in
	// the current quota period (panel-side); the agent adds its own run
	// totals on top for the fast-path cap check.
	QuotaUsed int64 `json:"quota_used_bytes"`
}

// Manager owns every running tunnel on this agent.
type Manager struct {
	serverID string
	certsDir string
	stateDir string
	link     model.Transport
	logf     func(format string, args ...any)

	mu     sync.Mutex
	runs   map[string]*run
	groups map[string]*tunnel.PortGroup
	nets   networkApplier
	ctx    context.Context
	// pending holds log lines produced while mu is held; they are emitted by
	// flushLogs after the lock is released, because logTo needs mu itself.
	pending []pendingLog
	// updatePubkey is the release Ed25519 public key the panel distributes
	// (empty = no signature checks on agent updates).
	updatePubkey string
}

// SetUpdatePubkey records the release public key for agent-update checks.
func (m *Manager) SetUpdatePubkey(key string) {
	m.mu.Lock()
	m.updatePubkey = key
	m.mu.Unlock()
}

// UpdatePubkey returns the recorded release public key ("" when unset).
func (m *Manager) UpdatePubkey() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.updatePubkey
}

type pendingLog struct {
	tunnelID string
	level    string
	message  string
}

// NewManager builds a manager. certsDir holds the self-signed certificates so
// the TLS fingerprint of a wss tunnel survives restarts.
func NewManager(serverID, stateDir string) *Manager {
	m := &Manager{
		serverID: serverID,
		stateDir: stateDir,
		certsDir: filepath.Join(stateDir, "certs"),
		runs:     map[string]*run{},
		groups:   map[string]*tunnel.PortGroup{},
	}
	_ = os.MkdirAll(m.certsDir, 0o700)
	return m
}

// SetLogger sets the log sink (kept per tunnel as well).
func (m *Manager) SetLogger(f func(format string, args ...any)) { m.logf = f }

// SetLink records the preferred carrier transport this agent uses to the panel.
func (m *Manager) SetLink(t model.Transport) { m.link = t }

func (m *Manager) logTo(tunnelID, level, format string, args ...any) {
	msg := fmt.Sprintf(format, args...)
	if m.logf != nil {
		m.logf("%s: %s", tunnelID, msg)
	}
	m.mu.Lock()
	if r := m.runs[tunnelID]; r != nil {
		r.addLog(level, "agent", msg)
	}
	m.mu.Unlock()
}

// run is one tunnel running on this host.
type run struct {
	desired Desired
	key     string
	rt      *tunnel.Runtime
	sink    *tunnel.Sink
	stats   *tunnel.Stats
	stop    context.CancelFunc
	// quotaBase is the panel-side quota usage when this run started; the
	// agent-side cap check adds this run's own bytes on top of it.
	quotaBase int64

	rtt      atomic.Int64 // microseconds
	loss     atomic.Int64 // permille
	probeOK  atomic.Bool
	probeAt  atomic.Int64
	upSince  atomic.Int64
	lastErr  atomic.Value
	forwards []model.ForwardStatus

	logMu  sync.Mutex
	logs   []model.LogLine
	logSeq int
}

func (r *run) addLog(level, source, msg string) {
	r.logMu.Lock()
	defer r.logMu.Unlock()
	r.logs = append(r.logs, model.LogLine{At: time.Now(), Level: level, Source: source, Message: msg})
	if len(r.logs) > 120 {
		r.logs = r.logs[len(r.logs)-120:]
	}
}

func (r *run) newLogs() []model.LogLine {
	r.logMu.Lock()
	defer r.logMu.Unlock()
	if r.logSeq >= len(r.logs) {
		return nil
	}
	out := make([]model.LogLine, len(r.logs)-r.logSeq)
	copy(out, r.logs[r.logSeq:])
	r.logSeq = len(r.logs)
	return out
}

func (r *run) health() (rttMs, lossPct float64, up bool) {
	return float64(r.rtt.Load()) / 1000.0, float64(r.loss.Load()) / 10.0, r.probeOK.Load()
}

// key returns a stable fingerprint of the desired configuration. Display
// names and the panel-side quota counter are excluded: renaming a tunnel (or
// the quota counter moving) must not restart its carrier.
func desiredKey(d Desired) string {
	d.Name = ""
	d.PeerName = ""
	d.QuotaUsed = 0
	b, _ := json.Marshal(struct {
		D Desired
	}{d})
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:8])
}

// Apply reconciles the running tunnels with the panel's desired state. Carrier
// start and stop happen outside m.mu: both paths log through logTo, which needs
// the same lock, so holding it across them deadlocks the agent.
func (m *Manager) Apply(ctx context.Context, desired []Desired) {
	m.mu.Lock()
	m.ctx = ctx
	want := map[string]Desired{}
	for _, d := range desired {
		want[d.ID] = d
	}
	// Stop runs that are gone or whose configuration changed.
	var stops []*run
	for id, r := range m.runs {
		d, ok := want[id]
		if !ok || desiredKey(d) != r.key {
			stops = append(stops, r)
			delete(m.runs, id)
		}
	}
	m.mu.Unlock()

	for _, r := range stops {
		closeRun(r)
	}

	// Start new runs.
	for _, d := range desired {
		m.mu.Lock()
		r, running := m.runs[d.ID]
		if running {
			// The carrier is unchanged: refresh the display-only fields
			// (name, peer name, quota counter) without restarting it.
			r.desired.Name = d.Name
			r.desired.PeerName = d.PeerName
			r.desired.QuotaUsed = d.QuotaUsed
			m.mu.Unlock()
			continue
		}
		m.mu.Unlock()
		r, err := m.startRun(ctx, d)
		if err != nil {
			r = &run{desired: d, key: desiredKey(d), stats: tunnel.NewStats()}
			r.lastErr.Store(err.Error())
			r.addLog("error", "agent", "cannot start: "+err.Error())
			m.logTo(d.ID, "error", "cannot start %s: %v", d.Name, err)
		}
		m.mu.Lock()
		m.runs[d.ID] = r
		m.mu.Unlock()
	}

	m.rebuildGroups()
	m.flushLogs()
}

// startRun creates the carrier engine for one tunnel.
func (m *Manager) startRun(parent context.Context, d Desired) (*run, error) {
	ctx, cancel := context.WithCancel(parent)
	r := &run{desired: d, key: desiredKey(d), stats: tunnel.NewStats(), stop: cancel, quotaBase: d.QuotaUsed}
	t := d.Tunnel

	peerAddr := net.JoinHostPort(d.PeerAddr, itoa(t.CarrierPort))
	bindAddr := net.JoinHostPort(d.BindAddr, itoa(t.CarrierPort))
	if d.BindAddr == "" {
		bindAddr = net.JoinHostPort("0.0.0.0", itoa(t.CarrierPort))
	}
	if d.PeerAddr == "" {
		peerAddr = net.JoinHostPort("127.0.0.1", itoa(t.CarrierPort))
	}
	certFile := filepath.Join(m.certsDir, t.ID+".crt")
	keyFile := filepath.Join(m.certsDir, t.ID+".key")

	rt, err := tunnel.NewRuntime(tunnel.RuntimeOptions{
		Tunnel:   t,
		LocalID:  m.serverID,
		PeerAddr: peerAddr,
		BindAddr: bindAddr,
		CertFile: certFile,
		KeyFile:  keyFile,
		SNI:      d.PeerAddr,
		Logf: func(format string, args ...any) {
			m.logTo(t.ID, "info", format, args...)
		},
	})
	if err != nil {
		cancel()
		return nil, err
	}
	r.rt = rt
	if err := rt.Start(ctx); err != nil {
		// Starting is retried below; an unreachable peer is not fatal.
		r.lastErr.Store(err.Error())
		r.addLog("warn", "agent", "carrier not established yet: "+err.Error())
		m.logTo(t.ID, "warn", "carrier not established yet: %v", err)
	}

	if d.Role == "exit" {
		sink := tunnel.NewSink(t, rt, r.stats, func(format string, args ...any) {
			m.logTo(t.ID, "info", format, args...)
		})
		r.sink = sink
		go func() {
			if err := sink.Run(ctx); err != nil && ctx.Err() == nil {
				r.addLog("warn", "agent", "sink stopped: "+err.Error())
			}
		}()
	} else {
		// The entry side has no Sink, so nothing drains carrier streams:
		// without an echo loop the exit's health probe can never succeed
		// (0.3.8: a live reverse tunnel showed degraded / loss 100% on
		// the exit while the entry probed fine). Echo probe streams here;
		// anything else arriving is closed by RunProbeEcho.
		go tunnel.RunProbeEcho(ctx, rt, func(format string, args ...any) {
			m.logTo(t.ID, "info", format, args...)
		})
	}
	// Some single-stream listeners need no Start-time dial; keep trying until
	// the carrier is established.
	go m.retryLoop(ctx, r)
	go m.probeLoop(ctx, r)
	r.addLog("info", "agent", "tunnel started on "+string(t.Transport))
	return r, nil
}

func (m *Manager) retryLoop(ctx context.Context, r *run) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
		if m.quotaReached(r) {
			m.stopRunForQuota(r)
			return
		}
		if r.rt == nil || r.rt.Established() {
			continue
		}
		if err := r.rt.Kick(ctx); err != nil {
			r.lastErr.Store(err.Error())
			continue
		}
		r.lastErr.Store("")
	}
}

// quotaReached reports whether this run has passed its quota cap: the
// panel-side usage when the run started plus this run's own bytes, in the
// configured direction. The panel's one-minute quota tick stays the
// authority (it also disables the tunnel); this is only the fast path that
// stops traffic at once.
func (m *Manager) quotaReached(r *run) bool {
	o := r.desired.Options.Effective()
	if o.QuotaGB <= 0 || !r.desired.Enabled {
		return false
	}
	cap := int64(o.QuotaGB * 1e9)
	tx, rx, _, _, _ := r.stats.Snapshot()
	var used int64
	switch o.QuotaDirectionEff() {
	case "upload":
		used = tx
	case "download":
		used = rx
	default:
		used = tx + rx
	}
	return r.quotaBase+used >= cap
}

// stopRunForQuota stops a run that hit its quota cap and records why.
func (m *Manager) stopRunForQuota(r *run) {
	m.mu.Lock()
	if cur, ok := m.runs[r.desired.ID]; !ok || cur != r {
		m.mu.Unlock()
		return
	}
	delete(m.runs, r.desired.ID)
	m.mu.Unlock()
	closeRun(r)
	m.rebuildGroups()
	r.addLog("warn", "agent", "quota reached, tunnel stopped")
	m.logf("tunnel %s stopped: quota reached", r.desired.Name)
	m.flushLogs()
}

// probeLoop measures the end-to-end path across the tunnel.
func (m *Manager) probeLoop(ctx context.Context, r *run) {
	first := time.NewTimer(2 * time.Second)
	defer first.Stop()
	select {
	case <-ctx.Done():
		return
	case <-first.C:
	}
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()
	for {
		m.probeOnce(ctx, r)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (m *Manager) probeOnce(ctx context.Context, r *run) {
	if r.rt == nil {
		return
	}
	o := r.desired.Options.Effective()
	if !model.BoolPtr(o.HealthProbe, true) {
		if r.rt.Established() {
			r.probeOK.Store(true)
		}
		return
	}
	var best time.Duration
	ok := 0
	for i := 0; i < 3; i++ {
		d, err := r.rt.ProbeOnce(ctx, 5*time.Second)
		if err == nil {
			ok++
			if best == 0 || d < best {
				best = d
			}
		}
	}
	r.probeAt.Store(time.Now().UnixNano())
	if ok > 0 {
		r.probeOK.Store(true)
		r.rtt.Store(best.Microseconds())
		r.loss.Store(int64((3 - ok) * 333))
	} else {
		r.probeOK.Store(false)
		r.loss.Store(1000)
	}
}

// rebuildGroups (re)binds the entry listening ports. Groups with an unchanged
// signature keep their sockets and their live connections.
//
// It takes m.mu itself, in three phases: snapshot + close under the lock,
// start the new listeners WITHOUT the lock, install them under the lock
// again. Starting a group must never run under m.mu: PortGroup.Start logs a
// partial bind failure (TCP bound, UDP failed, or vice versa) through the
// manager Logf, which takes m.mu — holding it across Start deadlocks the
// agent exactly when a port is half-occupied (0.3.8). queueLog is likewise
// lock-only, so start results are collected locally and queued in phase 3.
func (m *Manager) rebuildGroups() {
	type member struct {
		runID string
		path  *tunnel.Path
	}
	type pendingGroup struct {
		key  string
		sig  string
		meta struct {
			port     int
			bindAddr string
			smart    bool
			proto    string
		}
		members []member
		keys    map[string]string // runID -> desiredKey at snapshot time
		group   *tunnel.PortGroup
	}

	m.mu.Lock()
	groupMembers := map[string][]member{}
	groupMeta := map[string]struct {
		port     int
		bindAddr string
		smart    bool
		proto    string
	}{}
	sigs := map[string]string{}

	for id, r := range m.runs {
		if r.desired.Role != "entry" || r.rt == nil {
			continue
		}
		o := r.desired.Options.Effective()
		for _, f := range r.desired.Forwards {
			var gkey string
			smart := o.SmartPath && r.desired.SmartGroup != ""
			if smart {
				gkey = "smart|" + r.desired.SmartGroup + "|" + itoa(f.ListenPort)
			} else {
				gkey = "solo|" + id + "|" + itoa(f.ListenPort)
			}
			bind := r.desired.BindAddr
			if bind == "" {
				bind = "0.0.0.0"
			}
			forward := f
			run := r
			p := &tunnel.Path{
				TunnelID: id,
				Forward:  forward,
				Open:     r.rt.Open,
				// The closure must NOT lock m.mu: Status() calls it through
				// Candidates() while already holding m.mu, and a second lock
				// deadlocks the agent after its first heartbeat (0.3.6: the
				// entry agent synced once, then hung in Report forever).
				// The run pointer is safe to capture: rebuildGroups runs at
				// the end of every Apply and after every Restart, so the
				// closures always point at the current runs; a stale one
				// only reads atomics and Established() on a stopped runtime.
				Health: func() (float64, float64, bool) {
					if run == nil || run.rt == nil {
						return 0, 100, false
					}
					rtt, loss, up := run.health()
					return rtt, loss, up && run.rt.Established()
				},
			}
			groupMembers[gkey] = append(groupMembers[gkey], member{runID: id, path: p})
			groupMeta[gkey] = struct {
				port     int
				bindAddr string
				smart    bool
				proto    string
			}{f.ListenPort, bind, smart, f.Proto()}
			ids := make([]string, 0, len(groupMembers[gkey]))
			for _, mem := range groupMembers[gkey] {
				ids = append(ids, mem.runID)
			}
			sort.Strings(ids)
			fb, _ := json.Marshal(f)
			sigs[gkey] = fmt.Sprintf("%x", sha256.Sum256([]byte(strings.Join(ids, ",")+string(fb))))
		}
	}

	// Close groups that vanished or changed. PortGroup.Close never logs,
	// so this is safe under the lock.
	for key, g := range m.groups {
		if sigs[key] == "" || sigs[key] != gSignature(g) {
			_ = g.Close()
			delete(m.groups, key)
		}
	}
	// Build the missing groups (without starting them yet).
	var pending []*pendingGroup
	for key, members := range groupMembers {
		if _, ok := m.groups[key]; ok {
			continue
		}
		meta := groupMeta[key]
		var paths []*tunnel.Path
		var stats *tunnel.Stats
		var limit *tunnel.RateLimiter
		var maxPerIP int
		var sel tunnel.Selector
		if meta.smart {
			sel = *tunnel.NewSelector()
		}
		keys := map[string]string{}
		for _, mem := range members {
			paths = append(paths, mem.path)
			r := m.runs[mem.runID]
			keys[mem.runID] = r.key
			if stats == nil {
				stats = r.stats
				limit = tunnel.NewRateLimiter(r.desired.Options.Effective().RateLimitMbps)
				maxPerIP = mem.path.Forward.MaxPerIP
			}
		}
		g := &tunnel.PortGroup{
			BindAddr: meta.bindAddr,
			Port:     meta.port,
			Smart:    meta.smart,
			Paths:    paths,
			Stats:    stats,
			Limit:    limit,
			MaxPerIP: maxPerIP,
			Logf: func(format string, args ...any) {
				for _, mem := range members {
					m.logTo(mem.runID, "info", format, args...)
				}
			},
		}
		if meta.smart {
			g.Selector = &sel
		}
		pg := &pendingGroup{key: key, sig: sigs[key], members: members, keys: keys, group: g}
		pg.meta.port, pg.meta.bindAddr, pg.meta.smart, pg.meta.proto = meta.port, meta.bindAddr, meta.smart, meta.proto
		pending = append(pending, pg)
	}
	ctx := m.ctx
	m.mu.Unlock()

	// Phase 2: start the listeners with the manager lock released, so the
	// Logf call inside Start (partial bind failure) can take m.mu.
	if ctx == nil {
		ctx = context.Background()
	}
	type startedGroup struct {
		pg  *pendingGroup
		err error
	}
	started := make([]startedGroup, 0, len(pending))
	for _, pg := range pending {
		started = append(started, startedGroup{pg: pg, err: pg.group.Start(ctx)})
	}

	// Phase 3: install the groups that started, under the lock again. A
	// group is dropped (and closed) when a concurrent Apply already
	// installed one for the key or its member runs have been replaced
	// since the snapshot — the next Apply rebuilds it.
	m.mu.Lock()
	for _, st := range started {
		pg := st.pg
		if st.err != nil {
			for _, mem := range pg.members {
				m.queueLog(mem.runID, "error", fmt.Sprintf("port %d: %v", pg.meta.port, st.err))
			}
			continue
		}
		if _, ok := m.groups[pg.key]; ok {
			_ = pg.group.Close()
			continue
		}
		stale := false
		for runID, key := range pg.keys {
			r, ok := m.runs[runID]
			if !ok || r.key != key {
				stale = true
				break
			}
		}
		if stale {
			_ = pg.group.Close()
			continue
		}
		pg.group.SetSignature(pg.sig)
		m.groups[pg.key] = pg.group
		for _, mem := range pg.members {
			m.queueLog(mem.runID, "info", fmt.Sprintf("listening on %s:%d/%s", pg.meta.bindAddr, pg.meta.port, pg.meta.proto))
		}
	}
	m.mu.Unlock()
}

func gSignature(g *tunnel.PortGroup) string { return g.Signature() }

// Stop tears every tunnel down.
func (m *Manager) Stop() {
	m.mu.Lock()
	groups := make([]*tunnel.PortGroup, 0, len(m.groups))
	for key, g := range m.groups {
		groups = append(groups, g)
		delete(m.groups, key)
	}
	runs := make([]*run, 0, len(m.runs))
	for id, r := range m.runs {
		runs = append(runs, r)
		delete(m.runs, id)
	}
	m.mu.Unlock()
	for _, g := range groups {
		_ = g.Close()
	}
	for _, r := range runs {
		closeRun(r)
	}
	m.flushLogs()
}

func (m *Manager) stopRun(id string) {
	if r, ok := m.runs[id]; ok {
		closeRun(r)
	}
}

// closeRun tears one run down. Call it without holding m.mu.
func closeRun(r *run) {
	if r == nil {
		return
	}
	if r.stop != nil {
		r.stop()
	}
	if r.sink != nil {
		r.sink.Close()
	}
	if r.rt != nil {
		_ = r.rt.Close()
	}
}

// queueLog buffers a log line produced while m.mu is held.
func (m *Manager) queueLog(tunnelID, level, message string) {
	m.pending = append(m.pending, pendingLog{tunnelID: tunnelID, level: level, message: message})
}

// flushLogs emits buffered log lines. Call it without holding m.mu.
func (m *Manager) flushLogs() {
	m.mu.Lock()
	pending := m.pending
	m.pending = nil
	m.mu.Unlock()
	for _, p := range pending {
		m.logTo(p.tunnelID, p.level, "%s", p.message)
	}
}

// Status builds the report payload.
func (m *Manager) Status() []model.TunnelStatus {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]model.TunnelStatus, 0, len(m.runs))
	now := time.Now()
	for _, r := range m.runs {
		st := model.TunnelStatus{
			ID:        r.desired.ID,
			Name:      r.desired.Name,
			Transport: string(r.desired.Transport),
			Since:     now,
			Logs:      r.newLogs(),
		}
		if r.rt != nil {
			st.Active = r.rt.ActiveTransport()
			st.LastError = r.rt.LastError()
			st.Streams = r.rt.StreamCount()
			st.StreamsMax = r.rt.StreamLimit()
			st.Full = streamFull(st.Streams, st.StreamsMax)
		} else {
			if v, ok := r.lastErr.Load().(string); ok {
				st.LastError = v
			}
		}
		tx, rx, conns, udp, _ := r.stats.Snapshot()
		st.TxBytes, st.RxBytes = tx, rx
		st.Conns, st.UDPFlows = int(conns), int(udp)
		rtt, loss, up := r.health()
		st.RTTms, st.LossPct = rtt, loss
		st.ProbeOK = r.probeOK.Load()
		if at := r.probeAt.Load(); at > 0 {
			st.ProbeAt = time.Unix(0, at)
		}
		established := r.rt != nil && r.rt.Established()
		switch {
		case !r.desired.Enabled:
			st.State = model.StateStopped
		case established && up:
			st.State = model.StateUp
			if r.upSince.Load() == 0 {
				r.upSince.Store(now.UnixNano())
			}
			st.Since = time.Unix(0, r.upSince.Load())
		case established && !up:
			st.State = model.StateDegraded
			st.DownReason = "carrier is up but the end-to-end probe fails"
			r.upSince.Store(0)
		case r.rt == nil:
			st.State = model.StateDown
			st.DownReason = st.LastError
		default:
			st.State = model.StateConnecting
			st.DownReason = st.LastError
		}
		// Per-forward live numbers.
		ports := r.stats.PortSnapshot()
		for _, f := range r.desired.Forwards {
			pc := ports[f.ListenPort]
			fs := model.ForwardStatus{
				ListenPort: f.ListenPort,
				Proto:      f.Proto(),
				Conns:      int(pc.Conns),
				UDPFlows:   int(pc.UDPFlows),
				Backends:   f.Backends,
			}
			if r.sink != nil {
				fs.LiveBackends = r.sink.LiveBackends()[f.ListenPort]
			}
			st.Forwards = append(st.Forwards, fs)
		}
		if st.Forwards == nil {
			st.Forwards = []model.ForwardStatus{}
		}
		// Smart group view.
		if o := r.desired.Options.Effective(); o.SmartPath && r.desired.SmartGroup != "" {
			sm := &model.SmartStatus{Enabled: true}
			for _, g := range m.groups {
				if g.Port != 0 && g.Smart && g.Signature() != "" {
					for _, c := range g.Candidates() {
						sm.Candidates = append(sm.Candidates, model.Candidate{
							TunnelID: c.TunnelID, Score: c.Score, RTTms: c.RTTms, LossPct: c.LossPct, Up: c.Up,
						})
					}
					cur, reason, _ := g.SelectorState()
					if cur != "" {
						sm.Active = cur
						sm.SwitchReason = reason
					}
					break
				}
			}
			st.Smart = sm
		}
		out = append(out, st)
	}
	return out
}

// Restart restarts one tunnel (used by the restart command).
func (m *Manager) Restart(id string) error {
	m.mu.Lock()
	r, ok := m.runs[id]
	if !ok {
		m.mu.Unlock()
		return fmt.Errorf("tunnel %s is not running on this server", id)
	}
	d := r.desired
	ctx := m.ctx
	delete(m.runs, id)
	m.mu.Unlock()

	closeRun(r)
	nr, err := m.startRun(ctx, d)
	if err != nil {
		return err
	}
	m.mu.Lock()
	m.runs[id] = nr
	m.mu.Unlock()
	m.rebuildGroups()
	m.flushLogs()
	return nil
}

// Diagnose runs the local checks for one tunnel and returns a readable report.
// streamFull reports whether the live stream count reached the limit.
func streamFull(streams, max int) bool {
	return max > 0 && streams >= max
}

// LinkTest measures the path to a peer host and recommends a carrier.
// transport is the carrier the operator asked about: the probe itself stays
// a TCP/ICMP path measurement (no carrier is established), and the result
// records the request plus whether the recommendation matches it.
func (m *Manager) LinkTest(ctx context.Context, host string, port, count int, transport string) (string, error) {
	if strings.TrimSpace(host) == "" {
		return "", errors.New("linktest needs a host")
	}
	res := linktest.Run(ctx, host, port, count)
	out := map[string]any{
		"host": res.Host, "port": res.Port,
		"tcp_rtt_ms": res.TCPRTT, "tcp_jitter_ms": res.TCPJitter, "tcp_loss_pct": res.TCPLoss,
		"icmp_rtt_ms": res.ICMPRTT, "icmp_jitter_ms": res.ICMPJitter, "icmp_loss_pct": res.ICMPLoss,
		"icmp_ok": res.ICMPOK, "recommend": res.Recommend, "reason": res.Reason, "at": res.At,
		"transport":       transport,
		"transport_match": transport == "" || transport == res.Recommend,
	}
	b, _ := json.Marshal(out)
	m.logf("linktest %s: %s", host, res.Recommend)
	return string(b), nil
}

// SpeedTest measures the real throughput of one tunnel from its entry side:
// several streams are opened through the live carrier to the exit sink, so the
// number includes encryption, FEC and the path itself.
func (m *Manager) SpeedTest(ctx context.Context, tunnelID string, streams, seconds int) (string, error) {
	m.mu.Lock()
	r := m.runs[tunnelID]
	m.mu.Unlock()
	if r == nil {
		return "", fmt.Errorf("tunnel %s is not running on this host", tunnelID)
	}
	if r.rt == nil {
		return "", errors.New("tunnel has no carrier")
	}
	o := r.desired.Options.Effective()
	if o.Speedtest != nil && !*o.Speedtest {
		return "", errors.New("speed test is disabled for this tunnel")
	}
	cctx, cancel := context.WithTimeout(ctx, time.Duration(seconds+20)*time.Second)
	defer cancel()
	res := tunnel.RunSpeedtest(cctx, r.rt, streams, seconds, r.health)
	b, _ := json.Marshal(res)
	r.addLog("info", "speedtest", fmt.Sprintf("%d streams, %.2f Mbps", res.Streams, res.Mbps))
	return string(b), nil
}

func (m *Manager) Diagnose(tunnelID string) string {
	m.mu.Lock()
	defer m.mu.Unlock()
	var b strings.Builder
	if tunnelID == "" {
		b.WriteString("all tunnels on this agent\n")
	}
	ids := make([]string, 0, len(m.runs))
	for id := range m.runs {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		r := m.runs[id]
		if tunnelID != "" && id != tunnelID {
			continue
		}
		st := "down"
		if r.rt != nil && r.rt.Established() {
			st = "carrier established"
		}
		fmt.Fprintf(&b, "tunnel %s (%s, role %s, transport %s): %s\n", r.desired.Name, id, r.desired.Role, r.desired.Transport, st)
		for _, f := range r.desired.Forwards {
			proto := f.Proto()
			status := "n/a"
			if r.desired.Role == "entry" {
				addr := net.JoinHostPort(r.desired.BindAddr, itoa(f.ListenPort))
				if c, err := net.DialTimeout("tcp", addr, 2*time.Second); err == nil && (proto == "tcp" || proto == "both") {
					status = "listening"
					_ = c.Close()
				} else if proto == "udp" {
					status = "udp"
				} else {
					status = "not listening"
				}
			} else if r.sink != nil {
				status = strings.Join(r.sink.LiveBackends()[f.ListenPort], ",")
				if status == "" {
					status = "no live backend"
				}
			}
			fmt.Fprintf(&b, "  port %d/%s: %s\n", f.ListenPort, proto, status)
		}
		if r.rt != nil {
			if err := r.rt.LastError(); err != "" {
				fmt.Fprintf(&b, "  last carrier error: %s\n", err)
			}
		}
		if rtt, loss, up := r.health(); up {
			fmt.Fprintf(&b, "  probe: %.1f ms, loss %.1f%%\n", rtt, loss)
		} else {
			b.WriteString("  probe: failing\n")
		}
	}
	return b.String()
}
