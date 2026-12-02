package menu

import (
	"fmt"
	"strings"
)

// Level colours a status dot and a menu line.
type Level string

const (
	LevelOK   Level = "ok"
	LevelBad  Level = "bad"
	LevelWarn Level = "warn"
	LevelInfo Level = "info"
)

// ANSI colours; dimmed terminals still get the ASCII markers.
const (
	ansiReset  = "\x1b[0m"
	ansiBold   = "\x1b[1m"
	ansiDim    = "\x1b[2m"
	ansiGreen  = "\x1b[32m"
	ansiRed    = "\x1b[31m"
	ansiYellow = "\x1b[33m"
	ansiCyan   = "\x1b[36m"
)

// Theme renders colour when the terminal wants it.
type Theme struct{ On bool }

// Paint wraps s in an ANSI code when colour is on.
func (t Theme) Paint(code, s string) string {
	if !t.On {
		return s
	}
	return code + s + ansiReset
}

// Bold renders a heading.
func (t Theme) Bold(s string) string { return t.Paint(ansiBold, s) }

// Dim renders secondary text.
func (t Theme) Dim(s string) string { return t.Paint(ansiDim, s) }

// Good renders a positive state.
func (t Theme) Good(s string) string { return t.Paint(ansiGreen, s) }

// Bad renders a failure.
func (t Theme) Bad(s string) string { return t.Paint(ansiRed, s) }

// Warn renders a degraded state.
func (t Theme) Warn(s string) string { return t.Paint(ansiYellow, s) }

// Dot is the status marker for a level: green, red, yellow or grey.
func (t Theme) Dot(l Level) string {
	switch l {
	case LevelOK:
		return t.Good("●")
	case LevelBad:
		return t.Bad("●")
	case LevelWarn:
		return t.Warn("●")
	default:
		return t.Dim("○")
	}
}

// StatusText colours a status word by level.
func (t Theme) StatusText(l Level, s string) string {
	switch l {
	case LevelOK:
		return t.Good(s)
	case LevelBad:
		return t.Bad(s)
	case LevelWarn:
		return t.Warn(s)
	default:
		return t.Dim(s)
	}
}

// Banner is the ASCII ghost, tool name and version shown above the menu.
func Banner(version string) string {
	ghost := []string{
		`        .-~~~~~~-.        `,
		`      .'  o    o  '.      `,
		`     /      __      \     `,
		`    |      /  \      |    `,
		`    |      \__/      |    `,
		`    |                |    `,
		`     \   \  /\  /   /     `,
		`      '.  \/  \/  .'      `,
		`        '-......-'        `,
	}
	var b strings.Builder
	b.WriteString("\n")
	for _, line := range ghost {
		b.WriteString(line + "\n")
	}
	b.WriteString("\n")
	b.WriteString("  Ghost7X  " + version + "\n")
	b.WriteString("  on-server menu · ghost7x menu\n")
	return b.String()
}

// Item is one menu entry with its inline status.
type Item struct {
	Num    int
	Label  string
	Status string
	Level  Level
}

// stateLevel maps a tunnel state to a menu level.
func stateLevel(s string) Level {
	switch s {
	case "up":
		return LevelOK
	case "degraded":
		return LevelWarn
	case "down", "error":
		return LevelBad
	case "connecting":
		return LevelWarn
	default:
		return LevelInfo
	}
}

// StateWord is the Persian word for a tunnel state, next to the raw value.
func StateWord(s string) string {
	switch s {
	case "up":
		return "برقرار"
	case "degraded":
		return "ضعیف"
	case "connecting":
		return "در حال اتصال"
	case "stopped":
		return "خاموش"
	case "paused":
		return "متوقف"
	case "down":
		return "قطع"
	default:
		return s
	}
}

// ServerName resolves a server ID to its name for display.
func ServerName(st *State, id string) string {
	for _, s := range st.Servers {
		if s.ID == id {
			return s.Name
		}
	}
	if id == "" {
		return "—"
	}
	return id
}

// BuildMenu derives the eight entries and their live statuses from a snapshot.
func BuildMenu(st *State) []Item {
	online, up, down := 0, 0, 0
	smartGroups := map[string]bool{}
	smartMissing := 0
	for _, s := range st.Servers {
		if s.Online {
			online++
		}
	}
	for _, t := range st.Tunnels {
		switch t.Status.State {
		case "up":
			up++
		case "down":
			down++
		}
		if t.SmartGroup != "" {
			smartGroups[t.SmartGroup] = true
			if t.Status.Smart == nil || t.Status.Smart.Active == "" {
				smartMissing++
			}
		}
	}

	serversLevel := LevelOK
	serversText := fmt.Sprintf("%d/%d آنلاین", online, len(st.Servers))
	if len(st.Servers) == 0 {
		serversLevel, serversText = LevelInfo, "بدون سرور"
	} else if online < len(st.Servers) {
		serversLevel = LevelBad
	}

	tunnelsLevel := LevelOK
	tunnelsText := fmt.Sprintf("%d برقرار", up)
	if len(st.Tunnels) == 0 {
		tunnelsLevel, tunnelsText = LevelInfo, "بدون تونل"
	} else if down > 0 {
		tunnelsLevel = LevelBad
		tunnelsText = fmt.Sprintf("%d برقرار · %d قطع", up, down)
	}

	speedLevel, speedText := LevelOK, "آماده"
	if up == 0 {
		speedLevel, speedText = LevelBad, "تونل برقراری نیست"
	}

	smartLevel, smartText := LevelInfo, "گروهی نیست"
	if len(smartGroups) > 0 {
		smartLevel, smartText = LevelOK, fmt.Sprintf("%d گروه", len(smartGroups))
		if smartMissing > 0 {
			smartLevel, smartText = LevelWarn, fmt.Sprintf("%d گروه · %d بدون مسیر فعال", len(smartGroups), smartMissing)
		}
	}

	problems := ProblemCount(st)
	healthLevel, healthText := LevelOK, "سالم"
	if problems > 0 {
		healthLevel, healthText = LevelBad, fmt.Sprintf("%d مشکل", problems)
	}

	return []Item{
		{1, "سرورها  Servers", serversText, serversLevel},
		{2, "تونل‌ها  Tunnels", tunnelsText, tunnelsLevel},
		{3, "تست سرعت  Speed test", speedText, speedLevel},
		{4, "لاگ‌ها  Logs", fmt.Sprintf("%d رویداد", len(st.Events)), LevelInfo},
		{5, "مسیریابی هوشمند  Smart routing", smartText, smartLevel},
		{6, "سلامت  Health", healthText, healthLevel},
		{7, "تنظیمات  Settings", st.Info.Version, LevelInfo},
		{8, "خروج  Exit", "", LevelInfo},
	}
}

// RenderMenu prints the banner and the numbered entries.
func RenderMenu(t Theme, version string, st *State) string {
	var b strings.Builder
	b.WriteString(t.Paint(ansiCyan, Banner(version)))
	for _, it := range BuildMenu(st) {
		line := fmt.Sprintf("  %s) %s", t.Bold(fmt.Sprintf("%d", it.Num)), pad(it.Label, 34))
		if it.Status != "" {
			line += " " + t.Dot(it.Level) + " " + t.StatusText(it.Level, it.Status)
		}
		b.WriteString(line + "\n")
	}
	return b.String()
}

// pad right-pads a string to n runes so the status column lines up: Persian
// letters are one terminal cell each, but two bytes in UTF-8.
func pad(s string, n int) string {
	w := len([]rune(s))
	if w >= n {
		return s
	}
	return s + strings.Repeat(" ", n-w)
}

// CheckProblems lists the failed checks of one tunnel with their causes.
func CheckProblems(t Tunnel) []string {
	var out []string
	for _, c := range t.Health.Checks {
		if !c.OK {
			detail := c.Detail
			if detail == "" {
				detail = "بدون جزئیات"
			}
			out = append(out, fmt.Sprintf("%s: %s", c.Name, detail))
		}
	}
	return out
}

// ProblemCount is how many tunnels carry a failed check, a reason or a config problem.
func ProblemCount(st *State) int {
	n := 0
	for _, t := range st.Tunnels {
		if len(CheckProblems(t)) > 0 || len(t.Health.Reasons) > 0 || len(t.Problems) > 0 || t.Status.State == "down" {
			n++
		}
	}
	return n
}

// HealthTable renders the same columns as the panel health page: state,
// transport, RTT, loss and ✓/✗ per check.
func HealthTable(t Theme, st *State) []string {
	if len(st.Tunnels) == 0 {
		return []string{"  هنوز تونلی ساخته نشده است."}
	}
	lines := make([]string, 0, len(st.Tunnels))
	for _, tn := range st.Tunnels {
		var checks []string
		for _, c := range tn.Health.Checks {
			if c.OK {
				checks = append(checks, t.Good("✓ "+c.Name))
			} else {
				checks = append(checks, t.Bad("✗ "+c.Name))
			}
		}
		carrier := tn.Status.Active
		if carrier == "" {
			carrier = tn.Status.Transport
		}
		if carrier == "" {
			carrier = string(tn.Transport)
		}
		rtt, loss := "—", "—"
		if tn.Health.RTTms > 0 {
			rtt = fmt.Sprintf("%.1f ms", tn.Health.RTTms)
		} else if tn.Status.RTTms > 0 {
			rtt = fmt.Sprintf("%.1f ms", tn.Status.RTTms)
		}
		if tn.Health.LossPct > 0 {
			loss = fmt.Sprintf("%.1f%%", tn.Health.LossPct)
		} else if tn.Status.LossPct > 0 {
			loss = fmt.Sprintf("%.1f%%", tn.Status.LossPct)
		}
		lines = append(lines, fmt.Sprintf("  %-14s %s  %-10s  %-9s  %-7s  %s",
			tn.Name,
			t.StatusText(stateLevel(tn.Status.State), StateWord(tn.Status.State)),
			carrier, rtt, loss, strings.Join(checks, " ")))
	}
	return lines
}

// HealthProblems renders every problem with its cause, one block per tunnel.
func HealthProblems(t Theme, st *State) []string {
	var out []string
	for _, tn := range st.Tunnels {
		causes := CheckProblems(tn)
		reasons := tn.Health.Reasons
		if len(causes) == 0 && len(reasons) == 0 && len(tn.Problems) == 0 {
			continue
		}
		out = append(out, "  "+t.Bold(tn.Name)+" — "+t.StatusText(stateLevel(tn.Status.State), StateWord(tn.Status.State)))
		for _, c := range causes {
			out = append(out, "    "+t.Bad("✗")+" "+c)
		}
		for _, r := range reasons {
			out = append(out, "    "+t.Warn("!")+" "+r)
		}
		for _, p := range tn.Problems {
			out = append(out, "    "+t.Bad("✗")+" "+p)
		}
	}
	if len(out) == 0 {
		out = []string{"  " + t.Good("هیچ مشکلی پیدا نشد.")}
	}
	return out
}

// Bytes renders a byte count the way the panel does.
func Bytes(n int64) string {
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

// Ago renders a duration in Persian.
func Ago(d int64) string {
	switch {
	case d >= 86400:
		return fmt.Sprintf("%d روز", d/86400)
	case d >= 3600:
		return fmt.Sprintf("%d ساعت", d/3600)
	case d >= 60:
		return fmt.Sprintf("%d دقیقه", d/60)
	default:
		return "کمتر از یک دقیقه"
	}
}
