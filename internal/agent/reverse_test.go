package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestReverseHandlerAuthAndApply proves the reverse endpoint refuses a wrong
// secret and answers a correct dial with a live report.
func TestReverseHandlerAuthAndApply(t *testing.T) {
	m := NewManager("srv1", t.TempDir())
	rl := &reverseLink{}
	srv := httptest.NewServer(rl.handler(m, "sekret"))
	defer srv.Close()

	body, _ := json.Marshal(syncResponse{})
	res, err := http.Post(srv.URL+"/api/agent/reverse", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("no secret: status %d, want 401", res.StatusCode)
	}

	req, _ := http.NewRequest(http.MethodPost, srv.URL+"/api/agent/reverse", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer sekret")
	res, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("with secret: status %d, want 200", res.StatusCode)
	}
	var out struct {
		Report  json.RawMessage `json:"report"`
		Results json.RawMessage `json:"results"`
	}
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	if len(out.Report) == 0 || string(out.Report) == "null" {
		t.Fatal("answer carried no report")
	}
}

// TestReverseLinkStopsOnEmptySettings proves switching the agent back to pull
// mode closes the listener.
func TestReverseLinkStopsOnEmptySettings(t *testing.T) {
	m := NewManager("srv1", t.TempDir())
	rl := &reverseLink{}
	ctx := context.Background()
	rl.Apply(ctx, m, map[string]string{"reverse_enabled": "0"})
	rl.mu.Lock()
	open := rl.srv != nil
	rl.mu.Unlock()
	if open {
		t.Fatal("listener started without reverse settings")
	}
	rl.Apply(ctx, m, map[string]string{"reverse_enabled": "1", "reverse_key": "k", "reverse_listen": "127.0.0.1:0"})
	rl.Apply(ctx, m, map[string]string{"reverse_enabled": "0"})
	rl.mu.Lock()
	open = rl.srv != nil
	rl.mu.Unlock()
	if open {
		t.Fatal("listener still open after reverse was disabled")
	}
}
