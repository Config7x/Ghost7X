package agent

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"

	"ghost7x/internal/model"
	"ghost7x/internal/tunnel"
)

// TestDesiredKeyIgnoresName proves renaming a tunnel does not change the
// config fingerprint, so Apply keeps the carrier running.
func TestDesiredKeyIgnoresName(t *testing.T) {
	base := Desired{
		Tunnel: model.Tunnel{
			ID: "tk1", Name: "before", Transport: model.TransportTCPMux,
			CarrierPort: 39121, Entry: "e1", Exit: "x1",
			Forwards: []model.Forward{{ListenPort: 39122, Backends: []string{"127.0.0.1:80"}}},
		},
		Role: "entry", PeerAddr: "127.0.0.1", BindAddr: "127.0.0.1", PeerName: "exit-1",
	}
	renamed := base
	renamed.Name = "after"
	renamed.PeerName = "exit-renamed"
	renamed.QuotaUsed = 12345
	if desiredKey(base) != desiredKey(renamed) {
		t.Fatalf("rename changed the config fingerprint")
	}
	changed := base
	changed.CarrierPort = 39199
	if desiredKey(base) == desiredKey(changed) {
		t.Fatalf("a real config change left the fingerprint unchanged")
	}
}

// TestApplyRenameKeepsCarrier proves Apply with only a new name reuses the
// running tunnel instead of restarting it.
func TestApplyRenameKeepsCarrier(t *testing.T) {
	m := NewManager("srv-1", t.TempDir())
	m.SetLogger(func(string, ...any) {})
	ctx := context.Background()
	d := Desired{
		Tunnel: model.Tunnel{
			ID: "tk2", Name: "first", Transport: model.TransportTCP,
			CarrierPort: 39123, Entry: "srv-1", Exit: "x1",
			Forwards: []model.Forward{{ListenPort: 39124, Backends: []string{"127.0.0.1:1"}}},
		},
		Role: "entry", PeerAddr: "127.0.0.1", BindAddr: "127.0.0.1",
	}
	m.Apply(ctx, []Desired{d})
	m.mu.Lock()
	first := m.runs["tk2"]
	m.mu.Unlock()
	if first == nil || first.rt == nil {
		t.Fatalf("first apply did not start a run")
	}
	renamed := d
	renamed.Name = "second"
	m.Apply(ctx, []Desired{renamed})
	m.mu.Lock()
	second := m.runs["tk2"]
	m.mu.Unlock()
	if second != first {
		t.Fatalf("rename restarted the run")
	}
	if second.desired.Name != "second" {
		t.Fatalf("run name = %q, want second", second.desired.Name)
	}
	m.Stop()
}

// TestStreamFullBoundaries proves the streams-full predicate.
func TestStreamFullBoundaries(t *testing.T) {
	if !streamFull(1024, 1024) || !streamFull(1500, 1024) {
		t.Fatalf("at/over the limit must be full")
	}
	if streamFull(1023, 1024) || streamFull(0, 0) || streamFull(5, 0) {
		t.Fatalf("under the limit (or no limit) must not be full")
	}
}

// TestQuotaReachedStopsRun proves the agent-side cap check: a run whose own
// bytes plus the panel-side baseline reach the cap is flagged.
func TestQuotaReachedStopsRun(t *testing.T) {
	r := &run{
		desired: Desired{Tunnel: model.Tunnel{
			Enabled: true,
			Options: model.Options{QuotaGB: 0.00001}, // 10 KB
		}},
		stats:     tunnel.NewStats(),
		quotaBase: 9000,
	}
	r.stats.Add(8080, 500, 500) // 1 KB more through this run
	m := NewManager("srv-1", t.TempDir())
	if !m.quotaReached(r) {
		t.Fatalf("9000 + 1000 bytes of a 10 KB quota must be reached")
	}
	r2 := &run{
		desired: Desired{Tunnel: model.Tunnel{
			Enabled: true,
			Options: model.Options{QuotaGB: 0.00001, QuotaDirection: "upload"},
		}},
		stats:     tunnel.NewStats(),
		quotaBase: 0,
	}
	r2.stats.Add(8080, 100, 9500) // mostly download: must not trip upload-only
	if m.quotaReached(r2) {
		t.Fatalf("download bytes tripped an upload-only quota")
	}
}

// TestLinktestTransportField proves the requested transport is recorded on
// the result and matched against the recommendation.
func TestLinktestTransportField(t *testing.T) {
	m := NewManager("srv-1", t.TempDir())
	m.SetLogger(func(string, ...any) {})
	out, err := m.LinkTest(context.Background(), "127.0.0.1", 1, 3, "auto")
	if err != nil {
		t.Fatalf("LinkTest: %v", err)
	}
	var res map[string]any
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("LinkTest output is not JSON: %v", err)
	}
	if res["transport"] != "auto" {
		t.Fatalf("transport = %v", res["transport"])
	}
	// transport_match must agree with the recommendation, whatever it is.
	if res["transport_match"] != (res["recommend"] == "auto") {
		t.Fatalf("recommend/match = %v/%v", res["recommend"], res["transport_match"])
	}
	out, err = m.LinkTest(context.Background(), "127.0.0.1", 1, 3, "kcp")
	if err != nil {
		t.Fatalf("LinkTest kcp: %v", err)
	}
	_ = json.Unmarshal([]byte(out), &res)
	if res["transport_match"] != (res["recommend"] == "kcp") {
		t.Fatalf("kcp match flag wrong: %v", res)
	}
}

// TestNetworksPersisted proves the agent saves its link specs and can read
// them back for a pre-sync apply.
func TestNetworksPersisted(t *testing.T) {
	m := NewManager("srv-1", t.TempDir())
	m.SetLogger(func(string, ...any) {})
	specs := []model.NetworkSpec{
		{ID: "n1", Name: "gre-1", Kind: model.NetworkGRE, SelfAddress: "10.9.0.1",
			PeerAddress: "10.9.0.2", SelfEndpoint: "203.0.113.10", PeerEndpoint: "198.51.100.20", MTU: 1400, Enabled: true},
	}
	m.ApplyNetworks(context.Background(), specs)
	loaded, err := m.loadPersistedNetworks()
	if err != nil {
		t.Fatalf("loadPersistedNetworks: %v", err)
	}
	if len(loaded) != 1 || loaded[0].ID != "n1" || loaded[0].Kind != model.NetworkGRE {
		t.Fatalf("persisted networks = %+v", loaded)
	}
	// Applying the persisted specs again is a no-op for the store and does
	// not crash when the `ip` tool cannot create the link here.
	m.ApplyPersistedNetworks(context.Background())
}

// TestAgentUpdateSignature proves an agent that knows the release key
// refuses an unsigned or badly signed update before downloading anything.
func TestAgentUpdateSignature(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("keygen: %v", err)
	}
	pubB64 := base64.StdEncoding.EncodeToString(pub)
	manifest := `{"version":"9.9.9","agent":{"url":"https://example.invalid/a","sha256":"def"}}`
	sig := base64.StdEncoding.EncodeToString(ed25519.Sign(priv, []byte(manifest)))

	m := NewManager("srv-1", t.TempDir())
	m.SetLogger(func(string, ...any) {})
	m.SetUpdatePubkey(pubB64)
	ctx := context.Background()
	// No manifest at all: refused.
	if got := applyAgentUpdate(ctx, m, "https://example.invalid/a", "def", "9.9.9", "", ""); !strings.Contains(got, "signed manifest required") {
		t.Fatalf("unsigned update: %q", got)
	}
	// Bad signature: refused.
	if got := applyAgentUpdate(ctx, m, "https://example.invalid/a", "def", "9.9.9", manifest, "AAAA"); !strings.Contains(got, "signature does not verify") {
		t.Fatalf("bad signature: %q", got)
	}
	// Good signature: passes verification and fails later, at the download.
	if got := applyAgentUpdate(ctx, m, "https://example.invalid/a", "def", "9.9.9", manifest, sig); !strings.Contains(got, "update failed:") || strings.Contains(got, "signature") {
		t.Fatalf("good signature should reach the download step: %q", got)
	}
	// No key configured: no signature check (checksum still enforced).
	m2 := NewManager("srv-1", t.TempDir())
	m2.SetLogger(func(string, ...any) {})
	if got := applyAgentUpdate(ctx, m2, "", "def", "9.9.9", "", ""); !strings.Contains(got, "no url or checksum") {
		t.Fatalf("no-key path: %q", got)
	}
}
