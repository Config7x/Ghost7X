package model

import "testing"

// A profile's DSCP/duplicate apply where the transport allows them and are
// ignored where they cannot: Gaming and Ultra speed must validate on every
// transport. Only an explicit value the transport cannot use is rejected
// (0.3.5: Validate checks the raw options, not the profile table).
func TestValidateProfilesSaveOnEveryTransport(t *testing.T) {
	base := func() Tunnel {
		return Tunnel{
			Name:        "main",
			Entry:       "entry-1",
			Exit:        "exit-1",
			CarrierPort: 30000,
			Forwards:    []Forward{{ListenPort: 8080, Protocol: "tcp", Backends: []string{"127.0.0.1:80"}}},
		}
	}
	for _, tc := range []struct {
		profile   Profile
		transport Transport
	}{
		{ProfileGaming, TransportPCK},
		{ProfileGaming, TransportTCPMux},
		{ProfileGaming, TransportQUIC},
		{ProfileUltraSpeed, TransportTCPMux},
		{ProfileUltraSpeed, TransportQUIC},
		{ProfileBalanced, TransportPCK},
	} {
		tun := base()
		tun.Transport = tc.transport
		tun.Options.Profile = tc.profile
		if probs := tun.Validate(); len(probs) != 0 {
			t.Errorf("profile %s on %s: unexpected problems %v", tc.profile, tc.transport, probs)
		}
	}
}

func TestValidateRejectsExplicitDSCPDuplicate(t *testing.T) {
	base := func() Tunnel {
		return Tunnel{
			Name:        "main",
			Entry:       "entry-1",
			Exit:        "exit-1",
			CarrierPort: 30000,
			Forwards:    []Forward{{ListenPort: 8080, Protocol: "tcp", Backends: []string{"127.0.0.1:80"}}},
		}
	}
	tun := base()
	tun.Transport = TransportQUIC
	tun.Options.DSCP = 46
	if probs := tun.Validate(); len(probs) == 0 {
		t.Error("explicit DSCP on a UDP carrier must be rejected")
	}
	tun = base()
	tun.Transport = TransportTCPMux
	tun.Options.Duplicate = 2
	if probs := tun.Validate(); len(probs) == 0 {
		t.Error("explicit duplicate on a TCP carrier must be rejected")
	}
}
