package telegram

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Backend is what the bot needs from the panel. The panel implements it; the
// bot never touches the database or the tunnel runtime directly.
type Backend interface {
	// Status returns the health report shown for /status.
	Status(ctx context.Context) string
	// Restart restarts the named tunnel, or every tunnel when name is empty.
	Restart(ctx context.Context, name string) (string, error)
	// SpeedTest runs a speed test for the named server or tunnel.
	SpeedTest(ctx context.Context, name string) (string, error)
	// Pair claims a pairing code for a chat; it fails when the code is
	// unknown or expired.
	Pair(ctx context.Context, code string, chatID int64) error
	// Servers lists every server with its live state.
	Servers(ctx context.Context) string
	// Server returns the detail view of one server by name or ID.
	Server(ctx context.Context, name string) (string, error)
	// Tunnels lists every tunnel with its state.
	Tunnels(ctx context.Context) string
	// Tunnel returns the detail view of one tunnel by name or ID.
	Tunnel(ctx context.Context, name string) (string, error)
	// MuteUntil is when alerting resumes; the zero time means not muted.
	MuteUntil(ctx context.Context) time.Time
	// SetMuteUntil stores the mute deadline; the zero time clears it.
	SetMuteUntil(ctx context.Context, until time.Time) error
	// ReportInterval is the period of the periodic report; 0 disables it.
	ReportInterval(ctx context.Context) time.Duration
	// SetReportInterval stores the period of the periodic report.
	SetReportInterval(ctx context.Context, every time.Duration) error
}

// Bot answers commands for the operator's chat and pushes alerts.
type Bot struct {
	c   *Client
	be  Backend
	log Logger

	alerts chan string

	mu         sync.Mutex
	auth       map[int64]bool
	offset     int64
	drops      int
	lastReport time.Time
}

// AlertQueue is the number of pending alerts; beyond it alerts are dropped
// rather than slowing the panel down.
const AlertQueue = 32

// New builds a bot. The token is validated lazily by Run (getMe).
func New(cfg Config, be Backend) (*Bot, error) {
	c, err := NewClient(cfg)
	if err != nil {
		return nil, err
	}
	if be == nil {
		return nil, errors.New("telegram: nil backend")
	}
	b := &Bot{c: c, be: be, log: cfg.Logger, auth: map[int64]bool{}, alerts: make(chan string, AlertQueue)}
	return b, nil
}

func (b *Bot) logf(format string, args ...any) {
	if b.log != nil {
		b.log.Printf(format, args...)
	}
}

// SetAuthorized replaces the set of chats allowed to command the bot.
func (b *Bot) SetAuthorized(chatIDs ...int64) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.auth = map[int64]bool{}
	for _, id := range chatIDs {
		if id != 0 {
			b.auth[id] = true
		}
	}
}

// Authorized reports whether a chat may command the bot.
func (b *Bot) Authorized(chatID int64) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.auth[chatID]
}

// Alert queues a notification for the operator without blocking the caller.
func (b *Bot) Alert(msg string) {
	if strings.TrimSpace(msg) == "" {
		return
	}
	select {
	case b.alerts <- msg:
	default:
		b.mu.Lock()
		b.drops++
		n := b.drops
		b.mu.Unlock()
		if n == 1 || n%50 == 0 {
			b.logf("telegram: alert queue full, dropped %d alert(s)", n)
		}
	}
}

// Run validates the token and polls until ctx is cancelled. A poll error is
// logged and retried with backoff; it never returns to the caller except on
// cancellation or an invalid token, so the panel can start it in a goroutine
// and forget it.
func (b *Bot) Run(ctx context.Context) error {
	if _, err := b.c.GetMe(ctx); err != nil {
		return err
	}
	go b.pump(ctx)
	go b.reportLoop(ctx)
	verr := 0
	for {
		if ctx.Err() != nil {
			return nil
		}
		ups, err := b.c.GetUpdates(ctx, b.offset, 25*time.Second)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			var ra retryAfterError
			if errors.As(err, &ra) {
				sleep(ctx, time.Duration(ra.seconds)*time.Second)
				continue
			}
			verr++
			backoff := time.Duration(verr) * 2 * time.Second
			if backoff > 60*time.Second {
				backoff = 60 * time.Second
			}
			b.logf("telegram: poll: %v (retry in %s)", err, backoff)
			sleep(ctx, backoff)
			continue
		}
		verr = 0
		for _, u := range ups {
			if u.UpdateID >= b.offset {
				b.offset = u.UpdateID + 1
			}
			if err := b.HandleUpdate(ctx, u); err != nil {
				b.logf("telegram: update %d: %v", u.UpdateID, err)
			}
		}
	}
}

func sleep(ctx context.Context, d time.Duration) {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
	case <-t.C:
	}
}

// pump sends queued alerts to every authorized chat, unless alerts are muted.
func (b *Bot) pump(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case msg := <-b.alerts:
			if until := b.be.MuteUntil(ctx); until.After(time.Now()) {
				b.logf("telegram: alerts muted until %s, dropped one", until.Format(time.RFC3339))
				continue
			}
			b.broadcast(ctx, msg)
		}
	}
}

// reportLoop posts the periodic status report while a period is configured.
func (b *Bot) reportLoop(ctx context.Context) {
	t := time.NewTicker(reportTick)
	defer t.Stop()
	b.mu.Lock()
	b.lastReport = time.Now()
	b.mu.Unlock()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-t.C:
			b.maybeReport(ctx, now)
		}
	}
}

// maybeReport sends the periodic report when one is due. A muted bot stays
// quiet but keeps its schedule, so the next report after /unmute is a full
// period away rather than immediate.
func (b *Bot) maybeReport(ctx context.Context, now time.Time) {
	every := b.be.ReportInterval(ctx)
	if every <= 0 {
		return
	}
	if until := b.be.MuteUntil(ctx); until.After(now) {
		return
	}
	b.mu.Lock()
	due := now.Sub(b.lastReport) >= every
	if due {
		b.lastReport = now
	}
	b.mu.Unlock()
	if !due {
		return
	}
	b.broadcast(ctx, b.be.Status(ctx))
}

// chats is the current set of allowed chat IDs.
func (b *Bot) chats() []int64 {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := make([]int64, 0, len(b.auth))
	for id := range b.auth {
		out = append(out, id)
	}
	return out
}

// broadcast posts text to every authorized chat.
func (b *Bot) broadcast(ctx context.Context, text string) {
	for _, id := range b.chats() {
		sctx, cancel := context.WithTimeout(ctx, 30*time.Second)
		if err := b.c.SendMessage(sctx, id, text); err != nil {
			b.logf("telegram: alert to %d failed: %v", id, err)
		}
		cancel()
	}
}

// HandleUpdate executes one incoming message. It is exported so the test
// suite can drive the command set without a polling loop.
func (b *Bot) HandleUpdate(ctx context.Context, u Update) error {
	if u.Message == nil {
		return nil
	}
	m := u.Message
	chatID := m.Chat.ID
	text := strings.TrimSpace(m.Text)
	if text == "" {
		return nil
	}
	cmd, args := parseCommand(text)

	switch cmd {
	case "id":
		return b.reply(ctx, chatID, fmt.Sprintf("chat id: %d", chatID))
	case "start":
		code := ""
		if len(args) > 0 {
			code = args[0]
		}
		if code == "" {
			return b.reply(ctx, chatID, "سلام. برای اتصال این چت، کد جفت‌سازی پنل را بفرستید: /start CODE")
		}
		if err := b.be.Pair(ctx, code, chatID); err != nil {
			return b.reply(ctx, chatID, "کد جفت‌سازی نامعتبر یا منقضی شده است.")
		}
		b.mu.Lock()
		b.auth[chatID] = true
		b.mu.Unlock()
		return b.reply(ctx, chatID, "این چت به پنل Ghost7X وصل شد. /help برای فهرست دستورها.")
	}

	if !b.Authorized(chatID) {
		return b.reply(ctx, chatID, "این چت مجاز نیست. کد جفت‌سازی را با /start CODE بفرستید.")
	}

	switch cmd {
	case "status":
		return b.reply(ctx, chatID, b.be.Status(ctx))
	case "restart":
		name := strings.Join(args, " ")
		out, err := b.be.Restart(ctx, name)
		if err != nil {
			return b.reply(ctx, chatID, "راه‌اندازی دوباره ناموفق بود: "+err.Error())
		}
		return b.reply(ctx, chatID, out)
	case "speedtest":
		name := strings.Join(args, " ")
		out, err := b.be.SpeedTest(ctx, name)
		if err != nil {
			return b.reply(ctx, chatID, err.Error())
		}
		return b.reply(ctx, chatID, out)
	case "servers":
		return b.reply(ctx, chatID, b.be.Servers(ctx))
	case "server":
		name := strings.Join(args, " ")
		if name == "" {
			return b.reply(ctx, chatID, "نام یا شناسه‌ی سرور را بنویسید: /server NAME")
		}
		out, err := b.be.Server(ctx, name)
		if err != nil {
			return b.reply(ctx, chatID, err.Error())
		}
		return b.reply(ctx, chatID, out)
	case "tunnels":
		return b.reply(ctx, chatID, b.be.Tunnels(ctx))
	case "tunnel":
		name := strings.Join(args, " ")
		if name == "" {
			return b.reply(ctx, chatID, "نام یا شناسه‌ی تونل را بنویسید: /tunnel NAME")
		}
		out, err := b.be.Tunnel(ctx, name)
		if err != nil {
			return b.reply(ctx, chatID, err.Error())
		}
		return b.reply(ctx, chatID, out)
	case "mute":
		return b.mute(ctx, chatID, args)
	case "unmute":
		if err := b.be.SetMuteUntil(ctx, time.Time{}); err != nil {
			return b.reply(ctx, chatID, "اعلان‌ها روشن نشدند: "+err.Error())
		}
		return b.reply(ctx, chatID, "اعلان‌ها روشن شدند.")
	case "report":
		return b.setReport(ctx, chatID, args)
	case "help":
		return b.reply(ctx, chatID, helpText)
	default:
		return b.reply(ctx, chatID, "دستور ناشناخته. /help")
	}
}

const helpText = `/status — وضعیت سرورها و تونل‌ها
/servers — فهرست سرورها
/server NAME — جزئیات یک سرور
/tunnels — فهرست تونل‌ها
/tunnel NAME — جزئیات یک تونل
/restart [نام تونل] — راه‌اندازی دوباره (بدون نام: همه)
/speedtest [نام] — تست سرعت
/mute 30m|2h|1d — خاموش کردن اعلان‌ها (تا ۳۰ روز)
/unmute — روشن کردن اعلان‌ها
/report 6h|12h|24h|off — گزارش دوره‌ای وضعیت
/id — شناسه این چت
/help — همین راهنما`

func (b *Bot) reply(ctx context.Context, chatID int64, text string) error {
	sctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	return b.c.SendMessage(sctx, chatID, text)
}

// SendText posts text to one chat; the panel uses it for the test message.
func (b *Bot) SendText(ctx context.Context, chatID int64, text string) error {
	return b.reply(ctx, chatID, text)
}

// parseCommand splits "/status@MyBot arg1 arg2" into ("status", [arg1 arg2]).
func parseCommand(text string) (string, []string) {
	if !strings.HasPrefix(text, "/") {
		return "", nil
	}
	fields := strings.Fields(text)
	head := strings.TrimPrefix(fields[0], "/")
	if i := strings.IndexByte(head, '@'); i >= 0 {
		head = head[:i]
	}
	return strings.ToLower(head), fields[1:]
}

// ParseChatIDs turns the comma separated settings value into chat IDs.
func ParseChatIDs(s string) []int64 {
	var out []int64
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if id, err := strconv.ParseInt(part, 10, 64); err == nil && id != 0 {
			out = append(out, id)
		}
	}
	return out
}

// LastFour returns the token suffix the UI is allowed to show.
func LastFour(token string) string {
	token = strings.TrimSpace(token)
	if len(token) <= 4 {
		return ""
	}
	return token[len(token)-4:]
}
