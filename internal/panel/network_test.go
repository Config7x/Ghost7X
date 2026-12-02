package panel

import (
	"net/http"
	"testing"

	"ghost7x/internal/model"
)

// TestNetworkAPI proves the private-link endpoints validate, persist, toggle
// and delete a network, and that the state exposes it.
func TestNetworkAPI(t *testing.T) {
	srv, app := testPanel(t)
	c := newClient(t, srv.URL)
	c.setup("correct-horse-battery")

	if _, err := app.store.CreateServer(model.Server{ID: "na", Name: "alpha", Address: "203.0.113.1:7443"}); err != nil {
		t.Fatalf("CreateServer a: %v", err)
	}
	if _, err := app.store.CreateServer(model.Server{ID: "nb", Name: "beta", Address: "203.0.113.2:7443"}); err != nil {
		t.Fatalf("CreateServer b: %v", err)
	}

	body := map[string]any{
		"name": "backhaul", "kind": "gre",
		"a": "na", "b": "nb",
		"a_address": "10.77.0.1", "b_address": "10.77.0.2",
		"mtu": 1400,
	}
	code, res := c.do("POST", "/api/networks", body, nil)
	if code != http.StatusCreated {
		t.Fatalf("create: %d %v", code, res)
	}
	id, _ := res["id"].(string)
	if id == "" {
		t.Fatalf("no id returned: %v", res)
	}
	// Endpoints are filled from the servers' addresses.
	if res["a_endpoint"] != "203.0.113.1" || res["b_endpoint"] != "203.0.113.2" {
		t.Fatalf("endpoints not filled: %v", res)
	}

	code, st := c.do("GET", "/api/state", nil, nil)
	if code != 200 {
		t.Fatalf("state: %d", code)
	}
	nets, _ := st["networks"].([]any)
	if len(nets) != 1 {
		t.Fatalf("state has %d networks, want 1 (%v)", len(nets), st)
	}

	code, _ = c.do("POST", "/api/networks/"+id+"/toggle", nil, nil)
	if code != 200 {
		t.Fatalf("toggle: %d", code)
	}
	if n, _ := app.store.GetNetwork(id); n.Enabled {
		t.Fatalf("toggle did not disable the network")
	}

	code, _ = c.do("DELETE", "/api/networks/"+id, nil, nil)
	if code != 200 {
		t.Fatalf("delete: %d", code)
	}
	if list, _ := app.store.ListNetworks(); len(list) != 0 {
		t.Fatalf("network still exists: %+v", list)
	}
}

func TestNetworkAPIRejectsBadAddress(t *testing.T) {
	srv, _ := testPanel(t)
	c := newClient(t, srv.URL)
	c.setup("correct-horse-battery")
	code, _ := c.do("POST", "/api/networks", map[string]any{
		"name": "bad", "kind": "gre", "a": "x", "b": "y",
		"a_address": "not-an-ip", "b_address": "10.0.0.2",
	}, nil)
	if code != http.StatusBadRequest {
		t.Fatalf("bad address accepted: %d", code)
	}
}
