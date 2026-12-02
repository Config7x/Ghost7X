package menu

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"ghost7x/internal/model"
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
	// SecretFD is stdin's file descriptor when it is a terminal; askSecret
	// turns terminal echo off while reading. Zero means "not a terminal":
	// secrets are read like any other prompt.
	SecretFD uintptr
	// SystemRestart restarts the panel service; nil uses systemctl. Tests
	// replace it with a fake.
	SystemRestart func() error
	// exitRequested makes Run return cleanly, for actions whose effect drops
	// the panel connection (panel update, panel restart).
	exitRequested bool
}

// NewApp builds an app around a client.
func NewApp(c *Client, theme Theme, in io.Reader, out io.Writer, version string) *App {
	return &App{Client: c, Theme: theme, In: bufio.NewReader(in), Out: out, Version: version}
}

// Run shows the menu until the operator picks Exit or input ends.
func (a *App) Run() error {
	for {
		if a.exitRequested {
			return nil
		}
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

// ask reads one line; EOF behaves like Exit.
func (a *App) ask(prompt string) string {
	s, ok := a.askText(prompt)
	if !ok {
		return "8"
	}
	return s
}

// askText reads one line; ok is false on EOF.
func (a *App) askText(prompt string) (string, bool) {
	fmt.Fprintf(a.Out, "%s: ", prompt)
	line, err := a.In.ReadString('\n')
	if err != nil && line == "" {
		return "", false
	}
	return strings.TrimSpace(line), true
}

// askSecret reads a secret without echoing it back. On a terminal the echo
// is switched off while reading; otherwise it behaves like askText. The
// value is never printed anywhere.
func (a *App) askSecret(prompt string) (string, bool) {
	if a.SecretFD != 0 {
		if restore, ok := secretEchoOff(a.SecretFD); ok {
			fmt.Fprintf(a.Out, "%s: ", prompt)
			line, err := a.In.ReadString('\n')
			restore()
			fmt.Fprint(a.Out, "\n")
			if err != nil && line == "" {
				return "", false
			}
			return strings.TrimSpace(line), true
		}
	}
	return a.askText(prompt)
}

// askInt reads an integer; an empty line returns def.
func (a *App) askInt(prompt string, def int) (int, bool) {
	for {
		s, ok := a.askText(prompt)
		if !ok {
			return def, false
		}
		if s == "" {
			return def, true
		}
		n, err := strconv.Atoi(s)
		if err != nil {
			a.say("  عدد نیست؛ دوباره.")
			continue
		}
		return n, true
	}
}

// askFloat reads a number; an empty line returns def.
func (a *App) askFloat(prompt string, def float64) (float64, bool) {
	for {
		s, ok := a.askText(prompt)
		if !ok {
			return def, false
		}
		if s == "" {
			return def, true
		}
		f, err := strconv.ParseFloat(s, 64)
		if err != nil {
			a.say("  عدد نیست؛ دوباره.")
			continue
		}
		return f, true
	}
}

// confirm asks a yes/no question; y/yes/بله/آره/1 count as yes.
func (a *App) confirm(prompt string) bool {
	s, ok := a.askText(prompt + " (y/n)")
	if !ok {
		return false
	}
	switch strings.ToLower(s) {
	case "y", "yes", "بله", "آره", "1":
		return true
	default:
		return false
	}
}

// confirmName asks the operator to type name exactly, for destructive acts.
func (a *App) confirmName(name string) bool {
	s, ok := a.askText("برای تایید، نام را دقیق تایپ کن")
	if !ok {
		return false
	}
	return s == name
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

// fetchSettings reads GET /api/settings as a plain string map.
func (a *App) fetchSettings() (map[string]string, error) {
	var raw map[string]string
	if err := a.Client.Get("/api/settings", &raw); err != nil {
		return nil, err
	}
	if raw == nil {
		raw = map[string]string{}
	}
	return raw, nil
}

// putSetting writes one setting key.
func (a *App) putSetting(key, value string) error {
	return a.Client.Put("/api/settings", map[string]string{key: value}, nil)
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

// keepFields returns a copy of m with only the listed keys. The panel's
// readJSON rejects unknown fields, so an edit that sends back a whole
// fetched record (which carries view-only keys like "health" or "status")
// must be trimmed to the fields the handler's request struct accepts.
func keepFields(m map[string]any, keys ...string) map[string]any {
	out := map[string]any{}
	for _, k := range keys {
		if v, ok := m[k]; ok {
			out[k] = v
		}
	}
	return out
}

// tunnelPutFields are the JSON keys handleUpdateTunnel accepts (model.Tunnel).
var tunnelPutFields = []string{
	"id", "name", "order", "entry", "exit", "transport", "fallbacks",
	"direction", "entry_listen", "carrier_port", "forwards", "options",
	"enabled", "smart_group", "created_at", "updated_at",
}

// serverPutFields are the JSON keys handleUpdateServer accepts.
var serverPutFields = []string{
	"name", "role", "address", "agent_port", "link_transport", "reverse", "notes",
}

// failed prints an error and reports whether one happened.
func (a *App) failed(err error) bool {
	if err == nil {
		return false
	}
	a.say("  %s %v", a.Theme.Bad("خطا:"), err)
	return true
}

// pickServer lists servers and returns the chosen one; 0 cancels.
func (a *App) pickServer(prompt string, servers []Server, excludeID string) (Server, bool) {
	var list []Server
	for _, s := range servers {
		if s.ID != excludeID {
			list = append(list, s)
		}
	}
	if len(list) == 0 {
		a.say("  سروری نیست.")
		return Server{}, false
	}
	for i, s := range list {
		a.say("  %d) %s  (%s)", i+1, s.Name, s.Address)
	}
	i := a.pick(prompt, len(list))
	if i <= 0 {
		return Server{}, false
	}
	return list[i-1], true
}

// transportHints are the one-line descriptions of each carrier, in the
// order the panel offers them (model.ImplementedTransports).
var transportHints = map[string]string{
	"auto":        "خودکار: tcpmux + kcp + ws هم‌زمان",
	"tcp":         "TCP ساده",
	"tcpmux":      "TCP با مالتی‌پلکس (پیش‌فرض پنل)",
	"ws":          "WebSocket",
	"wss":         "WebSocket روی TLS",
	"ws-mux":      "WebSocket مالتی‌پلکس",
	"wss-mux":     "WebSocket روی TLS، مالتی‌پلکس",
	"quic":        "QUIC روی UDP",
	"kcp":         "KCP روی UDP",
	"udp-kcp-fec": "KCP روی UDP با FEC",
	"pck":         "TCP با لایه‌ی مبهم",
	"stealth":     "PCK + شکل‌دهی زمان/اندازه",
	"paqet":       "KCP داخل سگمنت TCP",
	"xdi":         "ICMP echo",
	"udp":         "UDP ساده",
	"ip-spoof":    "raw IPv4 با سورس جعلی (فقط direct، نیاز به root)",
}

// pickTransport lists the carriers the panel accepts; Enter keeps def.
func (a *App) pickTransport(def string) (string, bool) {
	for i, tr := range model.ImplementedTransports {
		hint := transportHints[string(tr)]
		mark := ""
		if string(tr) == def {
			mark = " ← فعلی"
		}
		a.say("  %d) %-12s %s%s", i+1, string(tr), hint, mark)
	}
	i := a.pick("  شماره‌ی حامل (Enter = "+def+")", len(model.ImplementedTransports))
	if i < 0 {
		return "", false
	}
	if i == 0 {
		return def, true
	}
	return string(model.ImplementedTransports[i-1]), true
}

// showEnroll prints a full agent install command and fixes its origin when
// the panel does not know its public address yet: a command pointing at
// 127.0.0.1 only works on this host, so the operator is offered a public
// base URL (and to save it as the panel_url setting).
func (a *App) showEnroll(title, install string) {
	a.say("  %s", a.Theme.Bold(title))
	origin := installOrigin(install)
	if origin != "" && isLoopbackOrigin(origin) {
		settings, _ := a.fetchSettings()
		public := settings["panel_url"]
		if public == "" {
			suggest := "http://" + a.Hostname + endpointPort(a.Endpoint)
			typed, ok := a.askText("  آدرس عمومی پنل (مثل " + suggest + ") — Enter یعنی همین 127.0.0.1 بماند")
			if ok && strings.TrimSpace(typed) != "" {
				public = strings.TrimRight(strings.TrimSpace(typed), "/")
				if a.confirm("  این آدرس را در تنظیمات پنل ذخیره کنم تا فرمان‌های بعدی درست باشند؟") {
					if err := a.putSetting("panel_url", public); err != nil {
						a.say("  %s ذخیره نشد: %v", a.Theme.Warn("!"), err)
					} else {
						a.say("  %s", a.Theme.Good("panel_url ذخیره شد."))
					}
				}
			}
		}
		if public != "" {
			install = strings.ReplaceAll(install, origin, strings.TrimRight(public, "/"))
		} else {
			a.say("  %s این فرمان فقط روی همین سرور کار می‌کند (127.0.0.1)؛ روی سرور دیگر اول panel_url را در تنظیمات بگذار.", a.Theme.Warn("!"))
		}
	}
	a.say("  %s", install)
	a.say("  %s", a.Theme.Dim("اعتبار توکن: ۳۰ دقیقه."))
}

// installOrigin extracts the base URL out of an install command.
func installOrigin(cmd string) string {
	i := strings.Index(cmd, "/install.sh")
	if i < 0 {
		return ""
	}
	start := strings.LastIndex(cmd[:i], " ")
	if start < 0 {
		return ""
	}
	return cmd[start+1 : i]
}

func isLoopbackOrigin(origin string) bool {
	return strings.Contains(origin, "127.0.0.1") || strings.Contains(origin, "localhost") || strings.Contains(origin, "[::1]")
}

// endpointPort returns ":8443" for an endpoint like http://127.0.0.1:8443.
func endpointPort(endpoint string) string {
	rest := strings.TrimPrefix(strings.TrimPrefix(endpoint, "http://"), "https://")
	_, port, err := net.SplitHostPort(rest)
	if err != nil || port == "" {
		return ":8443"
	}
	return ":" + port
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
		fmt.Fprint(a.Out, "\n  "+a.Theme.Dim("a) افزودن سرور  Add   0) بازگشت")+"\n")
		choice := a.ask("  شماره‌ی سرور")
		if choice == "a" {
			a.addServer()
			st, _ = a.fetchState()
			if st == nil {
				return
			}
			continue
		}
		if choice == "" || choice == "0" || choice == "q" || choice == "8" {
			return
		}
		i, err := strconv.Atoi(choice)
		if err != nil || i < 1 || i > len(st.Servers) {
			a.say("  گزینه‌ی نامعتبر.")
			a.pause()
			continue
		}
		a.serverDetail(st, st.Servers[i-1].ID)
		st, _ = a.fetchState()
		if st == nil {
			return
		}
	}
}

// serverRow finds a server by ID in the state.
func serverRow(st *State, id string) (Server, bool) {
	for _, s := range st.Servers {
		if s.ID == id {
			return s, true
		}
	}
	return Server{}, false
}

func (a *App) serverDetail(st *State, id string) {
	for {
		s, ok := serverRow(st, id)
		if !ok {
			a.say("  سرور دیگر نیست.")
			a.pause()
			return
		}
		a.header("سرور  " + s.Name)
		level := LevelBad
		if s.Online {
			level = LevelOK
		}
		fmt.Fprintf(a.Out, "  وضعیت: %s\n", a.Theme.StatusText(level, map[bool]string{true: "آنلاین", false: "آفلاین"}[s.Online]))
		a.say("  نقش: %s", roleWord(s.Role))
		a.say("  آدرس: %s:%d", s.Address, agentPort(s.AgentPort))
		if s.LinkTransport != "" {
			a.say("  حامل لینک: %s", s.LinkTransport)
		}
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

		fmt.Fprint(a.Out, "\n  "+a.Theme.Dim("r) اتصال مجدد   e) ویرایش   o) فرمان نصب   k) چرخش سکرت   v) اتصال معکوس   d) حذف   0) بازگشت")+"\n")
		switch a.ask("  ") {
		case "r":
			var res struct {
				Install string `json:"install"`
			}
			if err := a.Client.Post("/api/servers/"+esc(s.ID)+"/reconnect", map[string]any{}, &res); err != nil {
				a.say("  %s %v", a.Theme.Bad("خطا:"), err)
			} else {
				a.say("  %s", a.Theme.Good("کلید قدیمی ایجنت باطل شد؛ با فرمان تازه دوباره نصبش کن."))
				if res.Install != "" {
					a.showEnroll("فرمان نصب تازه", res.Install)
				}
			}
			a.pause()
		case "e":
			a.editServer(st, s)
			a.pause()
		case "o":
			var res struct {
				Install string `json:"install"`
			}
			if err := a.Client.Post("/api/servers/"+esc(s.ID)+"/enroll", map[string]any{}, &res); err != nil {
				a.say("  %s %v", a.Theme.Bad("خطا:"), err)
			} else {
				a.showEnroll("فرمان نصب", res.Install)
			}
			a.pause()
		case "k":
			var res struct {
				Install string `json:"install"`
				Note    string `json:"note"`
			}
			if err := a.Client.Post("/api/servers/"+esc(s.ID)+"/rotate", map[string]any{}, &res); err != nil {
				a.say("  %s %v", a.Theme.Bad("خطا:"), err)
			} else {
				a.say("  %s سکرت ایجنت عوض شد؛ ایجنت را با فرمان تازه دوباره نصب کن.", a.Theme.Warn("!"))
				if res.Install != "" {
					a.showEnroll("فرمان نصب تازه", res.Install)
				}
			}
			a.pause()
		case "v":
			var res struct {
				Reverse bool `json:"reverse"`
			}
			if err := a.Client.Post("/api/servers/"+esc(s.ID)+"/reverse", map[string]any{"enabled": !s.Reverse}, &res); err != nil {
				a.say("  %s %v", a.Theme.Bad("خطا:"), err)
			} else if res.Reverse {
				a.say("  %s اتصال معکوس روشن شد.", a.Theme.Good("✓"))
			} else {
				a.say("  %s اتصال معکوس خاموش شد.", a.Theme.Good("✓"))
			}
			a.pause()
		case "d":
			if a.deleteServer(st, s) {
				return
			}
			a.pause()
		default:
			return
		}
		fresh, err := a.fetchState()
		if err != nil {
			return
		}
		st = fresh
	}
}

// addServer creates a server and shows its install command right away.
func (a *App) addServer() {
	a.header("افزودن سرور  Add server")
	name, ok := a.askText("  نام")
	if !ok || name == "" {
		a.say("  لغو شد.")
		a.pause()
		return
	}
	addr, ok := a.askText("  آدرس (IP یا هاست)")
	if !ok || addr == "" {
		a.say("  لغو شد.")
		a.pause()
		return
	}
	a.say("  نقش: 1) ورودی+خروجی  2) ورودی  3) خروجی")
	role := "both"
	switch a.pick("  شماره‌ی نقش (Enter = ۱)", 3) {
	case 2:
		role = "entry"
	case 3:
		role = "exit"
	}
	port, ok := a.askInt("  پورت ایجنت [29001]", 29001)
	if !ok || port < 1 || port > 65535 {
		a.say("  پورت نامعتبر؛ لغو شد.")
		a.pause()
		return
	}
	link, ok := a.askText("  حامل لینک (Enter = پیش‌فرض)")
	if !ok {
		a.say("  لغو شد.")
		a.pause()
		return
	}
	notes, ok := a.askText("  یادداشت (Enter = خالی)")
	if !ok {
		a.say("  لغو شد.")
		a.pause()
		return
	}
	body := map[string]any{
		"name": name, "address": addr, "role": role,
		"agent_port": port, "link_transport": link, "notes": notes,
	}
	var res struct {
		Server struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"server"`
		Secret  string `json:"secret"`
		Install string `json:"install"`
	}
	if err := a.Client.Post("/api/servers", body, &res); err != nil {
		a.say("  %s %v", a.Theme.Bad("خطا:"), err)
		a.pause()
		return
	}
	a.say("  %s سرور %s ساخته شد.", a.Theme.Good("✓"), res.Server.Name)
	if res.Secret != "" {
		a.say("  سکرت ایجنت (فقط یک بار نشان داده می‌شود): %s", res.Secret)
	}
	if res.Install != "" {
		a.showEnroll("فرمان نصب", res.Install)
	}
	a.pause()
}

// editServer edits one server field by field, keeping every untouched field
// exactly as the panel stored it (the full record is fetched first).
func (a *App) editServer(st *State, s Server) {
	var list []map[string]any
	if err := a.Client.Get("/api/servers", &list); err != nil {
		a.say("  %s %v", a.Theme.Bad("خطا:"), err)
		return
	}
	var rec map[string]any
	for _, m := range list {
		if m["id"] == s.ID {
			rec = m
			break
		}
	}
	if rec == nil {
		a.say("  سرور در پنل پیدا نشد.")
		return
	}
	str := func(k string) string {
		if v, ok := rec[k].(string); ok {
			return v
		}
		return ""
	}
	num := func(k string) int {
		if v, ok := rec[k].(float64); ok {
			return int(v)
		}
		return 0
	}
	for {
		a.header("ویرایش سرور  " + s.Name)
		a.say("  1) نام: %s", str("name"))
		a.say("  2) آدرس: %s", str("address"))
		a.say("  3) نقش: %s", roleWord(str("role")))
		a.say("  4) پورت ایجنت: %d", num("agent_port"))
		a.say("  5) حامل لینک: %s", str("link_transport"))
		a.say("  6) اتصال معکوس: %s", map[bool]string{true: "بله", false: "خیر"}[rec["reverse"] == true])
		a.say("  7) یادداشت: %s", str("notes"))
		fmt.Fprint(a.Out, "\n  "+a.Theme.Dim("s) ذخیره   0) انصراف")+"\n")
		switch a.ask("  شماره‌ی فیلد") {
		case "1":
			if v, ok := a.askText("  نام تازه"); ok && v != "" {
				rec["name"] = v
			}
		case "2":
			if v, ok := a.askText("  آدرس تازه"); ok && v != "" {
				rec["address"] = v
			}
		case "3":
			a.say("  نقش: 1) ورودی+خروجی  2) ورودی  3) خروجی")
			switch a.pick("  شماره‌ی نقش", 3) {
			case 2:
				rec["role"] = "entry"
			case 3:
				rec["role"] = "exit"
			case 1:
				rec["role"] = "both"
			}
		case "4":
			if v, ok := a.askInt(fmt.Sprintf("  پورت ایجنت [%d]", num("agent_port")), num("agent_port")); ok && v >= 1 && v <= 65535 {
				rec["agent_port"] = v
			}
		case "5":
			if v, ok := a.askText("  حامل لینک (خالی = پیش‌فرض)"); ok {
				rec["link_transport"] = v
			}
		case "6":
			rec["reverse"] = a.confirm("  اتصال معکوس روشن باشد؟")
		case "7":
			if v, ok := a.askText("  یادداشت"); ok {
				rec["notes"] = v
			}
		case "s":
			if err := a.Client.Put("/api/servers/"+esc(s.ID), keepFields(rec, serverPutFields...), nil); err != nil {
				a.say("  %s %v", a.Theme.Bad("خطا:"), err)
			} else {
				a.say("  %s سرور به‌روز شد.", a.Theme.Good("✓"))
			}
			return
		default:
			return
		}
	}
}

// deleteServer deletes a server (and its tunnels) after the operator types
// its name. It reports true when the server is gone.
func (a *App) deleteServer(st *State, s Server) bool {
	var doomed []string
	for _, t := range st.Tunnels {
		if t.Entry == s.ID || t.Exit == s.ID {
			doomed = append(doomed, t.Name)
		}
	}
	a.say("  %s سرور %s با همه‌ی تونل‌هایش حذف می‌شود.", a.Theme.Warn("!"), s.Name)
	if len(doomed) > 0 {
		a.say("  تونل‌های حذف‌شونده: %s", strings.Join(doomed, "، "))
	}
	if !a.confirmName(s.Name) {
		a.say("  نام درست تایپ نشد؛ حذف لغو شد.")
		return false
	}
	if err := a.Client.Delete("/api/servers/"+esc(s.ID), nil); err != nil {
		a.say("  %s %v", a.Theme.Bad("خطا:"), err)
		return false
	}
	a.say("  %s سرور %s حذف شد.", a.Theme.Good("✓"), s.Name)
	return true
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
		fmt.Fprint(a.Out, "\n  "+a.Theme.Dim("a) افزودن تونل  Add   0) بازگشت")+"\n")
		choice := a.ask("  شماره‌ی تونل")
		if choice == "a" {
			a.addTunnel(st)
			st, _ = a.fetchState()
			if st == nil {
				return
			}
			continue
		}
		if choice == "" || choice == "0" || choice == "q" || choice == "8" {
			return
		}
		i, err := strconv.Atoi(choice)
		if err != nil || i < 1 || i > len(st.Tunnels) {
			a.say("  گزینه‌ی نامعتبر.")
			a.pause()
			continue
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
		if t.SmartGroup != "" {
			a.say("  گروه Smart: %s", t.SmartGroup)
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

		fmt.Fprint(a.Out, "\n  "+a.Theme.Dim("s) روشن/خاموش  r) ری‌استارت  t) تست سرعت  l) لاگ‌ها  e) ویرایش  d) حذف  0) بازگشت")+"\n")
		switch a.ask("  ") {
		case "s":
			want := !t.Enabled
			if err := a.Client.Post("/api/tunnels/"+esc(t.ID)+"/toggle", map[string]any{"enabled": want}, nil); err != nil {
				a.say("  %s %v", a.Theme.Bad("خطا:"), err)
			} else if want {
				a.say("  %s", a.Theme.Good("تونل روشن شد."))
			} else {
				a.say("  %s", a.Theme.Good("تونل خاموش شد."))
			}
			a.pause()
		case "r":
			err := a.Client.Post("/api/tunnels/"+esc(t.ID)+"/restart", map[string]any{}, nil)
			a.report(err, "ری‌استارت درخواست شد.", "")
			a.pause()
		case "t":
			a.runSpeed(t)
		case "l":
			a.tunnelLogs(t)
		case "e":
			a.editTunnel(st, t)
			a.pause()
		case "d":
			if a.deleteTunnel(t) {
				return
			}
			a.pause()
		default:
			return
		}
		fresh, err := a.fetchState()
		if err != nil {
			return
		}
		found := false
		for _, x := range fresh.Tunnels {
			if x.ID == t.ID {
				t = x
				found = true
			}
		}
		if !found {
			return
		}
		st = fresh
	}
}

// deleteTunnel deletes a tunnel after the operator types its name.
func (a *App) deleteTunnel(t Tunnel) bool {
	a.say("  %s تونل %s حذف می‌شود.", a.Theme.Warn("!"), t.Name)
	if !a.confirmName(t.Name) {
		a.say("  نام درست تایپ نشد؛ حذف لغو شد.")
		return false
	}
	if err := a.Client.Delete("/api/tunnels/"+esc(t.ID), nil); err != nil {
		a.say("  %s %v", a.Theme.Bad("خطا:"), err)
		return false
	}
	a.say("  %s تونل %s حذف شد.", a.Theme.Good("✓"), t.Name)
	return true
}

// promptForwards collects forwarded ports; the first row is prefilled with
// the web wizard's defaults (8080/tcp/127.0.0.1:80). It returns at least one
// forward, or ok=false when the operator cancels.
func (a *App) promptForwards() ([]map[string]any, bool) {
	var out []map[string]any
	first := true
	for {
		var portDef, backDef string
		if first {
			portDef, backDef = "8080", "127.0.0.1:80"
		}
		prompt := "  پورت گوش‌دادن"
		if first {
			prompt += " [" + portDef + "]"
		} else {
			prompt += " (Enter = تمام)"
		}
		s, ok := a.askText(prompt)
		if !ok {
			return nil, false
		}
		if s == "" {
			if first {
				s = portDef
			} else {
				if len(out) == 0 {
					a.say("  دست‌کم یک پورت لازم است.")
					continue
				}
				return out, true
			}
		}
		port, err := strconv.Atoi(s)
		if err != nil || port < 1 || port > 65535 {
			a.say("  پورت باید ۱ تا ۶۵۵۳۵ باشد.")
			continue
		}
		for _, f := range out {
			if f["listen_port"] == port {
				a.say("  پورت %d را قبلاً دادی.", port)
				port = 0
			}
		}
		if port == 0 {
			continue
		}
		proto, ok := a.askText("  پروتکل [tcp]")
		if !ok {
			return nil, false
		}
		if proto == "" {
			proto = "tcp"
		}
		if proto != "tcp" && proto != "udp" && proto != "both" {
			a.say("  پروتکل باید tcp یا udp یا both باشد.")
			continue
		}
		backends, ok := a.askText("  بک‌اندها [" + backDef + "] (host:port، با کاما جدا کن)")
		if !ok {
			return nil, false
		}
		if backends == "" {
			backends = backDef
		}
		var list []string
		bad := false
		for _, b := range strings.Split(backends, ",") {
			b = strings.TrimSpace(b)
			if b == "" {
				continue
			}
			if _, _, err := net.SplitHostPort(b); err != nil {
				a.say("  بک‌اند %q به شکل host:port نیست.", b)
				bad = true
			}
			list = append(list, b)
		}
		if bad || len(list) == 0 {
			continue
		}
		out = append(out, map[string]any{
			"listen_port": port, "protocol": proto, "backends": list,
		})
		first = false
	}
}

// addTunnel walks the operator through a tunnel draft, runs preflight and
// creates it. At least one forward is required; the carrier port may be left
// at 0 for the panel to assign.
func (a *App) addTunnel(st *State) {
	if len(st.Servers) < 2 {
		a.say("  برای تونل دست‌کم دو سرور لازم است؛ اول سرور اضافه کن.")
		a.pause()
		return
	}
	a.header("افزودن تونل  Add tunnel")
	name, ok := a.askText("  نام")
	if !ok || name == "" {
		a.say("  لغو شد.")
		a.pause()
		return
	}
	a.say("  سرور ورودی:")
	entry, ok := a.pickServer("  شماره‌ی ورودی", st.Servers, "")
	if !ok {
		a.say("  لغو شد.")
		a.pause()
		return
	}
	a.say("  سرور خروجی:")
	exit, ok := a.pickServer("  شماره‌ی خروجی", st.Servers, entry.ID)
	if !ok {
		a.say("  لغو شد.")
		a.pause()
		return
	}
	a.say("  حامل:")
	transport, ok := a.pickTransport("tcpmux")
	if !ok {
		a.say("  لغو شد.")
		a.pause()
		return
	}
	direction := "direct"
	if model.Transport(transport).DirectOnly() {
		a.say("  %s حامل %s فقط direct کار می‌کند.", a.Theme.Warn("!"), transport)
	} else {
		a.say("  جهت: 1) direct  2) reverse")
		if a.pick("  شماره‌ی جهت (Enter = ۱)", 2) == 2 {
			direction = "reverse"
		}
	}
	carrier, ok := a.askInt("  پورت حامل (0 = خودکار)", 0)
	if !ok || carrier < 0 || carrier > 65535 {
		a.say("  پورت نامعتبر؛ لغو شد.")
		a.pause()
		return
	}
	group, ok := a.askText("  گروه Smart (Enter = بدون گروه)")
	if !ok {
		a.say("  لغو شد.")
		a.pause()
		return
	}
	a.say("  پورت‌های هدایت:")
	forwards, ok := a.promptForwards()
	if !ok {
		a.say("  لغو شد.")
		a.pause()
		return
	}
	quota, ok := a.askFloat("  سهمیه گیگابایت (0 = نامحدود)", 0)
	if !ok {
		a.say("  لغو شد.")
		a.pause()
		return
	}
	rate, ok := a.askFloat("  سقف سرعت Mbps (0 = نامحدود)", 0)
	if !ok {
		a.say("  لغو شد.")
		a.pause()
		return
	}
	draft := map[string]any{
		"name": name, "entry": entry.ID, "exit": exit.ID,
		"transport": transport, "direction": direction, "enabled": true,
		"carrier_port": carrier, "smart_group": group, "forwards": forwards,
		"options": map[string]any{"quota_gb": quota, "rate_limit_mbps": rate},
	}
	a.say("\n  %s", a.Theme.Bold("پیش‌پرواز  Preflight"))
	var pf struct {
		OK     bool `json:"ok"`
		Checks []struct {
			Name   string `json:"name"`
			OK     bool   `json:"ok"`
			Detail string `json:"detail"`
		} `json:"checks"`
	}
	if err := a.Client.Post("/api/tunnels/preflight", draft, &pf); err != nil {
		a.say("  %s %v", a.Theme.Bad("خطا:"), err)
		a.pause()
		return
	}
	configFail, portsFail, onlineFail := false, false, false
	for _, c := range pf.Checks {
		mark := a.Theme.Good("✓")
		if !c.OK {
			mark = a.Theme.Bad("✗")
		}
		a.say("  %s %s: %s", mark, c.Name, c.Detail)
		if !c.OK {
			switch {
			case c.Name == "config":
				configFail = true
			case c.Name == "ports":
				portsFail = true
			case strings.HasSuffix(c.Name, ".online"):
				onlineFail = true
			}
		}
	}
	if configFail || portsFail {
		a.say("  %s این تونل با این مشکل‌ها ساخته نمی‌شود؛ اول رفعشان کن.", a.Theme.Warn("!"))
		a.pause()
		return
	}
	if onlineFail && !a.confirm("  یک سرور آفلاین است؛ با این حال بسازم؟") {
		a.say("  لغو شد.")
		a.pause()
		return
	}
	if !a.confirm("  تونل ساخته شود؟") {
		a.say("  لغو شد.")
		a.pause()
		return
	}
	var created struct {
		ID          string `json:"id"`
		Name        string `json:"name"`
		CarrierPort int    `json:"carrier_port"`
	}
	if err := a.Client.Post("/api/tunnels", draft, &created); err != nil {
		a.say("  %s %v", a.Theme.Bad("خطا:"), err)
		a.pause()
		return
	}
	a.say("  %s تونل %s ساخته شد (حامل %d).", a.Theme.Good("✓"), created.Name, created.CarrierPort)
	a.pause()
}

// editTunnel edits one tunnel field by field, keeping every untouched field
// exactly as the panel stored it (the full record is fetched first).
func (a *App) editTunnel(st *State, t Tunnel) {
	var rec map[string]any
	if err := a.Client.Get("/api/tunnels/"+esc(t.ID), &rec); err != nil {
		a.say("  %s %v", a.Theme.Bad("خطا:"), err)
		return
	}
	str := func(k string) string {
		if v, ok := rec[k].(string); ok {
			return v
		}
		return ""
	}
	num := func(k string) int {
		if v, ok := rec[k].(float64); ok {
			return int(v)
		}
		return 0
	}
	optNum := func(k string) float64 {
		if opts, ok := rec["options"].(map[string]any); ok {
			if v, ok := opts[k].(float64); ok {
				return v
			}
		}
		return 0
	}
	setOpt := func(k string, v float64) {
		opts, ok := rec["options"].(map[string]any)
		if !ok {
			opts = map[string]any{}
			rec["options"] = opts
		}
		opts[k] = v
	}
	forwardsSummary := func() string {
		fw, _ := rec["forwards"].([]any)
		var parts []string
		for _, f := range fw {
			if m, ok := f.(map[string]any); ok {
				parts = append(parts, fmt.Sprintf("%v/%v", m["listen_port"], m["protocol"]))
			}
		}
		if len(parts) == 0 {
			return "—"
		}
		return strings.Join(parts, "، ")
	}
	for {
		a.header("ویرایش تونل  " + t.Name)
		a.say("  1) نام: %s", str("name"))
		a.say("  2) حامل: %s", str("transport"))
		a.say("  3) جهت: %s", str("direction"))
		a.say("  4) پورت حامل: %d", num("carrier_port"))
		a.say("  5) گروه Smart: %s", str("smart_group"))
		a.say("  6) ورودی: %s", ServerName(st, str("entry")))
		a.say("  7) خروجی: %s", ServerName(st, str("exit")))
		a.say("  8) پورت‌های هدایت: %s", forwardsSummary())
		a.say("  9) سهمیه: %.0f گیگ — سقف: %.0f Mbps", optNum("quota_gb"), optNum("rate_limit_mbps"))
		fmt.Fprint(a.Out, "\n  "+a.Theme.Dim("s) ذخیره   0) انصراف")+"\n")
		switch a.ask("  شماره‌ی فیلد") {
		case "1":
			if v, ok := a.askText("  نام تازه"); ok && v != "" {
				rec["name"] = v
			}
		case "2":
			a.say("  حامل:")
			if v, ok := a.pickTransport(str("transport")); ok {
				rec["transport"] = v
				if model.Transport(v).DirectOnly() {
					rec["direction"] = "direct"
					a.say("  %s حامل %s فقط direct کار می‌کند؛ جهت direct شد.", a.Theme.Warn("!"), v)
				}
			}
		case "3":
			if model.Transport(str("transport")).DirectOnly() {
				a.say("  حامل فقط direct کار می‌کند.")
				break
			}
			a.say("  جهت: 1) direct  2) reverse")
			if a.pick("  شماره‌ی جهت", 2) == 2 {
				rec["direction"] = "reverse"
			} else {
				rec["direction"] = "direct"
			}
		case "4":
			if v, ok := a.askInt(fmt.Sprintf("  پورت حامل [%d] (0 = بدون تغییر)", num("carrier_port")), num("carrier_port")); ok && v >= 0 && v <= 65535 {
				if v != 0 {
					rec["carrier_port"] = v
				}
			}
		case "5":
			if v, ok := a.askText("  گروه Smart (خالی = بدون گروه)"); ok {
				rec["smart_group"] = v
			}
		case "6":
			if s, ok := a.pickServer("  شماره‌ی ورودی", st.Servers, str("exit")); ok {
				rec["entry"] = s.ID
			}
		case "7":
			if s, ok := a.pickServer("  شماره‌ی خروجی", st.Servers, str("entry")); ok {
				rec["exit"] = s.ID
			}
		case "8":
			a.say("  پورت‌های هدایت تازه:")
			if fw, ok := a.promptForwards(); ok {
				rec["forwards"] = fw
			}
		case "9":
			if v, ok := a.askFloat(fmt.Sprintf("  سهمیه گیگابایت [%.0f]", optNum("quota_gb")), optNum("quota_gb")); ok {
				setOpt("quota_gb", v)
			}
			if v, ok := a.askFloat(fmt.Sprintf("  سقف سرعت Mbps [%.0f]", optNum("rate_limit_mbps")), optNum("rate_limit_mbps")); ok {
				setOpt("rate_limit_mbps", v)
			}
		case "s":
			var updated struct {
				Name string `json:"name"`
			}
			if err := a.Client.Put("/api/tunnels/"+esc(t.ID), keepFields(rec, tunnelPutFields...), &updated); err != nil {
				a.say("  %s %v", a.Theme.Bad("خطا:"), err)
			} else {
				a.say("  %s تونل به‌روز شد.", a.Theme.Good("✓"))
			}
			return
		default:
			return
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
	for {
		a.header("مسیریابی هوشمند  Smart routing")
		groups := smartGroups(st)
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
		a.say("\n  %s", a.Theme.Dim("موتور Smart روی ایجنت‌ها مسیر فعال را انتخاب می‌کند؛ دکمه‌ی «تعویض دستی» در پنل نیست، پس قفل مسیر با خاموش‌کردن بقیه‌ی تونل‌های گروه انجام می‌شود — برای برگشت به خودکار، قفل را باز کن."))
		fmt.Fprint(a.Out, "\n  "+a.Theme.Dim("l) قفل مسیر   u) باز کردن قفل   0) بازگشت")+"\n")
		switch a.ask("  ") {
		case "l":
			a.lockPath(st, names, groups)
			a.pause()
		case "u":
			a.unlockPath(st, names, groups)
			a.pause()
		default:
			return
		}
		fresh, err := a.fetchState()
		if err != nil {
			return
		}
		st = fresh
	}
}

// smartGroups collects tunnels by their Smart group.
func smartGroups(st *State) map[string][]Tunnel {
	groups := map[string][]Tunnel{}
	for _, t := range st.Tunnels {
		if t.SmartGroup != "" {
			groups[t.SmartGroup] = append(groups[t.SmartGroup], t)
		}
	}
	return groups
}

// lockPath pins one tunnel of a group as the active path by switching the
// other members off; the selector then has only that path left.
func (a *App) lockPath(st *State, names []string, groups map[string][]Tunnel) {
	for i, g := range names {
		a.say("  %d) %s", i+1, g)
	}
	i := a.pick("  شماره‌ی گروه", len(names))
	if i <= 0 {
		return
	}
	members := groups[names[i-1]]
	for j, t := range members {
		mark := ""
		if t.Status.Smart != nil && t.Status.Smart.Active == t.ID {
			mark = " ← فعال"
		}
		a.say("  %d) %s%s", j+1, t.Name, mark)
	}
	j := a.pick("  شماره‌ی تونلی که قفل شود", len(members))
	if j <= 0 {
		return
	}
	chosen := members[j-1]
	a.say("  %s تونل‌های دیگر گروه خاموش می‌شوند و فقط %s می‌ماند؛ تا وقتی قفل باز نشود انتخاب خودکار کار نمی‌کند.", a.Theme.Warn("!"), chosen.Name)
	if !a.confirm("  قفل کنم؟") {
		a.say("  لغو شد.")
		return
	}
	for _, t := range members {
		want := t.ID == chosen.ID
		if t.Enabled == want {
			continue
		}
		if err := a.Client.Post("/api/tunnels/"+esc(t.ID)+"/toggle", map[string]any{"enabled": want}, nil); err != nil {
			a.say("  %s %s: %v", a.Theme.Bad("خطا:"), t.Name, err)
		}
	}
	a.say("  %s مسیر %s قفل شد.", a.Theme.Good("✓"), chosen.Name)
}

// unlockPath re-enables every tunnel of a group so auto selection resumes.
func (a *App) unlockPath(st *State, names []string, groups map[string][]Tunnel) {
	for i, g := range names {
		a.say("  %d) %s", i+1, g)
	}
	i := a.pick("  شماره‌ی گروه", len(names))
	if i <= 0 {
		return
	}
	members := groups[names[i-1]]
	for _, t := range members {
		if t.Enabled {
			continue
		}
		if err := a.Client.Post("/api/tunnels/"+esc(t.ID)+"/toggle", map[string]any{"enabled": true}, nil); err != nil {
			a.say("  %s %s: %v", a.Theme.Bad("خطا:"), t.Name, err)
		}
	}
	a.say("  %s قفل گروه %s باز شد؛ انتخاب خودکار برگشت.", a.Theme.Good("✓"), names[i-1])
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

// boolSettings are the settings whose value is "1" (on) or "0" (off).
var boolSettings = map[string]bool{
	"alerts_enabled": true, "alert_down": true, "alert_up": true,
	"panel_acme": true, "speedtest_enabled": true, "update_restart_tunnels": true,
}

// editableOrder is the order the panel's settings form offers its keys.
var editableOrder = []string{
	"language", "panel_url", "panel_name", "alerts_enabled", "alert_down", "alert_up",
	"telegram_token", "telegram_chat", "telegram_admins", "telegram_proxy", "telegram_api_base",
	"backup_schedule", "retention_days", "update_channel", "speedtest_enabled",
	"update_manifest_url", "update_pubkey", "update_restart_tunnels",
	"panel_domain", "panel_email", "panel_acme",
}

func (a *App) settings(st *State) {
	for {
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
		fmt.Fprint(a.Out, "\n  "+a.Theme.Dim("1) ویرایش یک تنظیم   2) تغییر گذرواژه   3) تلگرام   4) پشتیبان   5) به‌روزرسانی   6) ری‌استارت پنل   0) بازگشت")+"\n")
		switch a.ask("  ") {
		case "1":
			a.editSetting()
		case "2":
			a.changePassword()
		case "3":
			a.telegramMenu()
		case "4":
			a.backupMenu()
		case "5":
			a.updateMenu()
		case "6":
			if a.restartPanel() {
				return
			}
		default:
			return
		}
		if a.exitRequested {
			return
		}
		fresh, err := a.fetchState()
		if err != nil {
			return
		}
		st = fresh
	}
}

// editSetting lists the real settings with current values and lets the
// operator change one of them.
func (a *App) editSetting() {
	settings, err := a.fetchSettings()
	if err != nil {
		a.say("  %s %v", a.Theme.Bad("خطا:"), err)
		a.pause()
		return
	}
	a.header("ویرایش تنظیم  Edit setting")
	var keys []string
	seen := map[string]bool{}
	for _, k := range editableOrder {
		if _, ok := settings[k]; ok {
			keys = append(keys, k)
			seen[k] = true
		}
	}
	var extra []string
	for k := range settings {
		if seen[k] || k == "version" || k == "panel_url_guess" || k == "installer_url" {
			continue
		}
		extra = append(extra, k)
	}
	sort.Strings(extra)
	keys = append(keys, extra...)
	if len(keys) == 0 {
		keys = editableOrder
	}
	for i, k := range keys {
		a.say("  %d) %s = %s", i+1, k, maskValue(k, settings[k]))
	}
	i := a.pick("  شماره‌ی تنظیم (0 بازگشت)", len(keys))
	if i <= 0 {
		return
	}
	key := keys[i-1]
	cur := settings[key]
	var value string
	switch {
	case boolSettings[key]:
		on := cur != "" && cur != "0" && cur != "false"
		a.say("  مقدار فعلی: %s", map[bool]string{true: "روشن", false: "خاموش"}[on])
		if a.confirm("  روشن باشد؟") {
			value = "1"
		} else {
			value = "0"
		}
	case key == "language":
		a.say("  زبان: 1) fa  2) en")
		if a.pick("  شماره", 2) == 2 {
			value = "en"
		} else {
			value = "fa"
		}
	case key == "update_channel":
		a.say("  کانال: 1) stable  2) beta")
		if a.pick("  شماره", 2) == 2 {
			value = "beta"
		} else {
			value = "stable"
		}
	case key == "retention_days":
		curN, _ := strconv.Atoi(cur)
		n, ok := a.askInt(fmt.Sprintf("  مقدار تازه [%d]", curN), curN)
		if !ok {
			return
		}
		value = strconv.Itoa(n)
	case isSecretKey(key):
		v, ok := a.askSecret("  مقدار تازه (Enter = بدون تغییر)")
		if !ok || v == "" {
			a.say("  بدون تغییر.")
			a.pause()
			return
		}
		value = v
	default:
		v, ok := a.askText(fmt.Sprintf("  مقدار تازه [%s] (Enter = بدون تغییر)", cur))
		if !ok || v == "" {
			a.say("  بدون تغییر.")
			a.pause()
			return
		}
		value = v
	}
	if err := a.putSetting(key, value); err != nil {
		a.say("  %s %v", a.Theme.Bad("خطا:"), err)
	} else {
		a.say("  %s %s به‌روز شد.", a.Theme.Good("✓"), key)
	}
	a.pause()
}

// changePassword changes the admin password; the values are never printed.
func (a *App) changePassword() {
	a.header("تغییر گذرواژه‌ی پنل  Change password")
	cur, ok := a.askSecret("  گذرواژه‌ی فعلی")
	if !ok {
		a.say("  لغو شد.")
		a.pause()
		return
	}
	var nw string
	for {
		v, ok := a.askSecret("  گذرواژه‌ی تازه (دست‌کم ۸ حرف)")
		if !ok {
			a.say("  لغو شد.")
			a.pause()
			return
		}
		if len(v) >= 8 {
			nw = v
			break
		}
		a.say("  گذرواژه دست‌کم ۸ حرف باید باشد.")
	}
	again, ok := a.askSecret("  تکرار گذرواژه‌ی تازه")
	if !ok {
		a.say("  لغو شد.")
		a.pause()
		return
	}
	if again != nw {
		a.say("  %s دو بار یکی نیست؛ لغو شد.", a.Theme.Bad("✗"))
		a.pause()
		return
	}
	if err := a.Client.Post("/api/password", map[string]any{"current": cur, "new": nw}, nil); err != nil {
		a.say("  %s %v", a.Theme.Bad("خطا:"), err)
	} else {
		a.say("  %s گذرواژه‌ی پنل عوض شد.", a.Theme.Good("✓"))
	}
	a.pause()
}

// telegramMenu shows the bot status and offers pairing and a test message.
func (a *App) telegramMenu() {
	for {
		a.header("تلگرام  Telegram")
		var st map[string]any
		if err := a.Client.Get("/api/telegram", &st); err != nil {
			a.say("  %s %v", a.Theme.Bad("خطا:"), err)
			a.pause()
			return
		}
		a.say("  پیکربندی شده: %v", st["configured"])
		if v, ok := st["state"].(string); ok && v != "" {
			a.say("  وضعیت: %s", v)
		}
		if v := st["chat"]; v != nil && v != "" {
			a.say("  چت: %v", v)
		}
		if v, ok := st["token_hint"].(string); ok && v != "" {
			a.say("  توکن: …%s", v)
		}
		if v, ok := st["error"].(string); ok && v != "" {
			a.say("  خطا: %s", a.Theme.Warn(v))
		}
		fmt.Fprint(a.Out, "\n  "+a.Theme.Dim("1) تنظیم توکن و ادمین‌ها   2) جفت‌سازی   3) تست پیام   0) بازگشت")+"\n")
		switch a.ask("  ") {
		case "1":
			token, ok := a.askSecret("  توکن ربات (Enter = بدون تغییر)")
			if !ok {
				a.pause()
				continue
			}
			admins, ok := a.askText("  ادمین‌ها (Enter = بدون تغییر)")
			if !ok {
				a.pause()
				continue
			}
			base, ok := a.askText("  api_base (Enter = بدون تغییر)")
			if !ok {
				a.pause()
				continue
			}
			body := map[string]string{}
			if token != "" {
				body["telegram_token"] = token
			}
			if admins != "" {
				body["telegram_admins"] = admins
			}
			if base != "" {
				body["telegram_api_base"] = base
			}
			if len(body) == 0 {
				a.say("  بدون تغییر.")
			} else if err := a.Client.Put("/api/settings", body, nil); err != nil {
				a.say("  %s %v", a.Theme.Bad("خطا:"), err)
			} else {
				a.say("  %s تنظیمات تلگرام ذخیره شد.", a.Theme.Good("✓"))
			}
			a.pause()
		case "2":
			var res struct {
				Code      string `json:"code"`
				ExpiresIn int    `json:"expires_in"`
				Command   string `json:"command"`
			}
			if err := a.Client.Post("/api/telegram/pair", map[string]any{}, &res); err != nil {
				a.say("  %s %v", a.Theme.Bad("خطا:"), err)
			} else {
				a.say("  این دستور را در تلگرام به ربات بفرست:")
				a.say("  %s", a.Theme.Bold(res.Command))
				a.say("  %s", a.Theme.Dim(fmt.Sprintf("اعتبار: %d دقیقه.", res.ExpiresIn/60)))
			}
			a.pause()
		case "3":
			if err := a.Client.Post("/api/telegram/test", map[string]any{}, nil); err != nil {
				a.say("  %s %v", a.Theme.Bad("خطا:"), err)
			} else {
				a.say("  %s پیام آزمایشی فرستاده شد.", a.Theme.Good("✓"))
			}
			a.pause()
		default:
			return
		}
	}
}

// backupMenu exports an encrypted backup to a file or imports one.
func (a *App) backupMenu() {
	for {
		a.header("پشتیبان  Backup")
		a.say("  خروجی رمزنگاری‌شده است و با گذرواژه باز می‌شود؛ ورودی سرورها و تونل‌ها را جایگزین می‌کند.")
		fmt.Fprint(a.Out, "\n  "+a.Theme.Dim("1) خروجی (ذخیره در همین سرور)   2) ورودی   0) بازگشت")+"\n")
		switch a.ask("  ") {
		case "1":
			a.backupExport()
		case "2":
			a.backupImport()
		default:
			return
		}
	}
}

func (a *App) backupExport() {
	pass, ok := a.askSecret("  گذرواژه‌ی بکاپ (دست‌کم ۱۲ حرف)")
	if !ok {
		a.say("  لغو شد.")
		a.pause()
		return
	}
	if len(pass) < 12 {
		a.say("  گذرواژه دست‌کم ۱۲ حرف باید باشد.")
		a.pause()
		return
	}
	data, header, err := a.Client.PostRaw("/api/backup/export", map[string]any{"passphrase": pass})
	if err != nil {
		a.say("  %s %v", a.Theme.Bad("خطا:"), err)
		a.pause()
		return
	}
	name := backupFilename(header.Get("Content-Disposition"))
	if name == "" {
		name = "ghost7x-backup-" + time.Now().Format("20060102-1504") + ".json"
	}
	name = filepath.Base(name)
	abs, _ := filepath.Abs(name)
	if err := os.WriteFile(abs, data, 0o600); err != nil {
		a.say("  %s ذخیره نشد: %v", a.Theme.Bad("خطا:"), err)
		a.pause()
		return
	}
	a.say("  %s بکاپ ذخیره شد: %s (%d بایت).", a.Theme.Good("✓"), abs, len(data))
	a.say("  %s گذرواژه را نگه دار؛ بدون آن فایل باز نمی‌شود.", a.Theme.Warn("!"))
	a.pause()
}

func (a *App) backupImport() {
	a.say("  %s ورودی همه‌ی سرورها و تونل‌های فعلی را جایگزین می‌کند (گذرواژه‌ی پنل می‌ماند).", a.Theme.Warn("!"))
	if !a.confirm("  ادامه بدهم؟") {
		a.say("  لغو شد.")
		a.pause()
		return
	}
	path, ok := a.askText("  مسیر فایل بکاپ")
	if !ok || path == "" {
		a.say("  لغو شد.")
		a.pause()
		return
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		a.say("  %s فایل خوانده نشد: %v", a.Theme.Bad("خطا:"), err)
		a.pause()
		return
	}
	pass, ok := a.askSecret("  گذرواژه‌ی بکاپ")
	if !ok {
		a.say("  لغو شد.")
		a.pause()
		return
	}
	var res struct {
		OK      bool `json:"ok"`
		Servers int  `json:"servers"`
		Tunnels int  `json:"tunnels"`
	}
	if err := a.Client.Post("/api/backup/import", map[string]any{"passphrase": pass, "file": string(raw)}, &res); err != nil {
		a.say("  %s %v", a.Theme.Bad("خطا:"), err)
	} else {
		a.say("  %s بکاپ برگردانده شد: %d سرور، %d تونل.", a.Theme.Good("✓"), res.Servers, res.Tunnels)
	}
	a.pause()
}

// backupFilename extracts filename="..." from a Content-Disposition header.
func backupFilename(cd string) string {
	for _, part := range strings.Split(cd, ";") {
		part = strings.TrimSpace(part)
		if strings.HasPrefix(part, "filename=") {
			name := strings.Trim(strings.TrimPrefix(part, "filename="), `"`)
			if name != "" {
				return name
			}
		}
	}
	return ""
}

// updateCheckResp is the real shape of GET /api/update/check: the 0.3.3 menu
// decoded Latest/URL fields that the panel never sends, so it always claimed
// to be up to date.
type updateCheckResp struct {
	Current   string `json:"current"`
	Channel   string `json:"channel"`
	Available bool   `json:"available"`
	Major     bool   `json:"major"`
	Manifest  struct {
		Version string `json:"version"`
	} `json:"manifest"`
	Error string `json:"error"`
}

// updateMenu checks for an update and, on approval, installs it.
func (a *App) updateMenu() {
	a.header("به‌روزرسانی  Update")
	var chk updateCheckResp
	if err := a.Client.Get("/api/update/check", &chk); err != nil {
		a.say("  %s %v", a.Theme.Bad("خطا:"), err)
		a.pause()
		return
	}
	if chk.Error != "" {
		a.say("  %s %s", a.Theme.Warn("!"), chk.Error)
		a.pause()
		return
	}
	a.say("  نسخه‌ی فعلی: %s (کانال %s)", chk.Current, chk.Channel)
	if !chk.Available {
		a.say("  %s نسخه به‌روز است.", a.Theme.Good("✓"))
		a.pause()
		return
	}
	a.say("  %s نسخه‌ی تازه: %s", a.Theme.Warn("!"), chk.Manifest.Version)
	if chk.Major {
		a.say("  %s این یک نسخه‌ی اصلی (major) است.", a.Theme.Warn("!"))
	}
	a.say("  1) نصب روی پنل   2) نصب روی ایجنت‌ها   0) انصراف")
	choice := a.ask("  ")
	var target string
	switch choice {
	case "1":
		target = "panel"
	case "2":
		target = "agents"
	default:
		return
	}
	confirmMajor := false
	if chk.Major && !a.confirm("  نسخه‌ی اصلی است؛ مطمئنی؟") {
		a.say("  لغو شد.")
		a.pause()
		return
	}
	if chk.Major {
		confirmMajor = true
	}
	if target == "panel" {
		a.say("  %s پنل ری‌استارت می‌شود و منو بسته می‌شود.", a.Theme.Warn("!"))
		if !a.confirm("  نصب کنم؟") {
			a.say("  لغو شد.")
			a.pause()
			return
		}
	}
	var res struct {
		OK         bool   `json:"ok"`
		Restarting bool   `json:"restarting"`
		Queued     int    `json:"queued"`
		To         string `json:"to"`
		Message    string `json:"message"`
	}
	if err := a.Client.Post("/api/update/apply", map[string]any{"target": target, "confirm_major": confirmMajor}, &res); err != nil {
		a.say("  %s %v", a.Theme.Bad("خطا:"), err)
		a.pause()
		return
	}
	if target == "panel" {
		a.say("  %s پنل در حال به‌روزرسانی به %s و ری‌استارت است؛ منو بسته می‌شود.", a.Theme.Good("✓"), res.To)
		a.pause()
		a.exitRequested = true
		return
	}
	a.say("  %s به‌روزرسانی ایجنت‌ها صف شد (%d سرور).", a.Theme.Good("✓"), res.Queued)
	a.pause()
}

// restartPanel restarts the panel service and exits the menu, since the
// connection it talks over is about to drop. It reports false when the
// restart did not happen (menu stays open).
func (a *App) restartPanel() bool {
	a.say("  %s پنل ری‌استارت می‌شود و منو بسته می‌شود.", a.Theme.Warn("!"))
	if !a.confirm("  ری‌استارت کنم؟") {
		a.say("  لغو شد.")
		a.pause()
		return false
	}
	restart := a.SystemRestart
	if restart == nil {
		restart = defaultSystemRestart
	}
	if err := restart(); err != nil {
		a.say("  %s ری‌استارت نشد: %v", a.Theme.Bad("خطا:"), err)
		a.pause()
		return false
	}
	a.say("  %s پنل ری‌استارت شد؛ منو بسته می‌شود.", a.Theme.Good("✓"))
	a.pause()
	a.exitRequested = true
	return true
}

// defaultSystemRestart restarts the panel service. The menu runs as its own
// process (the operator's shell), never as a child of the panel, so this
// does not kill the menu itself — it only drops the API connection.
func defaultSystemRestart() error {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "systemctl", "restart", "ghost7x-panel.service")
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%v: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// configSummary reads the panel settings the menu can show without secrets.
func (a *App) configSummary() []string {
	var out []string
	raw, err := a.fetchSettings()
	if err != nil {
		return []string{"تنظیمات خوانده نشد: " + err.Error()}
	}
	keys := make([]string, 0, len(raw))
	for k := range raw {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		v := raw[k]
		if strings.TrimSpace(v) == "" {
			continue
		}
		out = append(out, fmt.Sprintf("%s = %s", k, truncate(maskValue(k, v), 60)))
	}
	if len(out) == 0 {
		return []string{"تنظیماتی ثبت نشده است."}
	}
	return out
}

// maskValue hides secrets the way the panel's own summary does.
func maskValue(k, v string) string {
	if isSecretKey(k) {
		return "•••"
	}
	return v
}

// isSecretKey reports whether a setting key holds a secret.
func isSecretKey(k string) bool {
	lk := strings.ToLower(k)
	return strings.Contains(lk, "token") || strings.Contains(lk, "secret") || strings.Contains(lk, "password")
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
