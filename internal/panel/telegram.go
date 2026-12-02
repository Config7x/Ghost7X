package panel

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"ghost7x/internal/model"
	"ghost7x/internal/telegram"
	"ghost7x/internal/tunnel"
)

// pairTTL is how long a pairing code stays valid.
const pairTTL = 10 * time.Minute

// TelegramModule runs the management bot as an optional panel module: a bad
// token, a blocked network or a hanging request only ever affects the bot.
type TelegramModule struct {
	mu    sync.Mutex
	bot   *telegram.Bot
	stop  context.CancelFunc
	pairs map[string]time.Time
	state string // disabled | running | error
	err   string
	chat  int64
	// allowed, when non-empty, is the optional allow-list for pairing
	// (telegram_admin_ids): only these chat IDs may claim a pairing code.
	// When empty, any chat holding a code may pair (the old behaviour).
	allowed map[int64]bool
}

// NewTelegramModule builds the module; call RegisterModule with it.
func NewTelegramModule() *TelegramModule {
	return &TelegramModule{pairs: map[string]time.Time{}, state: "disabled"}
}

// Name implements Module.
func (m *TelegramModule) Name() string { return "telegram" }

// Start implements Module: it loads the settings and starts polling when a
// token is configured.
func (m *TelegramModule) Start(ctx context.Context, a *App) error {
	return m.Reload(ctx, a)
}

// Stop implements Module.
func (m *TelegramModule) Stop() {
	m.mu.Lock()
	stop := m.stop
	m.stop = nil
	m.bot = nil
	m.state = "disabled"
	m.mu.Unlock()
	if stop != nil {
		stop()
	}
	setTelegramHook(nil)
}

// Reload re-reads the bot settings and restarts the poll loop. It is called
// when settings change, so enabling the bot does not need a panel restart.
func (m *TelegramModule) Reload(ctx context.Context, a *App) error {
	m.Stop()

	token := a.store.Setting("telegram_token")
	if token == "" {
		return nil
	}
	cfg := telegram.Config{
		Token:    token,
		APIBase:  a.store.Setting("telegram_api_base"),
		ProxyURL: a.store.Setting("telegram_proxy"),
		Logger:   a.log,
	}
	bot, err := telegram.New(cfg, &telegramBackend{m: m, a: a})
	if err != nil {
		m.fail(err)
		return err
	}
	chats := telegram.ParseChatIDs(a.store.Setting("telegram_admins"))
	if chat := telegram.ParseChatIDs(a.store.Setting("telegram_chat")); len(chat) > 0 {
		chats = append(chats, chat[0])
		m.mu.Lock()
		m.chat = chat[0]
		m.mu.Unlock()
	}
	// Optional pairing allow-list (telegram_admin_ids). Empty = anyone with
	// a code may pair, as before.
	allowed := map[int64]bool{}
	for _, id := range telegram.ParseChatIDs(a.store.Setting("telegram_admin_ids")) {
		allowed[id] = true
	}
	m.mu.Lock()
	if len(allowed) > 0 {
		m.allowed = allowed
	} else {
		m.allowed = nil
	}
	m.mu.Unlock()
	bot.SetAuthorized(chats...)

	runCtx, cancel := context.WithCancel(context.Background())
	m.mu.Lock()
	m.bot = bot
	m.stop = cancel
	m.state = "running"
	m.err = ""
	m.mu.Unlock()
	setTelegramHook(bot.Alert)

	go func() {
		if err := bot.Run(runCtx); err != nil {
			m.fail(err)
			setTelegramHook(nil)
			a.log.Printf("telegram module stopped: %v", err)
		}
	}()
	return nil
}

func (m *TelegramModule) fail(err error) {
	m.mu.Lock()
	m.state = "error"
	m.err = err.Error()
	m.mu.Unlock()
}

// Status is the shape the panel UI and API return.
func (m *TelegramModule) Status() map[string]any {
	m.mu.Lock()
	defer m.mu.Unlock()
	running := m.state == "running"
	return map[string]any{
		"state":   m.state,
		"running": running,
		"error":   m.err,
		"chat":    m.chat,
		"pairing": len(m.pairs),
	}
}

// PairCode issues a one-time code the operator sends to the bot as
// /start CODE. Codes expire after pairTTL and are never reused.
func (m *TelegramModule) PairCode() (string, time.Duration) {
	code := strings.ToUpper(randomHex(4))
	now := time.Now()
	m.mu.Lock()
	defer m.mu.Unlock()
	for k, exp := range m.pairs {
		if now.After(exp) {
			delete(m.pairs, k)
		}
	}
	m.pairs[code] = now.Add(pairTTL)
	return code, pairTTL
}

// Claim consumes a pairing code for one chat. When the optional
// telegram_admin_ids allow-list is set, chats outside it are rejected.
func (m *TelegramModule) Claim(code string, chatID int64) error {
	code = strings.ToUpper(strings.TrimSpace(code))
	m.mu.Lock()
	if len(m.allowed) > 0 && !m.allowed[chatID] {
		m.mu.Unlock()
		return errors.New("this chat is not on the pairing allow-list")
	}
	exp, ok := m.pairs[code]
	if ok {
		delete(m.pairs, code)
	}
	m.mu.Unlock()
	if !ok {
		return errors.New("pairing code is not valid")
	}
	if time.Now().After(exp) {
		return errors.New("pairing code expired")
	}
	return nil
}

// SendTest sends one message to the configured chat.
func (m *TelegramModule) SendTest(ctx context.Context, text string) error {
	m.mu.Lock()
	bot := m.bot
	chat := m.chat
	state := m.state
	m.mu.Unlock()
	if bot == nil || state != "running" {
		return errors.New("telegram bot is not running")
	}
	if chat == 0 {
		return errors.New("no chat paired yet")
	}
	return bot.SendText(ctx, chat, text)
}

// telegramBackend adapts the panel to the bot's command surface.
type telegramBackend struct {
	m *TelegramModule
	a *App
}

func (b *telegramBackend) Status(ctx context.Context) string {
	servers, _ := b.a.store.ListServers()
	tunnels, _ := b.a.store.ListTunnels()
	st := b.a.buildState()
	byID := map[string]string{}
	for _, v := range st.Tunnels {
		byID[v.ID] = string(v.Status.State)
	}

	var sb strings.Builder
	online := 0
	for _, s := range servers {
		if s.Online {
			online++
		}
	}
	fmt.Fprintf(&sb, "سرورها: %d از %d آنلاین\n", online, len(servers))
	fmt.Fprintf(&sb, "تونل‌ها: %d\n", len(tunnels))
	for _, t := range tunnels {
		state := byID[t.ID]
		if state == "" {
			state = string(model.StateStopped)
		}
		fmt.Fprintf(&sb, "• %s — %s (%s)\n", t.Name, state, t.Transport)
	}
	if len(tunnels) == 0 {
		sb.WriteString("هنوز تونلی ساخته نشده است.\n")
	}
	return strings.TrimRight(sb.String(), "\n")
}

func (b *telegramBackend) Restart(ctx context.Context, name string) (string, error) {
	tunnels, err := b.a.store.ListTunnels()
	if err != nil {
		return "", err
	}
	name = strings.TrimSpace(name)
	var targets []model.Tunnel
	if name == "" {
		targets = tunnels
	} else {
		for _, t := range tunnels {
			if strings.EqualFold(t.Name, name) || t.ID == name {
				targets = append(targets, t)
			}
		}
	}
	if len(targets) == 0 {
		if name == "" {
			return "", errors.New("هیچ تونلی وجود ندارد")
		}
		return "", fmt.Errorf("تونلی با نام %q پیدا نشد", name)
	}
	queued := 0
	for _, t := range targets {
		for _, srv := range []string{t.Entry, t.Exit} {
			if _, err := b.a.store.EnqueueCommand(srv, "restart_tunnel", map[string]string{"tunnel_id": t.ID}); err != nil {
				return "", err
			}
		}
		queued++
		b.a.store.AddEvent(model.Event{Kind: "tunnel", Level: "warn", Subject: t.ID,
			Message: "restart requested from telegram for " + t.Name})
	}
	b.a.hub.Bump()
	if name == "" {
		return fmt.Sprintf("درخواست راه‌اندازی دوباره برای %d تونل ثبت شد", queued), nil
	}
	return fmt.Sprintf("درخواست راه‌اندازی دوباره برای %s ثبت شد", targets[0].Name), nil
}

func (b *telegramBackend) SpeedTest(ctx context.Context, name string) (string, error) {
	tunnels, err := b.a.store.ListTunnels()
	if err != nil {
		return "", err
	}
	var t *model.Tunnel
	for i := range tunnels {
		if tunnels[i].Name == name || tunnels[i].ID == name {
			t = &tunnels[i]
			break
		}
	}
	if t == nil {
		return "", fmt.Errorf("تونلی با نام %q پیدا نشد", name)
	}
	if v := b.a.store.Setting("speedtest_enabled"); v == "0" || v == "false" {
		return "", errors.New("تست سرعت در تنظیمات غیرفعال است")
	}
	id, err := b.a.store.EnqueueCommand(t.Entry, "speedtest", map[string]any{
		"tunnel_id": t.ID, "streams": 4, "seconds": 10,
	})
	if err != nil {
		return "", err
	}
	// A queued command is a config change for the agent: wake its long
	// poll at once (heartbeats alone no longer bump the revision).
	b.a.hub.Bump()
	deadline := time.Now().Add(60 * time.Second)
	for time.Now().Before(deadline) {
		c, err := b.a.store.CommandResult(id)
		if err == nil && c.Done {
			if strings.HasPrefix(c.Result, "speedtest failed:") {
				return "", errors.New(strings.TrimSpace(strings.TrimPrefix(c.Result, "speedtest failed:")))
			}
			res, perr := tunnel.UnmarshalSpeedtest(c.Result)
			if perr != nil {
				return "", perr
			}
			return fmt.Sprintf("تست سرعت تونل %s\nسرعت میانگین: %s\nاوج: %s\nصدک ۹۵: %s\nRTT: %.1f ms\nافت بسته: %.1f%%",
				t.Name, tunnel.FormatMbps(res.Mbps), tunnel.FormatMbps(res.BestMbps),
				tunnel.FormatMbps(res.P95Mbps), res.RTTms, res.LossPct), nil
		}
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-time.After(500 * time.Millisecond):
		}
	}
	return "", errors.New("ایجنت در ۶۰ ثانیه پاسخ نداد")
}

func (b *telegramBackend) Pair(ctx context.Context, code string, chatID int64) error {
	if err := b.m.Claim(code, chatID); err != nil {
		return err
	}
	if err := b.a.store.SetSetting("telegram_chat", fmt.Sprintf("%d", chatID)); err != nil {
		return err
	}
	b.m.mu.Lock()
	b.m.chat = chatID
	b.m.mu.Unlock()
	return nil
}

// ---- HTTP handlers -------------------------------------------------------

func (a *App) telegramModule() *TelegramModule {
	a.modulesMu.RLock()
	defer a.modulesMu.RUnlock()
	if m, ok := a.modules["telegram"].(*TelegramModule); ok {
		return m
	}
	return nil
}

func (a *App) handleTelegramStatus(w http.ResponseWriter, r *http.Request) {
	m := a.telegramModule()
	out := map[string]any{"configured": a.store.Setting("telegram_token") != ""}
	if m != nil {
		for k, v := range m.Status() {
			out[k] = v
		}
	}
	out["token_hint"] = lastFour(a.store.Setting("telegram_token"))
	writeJSON(w, 200, out)
}

func (a *App) handleTelegramPair(w http.ResponseWriter, r *http.Request) {
	m := a.telegramModule()
	if m == nil {
		writeErr(w, 503, "telegram module is not registered")
		return
	}
	if a.store.Setting("telegram_token") == "" {
		writeErr(w, 400, "bot token is not configured")
		return
	}
	code, ttl := m.PairCode()
	writeJSON(w, 200, map[string]any{"code": code, "expires_in": int(ttl.Seconds()), "command": "/start " + code})
}

func (a *App) handleTelegramTest(w http.ResponseWriter, r *http.Request) {
	m := a.telegramModule()
	if m == nil {
		writeErr(w, 503, "telegram module is not registered")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	if err := m.SendTest(ctx, "✅ پیام آزمایشی از پنل Ghost7X"); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// reloadTelegram applies new bot settings without a panel restart.
func (a *App) reloadTelegram() {
	if m := a.telegramModule(); m != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := m.Reload(ctx, a); err != nil {
			a.log.Printf("telegram reload: %v", err)
		}
	}
}

// lastFour renders the tail of a secret for the UI.
func lastFour(s string) string {
	s = strings.TrimSpace(s)
	if len(s) <= 4 {
		return ""
	}
	return s[len(s)-4:]
}
