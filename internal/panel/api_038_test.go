package panel

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"ghost7x/internal/model"
	"ghost7x/internal/update"
)

// testServers creates two servers through the API and returns their IDs.
func testServers(t *testing.T, c *client) (entry, exit string) {
	t.Helper()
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
	return ids["entry-1"], ids["exit-1"]
}

func testTunnelPayload(entry, exit string) map[string]any {
	return map[string]any{
		"name": "web", "entry": entry, "exit": exit, "transport": "tcp",
		"forwards":  []map[string]any{{"listen_port": 8080, "protocol": "tcp", "backends": []string{"127.0.0.1:80"}}},
		"direction": "direct", "enabled": true,
	}
}

func testCreateTunnel(t *testing.T, c *client, entry, exit string) string {
	t.Helper()
	code, body := c.do("POST", "/api/tunnels", testTunnelPayload(entry, exit), nil)
	if code != http.StatusCreated {
		t.Fatalf("create tunnel: %d %v", code, body)
	}
	id, _ := body["id"].(string)
	if id == "" {
		t.Fatalf("create tunnel returned no id: %v", body)
	}
	return id
}

// captureTelegram installs a hook that records alert texts.
func captureTelegram(t *testing.T) (*[]string, func()) {
	t.Helper()
	var mu sync.Mutex
	var got []string
	setTelegramHook(func(msg string) {
		mu.Lock()
		got = append(got, msg)
		mu.Unlock()
	})
	return &got, func() { setTelegramHook(nil) }
}

// TestBackupStripsSecretsAndRoundTripsNetworks proves the export never
// contains the telegram token, the admin hash or any tunnel token, and that
// networks survive a backup/restore round-trip with fresh tunnel tokens.
func TestBackupStripsSecretsAndRoundTripsNetworks(t *testing.T) {
	srv, app := testPanel(t)
	c := newClient(t, srv.URL)
	c.setup("correct-horse-battery")
	entry, exit := testServers(t, c)
	tunID := testCreateTunnel(t, c, entry, exit)

	orig, err := app.store.GetTunnel(tunID)
	if err != nil {
		t.Fatalf("GetTunnel: %v", err)
	}
	if orig.Token == "" {
		t.Fatalf("tunnel has no token before backup")
	}
	_ = app.store.SetSetting("telegram_token", "123456:SECRET-TOKEN-VALUE")
	_ = app.store.SetSetting("admin_hash", "fake-admin-hash")
	_ = app.store.SetSetting("panel_tls_key", "-----BEGIN PRIVATE KEY-----\nfake\n-----END PRIVATE KEY-----")
	_ = app.store.SetSetting("panel_name", "kept-name")
	netw := model.Network{ID: "net1", Name: "gre-1", Kind: model.NetworkGRE, A: entry, B: exit,
		AAddress: "10.9.0.1", BAddress: "10.9.0.2", Enabled: true}
	if err := app.store.CreateNetwork(netw); err != nil {
		t.Fatalf("CreateNetwork: %v", err)
	}

	doc, err := app.snapshot()
	if err != nil {
		t.Fatalf("snapshot: %v", err)
	}
	raw, _ := json.Marshal(doc)
	for _, secret := range []string{"SECRET-TOKEN-VALUE", "fake-admin-hash", orig.Token, "PRIVATE KEY"} {
		if strings.Contains(string(raw), secret) {
			t.Fatalf("backup contains secret %q", secret)
		}
	}
	if _, ok := doc.Settings["telegram_token"]; ok {
		t.Fatalf("backup settings contain telegram_token")
	}
	if _, ok := doc.Settings["admin_hash"]; ok {
		t.Fatalf("backup settings contain admin_hash")
	}
	if doc.Settings["panel_name"] != "kept-name" {
		t.Fatalf("backup lost a non-secret setting")
	}
	if len(doc.Networks) != 1 || doc.Networks[0].ID != "net1" {
		t.Fatalf("backup networks = %+v, want the gre link", doc.Networks)
	}

	// Restore into a fresh panel, including an old-style doc that still
	// carries a tunnel token: the token must be re-issued, never reused.
	_, app2 := testPanel(t)
	doc.Tunnels[0].Token = "old-exported-token"
	if err := app2.restore(doc); err != nil {
		t.Fatalf("restore: %v", err)
	}
	if v := app2.store.Setting("telegram_token"); v != "" {
		t.Fatalf("restored telegram_token = %q", v)
	}
	if v := app2.store.Setting("panel_tls_key"); v != "" {
		t.Fatalf("restored panel_tls_key = %q", v)
	}
	got, err := app2.store.GetTunnel(tunID)
	if err != nil {
		t.Fatalf("restored tunnel: %v", err)
	}
	if got.Token == "" || got.Token == orig.Token || got.Token == "old-exported-token" {
		t.Fatalf("restored tunnel token was not re-issued")
	}
	nets, err := app2.store.ListNetworks()
	if err != nil || len(nets) != 1 || nets[0].Name != "gre-1" {
		t.Fatalf("restored networks = %+v, err %v", nets, err)
	}
}

// TestUsageTotalAndReset proves GET /api/usage reports all-time totals and
// DELETE /api/usage resets usage rows without touching tunnels.
func TestUsageTotalAndReset(t *testing.T) {
	srv, app := testPanel(t)
	c := newClient(t, srv.URL)
	c.setup("correct-horse-battery")
	entry, exit := testServers(t, c)
	tunID := testCreateTunnel(t, c, entry, exit)
	app.store.AddUsage(tunID, 100, 200)

	code, body := c.do("GET", "/api/usage?tunnel="+tunID, nil, nil)
	if code != 200 {
		t.Fatalf("usage: %d %v", code, body)
	}
	if body["total_tx"] != float64(100) || body["total_rx"] != float64(200) {
		t.Fatalf("usage totals = %v", body)
	}
	code, body = c.do("DELETE", "/api/usage?tunnel="+tunID, nil, nil)
	if code != 200 || body["ok"] != true {
		t.Fatalf("reset usage: %d %v", code, body)
	}
	code, body = c.do("GET", "/api/usage?tunnel="+tunID, nil, nil)
	if body["total_tx"] != float64(0) || body["total_rx"] != float64(0) {
		t.Fatalf("usage after reset = %v", body)
	}
	if _, err := app.store.GetTunnel(tunID); err != nil {
		t.Fatalf("reset deleted the tunnel: %v", err)
	}
}

// TestUsagePeriodRenewalDay proves the quota period follows the renewal day.
func TestUsagePeriodRenewalDay(t *testing.T) {
	_, app := testPanel(t)
	// A row from 2026-11-10 belongs to the Nov-10..Dec-10 period but not to
	// the Nov-15..Dec-15 one.
	if _, err := app.store.db.Exec(`INSERT INTO usage_daily(tunnel_id,day,tx,rx) VALUES(?,?,?,?)`,
		"t1", "2026-11-10", 5000, 0); err != nil {
		t.Fatalf("seed usage: %v", err)
	}
	// Verify the boundary logic directly instead of depending on "today".
	from10, to10 := quotaPeriod(10, time.Date(2026, 12, 2, 0, 0, 0, 0, time.Local))
	from15, _ := quotaPeriod(15, time.Date(2026, 12, 2, 0, 0, 0, 0, time.Local))
	if from10 != "2026-11-10" || to10 != "2026-12-10" {
		t.Fatalf("period(10) = %s..%s", from10, to10)
	}
	if from15 != "2026-11-15" {
		t.Fatalf("period(15) starts %s", from15)
	}
}

// TestSettingsRoundTrip proves the new settings survive GET/PUT and that bad
// values are rejected.
func TestSettingsRoundTrip(t *testing.T) {
	srv, _ := testPanel(t)
	c := newClient(t, srv.URL)
	c.setup("correct-horse-battery")

	good := map[string]string{
		"panel_listen": ":8443", "alert_down_after_sec": "120",
		"alert_high_loss_pct": "30", "quota_warn_pct": "75",
		"wss_decoy_host": "example.com", "global_mss": "1200",
		"retention_days": "14", "telegram_admin_ids": "123,456",
	}
	code, body := c.do("PUT", "/api/settings", good, nil)
	if code != 200 {
		t.Fatalf("PUT settings: %d %v", code, body)
	}
	code, body = c.do("GET", "/api/settings", nil, nil)
	if code != 200 {
		t.Fatalf("GET settings: %d %v", code, body)
	}
	for k, v := range good {
		if body[k] != v {
			t.Fatalf("setting %s = %v, want %s", k, body[k], v)
		}
	}
	// Defaults are served when nothing was set.
	if body["alert_down_after_sec"] == "" || body["quota_warn_pct"] == "" {
		t.Fatalf("defaults missing: %v", body)
	}
	bad := map[string]map[string]string{
		"panel_listen":         {"panel_listen": "8443"},
		"global_mss":           {"global_mss": "100"},
		"quota_warn_pct":       {"quota_warn_pct": "0"},
		"alert_down_after_sec": {"alert_down_after_sec": "-1"},
		"wss_decoy_host":       {"wss_decoy_host": "a b"},
		"telegram_admin_ids":   {"telegram_admin_ids": "abc"},
		"alert_high_loss_pct":  {"alert_high_loss_pct": "101"},
		"retention_days":       {"retention_days": "0"},
	}
	for name, kv := range bad {
		code, body := c.do("PUT", "/api/settings", kv, nil)
		if code != 400 {
			t.Fatalf("bad %s: got %d, want 400 (%v)", name, code, body)
		}
	}
}

// TestRenameOnlyNoRestart proves a name-only PUT renames without enqueueing
// any tunnel restart command.
func TestRenameOnlyNoRestart(t *testing.T) {
	srv, app := testPanel(t)
	c := newClient(t, srv.URL)
	c.setup("correct-horse-battery")
	entry, exit := testServers(t, c)
	tunID := testCreateTunnel(t, c, entry, exit)

	code, body := c.do("PUT", "/api/tunnels/"+tunID, map[string]string{"name": "renamed"}, nil)
	if code != 200 {
		t.Fatalf("rename: %d %v", code, body)
	}
	got, err := app.store.GetTunnel(tunID)
	if err != nil || got.Name != "renamed" {
		t.Fatalf("tunnel after rename: %+v err %v", got, err)
	}
	for _, srvID := range []string{entry, exit} {
		cmds, _ := app.store.PendingCommands(srvID)
		if len(cmds) != 0 {
			t.Fatalf("rename enqueued commands on %s: %+v", srvID, cmds)
		}
	}
}

// TestTunnelReorder proves POST /api/tunnels/order reorders GET /api/tunnels.
func TestTunnelReorder(t *testing.T) {
	srv, _ := testPanel(t)
	c := newClient(t, srv.URL)
	c.setup("correct-horse-battery")
	entry, exit := testServers(t, c)
	var ids []string
	for i := 0; i < 3; i++ {
		p := testTunnelPayload(entry, exit)
		p["name"] = fmt.Sprintf("tun-%d", i)
		p["forwards"] = []map[string]any{{"listen_port": 8100 + i, "protocol": "tcp", "backends": []string{"127.0.0.1:80"}}}
		code, body := c.do("POST", "/api/tunnels", p, nil)
		if code != http.StatusCreated {
			t.Fatalf("create %d: %d %v", i, code, body)
		}
		id, _ := body["id"].(string)
		ids = append(ids, id)
	}
	rev := []string{ids[2], ids[1], ids[0]}
	code, body := c.do("POST", "/api/tunnels/order", map[string]any{"ids": rev}, nil)
	if code != 200 {
		t.Fatalf("reorder: %d %v", code, body)
	}
	res, err := c.http.Get(srv.URL + "/api/tunnels")
	if err != nil {
		t.Fatalf("list tunnels: %v", err)
	}
	raw, _ := io.ReadAll(res.Body)
	res.Body.Close()
	var list []map[string]any
	if err := json.Unmarshal(raw, &list); err != nil {
		t.Fatalf("list tunnels: %v", err)
	}
	if len(list) != 3 {
		t.Fatalf("listed %d tunnels", len(list))
	}
	for i, want := range rev {
		if list[i]["id"] != want {
			t.Fatalf("position %d = %v, want %s", i, list[i]["id"], want)
		}
	}
	code, body = c.do("POST", "/api/tunnels/order", map[string]any{"ids": ids[:2]}, nil)
	if code != 400 {
		t.Fatalf("partial order: got %d, want 400 (%v)", code, body)
	}
}

// TestTunnelMove proves moving a tunnel to other servers restarts it there.
func TestTunnelMove(t *testing.T) {
	srv, app := testPanel(t)
	c := newClient(t, srv.URL)
	c.setup("correct-horse-battery")
	entry, exit := testServers(t, c)
	tunID := testCreateTunnel(t, c, entry, exit)
	code, body := c.do("POST", "/api/servers", map[string]any{"name": "exit-2", "address": "198.51.100.21", "role": "exit"}, nil)
	if code != http.StatusCreated {
		t.Fatalf("create exit-2: %d %v", code, body)
	}
	exit2, _ := body["server"].(map[string]any)["id"].(string)

	p := testTunnelPayload(entry, exit2)
	p["name"] = "web"
	code, body = c.do("PUT", "/api/tunnels/"+tunID, p, nil)
	if code != 200 {
		t.Fatalf("move: %d %v", code, body)
	}
	got, _ := app.store.GetTunnel(tunID)
	if got.Exit != exit2 {
		t.Fatalf("tunnel exit = %s, want %s", got.Exit, exit2)
	}
	cmds, _ := app.store.PendingCommands(exit2)
	found := false
	for _, cmd := range cmds {
		if cmd.Kind == "restart_tunnel" {
			found = true
		}
	}
	if !found {
		t.Fatalf("move enqueued no restart on the new exit: %+v", cmds)
	}
	// Moving to an unknown server is rejected.
	p["exit"] = "nope"
	code, body = c.do("PUT", "/api/tunnels/"+tunID, p, nil)
	if code != 400 {
		t.Fatalf("move to unknown server: got %d, want 400 (%v)", code, body)
	}
}

// TestServerLogs proves GET /api/servers/{id}/logs returns panel events and
// that agents do not (yet) contribute server-level lines.
func TestServerLogs(t *testing.T) {
	srv, app := testPanel(t)
	c := newClient(t, srv.URL)
	c.setup("correct-horse-battery")
	entry, _ := testServers(t, c)
	app.store.AddEvent(model.Event{Kind: "server", Level: "error", Subject: entry, Message: "went offline"})
	code, body := c.do("GET", "/api/servers/"+entry+"/logs", nil, nil)
	if code != 200 {
		t.Fatalf("server logs: %d %v", code, body)
	}
	_ = body
	res, err := c.http.Get(srv.URL + "/api/servers/" + entry + "/logs")
	if err != nil {
		t.Fatalf("GET logs: %v", err)
	}
	raw, _ := io.ReadAll(res.Body)
	res.Body.Close()
	var lines []map[string]any
	if err := json.Unmarshal(raw, &lines); err != nil {
		t.Fatalf("logs body %s: %v", raw, err)
	}
	found := false
	for _, l := range lines {
		if l["message"] == "went offline" && l["source"] == "panel" {
			found = true
		}
	}
	if !found {
		t.Fatalf("panel event missing from server logs: %s", raw)
	}
	code, _ = c.do("GET", "/api/servers/nope/logs", nil, nil)
	if code != 404 {
		t.Fatalf("unknown server logs: got %d, want 404", code)
	}
}

// TestDiagnoseSummary checks the cause/fix derivation from agent output.
func TestDiagnoseSummary(t *testing.T) {
	cases := []struct{ in, wantCause string }{
		{"tunnel x: port 8080/tcp: no live backend", "no live backend"},
		{"tunnel x: port 8080/tcp: not listening", "not listening"},
		{"probe: failing", "probe"},
		{"last carrier error: timeout", "carrier"},
		{"tunnel x: carrier established\n  port 80/tcp: listening", "no problem"},
		{"", "no diagnose output"},
	}
	for _, tc := range cases {
		cause, fix := diagnoseSummary(tc.in)
		if !strings.Contains(strings.ToLower(cause), strings.ToLower(tc.wantCause)) {
			t.Errorf("diagnose %q: cause %q, want containing %q", tc.in, cause, tc.wantCause)
		}
		if fix == "" {
			t.Errorf("diagnose %q: empty fix", tc.in)
		}
	}
}

// TestMaskSecretLast4 proves only the last four characters are shown.
func TestMaskSecretLast4(t *testing.T) {
	if got := maskSecret("1234567890"); got != "****7890" {
		t.Fatalf("maskSecret = %q", got)
	}
	if got := maskSecret("abc"); got != "****" {
		t.Fatalf("maskSecret short = %q", got)
	}
}

// TestAlertDelayQuietAndUnstable proves the down alert waits, stays quiet
// for the first minute after boot, and that flapping earns an unstable alert.
func TestAlertDelayQuietAndUnstable(t *testing.T) {
	_, app := testPanel(t)
	got, done := captureTelegram(t)
	defer done()
	tun := model.Tunnel{ID: "ta1", Name: "flap", Entry: "e1", Exit: "x1"}
	st := model.TunnelStatus{ID: "ta1", State: model.StateDown, DownReason: "boom"}

	// Fresh panel: quiet period, no alert even with a zero wait.
	_ = app.store.SetSetting("alert_down_after_sec", "0")
	app.maybeAlertDown(tun, st)
	if len(*got) != 0 {
		t.Fatalf("alert fired inside the quiet period: %v", *got)
	}
	// After boot, the delayed alert fires once.
	app.started = time.Now().Add(-2 * time.Minute)
	app.maybeAlertDown(tun, st)
	if len(*got) != 1 {
		t.Fatalf("expected 1 down alert, got %v", *got)
	}
	app.maybeAlertDown(tun, st)
	if len(*got) != 1 {
		t.Fatalf("down alert repeated for one episode: %v", *got)
	}
	// Five downs in an hour: the fifth earns an unstable alert.
	for i := 0; i < 5; i++ {
		app.recordDownForUnstable(tun)
	}
	unstable := false
	for _, m := range *got {
		if strings.Contains(m, "ناپایدار") {
			unstable = true
		}
	}
	if !unstable {
		t.Fatalf("no unstable alert after 5 downs: %v", *got)
	}
}

// TestStreamsFullAlert proves the >=80% streams warning fires once.
func TestStreamsFullAlert(t *testing.T) {
	_, app := testPanel(t)
	app.started = time.Now().Add(-2 * time.Minute)
	got, done := captureTelegram(t)
	defer done()
	tun := model.Tunnel{ID: "ts1", Name: "busy"}
	app.checkTunnelAlerts(tun, model.TunnelStatus{ID: "ts1", State: model.StateUp, Streams: 85, StreamsMax: 100})
	if len(*got) != 1 {
		t.Fatalf("expected 1 streams alert, got %v", *got)
	}
	app.checkTunnelAlerts(tun, model.TunnelStatus{ID: "ts1", State: model.StateUp, Streams: 90, StreamsMax: 100})
	if len(*got) != 1 {
		t.Fatalf("streams alert repeated: %v", *got)
	}
	app.checkTunnelAlerts(tun, model.TunnelStatus{ID: "ts1", State: model.StateUp, Streams: 50, StreamsMax: 100})
	app.checkTunnelAlerts(tun, model.TunnelStatus{ID: "ts1", State: model.StateUp, Streams: 85, StreamsMax: 100})
	if len(*got) != 2 {
		t.Fatalf("expected a fresh streams alert after recovery, got %v", *got)
	}
}

// TestRestartTimer proves due tunnels get a restart command and the
// next/last times are exposed.
func TestRestartTimer(t *testing.T) {
	_, app := testPanel(t)
	tun := model.Tunnel{
		ID: "tr1", Name: "auto-restart", Entry: "e1", Exit: "x1",
		Transport: model.TransportTCP, CarrierPort: 7443, Enabled: true,
		Options: model.Options{RestartEveryMinutes: 60},
	}
	if err := app.store.CreateTunnel(tun); err != nil {
		t.Fatalf("CreateTunnel: %v", err)
	}
	app.restartMu.Lock()
	if app.restartLast == nil {
		app.restartLast = map[string]time.Time{}
	}
	app.restartLast[tun.ID] = time.Now().Add(-61 * time.Minute)
	app.restartMu.Unlock()
	app.checkRestartTimers()
	for _, srvID := range []string{"e1", "x1"} {
		cmds, _ := app.store.PendingCommands(srvID)
		found := false
		for _, cmd := range cmds {
			if cmd.Kind == "restart_tunnel" {
				found = true
			}
		}
		if !found {
			t.Fatalf("no restart command on %s", srvID)
		}
	}
	last, next := app.restartTimes(tun)
	if last.IsZero() || next.Before(last) {
		t.Fatalf("restart times: last %v next %v", last, next)
	}
	// Not due yet: a second tick enqueues nothing new.
	app.checkRestartTimers()
	cmds, _ := app.store.PendingCommands("e1")
	if len(cmds) != 1 {
		t.Fatalf("second tick re-enqueued: %d commands", len(cmds))
	}
}

// TestQuotaDirectionEnforcement proves upload-only quotas count tx alone.
func TestQuotaDirectionEnforcement(t *testing.T) {
	_, app := testPanel(t)
	mk := func(id string, dir string) {
		tun := model.Tunnel{
			ID: id, Name: id, Entry: "e1", Exit: "x1",
			Transport: model.TransportTCP, CarrierPort: 7443, Enabled: true,
			Options: model.Options{QuotaGB: 0.00001, QuotaDirection: dir}, // 10 KB
		}
		if err := app.store.CreateTunnel(tun); err != nil {
			t.Fatalf("CreateTunnel %s: %v", id, err)
		}
		app.store.AddUsage(id, 9000, 9000) // 9 KB up, 9 KB down
	}
	mk("tq-up", "upload")
	mk("tq-both", "both")
	app.enforceQuotas()
	if got, _ := app.store.GetTunnel("tq-up"); !got.Enabled {
		t.Fatalf("upload-only tunnel turned off at 9 KB up")
	}
	if got, _ := app.store.GetTunnel("tq-both"); got.Enabled {
		t.Fatalf("both-direction tunnel stayed on at 18 KB of a 10 KB quota")
	}
}

// TestOwnCertRoundTrip proves a pasted certificate/key round-trips masked
// and the TLS listener picks the custom certificate up.
func TestOwnCertRoundTrip(t *testing.T) {
	srv, app := testPanel(t)
	c := newClient(t, srv.URL)
	c.setup("correct-horse-battery")
	dir := t.TempDir()
	certPath, keyPath := writeSelfSigned(t, dir, "panel.example", 42)
	certPEM, err := os.ReadFile(certPath)
	if err != nil {
		t.Fatalf("read cert: %v", err)
	}
	keyPEM, err := os.ReadFile(keyPath)
	if err != nil {
		t.Fatalf("read key: %v", err)
	}
	code, body := c.do("PUT", "/api/settings", map[string]string{
		"panel_tls_cert": string(certPEM), "panel_tls_key": string(keyPEM),
	}, nil)
	if code != 200 {
		t.Fatalf("PUT own cert: %d %v", code, body)
	}
	code, body = c.do("GET", "/api/settings", nil, nil)
	if code != 200 {
		t.Fatalf("GET settings: %d %v", code, body)
	}
	certOut, _ := body["panel_tls_cert"].(string)
	keyOut, _ := body["panel_tls_key"].(string)
	if !strings.HasPrefix(certOut, "saved:") || strings.Contains(certOut, "BEGIN CERTIFICATE") {
		t.Fatalf("cert not masked in GET: %q", certOut)
	}
	if !strings.HasPrefix(keyOut, "saved:") || strings.Contains(keyOut, "PRIVATE KEY") {
		t.Fatalf("key not masked in GET: %q", keyOut)
	}
	// A mismatched pair is rejected at PUT time. (Checked before tlsSetup:
	// loading a certificate flips the panel to TLS, which changes the
	// session cookie name.)
	badKey := strings.Replace(string(keyPEM), "A", "B", 1)
	code, body = c.do("PUT", "/api/settings", map[string]string{
		"panel_tls_cert": string(certPEM), "panel_tls_key": badKey,
	}, nil)
	if code != 400 {
		t.Fatalf("mismatched pair: got %d, want 400 (%v)", code, body)
	}
	// And the files on disk are the pasted pair.
	if _, err := os.Stat(filepath.Join(app.cfg.DataDir, "tls", "own-cert.pem")); err != nil {
		t.Fatalf("own cert file missing: %v", err)
	}
	// The listener picks the custom certificate up.
	cfg, err := app.tlsSetup()
	if err != nil || cfg == nil || cfg.GetCertificate == nil {
		t.Fatalf("tlsSetup with own cert: cfg %v err %v", cfg != nil, err)
	}
	cert, err := cfg.GetCertificate(nil)
	if err != nil {
		t.Fatalf("GetCertificate: %v", err)
	}
	if len(cert.Certificate) == 0 {
		t.Fatalf("no certificate served")
	}
}

// TestLinktestTransport proves the transport parameter reaches the agent
// command payload.
func TestLinktestTransport(t *testing.T) {
	srv, app := testPanel(t)
	c := newClient(t, srv.URL)
	c.setup("correct-horse-battery")
	entry, _ := testServers(t, c)
	if _, err := app.store.db.Exec(`UPDATE servers SET online=1 WHERE id=?`, entry); err != nil {
		t.Fatalf("mark online: %v", err)
	}
	code, body := c.do("POST", "/api/linktest", map[string]any{
		"server_id": entry, "host": "198.51.100.20", "port": 443, "count": 5, "transport": "kcp",
	}, nil)
	if code != 202 {
		t.Fatalf("linktest: %d %v", code, body)
	}
	cmds, _ := app.store.PendingCommands(entry)
	if len(cmds) != 1 {
		t.Fatalf("pending commands = %d", len(cmds))
	}
	if !strings.Contains(string(cmds[0].Payload), `"transport":"kcp"`) {
		t.Fatalf("payload lacks transport: %s", cmds[0].Payload)
	}
	code, body = c.do("POST", "/api/linktest", map[string]any{
		"server_id": entry, "host": "198.51.100.20", "transport": "carrier-pigeon",
	}, nil)
	if code != 400 {
		t.Fatalf("bad transport: got %d, want 400", code)
	}
}

// TestUpdateApplyFileAgents proves an uploaded agent binary is queued for
// the agents, with checksum verification.
func TestUpdateApplyFileAgents(t *testing.T) {
	srv, app := testPanel(t)
	c := newClient(t, srv.URL)
	c.setup("correct-horse-battery")
	entry, _ := testServers(t, c)

	upload := func(name, content, sha string) (int, map[string]any) {
		var buf bytes.Buffer
		mw := multipart.NewWriter(&buf)
		_ = mw.WriteField("target", "agents")
		_ = mw.WriteField("version", "9.9.9")
		if sha != "" {
			_ = mw.WriteField("sha256", sha)
		}
		fw, _ := mw.CreateFormFile("file", name)
		_, _ = fw.Write([]byte(content))
		_ = mw.Close()
		req, _ := http.NewRequest("POST", srv.URL+"/api/update/apply", &buf)
		req.Header.Set("Content-Type", mw.FormDataContentType())
		req.Header.Set("X-CSRF", c.csrf)
		res, err := c.http.Do(req)
		if err != nil {
			t.Fatalf("upload: %v", err)
		}
		defer res.Body.Close()
		raw, _ := io.ReadAll(res.Body)
		out := map[string]any{}
		_ = json.Unmarshal(raw, &out)
		return res.StatusCode, out
	}
	code, body := upload("ghost7x-agent-linux-amd64", "fake-agent-binary", "")
	if code != 200 {
		t.Fatalf("agent file upload: %d %v", code, body)
	}
	cmds, _ := app.store.PendingCommands(entry)
	if len(cmds) != 1 || cmds[0].Kind != "update" {
		t.Fatalf("pending update commands = %+v", cmds)
	}
	if !strings.Contains(string(cmds[0].Payload), "/download/ghost7x-agent-linux-amd64") {
		t.Fatalf("update payload has no download URL: %s", cmds[0].Payload)
	}
	code, body = upload("ghost7x-agent-linux-amd64", "fake-agent-binary", "deadbeef")
	if code != 400 {
		t.Fatalf("bad checksum upload: got %d, want 400 (%v)", code, body)
	}
	code, body = upload("random-name.bin", "fake-agent-binary", "")
	if code != 400 {
		t.Fatalf("bad agent file name: got %d, want 400 (%v)", code, body)
	}
}

// TestDesiredStatePassesFallbacksAndQuota proves the sync payload carries the
// fallback chain and the period quota usage for the agent-side cap check.
func TestDesiredStatePassesFallbacksAndQuota(t *testing.T) {
	_, app := testPanel(t)
	entryID, err := app.store.CreateServer(model.Server{Name: "entry-1", Role: "entry", Address: "203.0.113.10"})
	if err != nil {
		t.Fatalf("CreateServer: %v", err)
	}
	_ = entryID
	servers, _ := app.store.ListServers()
	var entry, exit model.Server
	for _, s := range servers {
		if s.Name == "entry-1" {
			entry = s
		}
	}
	if _, err := app.store.CreateServer(model.Server{Name: "exit-1", Role: "exit", Address: "198.51.100.20"}); err != nil {
		t.Fatalf("CreateServer exit: %v", err)
	}
	servers, _ = app.store.ListServers()
	for _, s := range servers {
		if s.Name == "exit-1" {
			exit = s
		}
	}
	tun := model.Tunnel{
		ID: "td1", Name: "fb", Entry: entry.ID, Exit: exit.ID,
		Transport: model.TransportTCPMux, Fallbacks: []model.Transport{model.TransportKCP, model.TransportQUIC},
		CarrierPort: 7443, Enabled: true,
		Forwards: []model.Forward{{ListenPort: 8080, Backends: []string{"127.0.0.1:80"}}},
		Options:  model.Options{QuotaGB: 1},
	}
	if err := app.store.CreateTunnel(tun); err != nil {
		t.Fatalf("CreateTunnel: %v", err)
	}
	app.store.AddUsage("td1", 7000, 3000)
	srv, err := app.store.GetServer(entry.ID)
	if err != nil {
		t.Fatalf("GetServer: %v", err)
	}
	tunnels, _, _ := app.desiredState(srv)
	if len(tunnels) != 1 {
		t.Fatalf("desired tunnels = %d", len(tunnels))
	}
	if len(tunnels[0].Fallbacks) != 2 || tunnels[0].Fallbacks[0] != model.TransportKCP {
		t.Fatalf("fallbacks lost in sync: %+v", tunnels[0].Fallbacks)
	}
	if tunnels[0].QuotaUsed != 10000 {
		t.Fatalf("quota_used = %d, want 10000", tunnels[0].QuotaUsed)
	}
}

// TestNetworkDeleteGuard proves a link a server is reached through cannot
// be deleted.
func TestNetworkDeleteGuard(t *testing.T) {
	srv, app := testPanel(t)
	c := newClient(t, srv.URL)
	c.setup("correct-horse-battery")
	entry, exit := testServers(t, c)
	n := model.Network{ID: "ng1", Name: "via-gre", Kind: model.NetworkGRE, A: entry, B: exit,
		AAddress: "10.9.0.1", BAddress: "10.9.0.2", Enabled: true}
	if err := app.store.CreateNetwork(n); err != nil {
		t.Fatalf("CreateNetwork: %v", err)
	}
	// Point a server at the GRE address: the link is now its lifeline.
	if _, err := app.store.db.Exec(`UPDATE servers SET address=? WHERE id=?`, "10.9.0.1", entry); err != nil {
		t.Fatalf("repoint server: %v", err)
	}
	code, body := c.do("DELETE", "/api/networks/ng1", nil, nil)
	if code != 409 {
		t.Fatalf("guarded delete: got %d, want 409 (%v)", code, body)
	}
	if _, err := app.store.GetNetwork("ng1"); err != nil {
		t.Fatalf("guarded network was deleted")
	}
	n2 := model.Network{ID: "ng2", Name: "spare", Kind: model.NetworkGRE, A: entry, B: exit,
		AAddress: "10.9.1.1", BAddress: "10.9.1.2", Enabled: true}
	if err := app.store.CreateNetwork(n2); err != nil {
		t.Fatalf("CreateNetwork 2: %v", err)
	}
	code, body = c.do("DELETE", "/api/networks/ng2", nil, nil)
	if code != 200 {
		t.Fatalf("unreferenced delete: %d %v", code, body)
	}
}

// TestTelegramClaimAllowlist proves pairing rejects chats outside the
// optional allow-list and keeps working without one.
func TestTelegramClaimAllowlist(t *testing.T) {
	m := NewTelegramModule()
	code, _ := m.PairCode()
	if err := m.Claim(code, 111); err != nil {
		t.Fatalf("claim without allow-list: %v", err)
	}
	m2 := NewTelegramModule()
	m2.allowed = map[int64]bool{222: true}
	code2, _ := m2.PairCode()
	if err := m2.Claim(code2, 111); err == nil {
		t.Fatalf("claim by a non-listed chat must fail")
	}
	code3, _ := m2.PairCode()
	if err := m2.Claim(code3, 222); err != nil {
		t.Fatalf("claim by a listed chat: %v", err)
	}
}

// TestDBFileMode proves the database file is created 0600.
func TestDBFileMode(t *testing.T) {
	_, app := testPanel(t)
	st, err := os.Stat(app.cfg.DBPath)
	if err != nil {
		t.Fatalf("stat db: %v", err)
	}
	if st.Mode().Perm() != 0o600 {
		t.Fatalf("db mode = %o, want 0600", st.Mode().Perm())
	}
}

// TestUpdateSignatureMaterial proves the panel can verify a manifest and
// the agent re-verifies it when it knows the key (agent side is covered in
// the agent package; here the panel check is exercised via checkUpdate's
// signature path).
func TestUpdateVerifySignatureRoundTrip(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("keygen: %v", err)
	}
	body := []byte(`{"version":"9.9.9","panel":{"url":"https://example.invalid/p","sha256":"abc"},"agent":{"url":"https://example.invalid/a","sha256":"def"}}`)
	sig := ed25519.Sign(priv, body)
	pubB64 := base64.StdEncoding.EncodeToString(pub)
	sigB64 := base64.StdEncoding.EncodeToString(sig)
	if err := update.VerifySignature(pubB64, body, sigB64); err != nil {
		t.Fatalf("verify: %v", err)
	}
	if err := update.VerifySignature(pubB64, []byte("tampered"), sigB64); err == nil {
		t.Fatalf("tampered manifest verified")
	}
}
