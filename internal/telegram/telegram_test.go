package telegram

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

const testToken = "123456:AAHtestTOKENmustNotLeak0000abcd"

// fakeAPI is a minimal Bot API: it records sendMessage calls and hands out
// queued updates for getUpdates.
type fakeAPI struct {
	mu      sync.Mutex
	updates []Update
	sent    []sentMessage
}

type sentMessage struct {
	ChatID int64
	Text   string
}

func (f *fakeAPI) handler(token string) http.Handler {
	mux := http.NewServeMux()
	base := "/bot" + token
	check := func(w http.ResponseWriter, r *http.Request, method string) bool {
		if r.URL.Path != base+"/"+method {
			http.NotFound(w, r)
			return false
		}
		if err := r.ParseForm(); err != nil {
			http.Error(w, "bad form", http.StatusBadRequest)
			return false
		}
		return true
	}
	reply := func(w http.ResponseWriter, v any) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "result": v})
	}
	mux.HandleFunc(base+"/getMe", func(w http.ResponseWriter, r *http.Request) {
		if check(w, r, "getMe") {
			reply(w, User{ID: 42, Username: "ghost7x_bot"})
		}
	})
	mux.HandleFunc(base+"/getUpdates", func(w http.ResponseWriter, r *http.Request) {
		if !check(w, r, "getUpdates") {
			return
		}
		f.mu.Lock()
		out := f.updates
		f.updates = nil
		f.mu.Unlock()
		if out == nil {
			out = []Update{}
		}
		reply(w, out)
	})
	mux.HandleFunc(base+"/sendMessage", func(w http.ResponseWriter, r *http.Request) {
		if !check(w, r, "sendMessage") {
			return
		}
		chatID, _ := strconv.ParseInt(r.Form.Get("chat_id"), 10, 64)
		f.mu.Lock()
		f.sent = append(f.sent, sentMessage{ChatID: chatID, Text: r.Form.Get("text")})
		f.mu.Unlock()
		reply(w, map[string]any{"message_id": 1})
	})
	return mux
}

func (f *fakeAPI) push(u Update) {
	f.mu.Lock()
	f.updates = append(f.updates, u)
	f.mu.Unlock()
}

func (f *fakeAPI) pushed(chatID int64) []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []string
	for _, m := range f.sent {
		if m.ChatID == chatID {
			out = append(out, m.Text)
		}
	}
	return out
}

func (f *fakeAPI) waitFor(t *testing.T, chatID int64, contains string) []string {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		got := f.pushed(chatID)
		for _, g := range got {
			if strings.Contains(g, contains) {
				return got
			}
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("no reply to chat %d containing %q; got %v", chatID, contains, f.pushed(chatID))
	return nil
}

type fakeBackend struct {
	mu          sync.Mutex
	status      string
	restarted   []string
	speedErr    error
	paired      map[string]int64
	pairErr     error
	serversText string
	tunnelsText string
	serverErr   error
	tunnelErr   error
	muteUntil   time.Time
	reportEvery time.Duration
}

func (b *fakeBackend) Status(ctx context.Context) string { return b.status }

func (b *fakeBackend) Restart(ctx context.Context, name string) (string, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.restarted = append(b.restarted, name)
	if name == "" {
		return "همه تونل‌ها دوباره راه‌اندازی شدند", nil
	}
	return "تونل " + name + " دوباره راه‌اندازی شد", nil
}

func (b *fakeBackend) SpeedTest(ctx context.Context, name string) (string, error) {
	if b.speedErr != nil {
		return "", b.speedErr
	}
	return "سرعت: 100 Mbit/s", nil
}

func (b *fakeBackend) Pair(ctx context.Context, code string, chatID int64) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.pairErr != nil {
		return b.pairErr
	}
	if b.paired == nil {
		b.paired = map[string]int64{}
	}
	if _, ok := b.paired[code]; ok {
		return errors.New("code already used")
	}
	b.paired[code] = chatID
	return nil
}

func (b *fakeBackend) Servers(ctx context.Context) string { return b.serversText }

func (b *fakeBackend) Server(ctx context.Context, name string) (string, error) {
	if b.serverErr != nil {
		return "", b.serverErr
	}
	return "سرور " + name, nil
}

func (b *fakeBackend) Tunnels(ctx context.Context) string { return b.tunnelsText }

func (b *fakeBackend) Tunnel(ctx context.Context, name string) (string, error) {
	if b.tunnelErr != nil {
		return "", b.tunnelErr
	}
	return "تونل " + name, nil
}

func (b *fakeBackend) MuteUntil(ctx context.Context) time.Time {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.muteUntil
}

func (b *fakeBackend) SetMuteUntil(ctx context.Context, until time.Time) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.muteUntil = until
	return nil
}

func (b *fakeBackend) ReportInterval(ctx context.Context) time.Duration {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.reportEvery
}

func (b *fakeBackend) SetReportInterval(ctx context.Context, every time.Duration) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.reportEvery = every
	return nil
}

func newTestBot(t *testing.T) (*Bot, *fakeAPI, *fakeBackend, *bytes.Buffer) {
	t.Helper()
	api := &fakeAPI{}
	srv := httptest.NewServer(api.handler(testToken))
	t.Cleanup(srv.Close)
	logs := &bytes.Buffer{}
	be := &fakeBackend{status: "۲ سرور، ۳ تونل — همه سالم"}
	bot, err := New(Config{Token: testToken, APIBase: srv.URL, Logger: log.New(logs, "", 0)}, be)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return bot, api, be, logs
}

func msg(chatID int64, text string) Update {
	return Update{UpdateID: 1, Message: &Message{
		MessageID: 1, Chat: Chat{ID: chatID, Type: "private"}, From: &User{ID: chatID}, Text: text,
	}}
}

func TestUnauthorizedChatCannotCommand(t *testing.T) {
	bot, api, be, _ := newTestBot(t)
	if err := bot.HandleUpdate(context.Background(), msg(7, "/restart main")); err != nil {
		t.Fatalf("HandleUpdate: %v", err)
	}
	if len(be.restarted) != 0 {
		t.Fatalf("restart ran for an unauthorized chat: %v", be.restarted)
	}
	got := api.pushed(7)
	if len(got) != 1 || !strings.Contains(got[0], "مجاز نیست") {
		t.Fatalf("expected a not-authorized reply, got %q", got)
	}
}

func TestPairThenStatusAndRestart(t *testing.T) {
	bot, api, be, _ := newTestBot(t)
	ctx := context.Background()

	if err := bot.HandleUpdate(ctx, msg(99, "/start abcd1234")); err != nil {
		t.Fatalf("pair: %v", err)
	}
	be.mu.Lock()
	pairedTo := be.paired["abcd1234"]
	be.mu.Unlock()
	if pairedTo != 99 {
		t.Fatalf("pair code not claimed by chat: %v", be.paired)
	}
	if !bot.Authorized(99) {
		t.Fatal("paired chat is not authorized")
	}

	if err := bot.HandleUpdate(ctx, msg(99, "/status")); err != nil {
		t.Fatalf("status: %v", err)
	}
	got := api.pushed(99)
	if len(got) == 0 || got[len(got)-1] != be.status {
		t.Fatalf("status reply = %q", got)
	}

	if err := bot.HandleUpdate(ctx, msg(99, "/restart@ghost7x_bot main")); err != nil {
		t.Fatalf("restart: %v", err)
	}
	if len(be.restarted) != 1 || be.restarted[0] != "main" {
		t.Fatalf("restart args = %v", be.restarted)
	}
}

func TestPairRejectsBadCode(t *testing.T) {
	bot, api, be, _ := newTestBot(t)
	be.pairErr = errors.New("unknown code")
	if err := bot.HandleUpdate(context.Background(), msg(5, "/start nope")); err != nil {
		t.Fatalf("HandleUpdate: %v", err)
	}
	if bot.Authorized(5) {
		t.Fatal("chat authorized after a rejected code")
	}
	got := api.pushed(5)
	if len(got) != 1 || !strings.Contains(got[0], "نامعتبر") {
		t.Fatalf("reply = %q", got)
	}
}

func TestSpeedTestErrorIsReported(t *testing.T) {
	bot, api, be, _ := newTestBot(t)
	bot.SetAuthorized(3)
	be.speedErr = errors.New("speed test is not enabled")
	if err := bot.HandleUpdate(context.Background(), msg(3, "/speedtest srv1")); err != nil {
		t.Fatalf("HandleUpdate: %v", err)
	}
	got := api.pushed(3)
	if len(got) != 1 || !strings.Contains(got[0], "not enabled") {
		t.Fatalf("reply = %q", got)
	}
}

func TestIDCommandAlwaysAnswers(t *testing.T) {
	bot, api, _, _ := newTestBot(t)
	if err := bot.HandleUpdate(context.Background(), msg(-100123, "/id")); err != nil {
		t.Fatalf("HandleUpdate: %v", err)
	}
	got := api.pushed(-100123)
	if len(got) != 1 || !strings.Contains(got[0], "-100123") {
		t.Fatalf("reply = %q", got)
	}
}

// TestRunPollsAndReplies drives the real polling loop against the fake API.
func TestRunPollsAndReplies(t *testing.T) {
	bot, api, _, _ := newTestBot(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	done := make(chan error, 1)
	go func() { done <- bot.Run(ctx) }()

	api.push(msg(-55, "/id"))
	api.waitFor(t, -55, "-55")

	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Run returned %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not stop after cancel")
	}
}

func TestAlertIsDeliveredToAuthorizedChats(t *testing.T) {
	bot, api, _, _ := newTestBot(t)
	bot.SetAuthorized(11, 22)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go bot.Run(ctx)
	// Give the poll loop a moment to start the alert pump.
	time.Sleep(100 * time.Millisecond)

	bot.Alert("⚠️ سرویس down شد")
	api.waitFor(t, 11, "down شد")
	api.waitFor(t, 22, "down شد")
}

func TestAlertNeverBlocksAndLogsDrops(t *testing.T) {
	bot, _, _, logs := newTestBot(t)
	bot.SetAuthorized(1)
	for i := 0; i < AlertQueue+10; i++ {
		done := make(chan struct{})
		go func() {
			bot.Alert("alert")
			close(done)
		}()
		select {
		case <-done:
		case <-time.After(time.Second):
			t.Fatal("Alert blocked the caller")
		}
	}
	if !strings.Contains(logs.String(), "dropped") {
		t.Fatalf("expected a drop log line, got %q", logs.String())
	}
}

func TestTokenNeverAppearsInErrorOrLog(t *testing.T) {
	api := &fakeAPI{}
	// This server only knows a different token, so every call 404s: the
	// client must not leak the real token through the error or the log.
	srv := httptest.NewServer(api.handler("other"))
	t.Cleanup(srv.Close)
	logs := &bytes.Buffer{}
	bot, err := New(Config{Token: testToken, APIBase: srv.URL, Logger: log.New(logs, "", 0), Timeout: 2 * time.Second},
		&fakeBackend{})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	err = bot.HandleUpdate(context.Background(), msg(1, "/id"))
	if err == nil {
		t.Fatal("expected an error against a server that does not know the token")
	}
	if strings.Contains(err.Error(), testToken) {
		t.Fatalf("token leaked in error: %v", err)
	}
	if strings.Contains(logs.String(), testToken) {
		t.Fatalf("token leaked in logs: %q", logs.String())
	}
}

func TestParseCommand(t *testing.T) {
	cases := []struct {
		in   string
		cmd  string
		args []string
	}{
		{"/status", "status", nil},
		{"/status@ghost7x_bot", "status", nil},
		{"/restart main", "restart", []string{"main"}},
		{"/RESTART main two", "restart", []string{"main", "two"}},
		{"hello", "", nil},
	}
	for _, c := range cases {
		cmd, args := parseCommand(c.in)
		if cmd != c.cmd || strings.Join(args, ",") != strings.Join(c.args, ",") {
			t.Fatalf("parseCommand(%q) = %q %v", c.in, cmd, args)
		}
	}
}

func TestParseChatIDsAndLastFour(t *testing.T) {
	ids := ParseChatIDs(" 12, x, -100987, 0 ,34 ")
	if len(ids) != 3 || ids[0] != 12 || ids[1] != -100987 || ids[2] != 34 {
		t.Fatalf("ParseChatIDs = %v", ids)
	}
	if got := LastFour(testToken); got != "abcd" {
		t.Fatalf("LastFour = %q", got)
	}
}

func TestClientConfigValidation(t *testing.T) {
	if _, err := NewClient(Config{Token: testToken, ProxyURL: "socks5://user:pass@127.0.0.1:1080"}); err != nil {
		t.Fatalf("socks5 config: %v", err)
	}
	if _, err := NewClient(Config{Token: testToken, ProxyURL: "http://127.0.0.1:8080"}); err != nil {
		t.Fatalf("http proxy config: %v", err)
	}
	if _, err := NewClient(Config{Token: ""}); err == nil {
		t.Fatal("empty token accepted")
	}
	if _, err := New(Config{Token: testToken}, nil); err == nil {
		t.Fatal("nil backend accepted")
	}
}

func TestServersAndTunnelsCommands(t *testing.T) {
	bot, api, be, _ := newTestBot(t)
	bot.SetAuthorized(31)
	be.serversText = "سرورها (1):\n• edge1 — آنلاین"
	be.tunnelsText = "تونل‌ها (1):\n• main — برقرار"
	ctx := context.Background()

	for _, in := range []string{"/servers", "/server edge1", "/tunnels", "/tunnel main"} {
		if err := bot.HandleUpdate(ctx, msg(31, in)); err != nil {
			t.Fatalf("%s: %v", in, err)
		}
	}
	got := api.pushed(31)
	want := []string{be.serversText, "سرور edge1", be.tunnelsText, "تونل main"}
	if len(got) != len(want) {
		t.Fatalf("replies = %q", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("reply %d = %q, want %q", i, got[i], want[i])
		}
	}

	be.serverErr = errors.New("سروری با نام \"nope\" پیدا نشد")
	if err := bot.HandleUpdate(ctx, msg(31, "/server nope")); err != nil {
		t.Fatalf("/server nope: %v", err)
	}
	if last := api.pushed(31); len(last) == 0 || !strings.Contains(last[len(last)-1], "پیدا نشد") {
		t.Fatalf("unknown server reply = %q", last)
	}

	for _, in := range []string{"/server", "/tunnel"} {
		if err := bot.HandleUpdate(ctx, msg(31, in)); err != nil {
			t.Fatalf("%s: %v", in, err)
		}
		if last := api.pushed(31); len(last) == 0 || !strings.Contains(last[len(last)-1], "NAME") {
			t.Fatalf("%s without a name = %q", in, last)
		}
	}
}

func TestMuteSilencesAlertsThenUnmuteResumes(t *testing.T) {
	bot, api, be, _ := newTestBot(t)
	bot.SetAuthorized(41)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go bot.Run(ctx)
	time.Sleep(100 * time.Millisecond)

	if err := bot.HandleUpdate(ctx, msg(41, "/mute 2h")); err != nil {
		t.Fatalf("/mute 2h: %v", err)
	}
	got := api.pushed(41)
	if len(got) != 1 || !strings.Contains(got[0], "2 ساعت") {
		t.Fatalf("mute reply = %q", got)
	}
	left := time.Until(be.MuteUntil(ctx))
	if left < 2*time.Hour-time.Minute || left > 2*time.Hour {
		t.Fatalf("mute deadline is %v away, want about 2h", left)
	}

	bot.Alert("⚠️ تونل main قطع شد")
	time.Sleep(200 * time.Millisecond)
	for _, m := range api.pushed(41) {
		if strings.Contains(m, "قطع شد") {
			t.Fatalf("alert delivered while muted: %q", api.pushed(41))
		}
	}

	if err := bot.HandleUpdate(ctx, msg(41, "/unmute")); err != nil {
		t.Fatalf("/unmute: %v", err)
	}
	if !be.MuteUntil(ctx).IsZero() {
		t.Fatal("unmute did not clear the deadline")
	}
	bot.Alert("⚠️ تونل main برگشت")
	api.waitFor(t, 41, "برگشت")
}

func TestMuteRejectsOutOfRangeAndReportsRemaining(t *testing.T) {
	bot, api, be, _ := newTestBot(t)
	bot.SetAuthorized(42)
	ctx := context.Background()

	for _, in := range []string{"/mute 60d", "/mute nonsense", "/mute 5s"} {
		if err := bot.HandleUpdate(ctx, msg(42, in)); err != nil {
			t.Fatalf("%s: %v", in, err)
		}
		if last := api.pushed(42); len(last) == 0 || !strings.Contains(last[len(last)-1], "نامعتبر") {
			t.Fatalf("%s reply = %q", in, last)
		}
	}
	if !be.MuteUntil(ctx).IsZero() {
		t.Fatal("a rejected /mute still set a deadline")
	}

	be.muteUntil = time.Now().Add(90 * time.Minute)
	if err := bot.HandleUpdate(ctx, msg(42, "/mute")); err != nil {
		t.Fatalf("/mute: %v", err)
	}
	if last := api.pushed(42); len(last) == 0 || !strings.Contains(last[len(last)-1], "خاموش") {
		t.Fatalf("bare /mute reply = %q", last)
	}
}

func TestParseMute(t *testing.T) {
	cases := []struct {
		in   string
		want time.Duration
		ok   bool
	}{
		{"30m", 30 * time.Minute, true},
		{"2h", 2 * time.Hour, true},
		{"1d", 24 * time.Hour, true},
		{"30d", 30 * 24 * time.Hour, true},
		{"45", 45 * time.Minute, true},
		{"31d", 0, false},
		{"30s", 0, false},
		{"", 0, false},
	}
	for _, c := range cases {
		got, err := parseMute(c.in)
		if c.ok && (err != nil || got != c.want) {
			t.Fatalf("parseMute(%q) = %v, %v; want %v", c.in, got, err, c.want)
		}
		if !c.ok && err == nil {
			t.Fatalf("parseMute(%q) accepted a bad duration", c.in)
		}
	}
}

func TestReportCommandSetsThePeriod(t *testing.T) {
	bot, api, be, _ := newTestBot(t)
	bot.SetAuthorized(43)
	ctx := context.Background()

	if err := bot.HandleUpdate(ctx, msg(43, "/report 6h")); err != nil {
		t.Fatalf("/report 6h: %v", err)
	}
	if be.ReportInterval(ctx) != 6*time.Hour {
		t.Fatalf("report interval = %v", be.ReportInterval(ctx))
	}
	if err := bot.HandleUpdate(ctx, msg(43, "/report off")); err != nil {
		t.Fatalf("/report off: %v", err)
	}
	if be.ReportInterval(ctx) != 0 {
		t.Fatalf("report interval = %v after off", be.ReportInterval(ctx))
	}
	if err := bot.HandleUpdate(ctx, msg(43, "/report 7m")); err != nil {
		t.Fatalf("/report 7m: %v", err)
	}
	if last := api.pushed(43); len(last) == 0 || !strings.Contains(last[len(last)-1], "نامعتبر") {
		t.Fatalf("bad /report reply = %q", last)
	}
}

func TestPeriodicReportReachesChats(t *testing.T) {
	bot, api, be, _ := newTestBot(t)
	bot.SetAuthorized(51)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	be.reportEvery = time.Second
	go bot.Run(ctx)

	api.waitFor(t, 51, be.status)
}

func TestPeriodicReportStaysQuietWhileMuted(t *testing.T) {
	bot, api, be, _ := newTestBot(t)
	bot.SetAuthorized(52)
	be.reportEvery = time.Second
	be.muteUntil = time.Now().Add(time.Hour)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go bot.Run(ctx)

	time.Sleep(2500 * time.Millisecond)
	for _, m := range api.pushed(52) {
		if strings.Contains(m, be.status) {
			t.Fatalf("periodic report sent while muted: %q", api.pushed(52))
		}
	}
}
