package agent

import (
	"strings"
	"testing"

	"ghost7x/internal/model"
)

func TestNetworkCommandsGRE(t *testing.T) {
	n := model.NetworkSpec{
		ID: "abc12", Name: "priv", Kind: model.NetworkGRE,
		SelfAddress: "10.77.0.1", PeerAddress: "10.77.0.2",
		SelfEndpoint: "203.0.113.1", PeerEndpoint: "203.0.113.2", MTU: 1400,
	}
	cmds, err := networkCommands(n, netIfName(n.ID))
	if err != nil {
		t.Fatalf("networkCommands: %v", err)
	}
	flat := flatten(cmds)
	for _, want := range []string{
		"ip link del g7x-abc12",
		"ip link add g7x-abc12 type gre remote 203.0.113.2 local 203.0.113.1 ttl 64",
		"ip link set dev g7x-abc12 mtu 1400",
		"ip link set dev g7x-abc12 up",
		"ip addr replace 10.77.0.1/32 dev g7x-abc12",
		"ip route replace 10.77.0.2/32 dev g7x-abc12",
	} {
		if !strings.Contains(flat, want) {
			t.Fatalf("missing command %q in:\n%s", want, flat)
		}
	}
}

func TestNetworkCommandsVXLANStripsPort(t *testing.T) {
	n := model.NetworkSpec{
		ID: "vx901", Kind: model.NetworkVXLAN,
		SelfAddress: "10.88.0.1/32", PeerAddress: "10.88.0.2",
		PeerEndpoint: "198.51.100.7:7443", VNI: 4242,
	}
	cmds, err := networkCommands(n, netIfName(n.ID))
	if err != nil {
		t.Fatalf("networkCommands: %v", err)
	}
	flat := flatten(cmds)
	if !strings.Contains(flat, "ip link add g7x-vx901 type vxlan id 4242 remote 198.51.100.7 dstport 4789") {
		t.Fatalf("bad vxlan command:\n%s", flat)
	}
	if !strings.Contains(flat, "ip addr replace 10.88.0.1/32 dev g7x-vx901") {
		t.Fatalf("address was not normalised:\n%s", flat)
	}
}

func TestNetworkCommandsRejectsBadSpec(t *testing.T) {
	if _, err := networkCommands(model.NetworkSpec{ID: "x", Kind: model.NetworkGRE}, "g7x-x"); err == nil {
		t.Fatalf("missing address must fail")
	}
	if _, err := networkCommands(model.NetworkSpec{ID: "x", Kind: "ppp", SelfAddress: "10.0.0.1", PeerEndpoint: "10.0.0.2"}, "g7x-x"); err == nil {
		t.Fatalf("unknown kind must fail")
	}
}

func TestNetIfNameLength(t *testing.T) {
	if got := len(netIfName("abcdefghijklmnop")); got > 15 {
		t.Fatalf("interface name %d chars is too long", got)
	}
}

func flatten(cmds [][]string) string {
	var b strings.Builder
	for _, c := range cmds {
		b.WriteString(strings.Join(c, " "))
		b.WriteString("\n")
	}
	return b.String()
}
