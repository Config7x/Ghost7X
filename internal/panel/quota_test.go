package panel

import (
	"testing"

	"ghost7x/internal/model"
)

// TestQuotaTurnsTunnelOff proves the panel stops a tunnel once its monthly
// traffic passes the configured quota, using the real store and usage buckets.
func TestQuotaTurnsTunnelOff(t *testing.T) {
	_, app := testPanel(t)
	tun := model.Tunnel{
		ID: "tq1", Name: "quota-test", Entry: "e1", Exit: "x1",
		Transport: model.TransportTCP, CarrierPort: 7443, Enabled: true,
		Options: model.Options{QuotaGB: 0.000001}, // one kilobyte
	}
	if err := app.store.CreateTunnel(tun); err != nil {
		t.Fatalf("CreateTunnel: %v", err)
	}
	app.store.AddUsage(tun.ID, 4000, 2000)
	app.enforceQuotas()

	got, err := app.store.GetTunnel(tun.ID)
	if err != nil {
		t.Fatalf("GetTunnel: %v", err)
	}
	if got.Enabled {
		t.Fatalf("tunnel is still enabled after the quota was passed")
	}
	ev, err := app.store.ListEvents(50, "tunnel", tun.ID)
	if err != nil {
		t.Fatalf("ListEvents: %v", err)
	}
	found := false
	for _, e := range ev {
		if e.Level == "error" {
			found = true
		}
	}
	if !found {
		t.Fatalf("no error event was recorded: %+v", ev)
	}
}

// TestQuotaWarnsOnce proves the 80% warning fires once per month and does not
// turn the tunnel off.
func TestQuotaWarnsOnce(t *testing.T) {
	_, app := testPanel(t)
	tun := model.Tunnel{
		ID: "tq2", Name: "quota-warn", Entry: "e1", Exit: "x1",
		Transport: model.TransportTCP, CarrierPort: 7443, Enabled: true,
		Options: model.Options{QuotaGB: 0.00001}, // ten kilobytes
	}
	if err := app.store.CreateTunnel(tun); err != nil {
		t.Fatalf("CreateTunnel: %v", err)
	}
	app.store.AddUsage(tun.ID, 5000, 4000) // 90%
	app.enforceQuotas()
	app.enforceQuotas()

	got, _ := app.store.GetTunnel(tun.ID)
	if !got.Enabled {
		t.Fatalf("a 90%% usage must not switch the tunnel off")
	}
	warns := 0
	ev, _ := app.store.ListEvents(50, "tunnel", tun.ID)
	for _, e := range ev {
		if e.Level == "warn" {
			warns++
		}
	}
	if warns != 1 {
		t.Fatalf("expected exactly one warning, got %d", warns)
	}

	// Pushing past the quota now turns it off.
	app.store.AddUsage(tun.ID, 2000, 0)
	app.enforceQuotas()
	if got, _ := app.store.GetTunnel(tun.ID); got.Enabled {
		t.Fatalf("tunnel stayed enabled past its quota")
	}
}
