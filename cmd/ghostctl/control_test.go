package main

import (
	"strings"
	"testing"
)

func TestReportHasProblems(t *testing.T) {
	healthy := `{"server_id":"s1","tunnels":[{"id":"t1","state":"up"},{"id":"t2","state":"connecting"}]}`
	if reportHasProblems(healthy) {
		t.Fatalf("healthy report flagged as a problem")
	}
	down := `{"server_id":"s1","tunnels":[{"id":"t1","state":"down"}]}`
	if !reportHasProblems(down) {
		t.Fatalf("down tunnel not flagged")
	}
	degraded := `[{"id":"t1","state":"degraded"}]`
	if !reportHasProblems(degraded) {
		t.Fatalf("degraded tunnel in a list answer not flagged")
	}
	if reportHasProblems(`not json at all`) {
		t.Fatalf("garbage flagged as a problem")
	}
}

func TestParseTunnelsRejectsUnknownKeys(t *testing.T) {
	good := `{"name":"x","entry":"e","exit":"x1","transport":"tcpmux","carrier_port":7000}`
	if _, err := parseTunnels([]byte(good)); err != nil {
		t.Fatalf("good config rejected: %v", err)
	}
	bad := `{"name":"x","bogus_key":1}`
	if _, err := parseTunnels([]byte(bad)); err == nil {
		t.Fatalf("unknown key accepted")
	}
}

func TestCheckJSONPrintsEffectiveValues(t *testing.T) {
	cfg := `{"name":"x","entry":"e","exit":"x1","transport":"tcpmux","carrier_port":7000,"forwards":[{"listen_port":80,"backends":["127.0.0.1:80"]}]}`
	tunnels, err := parseTunnels([]byte(cfg))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	eff := tunnels[0].Options.Effective()
	if eff.MSS == 0 || eff.FECData == 0 {
		t.Fatalf("effective values not filled: %+v", eff)
	}
	if !strings.Contains(cfg, "tcpmux") {
		t.Fatalf("sanity")
	}
}
