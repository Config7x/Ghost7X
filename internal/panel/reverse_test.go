package panel

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"ghost7x/internal/model"
)

// TestReverseDialPushesStateAndRecordsReport proves the panel can reach an
// agent that listens instead of pulling: the dial carries the shared secret and
// the agent's answer marks the server online with its live report.
func TestReverseDialPushesStateAndRecordsReport(t *testing.T) {
	_, app := testPanel(t)
	mux := http.NewServeMux()
	var gotAuth string
	var gotPayload syncResponse
	mux.HandleFunc("POST /api/agent/reverse", func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		_ = json.NewDecoder(r.Body).Decode(&gotPayload)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"report": model.AgentReport{Version: "9.9.9", OS: "linux", Arch: "amd64"},
		})
	})
	agent := httptest.NewServer(mux)
	defer agent.Close()
	host, portStr, err := net.SplitHostPort(strings.TrimPrefix(agent.URL, "http://"))
	if err != nil {
		t.Fatal(err)
	}
	port, _ := strconv.Atoi(portStr)

	srv := model.Server{Name: "edge", Address: host, AgentPort: port, Reverse: true, Role: "exit"}
	secret, err := app.store.CreateServer(srv)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	_ = secret
	stored, err := app.store.ListServers()
	if err != nil || len(stored) != 1 {
		t.Fatalf("list: %v %d", err, len(stored))
	}
	key, err := app.store.ReverseKey(stored[0].ID)
	if err != nil || key == "" {
		t.Fatalf("reverse key: %v %q", err, key)
	}

	app.reverseDial(context.Background(), &stored[0])

	if gotAuth != "Bearer "+key {
		t.Fatalf("agent saw auth %q, want the reverse key", gotAuth)
	}
	if gotPayload.Settings["reverse_enabled"] != "1" {
		t.Fatalf("settings missing reverse flag: %v", gotPayload.Settings)
	}
	after, err := app.store.GetServer(stored[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	if !after.Online || after.Version != "9.9.9" {
		t.Fatalf("server not marked online from report: online=%v version=%q", after.Online, after.Version)
	}
	if gotPayload.Now.IsZero() {
		t.Fatal("payload carried no timestamp")
	}
}

// TestReverseDialRejectsWrongSecret proves a dial with the wrong key is
// rejected and the server is not marked online.
func TestReverseDialRejectsWrongSecret(t *testing.T) {
	_, app := testPanel(t)
	agent := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
	}))
	defer agent.Close()
	host, portStr, _ := net.SplitHostPort(strings.TrimPrefix(agent.URL, "http://"))
	port, _ := strconv.Atoi(portStr)

	if _, err := app.store.CreateServer(model.Server{Name: "edge", Address: host, AgentPort: port, Reverse: true}); err != nil {
		t.Fatal(err)
	}
	servers, _ := app.store.ListServers()
	app.reverseDial(context.Background(), &servers[0])
	after, _ := app.store.GetServer(servers[0].ID)
	if after.Online {
		t.Fatal("server marked online after a rejected dial")
	}
}
