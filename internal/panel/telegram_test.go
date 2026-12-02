package panel

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// tgFakeAPI is a tiny Bot API stand-in: it hands out queued updates and
// records outgoing messages, so the module can be exercised end to end over
// HTTP without touching Telegram.
type tgFakeAPI struct {
	mu      sync.Mutex
	updates []map[string]any
	sent    []string
}

func (f *tgFakeAPI) server(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	reply := func(w http.ResponseWriter, result any) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "result": result})
	}
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		switch {
		case strings.HasSuffix(r.URL.Path, "/getMe"):
			reply(w, map[string]any{"id": 42, "username": "ghost7x_bot"})
		case strings.HasSuffix(r.URL.Path, "/getUpdates"):
			f.mu.Lock()
			out := f.updates
			f.updates = nil
			f.mu.Unlock()
			if out == nil {
				out = []map[string]any{}
			}
			reply(w, out)
		case strings.HasSuffix(r.URL.Path, "/sendMessage"):
			f.mu.Lock()
			f.sent = append(f.sent, r.Form.Get("text"))
			f.mu.Unlock()
			reply(w, map[string]any{"message_id": 1})
		default:
			http.NotFound(w, r)
		}
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func (f *tgFakeAPI) push(text string, chatID int64, id int64) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.updates = append(f.updates, map[string]any{
		"update_id": id,
		"message": map[string]any{
			"message_id": id,
			"chat":       map[string]any{"id": chatID, "type": "private"},
			"from":       map[string]any{"id": chatID},
			"text":       text,
		},
	})
}

func (f *tgFakeAPI) messages() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.sent...)
}

func waitForSetting(t *testing.T, app *App, key, want string) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if app.store.Setting(key) == want {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("setting %s = %q, want %q", key, app.store.Setting(key), want)
}

func TestTelegramPairingAndTestMessage(t *testing.T) {
	srv, app := testPanel(t)
	mod := NewTelegramModule()
	app.RegisterModule(mod)
	t.Cleanup(func() {
		mod.Stop()
		setTelegramHook(nil)
	})

	api := &tgFakeAPI{}
	botAPI := api.server(t)

	c := newClient(t, srv.URL)
	c.setup("a-long-enough-password")

	code, body := c.do("PUT", "/api/settings", map[string]string{
		"telegram_token":    "123:TESTtoken",
		"telegram_api_base": botAPI.URL,
	}, nil)
	if code != 200 {
		t.Fatalf("settings: %d %v", code, body)
	}

	// The token must never come back from the API in clear text.
	code, settings := c.do("GET", "/api/settings", nil, nil)
	if code != 200 {
		t.Fatalf("get settings: %d", code)
	}
	got, _ := settings["telegram_token"].(string)
	if strings.Contains(got, "TESTtoken") || !strings.HasPrefix(got, "saved:") {
		t.Fatalf("token not masked: %q", got)
	}

	code, status := c.do("GET", "/api/telegram", nil, nil)
	if code != 200 || status["configured"] != true {
		t.Fatalf("telegram status: %d %v", code, status)
	}

	code, pair := c.do("POST", "/api/telegram/pair", map[string]string{}, nil)
	if code != 200 {
		t.Fatalf("pair: %d %v", code, pair)
	}
	pairCode, _ := pair["code"].(string)
	if pairCode == "" {
		t.Fatalf("no pairing code: %v", pair)
	}

	// The operator sends /start CODE; the bot pairs that chat.
	const chatID = 777001
	api.push("/start "+pairCode, chatID, 1)
	waitForSetting(t, app, "telegram_chat", strconv.FormatInt(chatID, 10))

	code, tb := c.do("POST", "/api/telegram/test", map[string]string{}, nil)
	if code != 200 {
		t.Fatalf("test message: %d %v", code, tb)
	}
	found := false
	for _, m := range api.messages() {
		if strings.Contains(m, "پیام آزمایشی") {
			found = true
		}
	}
	if !found {
		t.Fatalf("test message not delivered: %v", api.messages())
	}
}

func TestTelegramPairNeedsToken(t *testing.T) {
	srv, app := testPanel(t)
	mod := NewTelegramModule()
	app.RegisterModule(mod)
	t.Cleanup(mod.Stop)

	c := newClient(t, srv.URL)
	c.setup("a-long-enough-password")

	code, body := c.do("POST", "/api/telegram/pair", map[string]string{}, nil)
	if code != 400 {
		t.Fatalf("pair without token: %d %v", code, body)
	}
}

func TestTelegramPairCodeSingleUseAndExpiry(t *testing.T) {
	m := NewTelegramModule()
	code, _ := m.PairCode()
	if err := m.Claim(code, 5); err != nil {
		t.Fatalf("claim: %v", err)
	}
	if err := m.Claim(code, 6); err == nil {
		t.Fatal("code accepted twice")
	}

	m.pairs["OLD"] = time.Now().Add(-time.Minute)
	if err := m.Claim("OLD", 7); err == nil {
		t.Fatal("expired code accepted")
	}
}
