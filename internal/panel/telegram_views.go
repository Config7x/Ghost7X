package panel

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"ghost7x/internal/model"
)

// Settings the bot keeps: an alert mute deadline and the periodic report period.
const (
	settingTelegramMute   = "telegram_mute_until"
	settingTelegramReport = "telegram_report"
)

// Servers renders /servers: every server with its live state.
func (b *telegramBackend) Servers(ctx context.Context) string {
	servers, err := b.a.store.ListServers()
	if err != nil {
		return "فهرست سرورها خوانده نشد: " + err.Error()
	}
	if len(servers) == 0 {
		return "هنوز سروری اضافه نشده است."
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, "سرورها (%d):\n", len(servers))
	for _, s := range servers {
		fmt.Fprintf(&sb, "• %s — %s — %s — %s:%d", s.Name, tgServerState(s), model.RoleLabel(s.Role, "fa"), s.Address, agentPort(s))
		if s.Reverse {
			sb.WriteString(" — اتصال معکوس")
		}
		sb.WriteString("\n")
	}
	return strings.TrimRight(sb.String(), "\n")
}

// Server renders /server NAME: one server in detail.
func (b *telegramBackend) Server(ctx context.Context, name string) (string, error) {
	servers, err := b.a.store.ListServers()
	if err != nil {
		return "", err
	}
	var srv model.Server
	found := false
	for _, s := range servers {
		if strings.EqualFold(s.Name, name) || s.ID == name {
			srv, found = s, true
			break
		}
	}
	if !found {
		return "", fmt.Errorf("سروری با نام %q پیدا نشد", name)
	}

	var sb strings.Builder
	fmt.Fprintf(&sb, "سرور %s — %s\n", srv.Name, tgServerState(srv))
	fmt.Fprintf(&sb, "نقش: %s\n", model.RoleLabel(srv.Role, "fa"))
	fmt.Fprintf(&sb, "آدرس: %s:%d\n", srv.Address, agentPort(srv))
	link := string(srv.LinkTransport)
	if link == "" {
		link = "auto"
	}
	fmt.Fprintf(&sb, "حامل لینک پنل: %s", link)
	if srv.Reverse {
		sb.WriteString(" (اتصال معکوس)")
	}
	sb.WriteString("\n")
	if srv.Version != "" || srv.OS != "" {
		fmt.Fprintf(&sb, "نسخه: %s — %s/%s\n", orDash(srv.Version), orDash(srv.OS), orDash(srv.Arch))
	}
	if srv.PublicIP != "" {
		fmt.Fprintf(&sb, "IP عمومی: %s\n", srv.PublicIP)
	}
	if srv.Online {
		fmt.Fprintf(&sb, "بار: CPU %.0f%% — RAM %.0f%% — load %.2f\n", srv.CPUPct, srv.RAMPct, srv.Load1)
		fmt.Fprintf(&sb, "آپ‌تایم: %s\n", tgUptime(srv.UptimeSec))
	} else if !srv.LastSeen.IsZero() {
		fmt.Fprintf(&sb, "آخرین تماس: %s پیش\n", tgAgo(time.Since(srv.LastSeen)))
	}

	tunnels, _ := b.a.store.ListTunnels()
	var used []string
	for _, t := range tunnels {
		switch srv.ID {
		case t.Entry:
			used = append(used, t.Name+" (ورودی)")
		case t.Exit:
			used = append(used, t.Name+" (خروجی)")
		}
	}
	if len(used) == 0 {
		sb.WriteString("در هیچ تونلی استفاده نمی‌شود.")
	} else {
		fmt.Fprintf(&sb, "تونل‌ها: %s", strings.Join(used, "، "))
	}
	return strings.TrimRight(sb.String(), "\n"), nil
}

// Tunnels renders /tunnels: every tunnel with its live state.
func (b *telegramBackend) Tunnels(ctx context.Context) string {
	tunnels, err := b.a.store.ListTunnels()
	if err != nil {
		return "فهرست تونل‌ها خوانده نشد: " + err.Error()
	}
	if len(tunnels) == 0 {
		return "هنوز تونلی ساخته نشده است."
	}
	st := b.a.buildState()
	live := map[string]tunnelView{}
	for _, v := range st.Tunnels {
		live[v.ID] = v
	}
	servers, _ := b.a.store.ListServers()
	names := map[string]string{}
	for _, s := range servers {
		names[s.ID] = s.Name
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, "تونل‌ها (%d):\n", len(tunnels))
	for _, t := range tunnels {
		state := model.StateStopped
		if v, ok := live[t.ID]; ok {
			state = v.Status.State
		}
		fmt.Fprintf(&sb, "• %s — %s — %s ← %s — %s\n", t.Name, tgState(state),
			orDash(names[t.Entry]), orDash(names[t.Exit]), t.Transport)
	}
	return strings.TrimRight(sb.String(), "\n")
}

// Tunnel renders /tunnel NAME: one tunnel in detail.
func (b *telegramBackend) Tunnel(ctx context.Context, name string) (string, error) {
	tunnels, err := b.a.store.ListTunnels()
	if err != nil {
		return "", err
	}
	var tun model.Tunnel
	found := false
	for _, t := range tunnels {
		if strings.EqualFold(t.Name, name) || t.ID == name {
			tun, found = t, true
			break
		}
	}
	if !found {
		return "", fmt.Errorf("تونلی با نام %q پیدا نشد", name)
	}
	servers, _ := b.a.store.ListServers()
	names := map[string]string{}
	for _, s := range servers {
		names[s.ID] = s.Name
	}
	var v tunnelView
	for _, vv := range b.a.buildState().Tunnels {
		if vv.ID == tun.ID {
			v = vv
		}
	}
	state := model.StateStopped
	if v.ID != "" {
		state = v.Status.State
	}

	var sb strings.Builder
	fmt.Fprintf(&sb, "تونل %s — %s\n", tun.Name, tgState(state))
	fmt.Fprintf(&sb, "مسیر: %s ← %s\n", orDash(names[tun.Entry]), orDash(names[tun.Exit]))
	direction := "مستقیم"
	if tun.EffDirection() == model.Reverse {
		direction = "معکوس"
	}
	fmt.Fprintf(&sb, "حامل: %s (%s) روی پورت %d\n", tun.Transport, direction, tun.CarrierPort)
	if tun.SmartGroup != "" {
		fmt.Fprintf(&sb, "گروه انتخاب مسیر: %s\n", tun.SmartGroup)
	}
	if v.ID != "" {
		if v.Status.Active != "" && v.Status.Active != string(tun.Transport) {
			fmt.Fprintf(&sb, "حامل فعال: %s\n", v.Status.Active)
		}
		if v.Status.RTTms > 0 || v.Status.LossPct > 0 {
			fmt.Fprintf(&sb, "RTT: %.1f ms — افت: %.1f%%\n", v.Status.RTTms, v.Status.LossPct)
		}
		if !v.Status.Since.IsZero() && state == model.StateUp {
			fmt.Fprintf(&sb, "بالا از: %s پیش\n", tgAgo(time.Since(v.Status.Since)))
		}
		if v.Status.DownReason != "" {
			fmt.Fprintf(&sb, "علت قطعی: %s\n", v.Status.DownReason)
		} else if v.Status.LastError != "" {
			fmt.Fprintf(&sb, "آخرین خطا: %s\n", v.Status.LastError)
		}
		fmt.Fprintf(&sb, "ترافیک امروز: %s ارسال — %s دریافت\n", tgBytes(v.TodayTx), tgBytes(v.TodayRx))
	}
	if len(tun.Forwards) == 0 {
		sb.WriteString("هیچ پورت هدایتی ندارد.")
	} else {
		fmt.Fprintf(&sb, "پورت‌ها (%d):\n", len(tun.Forwards))
		for _, f := range tun.Forwards {
			fmt.Fprintf(&sb, "• %d/%s → %s\n", f.ListenPort, f.Proto(), strings.Join(f.Backends, "، "))
		}
	}
	return strings.TrimRight(sb.String(), "\n"), nil
}

// MuteUntil reads the alert mute deadline from the settings.
func (b *telegramBackend) MuteUntil(ctx context.Context) time.Time {
	n, err := strconv.ParseInt(strings.TrimSpace(b.a.store.Setting(settingTelegramMute)), 10, 64)
	if err != nil || n <= 0 {
		return time.Time{}
	}
	return time.Unix(n, 0)
}

// SetMuteUntil stores the alert mute deadline; the zero time clears it.
func (b *telegramBackend) SetMuteUntil(ctx context.Context, until time.Time) error {
	if until.IsZero() {
		return b.a.store.SetSetting(settingTelegramMute, "0")
	}
	return b.a.store.SetSetting(settingTelegramMute, strconv.FormatInt(until.Unix(), 10))
}

// ReportInterval reads the periodic report period from the settings.
func (b *telegramBackend) ReportInterval(ctx context.Context) time.Duration {
	return reportDuration(b.a.store.Setting(settingTelegramReport))
}

// SetReportInterval stores the periodic report period; 0 turns it off.
func (b *telegramBackend) SetReportInterval(ctx context.Context, every time.Duration) error {
	v := "off"
	switch {
	case every >= 24*time.Hour:
		v = "24h"
	case every >= 12*time.Hour:
		v = "12h"
	case every >= 6*time.Hour:
		v = "6h"
	case every > 0:
		return fmt.Errorf("گزارش دوره‌ای فقط 6h، 12h یا 24h می‌تواند باشد")
	}
	return b.a.store.SetSetting(settingTelegramReport, v)
}

// reportDuration maps the stored value to a period.
func reportDuration(v string) time.Duration {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "6", "6h":
		return 6 * time.Hour
	case "12", "12h":
		return 12 * time.Hour
	case "24", "24h", "1d":
		return 24 * time.Hour
	}
	return 0
}

// agentPort is the agent's port with its default.
func agentPort(s model.Server) int {
	if s.AgentPort <= 0 {
		return 29001
	}
	return s.AgentPort
}

func tgServerState(s model.Server) string {
	if s.Online {
		return "آنلاین"
	}
	return "آفلاین"
}

// tgState translates a tunnel state for the bot's messages.
func tgState(st model.TunnelState) string {
	switch st {
	case model.StateUp:
		return "برقرار"
	case model.StateConnecting:
		return "در حال اتصال"
	case model.StateDegraded:
		return "ضعیف"
	case model.StateStopped:
		return "خاموش"
	case model.StatePaused:
		return "متوقف"
	default:
		return "قطع"
	}
}

func orDash(s string) string {
	if strings.TrimSpace(s) == "" {
		return "—"
	}
	return s
}

// tgBytes renders a byte count for the bot.
func tgBytes(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for m := n / unit; m >= unit; m /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(n)/float64(div), "KMGTPE"[exp])
}

// tgAgo renders a duration as days, hours or minutes.
func tgAgo(d time.Duration) string {
	switch {
	case d >= 24*time.Hour:
		return fmt.Sprintf("%d روز", int(d/(24*time.Hour)))
	case d >= time.Hour:
		return fmt.Sprintf("%d ساعت", int(d/time.Hour))
	case d >= time.Minute:
		return fmt.Sprintf("%d دقیقه", int(d/time.Minute))
	default:
		return "کمتر از یک دقیقه"
	}
}

// tgUptime renders an uptime in seconds.
func tgUptime(sec int64) string {
	if sec <= 0 {
		return "—"
	}
	return tgAgo(time.Duration(sec) * time.Second)
}
