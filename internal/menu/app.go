package menu

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
	"time"
)

// App is the interactive menu: one screen per panel section.
type App struct {
	Client   *Client
	Theme    Theme
	In       *bufio.Reader
	Out      io.Writer
	Version  string
	Endpoint string
	Hostname string
}

// NewApp builds an app around a client.
func NewApp(c *Client, theme Theme, in io.Reader, out io.Writer, version string) *App {
	return &App{Client: c, Theme: theme, In: bufio.NewReader(in), Out: out, Version: version}
}

// Run shows the menu until the operator picks Exit or input ends.
func (a *App) Run() error {
	for {
		st, err := a.fetchState()
		if err != nil {
			return err
		}
		a.clear()
		fmt.Fprint(a.Out, RenderMenu(a.Theme, a.Version, st))
		fmt.Fprintf(a.Out, "\n  %s\n", a.Theme.Dim(fmt.Sprintf("%s · %s · %s", a.Hostname, a.Endpoint, time.Now().Format("15:04:05"))))
		choice := a.ask("\n  انتخاب  Choose")
		switch choice {
		case "1":
			a.servers(st)
		case "2":
			a.tunnels(st)
		case "3":
			a.speedTest(st)
		case "4":
			a.logs(st)
		case "5":
			a.smart(st)
		case "6":
			a.health(st)
		case "7":
			a.settings(st)
		case "8", "q", "exit":
			return nil
		case "":
			// A bare Enter refreshes the screen.
		default:
			a.say("  گزینه‌ی نامعتبر.")
			a.pause()
		}
	}
}

// ---- helpers ------------------------------------------------------------

func (a *App) clear() {
	fmt.Fprint(a.Out, "\x1b[H\x1b[2J")
}

func (a *App) say(format string, args ...any) {
	fmt.Fprintf(a.Out, format+"\n", args...)
}

func (a *App) ask(prompt string) string {
	fmt.Fprintf(a.Out, "%s: ", prompt)
	line, err := a.In.ReadString('\n')
	if err != nil && line == "" {
		return "8"
	}
	return strings.TrimSpace(line)
}

func (a *App) pause() {
	fmt.Fprint(a.Out, a.Theme.Dim("  Enter برای ادامه"))
	_, _ = a.In.ReadString('\n')
}

func (a *App) fetchState() (*State, error) {
	var st State
	if err := a.Client.Get("/api/state", &st); err != nil {
		return nil, err
	}
	return &st, nil
}

func (a *App) header(title string) {
	a.clear()
	fmt.Fprint(a.Out, a.Theme.Paint(ansiCyan, Banner(a.Version)))
	fmt.Fprintf(a.Out, "  %s\n\n", a.Theme.Bold(title))
}

// pick parses a menu number in [0, n]; 0 means back.
func (a *App) pick(prompt string, n int) int {
	choice := a.ask(prompt)
	if choice == "" || choice == "q" {
		return 0
	}
	i, err := strconv.Atoi(choice)
	if err != nil || i < 0 || i > n {
		return -1
	}
	return i
}

// ---- servers ------------------------------------------------------------

func (a *App) servers(st *State) {
	for {
		a.header("سرورها  Servers")
		for i, s := range st.Servers {
			level := LevelBad
			state := "آفلاین"
			if s.Online {
				level, state = LevelOK, "آنلاین"
			}
			fmt.Fprintf(a.Out, "  %s) %-14s %s %-8s %-14s %s:%d  %s\n",
				a.Theme.Bold(fmt.Sprint(i+1)), s.Name, a.Theme.Dot(level), state,
				roleWord(s.Role), s.Address, agentPort(s.AgentPort), s.Version)
		}
		if len(st.Servers) == 0 {
			a.say("  هنوز سروری اضافه نشده است.")
		}
		i := a.pick("\n  شماره‌ی سرور (0 بازگشت)", len(st.Servers))
		if i <= 0 {
			return
		}
		a.serverDetail(st, st.Servers[i-1])
		st, _ = a.fetchState()
		if st == nil {
			return
		}
	}
}

func (a *App) serverDetail(st *State, s Server) {
	a.header("سرور  " + s.Name)
	level := LevelBad
	if s.Online {
		level = LevelOK
	}
	fmt.Fprintf(a.Out, "  وضعیت: %s\n", a.Theme.StatusText(level, map[bool]string{true: "آنلاین", false: "آفلاین"}[s.Online]))
	a.say("  نقش: %s", roleWord(s.Role))
	a.say("  آدرس: %s:%d", s.Address, agentPort(s.AgentPort))
	if s.Reverse {
		a.say("  اتصال معکوس: بله")
	}
	if s.Version != "" {
		a.say("  نسخه: %s — %s/%s", s.Version, s.OS, s.Arch)
	}
	if s.Online {
		a.say("  بار: CPU %.0f%% — RAM %.0f%% — load %.2f", s.CPUPct, s.RAMPct, s.Load1)
	} else if !s.LastSeen.IsZero() {
		a.say("  آخرین تماس: %s پیش", Ago(int64(time.Since(s.LastSeen).Seconds())))
	}
	var used []string
	for _, t := range st.Tunnels {
		if t.Entry == s.ID {
			used = append(used, t.Name+" (ورودی)")
		}
		if t.Exit == s.ID {
			used = append(used, t.Name+" (خروجی)")
		}
	}
	if len(used) > 0 {
		a.say("  تونل‌ها: %s", strings.Join(used, "، "))
	}

	fmt.Fprint(a.Out, "\n  "+a.Theme.Dim("r) اتصال مجدد  Reconnect   Enter) بازگشت")+"\n")
	if a.ask("  ") != "r" {
		return
	}
	if err := a.Client.Post("/api/servers/"+esc(s.ID)+"/reconnect", map[string]any{}, nil); err != nil {
		a.say("  %s %v", a.Theme.Bad("خطا:"), err)
	} else {
		a.say("  %s", a.Theme.Good("درخواست اتصال مجدد فرستاده شد."))
	}
	a.pause()
}

// ---- tunnels ------------------------------------------------------------

func (a *App) tunnels(st *State) {
	for {
		a.header("تونل‌ها  Tunnels")
		for i, t := range st.Tunnels {
			lv := stateLevel(t.Status.State)
			fmt.Fprintf(a.Out, "  %s) %-14s %s %-12s %-8s %s ← %s\n",
				a.Theme.Bold(fmt.Sprint(i+1)), t.Name, a.Theme.Dot(lv),
				StateWord(t.Status.State), string(t.Transport),
				ServerName(st, t.Entry), ServerName(st, t.Exit))
		}
		if len(st.Tunnels) == 0 {
			a.say("  هنوز تونلی ساخته نشده است.")
		}
		i := a.pick("\n  شماره‌ی تونل (0 بازگشت)", len(st.Tunnels))
		if i <= 0 {
			return
		}
		a.tunnelDetail(st, st.Tunnels[i-1])
		st, _ = a.fetchState()
		if st == nil {
			return
		}
	}
}

func (a *App) tunnelDetail(st *State, t Tunnel) {
	for {
		a.header("تونل  " + t.Name)
		lv := stateLevel(t.Status.State)
		fmt.Fprintf(a.Out, "  وضعیت: %s\n", a.Theme.StatusText(lv, StateWord(t.Status.State)))
		a.say("  مسیر: %s ← %s", ServerName(st, t.Entry), ServerName(st, t.Exit))
		a.say("  حامل: %s (پورت %d)", t.Transport, t.CarrierPort)
		if t.Status.Active != "" && t.Status.Active != string(t.Transport) {
			a.say("  حامل فعال: %s", t.Status.Active)
		}
		if t.Status.RTTms > 0 || t.Status.LossPct > 0 {
			a.say("  RTT: %.1f ms — افت: %.1f%%", t.Status.RTTms, t.Status.LossPct)
		}
		if t.Status.DownReason != "" {
			a.say("  علت قطعی: %s", a.Theme.Warn(t.Status.DownReason))
		} else if t.Status.LastError != "" {
			a.say("  آخرین خطا: %s", a.Theme.Warn(t.Status.LastError))
		}
		a.say("  ترافیک امروز: %s ↑ — %s ↓", Bytes(t.TodayTx), Bytes(t.TodayRx))
		for _, f := range t.Forwards {
			a.say("  پورت: %d/%s → %s", f.ListenPort, proto(f.Protocol), strings.Join(f.Backends, "، "))
		}
		for _, p := range CheckProblems(t) {
			a.say("  %s %s", a.Theme.Bad("✗"), p)
		}

		fmt.Fprint(a.Out, "\n  "+a.Theme.Dim("s) روشن/خاموش  r) ری‌استارت  t) تست سرعت  l) لاگ‌ها  0) بازگشت")+"\n")
		switch a.ask("  ") {
		case "s":
			want := !t.Enabled
			err := a.Client.Post("/api/tunnels/"+esc(t.ID)+"/toggle", map[string]any{"enabled": want}, nil)
			a.report(err, "تونل روشن شد.", "تونل خاموش شد.")
			a.pause()
		case "r":
			err := a.Client.Post("/api/tunnels/"+esc(t.ID)+"/restart", map[string]any{}, nil)
			a.report(err, "ری‌استارت درخواست شد.", "")
			a.pause()
		case "t":
			a.runSpeed(t)
		case "l":
			a.tunnelLogs(t)
		default:
			return
		}
		fresh, err := a.fetchState()
		if err != nil {
			return
		}
		for _, x := range fresh.Tunnels {
			if x.ID == t.ID {
				t = x
			}
		}
	}
}

func (a *App) report(err error, okMsg, okMsg2 string) {
	if err != nil {
		a.say("  %s %v", a.Theme.Bad("خطا:"), err)
		return
	}
	if okMsg2 != "" {
		a.say("  %s", a.Theme.Good(okMsg2))
		return
	}
	a.say("  %s", a.Theme.Good(okMsg))
}

// ---- speed test ---------------------------------------------------------

func (a *App) speedTest(st *State) {
	a.header("تست سرعت  Speed test")
	var ready []Tunnel
	for _, t := range st.Tunnels {
		if t.Status.State == "up" {
			ready = append(ready, t)
		}
	}
	if len(ready) == 0 {
		a.say("  هیچ تونلی برقرار نیست؛ تست سرعت از مسیر تونل ممکن نیست.")
		a.pause()
		return
	}
	for i, t := range ready {
		a.say("  %d) %-14s %s ← %s  (%s)", i+1, t.Name,
			ServerName(st, t.Entry), ServerName(st, t.Exit), string(t.Transport))
	}
	i := a.pick("\n  شماره‌ی تونل (0 بازگشت)", len(ready))
	if i <= 0 {
		return
	}
	a.runSpeed(ready[i-1])
}

func (a *App) runSpeed(t Tunnel) {
	a.header("تست سرعت  " + t.Name)
	var started struct {
		Command string `json:"command"`
	}
	if err := a.Client.Post("/api/tunnels/"+esc(t.ID)+"/speedtest", map[string]any{"streams": 4, "seconds": 10}, &started); err != nil {
		a.say("  %s %v", a.Theme.Bad("خطا:"), err)
		a.pause()
		return
	}
	if started.Command == "" {
		a.say("  %s", a.Theme.Bad("پنل شناسه‌ی دستور را برنگرداند."))
		a.pause()
		return
	}
	a.say("  در حال اجرا (۴ جریان، ۱۰ ثانیه)…")
	deadline := time.Now().Add(90 * time.Second)
	for time.Now().Before(deadline) {
		var c Command
		if err := a.Client.Get("/api/commands/"+esc(started.Command), &c); err == nil && c.Done {
			var res SpeedResult
			if jsonUnmarshal(c.Result, &res) && res.Mbps > 0 {
				a.say("  %s %s", a.Theme.Good("نتیجه:"), a.Theme.Bold(fmt.Sprintf("%.1f Mbps", res.Mbps)))
				if res.RTTms > 0 {
					a.say("  RTT: %.1f ms", res.RTTms)
				}
			} else {
				a.say("  %s نتیجه‌ای برنگشت (%s)", a.Theme.Warn("!"), strings.TrimSpace(c.Result))
			}
			a.pause()
			return
		}
		time.Sleep(time.Second)
	}
	a.say("  %s", a.Theme.Bad("زمان تست تمام شد؛ ایجنت پاسخ نداد."))
	a.pause()
}

// ---- logs ---------------------------------------------------------------

func (a *App) logs(st *State) {
	a.header("لاگ‌ها  Logs")
	if len(st.Events) == 0 {
		a.say("  هنوز رویدادی ثبت نشده است.")
	} else {
		for i := len(st.Events) - 1; i >= 0; i-- {
			e := st.Events[i]
			fmt.Fprintf(a.Out, "  %s  %-7s %-18s %s\n",
				e.At.Format("15:04:05"), levelPaint(a.Theme, e.Level, e.Kind), truncate(e.Subject, 18), e.Message)
		}
	}
	fmt.Fprint(a.Out, "\n  "+a.Theme.Dim("t) لاگ یک تونل  0) بازگشت")+"\n")
	if a.ask("  ") != "t" {
		return
	}
	for i, t := range st.Tunnels {
		a.say("  %d) %s", i+1, t.Name)
	}
	i := a.pick("  شماره‌ی تونل", len(st.Tunnels))
	if i <= 0 {
		return
	}
	a.tunnelLogs(st.Tunnels[i-1])
}

func (a *App) tunnelLogs(t Tunnel) {
	a.header("لاگ تونل  " + t.Name)
	var lines []LogLine
	if err := a.Client.Get("/api/tunnels/"+esc(t.ID)+"/logs", &lines); err != nil {
		a.say("  %s %v", a.Theme.Bad("خطا:"), err)
		a.pause()
		return
	}
	if len(lines) == 0 {
		a.say("  خطی در بافر نیست.")
	} else {
		for _, l := range lines {
			fmt.Fprintf(a.Out, "  %s  %-7s %s\n", l.At.Format("15:04:05"), levelPaint(a.Theme, l.Level, l.Source), l.Message)
		}
	}
	a.pause()
}

// ---- smart routing ------------------------------------------------------

func (a *App) smart(st *State) {
	a.header("مسیریابی هوشمند  Smart routing")
	groups := map[string][]Tunnel{}
	for _, t := range st.Tunnels {
		if t.SmartGroup != "" {
			groups[t.SmartGroup] = append(groups[t.SmartGroup], t)
		}
	}
	if len(groups) == 0 {
		a.say("  هیچ تونلی در گروه Smart نیست. در پنل، تونل‌های هم‌مسیر را در یک گروه بگذارید.")
		a.pause()
		return
	}
	names := make([]string, 0, len(groups))
	for g := range groups {
		names = append(names, g)
	}
	sort.Strings(names)
	byID := map[string]Tunnel{}
	for _, t := range st.Tunnels {
		byID[t.ID] = t
	}
	for _, g := range names {
		members := groups[g]
		active := ""
		for _, t := range members {
			if t.Status.Smart != nil && t.Status.Smart.Active != "" {
				active = t.Status.Smart.Active
				break
			}
		}
		lv := LevelWarn
		label := active
		if active != "" {
			lv = LevelOK
			label = byID[active].Name
		} else {
			label = "بدون مسیر فعال"
		}
		a.say("\n  %s  %s %s", a.Theme.Bold(g), a.Theme.Dot(lv), label)
		for _, t := range members {
			if t.Status.Smart == nil {
				continue
			}
			for _, c := range t.Status.Smart.Candidates {
				mark := " "
				if c.TunnelID == active {
					mark = a.Theme.Good("→")
				}
				name := byID[c.TunnelID].Name
				a.say("    %s %-14s score %.1f  RTT %.1f ms  افت %.1f%%", mark, name, c.Score, c.RTTms, c.LossPct)
			}
			if !t.Status.Smart.LastSwitch.IsZero() {
				a.say("    %s", a.Theme.Dim("آخرین سوییچ: "+Ago(int64(time.Since(t.Status.Smart.LastSwitch).Seconds()))+" پیش — "+t.Status.Smart.SwitchReason))
			}
		}
	}
	a.say("\n  %s", a.Theme.Dim("مسیر فعال را موتور انتخاب روی ایجنت‌ها تعیین می‌کند؛ این صفحه فقط وضعیت را نشان می‌دهد."))
	a.pause()
}

// ---- health -------------------------------------------------------------

func (a *App) health(st *State) {
	a.header("سلامت  Health")
	a.say("  %s", a.Theme.Dim("هر تونل: وضعیت، حامل، تأخیر، افت و چک‌ها — همان چیزی که صفحه‌ی سلامت پنل نشان می‌دهد."))
	a.say("")
	for _, line := range HealthTable(a.Theme, st) {
		a.say("%s", line)
	}
	a.say("")
	a.say("  %s", a.Theme.Bold("مشکل‌ها و علت‌ها"))
	for _, line := range HealthProblems(a.Theme, st) {
		a.say("%s", line)
	}
	fmt.Fprint(a.Out, "\n  "+a.Theme.Dim("d) تشخیص  Diagnose   0) بازگشت")+"\n")
	if a.ask("  ") != "d" {
		return
	}
	if err := a.Client.Post("/api/health/diagnose", map[string]any{}, nil); err != nil {
		a.say("  %s %v", a.Theme.Bad("خطا:"), err)
	} else {
		a.say("  %s", a.Theme.Good("تشخیص به ایجنت‌ها فرستاده شد؛ چند ثانیه بعد دوباره صفحه‌ی سلامت را باز کنید."))
	}
	a.pause()
}

// ---- settings -----------------------------------------------------------

func (a *App) settings(st *State) {
	a.header("تنظیمات  Settings")
	a.say("  نسخه: %s", st.Info.Version)
	a.say("  آپ‌تایم پنل: %s", Ago(st.Info.UptimeSec))
	a.say("  API محلی: %s", a.Endpoint)
	a.say("  ماژول‌های فعال: %s", strings.Join(st.Info.Modules, "، "))
	if st.Info.PanelTLS {
		a.say("  کوکی امن (HTTPS): بله")
	} else {
		a.say("  کوکی امن (HTTPS): نه — پنل پشت TLS نیست")
	}
	cfg := a.configSummary()
	for _, line := range cfg {
		a.say("  %s", line)
	}
	fmt.Fprint(a.Out, "\n  "+a.Theme.Dim("c) بررسی به‌روزرسانی   0) بازگشت")+"\n")
	if a.ask("  ") != "c" {
		return
	}
	var up struct {
		Current string `json:"current"`
		Latest  string `json:"latest"`
		URL     string `json:"url"`
		Error   string `json:"error"`
	}
	if err := a.Client.Get("/api/update/check", &up); err != nil {
		a.say("  %s %v", a.Theme.Bad("خطا:"), err)
	} else if up.Error != "" {
		a.say("  %s %s", a.Theme.Warn("!"), up.Error)
	} else if up.Latest != "" && up.Latest != up.Current {
		a.say("  %s نسخه‌ی تازه: %s (فعلی %s) — %s", a.Theme.Warn("!"), up.Latest, up.Current, up.URL)
	} else {
		a.say("  %s", a.Theme.Good("نسخه به‌روز است."))
	}
	a.pause()
}

// configSummary reads the panel settings the menu can show without secrets.
func (a *App) configSummary() []string {
	var out []string
	var raw map[string]any
	if err := a.Client.Get("/api/settings", &raw); err != nil {
		return []string{"تنظیمات خوانده نشد: " + err.Error()}
	}
	keys := make([]string, 0, len(raw))
	for k := range raw {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		v, ok := raw[k]
		if !ok || v == nil {
			continue
		}
		s := fmt.Sprintf("%v", v)
		if strings.TrimSpace(s) == "" {
			continue
		}
		if strings.Contains(strings.ToLower(k), "token") || strings.Contains(strings.ToLower(k), "secret") || strings.Contains(strings.ToLower(k), "password") {
			s = "•••"
		}
		out = append(out, fmt.Sprintf("%s = %s", k, truncate(s, 60)))
	}
	if len(out) == 0 {
		return []string{"تنظیماتی ثبت نشده است."}
	}
	return out
}

// ---- small formatters ---------------------------------------------------

func roleWord(role string) string {
	switch role {
	case "entry":
		return "ورودی"
	case "exit":
		return "خروجی"
	case "both":
		return "ورودی+خروجی"
	default:
		return role
	}
}

func agentPort(p int) int {
	if p <= 0 {
		return 29001
	}
	return p
}

func proto(p string) string {
	if p == "" {
		return "tcp"
	}
	return p
}

func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}

func levelPaint(t Theme, level, s string) string {
	switch level {
	case "error":
		return t.Bad(s)
	case "warn":
		return t.Warn(s)
	default:
		return t.Dim(s)
	}
}

func jsonUnmarshal(s string, out any) bool {
	return strings.TrimSpace(s) != "" && json.Unmarshal([]byte(s), out) == nil
}
