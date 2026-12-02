package panel

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"path/filepath"
	"testing"
)

// testPanel returns a panel backed by a fresh on-disk SQLite database, so the
// tests exercise the real store, schema and migrations.
func testPanel(t *testing.T) (*httptest.Server, *App) {
	t.Helper()
	dir := t.TempDir()
	app, err := New(Config{DataDir: dir, DBPath: filepath.Join(dir, "panel.db"), Version: "test"}, nil)
	if err != nil {
		t.Fatalf("panel.New: %v", err)
	}
	srv := httptest.NewServer(app.Handler())
	t.Cleanup(func() {
		srv.Close()
		_ = app.store.Close()
	})
	return srv, app
}

type client struct {
	t    *testing.T
	base string
	http *http.Client
	csrf string
}

func newClient(t *testing.T, base string) *client {
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatalf("cookiejar: %v", err)
	}
	return &client{t: t, base: base, http: &http.Client{Jar: jar}}
}

// do performs a request and returns the status and decoded body.
func (c *client) do(method, path string, body any, headers map[string]string) (int, map[string]any) {
	c.t.Helper()
	var rdr io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			c.t.Fatalf("marshal: %v", err)
		}
		rdr = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, c.base+path, rdr)
	if err != nil {
		c.t.Fatalf("request: %v", err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.csrf != "" {
		req.Header.Set("X-CSRF", c.csrf)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	res, err := c.http.Do(req)
	if err != nil {
		c.t.Fatalf("%s %s: %v", method, path, err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	out := map[string]any{}
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &out)
	}
	return res.StatusCode, out
}

func (c *client) setup(password string) {
	c.t.Helper()
	code, body := c.do("POST", "/api/setup", map[string]string{"password": password, "language": "en"}, nil)
	if code != 200 {
		c.t.Fatalf("setup: status %d body %v", code, body)
	}
	csrf, _ := body["csrf"].(string)
	if csrf == "" {
		c.t.Fatalf("setup returned no csrf token: %v", body)
	}
	c.csrf = csrf
}

func TestPanelRequiresLogin(t *testing.T) {
	srv, _ := testPanel(t)
	c := newClient(t, srv.URL)

	code, body := c.do("GET", "/api/servers", nil, nil)
	if code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated list: got %d, want 401", code)
	}
	if body["error"] != "login required" {
		t.Fatalf("error body: %v", body)
	}
}

func TestPanelSetupOnceThenLogin(t *testing.T) {
	srv, _ := testPanel(t)
	c := newClient(t, srv.URL)

	code, body := c.do("GET", "/api/session", nil, nil)
	if code != 200 || body["setup_needed"] != true {
		t.Fatalf("fresh session: %d %v", code, body)
	}

	c.setup("correct-horse-battery")

	code, body = c.do("POST", "/api/setup", map[string]string{"password": "another-password"}, nil)
	if code != http.StatusConflict {
		t.Fatalf("second setup: got %d, want 409 (%v)", code, body)
	}

	// A fresh client must log in; the wrong password is rejected.
	other := newClient(t, srv.URL)
	code, body = other.do("POST", "/api/login", map[string]string{"password": "wrong-password"}, nil)
	if code != http.StatusUnauthorized {
		t.Fatalf("bad login: got %d, want 401 (%v)", code, body)
	}
	code, body = other.do("POST", "/api/login", map[string]string{"password": "correct-horse-battery"}, nil)
	if code != 200 {
		t.Fatalf("login: got %d (%v)", code, body)
	}
	if csrf, _ := body["csrf"].(string); csrf == "" {
		t.Fatalf("login returned no csrf: %v", body)
	}
}

func TestPanelServerCreatePersistsAndNeedsCSRF(t *testing.T) {
	srv, app := testPanel(t)
	c := newClient(t, srv.URL)
	c.setup("correct-horse-battery")

	payload := map[string]any{"name": "edge-1", "address": "203.0.113.10", "role": "entry"}

	// Without the CSRF header a write must be refused.
	saved := c.csrf
	c.csrf = ""
	code, body := c.do("POST", "/api/servers", payload, nil)
	c.csrf = saved
	if code != http.StatusForbidden {
		t.Fatalf("write without CSRF: got %d, want 403 (%v)", code, body)
	}

	code, body = c.do("POST", "/api/servers", payload, nil)
	if code != http.StatusCreated {
		t.Fatalf("create server: got %d (%v)", code, body)
	}
	if secret, _ := body["secret"].(string); secret == "" {
		t.Fatalf("create server returned no one-time secret: %v", body)
	}

	// The row is in the database itself, not only in the response.
	var n int
	if err := app.store.db.QueryRow(`SELECT COUNT(*) FROM servers WHERE name = ?`, "edge-1").Scan(&n); err != nil {
		t.Fatalf("query servers: %v", err)
	}
	if n != 1 {
		t.Fatalf("servers rows for edge-1 = %d, want 1", n)
	}

	res, err := c.http.Get(srv.URL + "/api/servers")
	if err != nil {
		t.Fatalf("list servers: %v", err)
	}
	raw, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatalf("list servers: status %d (%s)", res.StatusCode, raw)
	}
	var list []map[string]any
	if err := json.Unmarshal(raw, &list); err != nil {
		t.Fatalf("list servers body %s: %v", raw, err)
	}
	if len(list) != 1 {
		t.Fatalf("listed %d servers, want 1 (%s)", len(list), raw)
	}

	// Re-adding the same host after a reinstall is allowed and mints a new
	// server row with its own secret.
	code, again := c.do("POST", "/api/servers", payload, nil)
	if code != http.StatusCreated {
		t.Fatalf("re-add server: got %d (%v)", code, body)
	}
	first, _ := body["server"].(map[string]any)
	second, _ := again["server"].(map[string]any)
	if first["id"] == second["id"] {
		t.Fatalf("re-added server reused id %v", first["id"])
	}
}

func TestPanelTunnelValidationAndPersistence(t *testing.T) {
	srv, app := testPanel(t)
	c := newClient(t, srv.URL)
	c.setup("correct-horse-battery")

	ids := map[string]string{}
	for _, s := range []map[string]any{
		{"name": "entry-1", "address": "203.0.113.10", "role": "entry"},
		{"name": "exit-1", "address": "198.51.100.20", "role": "exit"},
	} {
		code, body := c.do("POST", "/api/servers", s, nil)
		if code != http.StatusCreated {
			t.Fatalf("create %v: %d %v", s["name"], code, body)
		}
		srvObj, _ := body["server"].(map[string]any)
		ids[s["name"].(string)], _ = srvObj["id"].(string)
	}

	base := map[string]any{
		"name":      "web",
		"entry":     ids["entry-1"],
		"exit":      ids["exit-1"],
		"transport": "tcp",
		"forwards":  []map[string]any{{"listen_port": 8080, "protocol": "tcp", "backends": []string{"127.0.0.1:80"}}},
		"direction": "direct",
		"enabled":   true,
	}

	// An unknown transport is rejected at the boundary.
	bad := map[string]any{}
	for k, v := range base {
		bad[k] = v
	}
	bad["transport"] = "carrier-pigeon"
	code, body := c.do("POST", "/api/tunnels", bad, nil)
	if code != http.StatusBadRequest {
		t.Fatalf("bad transport: got %d, want 400 (%v)", code, body)
	}
	if probs, _ := body["problems"].([]any); len(probs) == 0 {
		t.Fatalf("bad transport gave no problems list: %v", body)
	}

	code, body = c.do("POST", "/api/tunnels", base, nil)
	if code != http.StatusCreated {
		t.Fatalf("create tunnel: got %d (%v)", code, body)
	}
	tunID, _ := body["id"].(string)
	if tunID == "" {
		t.Fatalf("create tunnel returned no id: %v", body)
	}
	if port, _ := body["carrier_port"].(float64); port == 0 {
		t.Fatalf("create tunnel assigned no carrier port: %v", body)
	}

	var name string
	if err := app.store.db.QueryRow(`SELECT name FROM tunnels WHERE id = ?`, tunID).Scan(&name); err != nil {
		t.Fatalf("query tunnel: %v", err)
	}
	if name != "web" {
		t.Fatalf("tunnel name = %q, want web", name)
	}

	// Delete removes it again and the database follows.
	code, body = c.do("DELETE", "/api/tunnels/"+tunID, nil, nil)
	if code != 200 && code != 204 {
		t.Fatalf("delete tunnel: got %d (%v)", code, body)
	}
	var left int
	if err := app.store.db.QueryRow(`SELECT COUNT(*) FROM tunnels WHERE id = ?`, tunID).Scan(&left); err != nil {
		t.Fatalf("count tunnels: %v", err)
	}
	if left != 0 {
		t.Fatalf("tunnel still present after delete: %d rows", left)
	}
}

func TestPanelServesUIAndStaticAssets(t *testing.T) {
	srv, _ := testPanel(t)
	c := newClient(t, srv.URL)

	for _, path := range []string{"/", "/install.sh"} {
		res, err := c.http.Get(srv.URL + path)
		if err != nil {
			t.Fatalf("GET %s: %v", path, err)
		}
		body, _ := io.ReadAll(res.Body)
		res.Body.Close()
		if res.StatusCode != 200 || len(body) == 0 {
			t.Fatalf("GET %s: status %d, %d bytes", path, res.StatusCode, len(body))
		}
	}
}

func TestAgentAPIRefusesBadToken(t *testing.T) {
	srv, _ := testPanel(t)
	c := newClient(t, srv.URL)
	c.setup("correct-horse-battery")

	code, body := c.do("POST", "/api/agent/sync", map[string]any{"since": 0}, map[string]string{"Authorization": "Bearer nope"})
	if code != http.StatusUnauthorized && code != http.StatusForbidden {
		t.Fatalf("agent sync with bad token: got %d (%v)", code, body)
	}
}
