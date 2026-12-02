package model

import (
	"testing"
)

func TestParseListenRule(t *testing.T) {
	cases := []struct {
		rule    string
		ports   []int
		mapped  map[int]int
		wantErr bool
	}{
		{"443", []int{443}, map[int]int{}, false},
		{"443, 8080-8082", []int{443, 8080, 8081, 8082}, map[int]int{}, false},
		{"2053=53", []int{2053}, map[int]int{2053: 53}, false},
		{"8080-8081, 8081, 9000", []int{8080, 8081, 9000}, map[int]int{}, false},
		{"", nil, nil, true},
		{"0", nil, nil, true},
		{"70000", nil, nil, true},
		{"8080-8079", nil, nil, true},
		{"abc", nil, nil, true},
		{"443=0", nil, nil, true},
		{"443=70000", nil, nil, true},
		{"1-2000", nil, nil, true}, // over the 1,000-port cap
	}
	for _, c := range cases {
		ports, mapped, err := ParseListenRule(c.rule)
		if c.wantErr {
			if err == nil {
				t.Errorf("rule %q: expected error, got ports %v", c.rule, ports)
			}
			continue
		}
		if err != nil {
			t.Errorf("rule %q: unexpected error %v", c.rule, err)
			continue
		}
		if len(ports) != len(c.ports) {
			t.Errorf("rule %q: ports %v, want %v", c.rule, ports, c.ports)
		}
		for i, p := range ports {
			if i < len(c.ports) && p != c.ports[i] {
				t.Errorf("rule %q: ports %v, want %v", c.rule, ports, c.ports)
				break
			}
		}
		for p, want := range c.mapped {
			if mapped[p] != want {
				t.Errorf("rule %q: backend port for %d = %d, want %d", c.rule, p, mapped[p], want)
			}
		}
	}
}

func TestExpandForwards(t *testing.T) {
	in := []Forward{
		{ListenRule: "443, 8080-8081", Protocol: "tcp", Backends: []string{"127.0.0.1:80"}},
		{ListenRule: "2053=53", Backends: []string{"127.0.0.1:8080"}},
		{ListenPort: 9000, Backends: []string{"127.0.0.1:9000"}},
	}
	out, err := ExpandForwards(in)
	if err != nil {
		t.Fatalf("ExpandForwards: %v", err)
	}
	if len(out) != 5 {
		t.Fatalf("expanded to %d forwards, want 5: %+v", len(out), out)
	}
	wantPorts := []int{443, 8080, 8081, 2053, 9000}
	for i, p := range wantPorts {
		if out[i].ListenPort != p {
			t.Errorf("forward %d: port %d, want %d", i, out[i].ListenPort, p)
		}
	}
	if got := out[3].Backends[0]; got != "127.0.0.1:53" {
		t.Errorf("mapped forward backend = %q, want 127.0.0.1:53", got)
	}
	if out[0].ListenRule == "" {
		t.Errorf("expanded forward lost its rule text")
	}

	if _, err := ExpandForwards([]Forward{{ListenRule: "nope"}}); err == nil {
		t.Errorf("bad rule must fail expansion")
	}
}

func TestTunnelValidateListenRule(t *testing.T) {
	tun := Tunnel{
		Name: "rule", Entry: "e1", Exit: "x1", Transport: TransportTCP, CarrierPort: 7000,
		Forwards: []Forward{{ListenRule: "443, 8080-8081", Backends: []string{"127.0.0.1:80"}}},
	}
	if problems := tun.Validate(); len(problems) != 0 {
		t.Fatalf("valid rule tunnel: %v", problems)
	}
	tun.Forwards = []Forward{{ListenRule: "7000", Backends: []string{"127.0.0.1:80"}}}
	if problems := tun.Validate(); len(problems) == 0 {
		t.Fatalf("rule using the carrier port must be rejected")
	}
	tun.Forwards = []Forward{{ListenRule: "bogus", Backends: []string{"127.0.0.1:80"}}}
	if problems := tun.Validate(); len(problems) == 0 {
		t.Fatalf("unparsable rule must be rejected")
	}
}

// TestTunnelValidateExpandedRule proves an already-expanded forward (a
// ListenPort plus the rule text it came from) validates as a single port
// and is not re-expanded per forward.
func TestTunnelValidateExpandedRule(t *testing.T) {
	tun := Tunnel{
		Name: "rule", Entry: "e1", Exit: "x1", Transport: TransportTCP, CarrierPort: 7000,
		Forwards: []Forward{{ListenRule: "443, 8080-8081", Backends: []string{"127.0.0.1:80"}}},
	}
	expanded, err := ExpandForwards(tun.Forwards)
	if err != nil {
		t.Fatalf("ExpandForwards: %v", err)
	}
	tun.Forwards = expanded
	if problems := tun.Validate(); len(problems) != 0 {
		t.Fatalf("expanded rule tunnel: %v", problems)
	}
}

func TestQuotaDirectionAndRenewalValidation(t *testing.T) {
	tun := Tunnel{
		Name: "q", Entry: "e1", Exit: "x1", Transport: TransportTCP, CarrierPort: 7000,
		Forwards: []Forward{{ListenPort: 80, Backends: []string{"127.0.0.1:80"}}},
		Options:  Options{QuotaDirection: "sideways"},
	}
	if problems := tun.Validate(); len(problems) == 0 {
		t.Fatalf("bad quota_direction must be rejected")
	}
	tun.Options = Options{QuotaDirection: "upload", QuotaRenewalDay: 29}
	if problems := tun.Validate(); len(problems) == 0 {
		t.Fatalf("renewal day 29 must be rejected")
	}
	tun.Options = Options{QuotaDirection: "download", QuotaRenewalDay: 15}
	if problems := tun.Validate(); len(problems) != 0 {
		t.Fatalf("valid quota options: %v", problems)
	}
	if got := tun.Options.QuotaDirectionEff(); got != "download" {
		t.Fatalf("direction = %q", got)
	}
	if got := (Options{}).QuotaRenewalDayEff(); got != 1 {
		t.Fatalf("default renewal day = %d, want 1", got)
	}
}
