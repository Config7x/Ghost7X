package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"ghost7x/internal/model"
)

// netIfName is the kernel interface name for a private link: "g7x-" plus the
// network's short ID, always inside the 15-character limit.
func netIfName(id string) string {
	name := "g7x-" + id
	if len(name) > 15 {
		name = name[:15]
	}
	return name
}

// networkCommands returns the exact `ip` command lines that create one side of
// a private link. It is pure so it can be tested without kernel modules.
// The first command is always the cleanup so re-applying is idempotent.
func networkCommands(n model.NetworkSpec, iface string) ([][]string, error) {
	self := strings.TrimSpace(n.SelfAddress)
	peer := strings.TrimSpace(n.PeerEndpoint)
	if self == "" || peer == "" {
		return nil, fmt.Errorf("network %s needs a self address and a peer endpoint", n.ID)
	}
	self = strings.TrimSuffix(self, "/32")
	peer = strings.TrimSuffix(peer, "/24")
	peerIP := peer
	if i := strings.LastIndex(peer, ":"); i > 0 && strings.Count(peer, ":") == 1 {
		peerIP = peer[:i]
	}
	cmds := [][]string{{"ip", "link", "del", iface}}
	switch n.Kind {
	case model.NetworkGRE:
		add := []string{"ip", "link", "add", iface, "type", "gre", "remote", peerIP}
		if local := strings.TrimSpace(n.SelfEndpoint); local != "" {
			add = append(add, "local", local)
		}
		add = append(add, "ttl", "64")
		cmds = append(cmds, add)
	case model.NetworkVXLAN:
		vni := n.VNI
		if vni == 0 {
			vni = 100
		}
		cmds = append(cmds, []string{"ip", "link", "add", iface, "type", "vxlan",
			"id", strconv.Itoa(vni), "remote", peerIP, "dstport", "4789"})
	default:
		return nil, fmt.Errorf("unknown network kind %q", n.Kind)
	}
	mtu := n.MTU
	if mtu <= 0 {
		mtu = 1400
	}
	cmds = append(cmds,
		[]string{"ip", "link", "set", "dev", iface, "mtu", strconv.Itoa(mtu)},
		[]string{"ip", "link", "set", "dev", iface, "up"},
		[]string{"ip", "addr", "replace", self + "/32", "dev", iface},
	)
	if peerAddr := strings.TrimSpace(n.PeerAddress); peerAddr != "" {
		cmds = append(cmds, []string{"ip", "route", "replace", peerAddr + "/32", "dev", iface})
	}
	return cmds, nil
}

func teardownCommands(iface string) [][]string {
	return [][]string{{"ip", "link", "del", iface}}
}

// netState tracks one applied link so repeated syncs do not rebuild it.
type netState struct {
	hash   string
	status model.NetworkStatus
}

// networkApplier owns the private links on this agent.
type networkApplier struct {
	mu    sync.Mutex
	state map[string]netState
}

// Apply reconciles the links of this host with the desired specs.
func (m *Manager) ApplyNetworks(ctx context.Context, specs []model.NetworkSpec) {
	m.nets.mu.Lock()
	defer m.nets.mu.Unlock()
	if m.nets.state == nil {
		m.nets.state = map[string]netState{}
	}
	desired := map[string]bool{}
	for _, s := range specs {
		if !s.Enabled {
			continue
		}
		desired[s.ID] = true
		hash := fmt.Sprintf("%s|%s|%s|%s|%s|%d|%d", s.Kind, s.SelfAddress, s.PeerAddress,
			s.SelfEndpoint, s.PeerEndpoint, s.VNI, s.MTU)
		if old, ok := m.nets.state[s.ID]; ok && old.hash == hash && old.status.State == "up" {
			continue
		}
		iface := netIfName(s.ID)
		cmds, err := networkCommands(s, iface)
		if err != nil {
			m.nets.state[s.ID] = netState{hash: hash, status: model.NetworkStatus{ID: s.ID, State: "error", Error: err.Error()}}
			m.logf("network %s: %v", s.Name, err)
			continue
		}
		if err := runIPCommands(ctx, cmds); err != nil {
			m.nets.state[s.ID] = netState{hash: hash, status: model.NetworkStatus{ID: s.ID, State: "error", Error: err.Error()}}
			m.logf("network %s: %v", s.Name, err)
			continue
		}
		m.nets.state[s.ID] = netState{hash: hash, status: model.NetworkStatus{ID: s.ID, State: "up"}}
		m.logf("network %s (%s) is up", s.Name, s.Kind)
	}
	for id := range m.nets.state {
		if desired[id] {
			continue
		}
		if err := runIPCommands(ctx, teardownCommands(netIfName(id))); err != nil {
			m.logf("network %s teardown: %v", id, err)
		}
		delete(m.nets.state, id)
	}
	// Persist the last specs on disk so a restarted agent can bring its
	// links up BEFORE the first panel sync — otherwise a panel reachable
	// only via GRE can never be reached to learn about the GRE link.
	m.persistNetworks(specs)
}

// networksFile is where the last applied link specs are kept.
func (m *Manager) networksFile() string {
	return filepath.Join(m.stateDir, "networks.json")
}

// persistNetworks saves the desired link specs (best effort).
func (m *Manager) persistNetworks(specs []model.NetworkSpec) {
	if m.stateDir == "" {
		return
	}
	raw, err := json.Marshal(specs)
	if err != nil {
		return
	}
	_ = os.WriteFile(m.networksFile(), raw, 0o600)
}

// loadPersistedNetworks reads the last saved link specs, if any.
func (m *Manager) loadPersistedNetworks() ([]model.NetworkSpec, error) {
	raw, err := os.ReadFile(m.networksFile())
	if err != nil {
		return nil, err
	}
	var specs []model.NetworkSpec
	if err := json.Unmarshal(raw, &specs); err != nil {
		return nil, err
	}
	return specs, nil
}

// ApplyPersistedNetworks brings up the links saved by an earlier run, before
// the first panel sync. A panel reachable only through one of those links
// depends on this; failures are logged, never fatal.
func (m *Manager) ApplyPersistedNetworks(ctx context.Context) {
	specs, err := m.loadPersistedNetworks()
	if err != nil || len(specs) == 0 {
		return
	}
	m.logf("applying %d persisted networks before first sync", len(specs))
	m.ApplyNetworks(ctx, specs)
}

// NetworkStatuses returns what this agent knows about its links.
func (m *Manager) NetworkStatuses() []model.NetworkStatus {
	m.nets.mu.Lock()
	defer m.nets.mu.Unlock()
	out := make([]model.NetworkStatus, 0, len(m.nets.state))
	for _, st := range m.nets.state {
		out = append(out, st.status)
	}
	return out
}

// runIPCommands runs the cleanup then the create chain; cleanup failures are
// expected when the link does not exist yet.
func runIPCommands(ctx context.Context, cmds [][]string) error {
	for i, args := range cmds {
		out, err := exec.CommandContext(ctx, args[0], args[1:]...).CombinedOutput()
		if err != nil {
			if i == 0 {
				continue // deleting a link that does not exist is normal
			}
			return fmt.Errorf("%s: %s", strings.Join(args, " "), strings.TrimSpace(string(out)))
		}
	}
	return nil
}
