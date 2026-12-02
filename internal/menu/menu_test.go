package menu

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// strictTunnel/strictServer mirror the request structs the real panel
// decodes with DisallowUnknownFields: a menu PUT body with any other key
// is rejected with 400, exactly like the real panel does.
type strictTunnel struct {
	ID          string           `json:"id"`
	Name        string           `json:"name"`
	Order       int              `json:"order"`
	Entry       string           `json:"entry"`
	Exit        string           `json:"exit"`
	Transport   string           `json:"transport"`
	Fallbacks   []string         `json:"fallbacks"`
	Direction   string           `json:"direction"`
	EntryListen string           `json:"entry_listen"`
	CarrierPort int              `json:"carrier_port"`
	Forwards    []map[string]any `json:"forwards"`
	Options     map[string]any   `json:"options"`
	Enabled     bool             `json:"enabled"`
	SmartGroup  string           `json:"smart_group"`
	CreatedAt   time.Time        `json:"created_at"`
	UpdatedAt   time.Time        `json:"updated_at"`
}

type strictServer struct {
	Name          string `json:"name"`
	Role          string `json:"role"`
	Address       string `json:"address"`
	AgentPort     int    `json:"agent_port"`
	LinkTransport string `json:"link_transport"`
	Reverse       bool   `json:"reverse"`
	Notes         string `json:"notes"`
}

func strictDecode(body []byte, v any) error {
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	return dec.Decode(v)
}

func sampleState() *State {
	st := &State{}
	st.Info.Version = "0.3.3"
	st.Info.UptimeSec = 7200
	st.Info.Modules = []string{"telegram"}
	st.Servers = []Server{
		{ID: "s1", Name: "edge1", Role: "entry", Address: "10.0.0.1", AgentPort: 29001, Online: true, Version: "0.3.3"},
		{ID: "s2", Name: "edge2", Role: "exit", Address: "10.0.0.2", AgentPort: 29001, Online: false},
	}
	st.Tunnels = []Tunnel{
		{
			ID: "t1", Name: "main", Entry: "s1", Exit: "s2", Transport: "tcp", Enabled: true,
			Status: Status{State: "up", Active: "tcp", RTTms: 12.5},
			Health: Health{Checks: []Check{{Name: "carrier", OK: true}, {Name: "probe", OK: true}}},
		},
		{
			ID: "t2", Name: "backup", Entry: "s1", Exit: "s2", Transport: "kcp", SmartGroup: "g1",
			Status: Status{State: "down", DownReason: "exit agent is offline"},
			Health: Health{
				Checks:  []Check{{Name: "carrier", OK: false, Detail: "dial 10.0.0.2:29001: connection refused"}, {Name: "probe", OK: true}},
				Reasons: []string{"agent link down for 4m"},
			},
		},
	}
	return st
}

func TestBannerShowsNameAndVersion(t *testing.T) {
	b := Banner("0.3.3")
	if !strings.Contains(b, "Ghost7X") || !strings.Contains(b, "0.3.3") {
		t.Fatalf("banner = %q", b)
	}
	if !strings.Contains(b, "ghost7x menu") {
		t.Fatal("banner does not name the menu entry point")
	}
}

func TestBuildMenuStatuses(t *testing.T) {
	items := BuildMenu(sampleState())
	if len(items) != 8 {
		t.Fatalf("got %d items, want 8", len(items))
	}
	want := map[int]Level{1: LevelBad, 2: LevelBad, 3: LevelOK, 5: LevelWarn, 6: LevelBad}
	for _, it := range items {
		if lv, ok := want[it.Num]; ok && it.Level != lv {
			t.Fatalf("item %d (%s) level = %s, want %s", it.Num, it.Label, it.Level, lv)
		}
	}
	if items[0].Status != "1/2 آنلاین" {
		t.Fatalf("servers status = %q", items[0].Status)
	}
	if !strings.Contains(items[1].Status, "1 قطع") {
		t.Fatalf("tunnels status = %q", items[1].Status)
	}
	if items[5].Status != "1 مشکل" {
		t.Fatalf("health status = %q", items[5].Status)
	}
}

func TestRenderMenuWithoutColourIsPlainAndNumbered(t *testing.T) {
	out := RenderMenu(Theme{On: false}, "0.3.3", sampleState())
	if strings.Contains(out, "\x1b[") {
		t.Fatal("plain render contains ANSI escapes")
	}
	for _, label := range []string{"Servers", "Tunnels", "Speed test", "Logs", "Smart routing", "Health", "Settings", "Exit"} {
		if !strings.Contains(out, label) {
			t.Fatalf("menu misses %q", label)
		}
	}
	for i := 1; i <= 8; i++ {
		if !strings.Contains(out, "  "+string(rune('0'+i))+")") {
			t.Fatalf("menu misses number %d", i)
		}
	}
}

func TestRenderMenuWithColour(t *testing.T) {
	out := RenderMenu(Theme{On: true}, "0.3.3", sampleState())
	if !strings.Contains(out, "\x1b[32m") || !strings.Contains(out, "\x1b[31m") {
		t.Fatal("coloured render has no green/red marker")
	}
}

func TestHealthTableAndProblems(t *testing.T) {
	st := sampleState()
	lines := HealthTable(Theme{On: false}, st)
	if len(lines) != 2 {
		t.Fatalf("health lines = %d", len(lines))
	}
	if !strings.Contains(lines[0], "main") || !strings.Contains(lines[0], "برقرار") || !strings.Contains(lines[0], "✓ carrier") {
		t.Fatalf("up line = %q", lines[0])
	}
	if !strings.Contains(lines[1], "✗ carrier") {
		t.Fatalf("down line = %q", lines[1])
	}

	problems := HealthProblems(Theme{On: false}, st)
	joined := strings.Join(problems, "\n")
	if !strings.Contains(joined, "carrier: dial 10.0.0.2:29001: connection refused") {
		t.Fatalf("cause missing: %s", joined)
	}
	if !strings.Contains(joined, "agent link down for 4m") {
		t.Fatalf("reason missing: %s", joined)
	}
	if strings.Contains(joined, "probe") {
		t.Fatalf("passing check listed as a problem: %s", joined)
	}
}

func TestHealthProblemsWhenClean(t *testing.T) {
	st := sampleState()
	st.Tunnels = st.Tunnels[:1]
	out := strings.Join(HealthProblems(Theme{On: false}, st), "\n")
	if !strings.Contains(out, "هیچ مشکلی") {
		t.Fatalf("clean report = %q", out)
	}
}

func TestEndpointFor(t *testing.T) {
	cases := map[string]string{
		":8443":          "http://127.0.0.1:8443",
		"0.0.0.0:8443":   "http://127.0.0.1:8443",
		"127.0.0.1:9000": "http://127.0.0.1:9000",
		"[::]:8443":      "http://127.0.0.1:8443",
	}
	for in, want := range cases {
		got, err := EndpointFor(in)
		if err != nil || got != want {
			t.Fatalf("EndpointFor(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	if _, err := EndpointFor("8443"); err == nil {
		t.Fatal("EndpointFor accepted an address without a port")
	}
}

// fakePanel serves the endpoints the menu uses.
func fakePanel(t *testing.T) (*httptest.Server, *[]string) {
	return fakePanelWithState(t, sampleState())
}

func fakePanelWithState(t *testing.T, st *State) (*httptest.Server, *[]string) {
	t.Helper()
	var calls []string
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/state", func(w http.ResponseWriter, r *http.Request) {
		calls = append(calls, "state:"+r.Header.Get("Authorization"))
		_ = json.NewEncoder(w).Encode(st)
	})
	mux.HandleFunc("POST /api/tunnels/{id}/toggle", func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		calls = append(calls, "toggle:"+r.PathValue("id")+":"+strings.TrimSpace(strings.Join([]string{jsonBool(body["enabled"])}, "")))
		for i := range st.Tunnels {
			if st.Tunnels[i].ID == r.PathValue("id") {
				if b, ok := body["enabled"].(bool); ok {
					st.Tunnels[i].Enabled = b
				}
			}
		}
		w.WriteHeader(200)
	})
	mux.HandleFunc("POST /api/tunnels/{id}/restart", func(w http.ResponseWriter, r *http.Request) {
		calls = append(calls, "restart:"+r.PathValue("id"))
		w.WriteHeader(200)
	})
	mux.HandleFunc("POST /api/servers/{id}/reconnect", func(w http.ResponseWriter, r *http.Request) {
		calls = append(calls, "reconnect:"+r.PathValue("id"))
		w.WriteHeader(200)
	})
	mux.HandleFunc("GET /api/tunnels/{id}/logs", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode([]LogLine{{Level: "info", Source: "carrier", Message: "listening"}})
	})
	mux.HandleFunc("POST /api/servers", func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		raw, _ := json.Marshal(body)
		calls = append(calls, "create-server:"+string(raw))
		w.WriteHeader(201)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"server":     map[string]any{"id": "s3", "name": body["name"]},
			"secret":     "sec-1",
			"install":    "curl -fsSL http://127.0.0.1:18445/install.sh | sudo bash -s -- --panel http://127.0.0.1:18445 --token tok1",
			"expires_in": "30m",
		})
	})
	mux.HandleFunc("GET /api/servers", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode([]map[string]any{
			{"id": "s1", "name": "edge1", "role": "entry", "address": "10.0.0.1", "agent_port": 29001, "reverse": false, "notes": ""},
			{"id": "s2", "name": "edge2", "role": "exit", "address": "10.0.0.2", "agent_port": 29001, "reverse": false, "notes": ""},
		})
	})
	mux.HandleFunc("PUT /api/servers/{id}", func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var body strictServer
		if err := strictDecode(raw, &body); err != nil {
			calls = append(calls, "strict-reject:servers:"+err.Error())
			w.WriteHeader(400)
			return
		}
		calls = append(calls, "update-server:"+r.PathValue("id")+":"+string(raw))
		_ = json.NewEncoder(w).Encode(body)
	})
	mux.HandleFunc("DELETE /api/servers/{id}", func(w http.ResponseWriter, r *http.Request) {
		calls = append(calls, "delete-server:"+r.PathValue("id"))
		_ = json.NewEncoder(w).Encode(map[string]bool{"ok": true})
	})
	mux.HandleFunc("POST /api/servers/{id}/enroll", func(w http.ResponseWriter, r *http.Request) {
		calls = append(calls, "enroll:"+r.PathValue("id"))
		_ = json.NewEncoder(w).Encode(map[string]any{
			"install": "curl -fsSL http://127.0.0.1:18445/install.sh | sudo bash -s -- --panel http://127.0.0.1:18445 --token tok2",
			"expires": "30m",
		})
	})
	mux.HandleFunc("POST /api/servers/{id}/rotate", func(w http.ResponseWriter, r *http.Request) {
		calls = append(calls, "rotate:"+r.PathValue("id"))
		_ = json.NewEncoder(w).Encode(map[string]any{
			"install": "curl -fsSL http://127.0.0.1:18445/install.sh | sudo bash -s -- --panel http://127.0.0.1:18445 --token tok3",
			"note":    "reinstall the agent",
		})
	})
	mux.HandleFunc("POST /api/servers/{id}/reverse", func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		calls = append(calls, "reverse:"+r.PathValue("id")+":"+jsonBool(body["enabled"]))
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "reverse": body["enabled"]})
	})
	mux.HandleFunc("POST /api/tunnels/preflight", func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		raw, _ := json.Marshal(body)
		calls = append(calls, "preflight:"+string(raw))
		_ = json.NewEncoder(w).Encode(map[string]any{
			"ok": true,
			"checks": []map[string]any{
				{"name": "config", "ok": true, "detail": "ok"},
				{"name": "entry.online", "ok": true, "detail": "edge1 online"},
				{"name": "exit.online", "ok": true, "detail": "edge2 online"},
				{"name": "ports", "ok": true, "detail": "no port conflicts"},
			},
		})
	})
	mux.HandleFunc("POST /api/tunnels", func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		raw, _ := json.Marshal(body)
		calls = append(calls, "create-tunnel:"+string(raw))
		w.WriteHeader(201)
		_ = json.NewEncoder(w).Encode(map[string]any{"id": "t9", "name": body["name"], "carrier_port": 23456})
	})
	mux.HandleFunc("GET /api/tunnels/{id}", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id": "t1", "name": "main", "entry": "s1", "exit": "s2", "transport": "tcp",
			"direction": "direct", "carrier_port": 20000, "smart_group": "",
			"forwards": []map[string]any{{"listen_port": 8080, "protocol": "tcp", "backends": []string{"127.0.0.1:80"}}},
			"options":  map[string]any{"quota_gb": 0, "rate_limit_mbps": 0},
			"enabled":  true,
			// View-only keys the real panel's tunnelView adds; a PUT that
			// sends these back is rejected by the real panel.
			"status":   map[string]any{"state": "down", "active": "tcp", "rtt_ms": 0},
			"health":   map[string]any{"status": "ok"},
			"sides":    map[string]any{"entry": map[string]any{"online": true}, "exit": map[string]any{"online": false}},
			"today_tx": 0, "today_rx": 0, "month_tx": 0, "month_rx": 0,
			"problems": []string{},
		})
	})
	mux.HandleFunc("PUT /api/tunnels/{id}", func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var body strictTunnel
		if err := strictDecode(raw, &body); err != nil {
			calls = append(calls, "strict-reject:tunnels:"+err.Error())
			w.WriteHeader(400)
			return
		}
		calls = append(calls, "update-tunnel:"+r.PathValue("id")+":"+string(raw))
		_ = json.NewEncoder(w).Encode(body)
	})
	mux.HandleFunc("DELETE /api/tunnels/{id}", func(w http.ResponseWriter, r *http.Request) {
		calls = append(calls, "delete-tunnel:"+r.PathValue("id"))
		_ = json.NewEncoder(w).Encode(map[string]bool{"ok": true})
	})
	mux.HandleFunc("GET /api/settings", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]string{
			"panel_url": "", "panel_name": "Ghost", "language": "fa", "retention_days": "30",
		})
	})
	mux.HandleFunc("PUT /api/settings", func(w http.ResponseWriter, r *http.Request) {
		var body map[string]string
		_ = json.NewDecoder(r.Body).Decode(&body)
		raw, _ := json.Marshal(body)
		calls = append(calls, "put-settings:"+string(raw))
		_ = json.NewEncoder(w).Encode(map[string]bool{"ok": true})
	})
	mux.HandleFunc("POST /api/password", func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		calls = append(calls, "change-password")
		if body["current"] != "oldpass1" {
			w.WriteHeader(403)
			_, _ = w.Write([]byte(`{"error":"current password is wrong"}`))
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]bool{"ok": true})
	})
	mux.HandleFunc("GET /api/telegram", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"configured": false, "state": "disabled"})
	})
	mux.HandleFunc("POST /api/telegram/pair", func(w http.ResponseWriter, r *http.Request) {
		calls = append(calls, "telegram-pair")
		_ = json.NewEncoder(w).Encode(map[string]any{"code": "ABC123", "expires_in": 600, "command": "/start ABC123"})
	})
	mux.HandleFunc("POST /api/telegram/test", func(w http.ResponseWriter, r *http.Request) {
		calls = append(calls, "telegram-test")
		_ = json.NewEncoder(w).Encode(map[string]bool{"ok": true})
	})
	mux.HandleFunc("POST /api/backup/export", func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		pass, _ := body["passphrase"].(string)
		if len(pass) < 12 {
			w.WriteHeader(400)
			_, _ = w.Write([]byte(`{"error":"passphrase must be at least 12 characters"}`))
			return
		}
		calls = append(calls, "backup-export")
		w.Header().Set("Content-Disposition", `attachment; filename="ghost7x-backup-20261202-0835.json"`)
		_ = json.NewEncoder(w).Encode(map[string]string{"format": "ghost7x-backup-v1", "data": "e30="})
	})
	mux.HandleFunc("POST /api/backup/import", func(w http.ResponseWriter, r *http.Request) {
		calls = append(calls, "backup-import")
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "servers": 2, "tunnels": 1})
	})
	mux.HandleFunc("GET /api/update/check", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"current": "0.3.4", "channel": "stable", "available": true, "major": false,
			"manifest": map[string]any{"version": "0.3.5"},
		})
	})
	mux.HandleFunc("POST /api/update/apply", func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		calls = append(calls, "update-apply:"+body["target"].(string))
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "restarting": true, "to": "0.3.5"})
	})
	return httptest.NewServer(mux), &calls
}

func jsonBool(v any) string {
	if b, ok := v.(bool); ok && b {
		return "true"
	}
	return "false"
}

func TestClientSendsTokenAndParsesState(t *testing.T) {
	srv, calls := fakePanel(t)
	defer srv.Close()
	c := NewClient(srv.URL, "tok-123")
	st, err := c.State()
	if err != nil {
		t.Fatalf("state: %v", err)
	}
	if len(st.Tunnels) != 2 || st.Info.Version != "0.3.3" {
		t.Fatalf("state = %+v", st)
	}
	if len(*calls) == 0 || (*calls)[0] != "state:Bearer tok-123" {
		t.Fatalf("token not sent: %v", *calls)
	}
}

func TestClientPostsToggleAndRestart(t *testing.T) {
	srv, calls := fakePanel(t)
	defer srv.Close()
	c := NewClient(srv.URL, "t")
	if err := c.Post("/api/tunnels/t1/toggle", map[string]any{"enabled": false}, nil); err != nil {
		t.Fatalf("toggle: %v", err)
	}
	if err := c.Post("/api/tunnels/t1/restart", map[string]any{}, nil); err != nil {
		t.Fatalf("restart: %v", err)
	}
	joined := strings.Join(*calls, ",")
	if !strings.Contains(joined, "toggle:t1:false") || !strings.Contains(joined, "restart:t1") {
		t.Fatalf("calls = %v", *calls)
	}
}

func TestAPIErrorCarriesProblems(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(400)
		_, _ = w.Write([]byte(`{"error":"tunnel has problems","problems":["no forwards"]}`))
	}))
	defer srv.Close()
	err := NewClient(srv.URL, "t").Get("/api/state", nil)
	apiErr, ok := err.(*APIError)
	if !ok {
		t.Fatalf("error = %T %v", err, err)
	}
	if len(apiErr.Problems) != 1 || apiErr.Problems[0] != "no forwards" {
		t.Fatalf("problems = %v", apiErr.Problems)
	}
}

func TestAppRunsHealthThenExit(t *testing.T) {
	srv, _ := fakePanel(t)
	defer srv.Close()
	var out bytes.Buffer
	app := NewApp(NewClient(srv.URL, "t"), Theme{On: false}, strings.NewReader("6\n\n8\n"), &out, "0.3.3")
	app.Endpoint = srv.URL
	app.Hostname = "testhost"
	if err := app.Run(); err != nil {
		t.Fatalf("run: %v", err)
	}
	text := out.String()
	if !strings.Contains(text, "Health") || !strings.Contains(text, "connection refused") {
		t.Fatalf("health screen missing:\n%s", text)
	}
}

func TestBytesAndAgo(t *testing.T) {
	if got := Bytes(2048); got != "2.0 KB" {
		t.Fatalf("Bytes = %q", got)
	}
	if got := Ago(3700); got != "1 ساعت" {
		t.Fatalf("Ago = %q", got)
	}
}

// runApp drives the menu with scripted input and returns its output.
func runApp(t *testing.T, srv *httptest.Server, input string) string {
	t.Helper()
	var out bytes.Buffer
	app := NewApp(NewClient(srv.URL, "t"), Theme{On: false}, strings.NewReader(input), &out, "0.3.4")
	app.Endpoint = srv.URL
	app.Hostname = "testhost"
	if err := app.Run(); err != nil {
		t.Fatalf("run: %v", err)
	}
	return out.String()
}

func TestClientPutDelete(t *testing.T) {
	srv, calls := fakePanel(t)
	defer srv.Close()
	c := NewClient(srv.URL, "t")
	if err := c.Put("/api/servers/s1", map[string]any{"name": "edge1b"}, nil); err != nil {
		t.Fatalf("put server: %v", err)
	}
	if err := c.Delete("/api/tunnels/t1", nil); err != nil {
		t.Fatalf("delete tunnel: %v", err)
	}
	joined := strings.Join(*calls, ",")
	if !strings.Contains(joined, "update-server:s1:") || !strings.Contains(joined, "edge1b") {
		t.Fatalf("put not recorded: %v", *calls)
	}
	if !strings.Contains(joined, "delete-tunnel:t1") {
		t.Fatalf("delete not recorded: %v", *calls)
	}
}

func TestAddServerShowsEnrollCommand(t *testing.T) {
	srv, calls := fakePanel(t)
	defer srv.Close()
	// 1 servers, a add, name, address, role Enter, port Enter, link Enter,
	// notes Enter, public-base Enter (keep loopback), pause Enter, 0 back, 8 exit.
	out := runApp(t, srv, "1\na\nedge3\n10.0.0.3\n\n\n\n\n\n0\n8\n")
	joined := strings.Join(*calls, ",")
	if !strings.Contains(joined, "create-server:") {
		t.Fatalf("no create call: %v", *calls)
	}
	var created map[string]any
	for _, c := range *calls {
		if strings.HasPrefix(c, "create-server:") {
			_ = json.Unmarshal([]byte(strings.TrimPrefix(c, "create-server:")), &created)
		}
	}
	if created["name"] != "edge3" || created["address"] != "10.0.0.3" || created["role"] != "both" {
		t.Fatalf("create body = %v", created)
	}
	if created["agent_port"] != float64(29001) {
		t.Fatalf("agent_port = %v, want 29001", created["agent_port"])
	}
	if !strings.Contains(out, "curl -fsSL http://127.0.0.1:18445/install.sh") {
		t.Fatalf("enroll command not shown:\n%s", out)
	}
	if !strings.Contains(out, "۳۰ دقیقه") {
		t.Fatalf("expiry note missing:\n%s", out)
	}
}

func TestAddTunnelPreflightThenCreate(t *testing.T) {
	srv, calls := fakePanel(t)
	defer srv.Close()
	// 2 tunnels, a add, name, entry 1, exit 1, transport Enter, direction
	// Enter, carrier Enter, group Enter, forward port/proto/backends Enter
	// (prefilled 8080/tcp/127.0.0.1:80), forward Enter (done), quota Enter,
	// rate Enter, confirm y, pause Enter, 0 back, 8 exit.
	out := runApp(t, srv, "2\na\ntun1\n1\n1\n\n\n\n\n\n\n\n\n\n\ny\n\n0\n8\n")
	joined := strings.Join(*calls, ",")
	pre := strings.Index(joined, "preflight:")
	cre := strings.Index(joined, "create-tunnel:")
	if pre < 0 || cre < 0 || pre > cre {
		t.Fatalf("preflight must run before create: %v", *calls)
	}
	var draft map[string]any
	for _, c := range *calls {
		if strings.HasPrefix(c, "create-tunnel:") {
			_ = json.Unmarshal([]byte(strings.TrimPrefix(c, "create-tunnel:")), &draft)
		}
	}
	if draft["name"] != "tun1" || draft["transport"] != "tcpmux" || draft["entry"] != "s1" || draft["exit"] != "s2" {
		t.Fatalf("draft = %v", draft)
	}
	fw, ok := draft["forwards"].([]any)
	if !ok || len(fw) != 1 {
		t.Fatalf("forwards = %v", draft["forwards"])
	}
	f0 := fw[0].(map[string]any)
	if f0["listen_port"] != float64(8080) || f0["protocol"] != "tcp" {
		t.Fatalf("forward = %v", f0)
	}
	if !strings.Contains(out, "✓ config") || !strings.Contains(out, "ساخته شد") {
		t.Fatalf("preflight/create output missing:\n%s", out)
	}
}

func TestSettingsPutRoundTrip(t *testing.T) {
	srv, calls := fakePanel(t)
	defer srv.Close()
	// 7 settings, 1 edit, pick 3 (panel_name: keys follow editableOrder —
	// language 1, panel_url 2, panel_name 3), new value, pause, 0 back, 8 exit.
	out := runApp(t, srv, "7\n1\n3\nPanel2\n\n0\n8\n")
	joined := strings.Join(*calls, ",")
	if !strings.Contains(joined, `put-settings:{"panel_name":"Panel2"}`) {
		t.Fatalf("put not recorded: %v", *calls)
	}
	if !strings.Contains(out, "به‌روز شد") {
		t.Fatalf("confirmation missing:\n%s", out)
	}
}

func TestDeleteTunnelRequiresExactName(t *testing.T) {
	srv, calls := fakePanel(t)
	defer srv.Close()
	// 2 tunnels, 1 main, d delete, wrong name, pause, d again, exact name,
	// 0 back, 8 exit.
	out := runApp(t, srv, "2\n1\nd\nwrong\n\nd\nmain\n0\n8\n")
	deletes := 0
	for _, c := range *calls {
		if c == "delete-tunnel:t1" {
			deletes++
		}
	}
	if deletes != 1 {
		t.Fatalf("deletes = %d, calls = %v", deletes, *calls)
	}
	if !strings.Contains(out, "نام درست تایپ نشد") {
		t.Fatalf("wrong-name refusal missing:\n%s", out)
	}
}

func smartGroupState() *State {
	st := &State{}
	st.Info.Version = "0.3.4"
	st.Servers = []Server{
		{ID: "s1", Name: "edge1", Role: "entry", Address: "10.0.0.1", Online: true},
		{ID: "s2", Name: "edge2", Role: "exit", Address: "10.0.0.2", Online: true},
	}
	st.Tunnels = []Tunnel{
		{ID: "t1", Name: "path-a", Entry: "s1", Exit: "s2", Transport: "tcp", Enabled: true, SmartGroup: "g1",
			Status: Status{State: "up", Smart: &Smart{Active: "t1", Candidates: []Candidate{{TunnelID: "t1", Score: 12, RTTms: 12}, {TunnelID: "t2", Score: 25, RTTms: 25}}}}},
		{ID: "t2", Name: "path-b", Entry: "s1", Exit: "s2", Transport: "kcp", Enabled: true, SmartGroup: "g1",
			Status: Status{State: "up", Smart: &Smart{Active: "t1", Candidates: []Candidate{{TunnelID: "t1", Score: 12, RTTms: 12}, {TunnelID: "t2", Score: 25, RTTms: 25}}}}},
	}
	return st
}

func TestSmartLockAndUnlock(t *testing.T) {
	srv, calls := fakePanelWithState(t, smartGroupState())
	defer srv.Close()
	// 5 smart, l lock, group 1, tunnel 2 (path-b), confirm y, pause,
	// u unlock, group 1, pause, 0 back, 8 exit.
	out := runApp(t, srv, "5\nl\n1\n2\ny\n\nu\n1\n\n0\n8\n")
	joined := strings.Join(*calls, ",")
	if !strings.Contains(joined, "toggle:t1:false") {
		t.Fatalf("lock did not switch path-a off: %v", *calls)
	}
	if strings.Contains(joined, "toggle:t2:false") {
		t.Fatalf("lock switched the chosen path off: %v", *calls)
	}
	if !strings.Contains(joined, "toggle:t1:true") {
		t.Fatalf("unlock did not switch path-a back on: %v", *calls)
	}
	if !strings.Contains(out, "قفل شد") || !strings.Contains(out, "قفل گروه") {
		t.Fatalf("lock/unlock confirmation missing:\n%s", out)
	}
}

// TestEditTunnelSavesNameAndQuota drives the real edit screen: rename the
// tunnel and set a quota, then save. The fake panel decodes the PUT with
// DisallowUnknownFields like the real one, so a body carrying the
// view-only keys (health, status, ...) fails and is recorded as a
// strict-reject instead of a silent pass.
func TestEditTunnelSavesNameAndQuota(t *testing.T) {
	srv, calls := fakePanel(t)
	defer srv.Close()
	runApp(t, srv, strings.Join([]string{
		"2", "1", "e", "1", "t-live2", "9", "50", "", "s", "", "0", "0", "8",
	}, "\n")+"\n")
	joined := strings.Join(*calls, "\n")
	if strings.Contains(joined, "strict-reject") {
		t.Fatalf("PUT body rejected by strict decode: %s", joined)
	}
	if !strings.Contains(joined, "update-tunnel:t1:") {
		t.Fatalf("no update-tunnel call recorded: %s", joined)
	}
	for _, want := range []string{`"name":"t-live2"`, `"quota_gb":50`} {
		if !strings.Contains(joined, want) {
			t.Fatalf("PUT body missing %s: %s", want, joined)
		}
	}
}

// TestEditServerSavesAddress drives the real server edit screen and asserts
// the PUT body contains only the fields handleUpdateServer accepts.
func TestEditServerSavesAddress(t *testing.T) {
	srv, calls := fakePanel(t)
	defer srv.Close()
	runApp(t, srv, strings.Join([]string{
		"1", "1", "e", "2", "10.9.9.9", "s", "", "0", "0", "8",
	}, "\n")+"\n")
	joined := strings.Join(*calls, "\n")
	if strings.Contains(joined, "strict-reject") {
		t.Fatalf("PUT body rejected by strict decode: %s", joined)
	}
	if !strings.Contains(joined, `"address":"10.9.9.9"`) {
		t.Fatalf("PUT body missing new address: %s", joined)
	}
}

func TestUpdateCheckDecodesAvailable(t *testing.T) {
	srv, _ := fakePanel(t)
	defer srv.Close()
	// 7 settings, 5 update, 1 panel target, n (do not install), pause,
	// 0 back, 8 exit.
	out := runApp(t, srv, "7\n5\n1\nn\n0\n8\n")
	if !strings.Contains(out, "نسخه‌ی تازه: 0.3.5") {
		t.Fatalf("available version not shown (0.3.3 bug would print up-to-date):\n%s", out)
	}
}

func TestChangePasswordPostsTwiceChecked(t *testing.T) {
	srv, calls := fakePanel(t)
	defer srv.Close()
	// 7 settings, 2 change password, current, new, repeat, pause, 0, 8.
	out := runApp(t, srv, "7\n2\noldpass1\nnewpass99\nnewpass99\n\n0\n8\n")
	if !strings.Contains(strings.Join(*calls, ","), "change-password") {
		t.Fatalf("password change not called: %v", *calls)
	}
	if !strings.Contains(out, "گذرواژه‌ی پنل عوض شد") {
		t.Fatalf("confirmation missing:\n%s", out)
	}
}

func TestAskSecretFallsBackToPlainPrompt(t *testing.T) {
	app := NewApp(NewClient("http://127.0.0.1:9", "t"), Theme{On: false}, strings.NewReader("hunter2\n"), &bytes.Buffer{}, "0.3.4")
	v, ok := app.askSecret("گذرواژه")
	if !ok || v != "hunter2" {
		t.Fatalf("askSecret = %q, %v", v, ok)
	}
}

func TestAppExitsOnEOF(t *testing.T) {
	// Regression: an EOF inside a list screen used to spin the render loop
	// forever (ask maps EOF to "8", which the list treated as an invalid
	// number instead of Exit).
	srv, _ := fakePanel(t)
	defer srv.Close()
	var out bytes.Buffer
	app := NewApp(NewClient(srv.URL, "t"), Theme{On: false}, strings.NewReader("2\n"), &out, "0.3.4")
	app.Endpoint = srv.URL
	app.Hostname = "testhost"
	done := make(chan error, 1)
	go func() { done <- app.Run() }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("run: %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("menu did not exit on EOF (list screen looped)")
	}
}

func TestInstallOriginAndLoopback(t *testing.T) {
	cmd := "curl -fsSL http://127.0.0.1:18445/install.sh | sudo bash -s -- --panel http://127.0.0.1:18445 --token tok1"
	if got := installOrigin(cmd); got != "http://127.0.0.1:18445" {
		t.Fatalf("installOrigin = %q", got)
	}
	if !isLoopbackOrigin("http://127.0.0.1:18445") || isLoopbackOrigin("http://13.48.147.98:8443") {
		t.Fatal("isLoopbackOrigin mismatch")
	}
	if got := endpointPort("http://127.0.0.1:8443"); got != ":8443" {
		t.Fatalf("endpointPort = %q", got)
	}
}
