package menu

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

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
	t.Helper()
	var calls []string
	st := sampleState()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/state", func(w http.ResponseWriter, r *http.Request) {
		calls = append(calls, "state:"+r.Header.Get("Authorization"))
		_ = json.NewEncoder(w).Encode(st)
	})
	mux.HandleFunc("POST /api/tunnels/{id}/toggle", func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		calls = append(calls, "toggle:"+r.PathValue("id")+":"+strings.TrimSpace(strings.Join([]string{jsonBool(body["enabled"])}, "")))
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
