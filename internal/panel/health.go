package panel

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"ghost7x/internal/model"
)

// Check is one line of a health report.
type Check struct {
	Name   string `json:"name"`
	OK     bool   `json:"ok"`
	Level  string `json:"level"` // info | warn | error
	Detail string `json:"detail"`
}

// TunnelHealth is the derived health of one tunnel with its checks.
type TunnelHealth struct {
	State   model.TunnelState `json:"state"`
	Checks  []Check           `json:"checks"`
	Reasons []string          `json:"reasons,omitempty"`
	RTTms   float64           `json:"rtt_ms"`
	LossPct float64           `json:"loss_pct"`
}

// aggregateStatus combines both sides into the state the operator sees.
func aggregateStatus(t model.Tunnel, servers map[string]model.Server, sides map[string]model.TunnelStatus) model.TunnelStatus {
	st := model.TunnelStatus{ID: t.ID, Name: t.Name, Transport: string(t.Transport), State: model.StateDown, Since: time.Now()}
	if !t.Enabled {
		st.State = model.StateStopped
		st.DownReason = "disabled by the operator"
		return st
	}
	entry, okEntry := servers[t.Entry]
	exit, okExit := servers[t.Exit]
	if !okEntry || !okExit {
		st.State = model.StateDown
		st.DownReason = "a server used by this tunnel was deleted"
		return st
	}
	es, hasEntry := sides[t.Entry]
	xs, hasExit := sides[t.Exit]

	switch {
	case !entry.Online && !exit.Online:
		st.State = model.StateDown
		st.DownReason = "both agents are offline"
	case !entry.Online:
		st.State = model.StateDown
		st.DownReason = "agent on " + entry.Name + " is offline"
	case !exit.Online:
		st.State = model.StateDown
		st.DownReason = "agent on " + exit.Name + " is offline"
	case hasEntry && hasExit && es.State == model.StateUp && xs.State == model.StateUp:
		st.State = model.StateUp
	case hasEntry && hasExit && (es.State == model.StateUp || xs.State == model.StateUp):
		st.State = model.StateDegraded
		st.DownReason = "one side is not established yet"
	case hasEntry && es.State == model.StateConnecting:
		st.State = model.StateConnecting
	case hasExit && xs.State == model.StateConnecting:
		st.State = model.StateConnecting
	case !hasEntry && !hasExit:
		st.State = model.StateConnecting
		st.DownReason = "waiting for the agents to report this tunnel"
	}
	// Live numbers prefer the entry (the side users touch) then the exit.
	src := model.TunnelStatus{}
	if hasEntry {
		src = es
	} else if hasExit {
		src = xs
	}
	st.Transport = src.Transport
	if st.Transport == "" {
		st.Transport = string(t.Transport)
	}
	st.Active = src.Active
	st.Since = src.Since
	st.RTTms = src.RTTms
	st.JitterMs = src.JitterMs
	st.LossPct = src.LossPct
	st.TxBytes = es.TxBytes + xs.TxBytes
	st.RxBytes = es.RxBytes + xs.RxBytes
	st.TxRate = src.TxRate
	st.RxRate = src.RxRate
	st.Conns = src.Conns
	st.UDPFlows = src.UDPFlows
	st.Streams = src.Streams
	st.StreamsMax = src.StreamsMax
	st.Full = src.Full
	st.ProbeOK = (hasEntry && es.ProbeOK) || (hasExit && xs.ProbeOK)
	st.ProbeAt = src.ProbeAt
	st.Forwards = src.Forwards
	st.Smart = src.Smart
	if st.DownReason == "" {
		if hasEntry && es.LastError != "" {
			st.DownReason = es.LastError
		} else if hasExit && xs.LastError != "" {
			st.DownReason = xs.LastError
		}
	}
	return st
}

// computeTunnelHealth runs the offline checks (config, agents, sides, probe,
// listeners, backends, loss) and lists what is wrong in plain words.
func (a *App) computeTunnelHealth(t model.Tunnel, servers map[string]model.Server, sides map[string]model.TunnelStatus) TunnelHealth {
	var checks []Check
	add := func(name string, ok bool, level, detail string) {
		checks = append(checks, Check{Name: name, OK: ok, Level: level, Detail: detail})
	}

	problems := t.Validate()
	add("config", len(problems) == 0, "error", strings.Join(problems, "; "))

	entry, okEntry := servers[t.Entry]
	exit, okExit := servers[t.Exit]
	entryOnline := okEntry && entry.Online
	exitOnline := okExit && exit.Online
	add("entry.agent", entryOnline, "error", nameOf(entry, okEntry)+" is offline")
	add("exit.agent", exitOnline, "error", nameOf(exit, okExit)+" is offline")

	es, hasEntry := sides[t.Entry]
	xs, hasExit := sides[t.Exit]
	entryUp := hasEntry && es.State == model.StateUp
	exitUp := hasExit && xs.State == model.StateUp
	add("entry.tunnel", entryUp, "error", sideDetail(hasEntry, es))
	add("exit.tunnel", exitUp, "error", sideDetail(hasExit, xs))

	probeOK := (hasEntry && es.ProbeOK) || (hasExit && xs.ProbeOK)
	add("probe", probeOK, "warn", "end-to-end probe through the tunnel")

	// Every forward must have a listener on the entry.
	var missing []string
	if hasEntry {
		bound := map[int]bool{}
		for _, f := range es.Forwards {
			bound[f.ListenPort] = true
		}
		for _, f := range t.Forwards {
			if !bound[f.ListenPort] {
				missing = append(missing, fmt.Sprintf("%d/%s", f.ListenPort, f.Proto()))
			}
		}
	}
	add("listeners", hasEntry && len(missing) == 0, "warn", "not listening: "+strings.Join(missing, ", "))

	// Backends live on the exit.
	var downBackends []string
	if hasExit {
		for _, f := range xs.Forwards {
			if len(f.LiveBackends) == 0 && len(f.Backends) > 0 {
				downBackends = append(downBackends, fmt.Sprintf("%d", f.ListenPort))
			}
		}
	}
	add("backends", hasExit && len(downBackends) == 0, "warn", "no live backend on ports: "+strings.Join(downBackends, ", "))

	// Loss against the configured high-loss threshold (alert_high_loss_pct).
	loss := es.LossPct
	if !hasEntry && hasExit {
		loss = xs.LossPct
	}
	lossOK := !hasEntry && !hasExit || loss < a.highLossPct()
	add("loss", lossOK, "warn", fmt.Sprintf("loss %.1f%% (threshold %.0f%%)", loss, a.highLossPct()))

	h := TunnelHealth{Checks: checks, RTTms: es.RTTms, LossPct: es.LossPct}
	if !hasEntry && hasExit {
		h.RTTms, h.LossPct = xs.RTTms, xs.LossPct
	}
	for _, c := range checks {
		if !c.OK && c.Level != "info" {
			h.Reasons = append(h.Reasons, reasonText(c, t))
		}
	}
	h.State = aggregateStatus(t, servers, sides).State
	return h
}

func nameOf(s model.Server, ok bool) string {
	if !ok {
		return "server"
	}
	return s.Name
}

func sideDetail(has bool, st model.TunnelStatus) string {
	if !has {
		return "no report from this side yet"
	}
	if st.LastError != "" {
		return st.LastError
	}
	if st.DownReason != "" {
		return st.DownReason
	}
	return string(st.State)
}

func reasonText(c Check, t model.Tunnel) string {
	switch c.Name {
	case "config":
		return "تنظیمات تونل نامعتبر است: " + c.Detail
	case "entry.agent":
		return "ایجنت سمت ورودی آفلاین است"
	case "exit.agent":
		return "ایجنت سمت خروجی آفلاین است"
	case "entry.tunnel":
		return "تونل در سمت ورودی برقرار نیست: " + c.Detail
	case "exit.tunnel":
		return "تونل در سمت خروجی برقرار نیست: " + c.Detail
	case "probe":
		return "پروب سرتاسری پاسخ نداد (کاریر برپاست اما مسیر سالم نیست)"
	case "listeners":
		if c.OK {
			return ""
		}
		return "پورت‌های ورودی گوش نمی‌دهند: " + strings.TrimPrefix(c.Detail, "not listening: ")
	case "backends":
		if c.OK {
			return ""
		}
		return "بک‌اند خروجی پاسخ نمی‌دهد: " + strings.TrimPrefix(c.Detail, "no live backend on ports: ")
	case "loss":
		if c.OK {
			return ""
		}
		return "افت بسته بالاست: " + c.Detail
	}
	return c.Name + ": " + c.Detail
}

// ---- live monitors ------------------------------------------------------

type usagePair struct{ tx, rx int64 }

var usageMu sync.Mutex

// flushUsage turns reported byte totals into deltas and stores them.
func (a *App) flushUsage() {
	usageMu.Lock()
	defer usageMu.Unlock()
	if a.usageLast == nil {
		a.usageLast = map[string]usagePair{}
	}
	reports := a.hub.Reports()
	for _, rep := range reports {
		for _, ts := range rep.Tunnels {
			cur := usagePair{tx: ts.TxBytes, rx: ts.RxBytes}
			last := a.usageLast[ts.ID+"/"+rep.ServerID]
			if cur.tx >= last.tx && cur.rx >= last.rx {
				a.store.AddUsage(ts.ID, cur.tx-last.tx, cur.rx-last.rx)
			}
			a.usageLast[ts.ID+"/"+rep.ServerID] = cur
		}
	}
}

// checkTunnels emits events when a tunnel changes state.
func (a *App) checkTunnels(last map[string]model.TunnelState) {
	servers, _ := a.store.ListServers()
	tunnels, _ := a.store.ListTunnels()
	srvByID := map[string]model.Server{}
	for _, s := range servers {
		srvByID[s.ID] = s
	}
	reports := a.hub.Reports()
	for _, t := range tunnels {
		sides := map[string]model.TunnelStatus{}
		for _, side := range []string{t.Entry, t.Exit} {
			if r, ok := reports[side]; ok {
				for _, ts := range r.Tunnels {
					if ts.ID == t.ID {
						sides[side] = ts
					}
				}
			}
		}
		st := aggregateStatus(t, srvByID, sides)
		prev := last[t.ID]
		if prev == "" {
			prev = model.StateStopped
		}
		if prev != st.State {
			last[t.ID] = st.State
			a.recordTransition(t, prev, st.State, st)
		}
		a.checkTunnelAlerts(t, st)
	}
}

// checkTunnelAlerts handles the alerts that are not tied to a single
// transition: the delayed down alert, the unstable-tunnel alert and the
// streams-nearly-full warning.
func (a *App) checkTunnelAlerts(t model.Tunnel, st model.TunnelStatus) {
	if st.State == model.StateDown {
		a.maybeAlertDown(t, st)
	} else {
		a.alertMu.Lock()
		if a.downSince != nil {
			delete(a.downSince, t.ID)
		}
		if a.downAlerted != nil {
			delete(a.downAlerted, t.ID)
		}
		a.alertMu.Unlock()
	}
	if st.StreamsMax > 0 {
		pct := st.Streams * 100 / st.StreamsMax
		a.alertMu.Lock()
		if a.streamFullWarn == nil {
			a.streamFullWarn = map[string]bool{}
		}
		warned := a.streamFullWarn[t.ID]
		if pct >= 80 && !warned {
			a.streamFullWarn[t.ID] = true
			a.alertMu.Unlock()
			if a.alertsEnabled() && !a.inQuietPeriod() {
				a.notifyTelegram(fmt.Sprintf("⚠️ تونل «%s» نزدیک سقف استریم است: %d از %d استریم (%d%%)", t.Name, st.Streams, st.StreamsMax, pct))
			}
			a.store.AddEvent(model.Event{Kind: "tunnel", Level: "warn", Subject: t.ID,
				Message: fmt.Sprintf("%s is at %d%% of its stream limit (%d/%d)", t.Name, pct, st.Streams, st.StreamsMax)})
		} else {
			if pct < 70 {
				a.streamFullWarn[t.ID] = false
			}
			a.alertMu.Unlock()
		}
	}
}

// maybeAlertDown sends the down alert only after the tunnel has stayed down
// for the configured wait (alert_down_after_sec), and only once per episode.
func (a *App) maybeAlertDown(t model.Tunnel, st model.TunnelStatus) {
	a.alertMu.Lock()
	if a.downSince == nil {
		a.downSince = map[string]time.Time{}
	}
	if a.downAlerted == nil {
		a.downAlerted = map[string]bool{}
	}
	since, ok := a.downSince[t.ID]
	if !ok {
		since = time.Now()
		a.downSince[t.ID] = since
	}
	if a.downAlerted[t.ID] || time.Since(since) < a.alertDownAfter() {
		a.alertMu.Unlock()
		return
	}
	// Only mark the episode as alerted once the alert actually goes out:
	// a quiet period or a disabled toggle must not swallow it.
	if !a.alertKindEnabled("alert_down") || a.inQuietPeriod() {
		a.alertMu.Unlock()
		return
	}
	a.downAlerted[t.ID] = true
	a.alertMu.Unlock()
	a.notifyTelegram(fmt.Sprintf("❌ تونل %s قطع شد: %s", t.Name, st.DownReason))
}

func (a *App) recordTransition(t model.Tunnel, prev model.TunnelState, state model.TunnelState, st model.TunnelStatus) {
	switch state {
	case model.StateUp:
		a.store.AddEvent(model.Event{Kind: "tunnel", Level: "info", Subject: t.ID, Message: t.Name + " is up", Detail: st.Transport})
		a.hub.Publish("event", map[string]any{"kind": "tunnel", "level": "info", "message": t.Name + " up"})
		if a.alertKindEnabled("alert_up") && !a.inQuietPeriod() {
			a.notifyTelegram(fmt.Sprintf("✅ تونل %s بالا آمد", t.Name))
		}
		a.hub.AppendLog(t.ID, LogLine{At: time.Now(), Level: "info", Source: "panel", Message: "tunnel is up"})
	case model.StateDown:
		if prev == model.StateStopped {
			return
		}
		a.store.AddEvent(model.Event{Kind: "tunnel", Level: "error", Subject: t.ID, Message: t.Name + " went down", Detail: st.DownReason})
		a.hub.Publish("event", map[string]any{"kind": "tunnel", "level": "error", "message": t.Name + " down: " + st.DownReason})
		// The Telegram down alert is delayed (see maybeAlertDown): a flap
		// that recovers inside the wait never pages the operator.
		a.recordDownForUnstable(t)
		a.hub.AppendLog(t.ID, LogLine{At: time.Now(), Level: "error", Source: "panel", Message: "tunnel is down: " + st.DownReason})
	case model.StateDegraded:
		a.store.AddEvent(model.Event{Kind: "tunnel", Level: "warn", Subject: t.ID, Message: t.Name + " is degraded", Detail: st.DownReason})
		if a.alertsEnabled() && !a.inQuietPeriod() {
			a.notifyTelegram(fmt.Sprintf("⚠️ تونل %s نیمه‌سالم است: %s", t.Name, st.DownReason))
		}
	case model.StateStopped:
		a.hub.AppendLog(t.ID, LogLine{At: time.Now(), Level: "info", Source: "panel", Message: "tunnel stopped"})
	}
}

// recordDownForUnstable counts downs in the last hour; more than four means
// the tunnel is flapping and earns one "unstable" alert per hour.
func (a *App) recordDownForUnstable(t model.Tunnel) {
	now := time.Now()
	a.alertMu.Lock()
	if a.downHistory == nil {
		a.downHistory = map[string][]time.Time{}
	}
	hist := append(a.downHistory[t.ID], now)
	var kept []time.Time
	for _, ts := range hist {
		if now.Sub(ts) <= time.Hour {
			kept = append(kept, ts)
		}
	}
	a.downHistory[t.ID] = kept
	if a.unstableAlerted == nil {
		a.unstableAlerted = map[string]time.Time{}
	}
	lastAlert := a.unstableAlerted[t.ID]
	unstable := len(kept) > 4 && now.Sub(lastAlert) > time.Hour
	if unstable {
		a.unstableAlerted[t.ID] = now
	}
	a.alertMu.Unlock()
	if !unstable {
		return
	}
	a.store.AddEvent(model.Event{Kind: "tunnel", Level: "error", Subject: t.ID,
		Message: fmt.Sprintf("%s is unstable: %d downs in the last hour", t.Name, len(kept))})
	if a.alertsEnabled() && !a.inQuietPeriod() {
		a.notifyTelegram(fmt.Sprintf("🔁 تونل «%s» ناپایدار است: %d بار قطع در یک ساعت گذشته", t.Name, len(kept)))
	}
}
