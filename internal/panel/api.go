package panel

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"ghost7x/internal/model"
)

func idFrom(r *http.Request) string { return r.PathValue("id") }

// ---- servers ------------------------------------------------------------

func (a *App) handleServers(w http.ResponseWriter, r *http.Request) {
	list, err := a.store.ListServers()
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, list)
}

type createServerReq struct {
	Name          string          `json:"name"`
	Role          string          `json:"role"`
	Address       string          `json:"address"`
	AgentPort     int             `json:"agent_port"`
	LinkTransport model.Transport `json:"link_transport"`
	Reverse       bool            `json:"reverse"`
	Notes         string          `json:"notes"`
}

func (a *App) handleCreateServer(w http.ResponseWriter, r *http.Request) {
	var req createServerReq
	if err := readJSON(r, &req); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" || req.Address == "" {
		writeErr(w, 400, "name and address are required")
		return
	}
	if req.Role != "entry" && req.Role != "exit" && req.Role != "both" {
		req.Role = "both"
	}
	if req.AgentPort == 0 {
		req.AgentPort = 8080
	}
	srv := model.Server{
		Name: req.Name, Role: req.Role, Address: req.Address, AgentPort: req.AgentPort,
		LinkTransport: req.LinkTransport, Reverse: req.Reverse, Notes: req.Notes,
	}
	secret, err := a.store.CreateServer(srv)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	saved, _ := a.store.ListServers()
	var created model.Server
	for _, s := range saved {
		if s.Name == req.Name && s.Address == req.Address {
			created = s
		}
	}
	token, err := a.store.CreateEnrollment(created.ID, 30*time.Minute)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	a.store.AddEvent(model.Event{Kind: "server", Level: "info", Subject: created.ID, Message: "server " + created.Name + " added"})
	a.hub.Bump()
	writeJSON(w, 201, map[string]any{
		"server":     created,
		"secret":     secret, // shown once, so an operator can install by hand
		"token":      token,
		"install":    a.installCommand(r, token),
		"expires_in": "30m",
	})
}

// panelURL guesses the public address of the panel for install commands.
func (a *App) panelURL(r *http.Request) string {
	if v := a.store.Setting("panel_url"); v != "" {
		return strings.TrimRight(v, "/")
	}
	scheme := "http"
	if a.secureCookie() {
		scheme = "https"
	}
	if p := r.Header.Get("X-Forwarded-Proto"); p == "https" {
		scheme = "https"
	}
	return scheme + "://" + r.Host
}

func (a *App) installCommand(r *http.Request, token string) string {
	base := a.panelURL(r)
	return fmt.Sprintf("curl -fsSL %s/install.sh | sudo bash -s -- --panel %s --token %s", base, base, token)
}

func (a *App) handleUpdateServer(w http.ResponseWriter, r *http.Request) {
	srv, err := a.store.GetServer(idFrom(r))
	if err != nil {
		writeErr(w, 404, "server not found")
		return
	}
	var req createServerReq
	if err := readJSON(r, &req); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	if strings.TrimSpace(req.Name) != "" {
		srv.Name = strings.TrimSpace(req.Name)
	}
	if req.Role == "entry" || req.Role == "exit" || req.Role == "both" {
		srv.Role = req.Role
	}
	if req.Address != "" {
		srv.Address = req.Address
	}
	if req.AgentPort != 0 {
		srv.AgentPort = req.AgentPort
	}
	if req.LinkTransport != "" {
		srv.LinkTransport = model.Transport(req.LinkTransport)
	}
	srv.Reverse = req.Reverse
	if !srv.Reverse {
		_ = a.store.ClearReverseKey(srv.ID)
	}
	srv.Notes = req.Notes
	if err := a.store.UpdateServer(*srv); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	a.store.AddEvent(model.Event{Kind: "server", Level: "info", Subject: srv.ID, Message: "server " + srv.Name + " updated"})
	a.hub.Bump()
	writeJSON(w, 200, srv)
}

func (a *App) handleDeleteServer(w http.ResponseWriter, r *http.Request) {
	id := idFrom(r)
	srv, err := a.store.GetServer(id)
	if err != nil {
		writeErr(w, 404, "server not found")
		return
	}
	if err := a.store.DeleteServer(id); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	a.store.AddEvent(model.Event{Kind: "server", Level: "warn", Subject: id, Message: "server " + srv.Name + " deleted with its tunnels"})
	a.hub.Bump()
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (a *App) handleEnrollCommand(w http.ResponseWriter, r *http.Request) {
	srv, err := a.store.GetServer(idFrom(r))
	if err != nil {
		writeErr(w, 404, "server not found")
		return
	}
	token, err := a.store.CreateEnrollment(srv.ID, 30*time.Minute)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{
		"token":   token,
		"install": a.installCommand(r, token),
		"expires": "30m",
	})
}

func (a *App) handleRotateSecret(w http.ResponseWriter, r *http.Request) {
	srv, err := a.store.GetServer(idFrom(r))
	if err != nil {
		writeErr(w, 404, "server not found")
		return
	}
	if _, err := a.store.RotateServerSecret(srv.ID); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	token, _ := a.store.CreateEnrollment(srv.ID, 30*time.Minute)
	a.store.AddEvent(model.Event{Kind: "auth", Level: "warn", Subject: srv.ID, Message: "agent secret rotated for " + srv.Name})
	writeJSON(w, 200, map[string]any{
		"install": a.installCommand(r, token),
		"note":    "reinstall the agent on the server to pick up the new secret",
	})
}

// handleSetReverse turns the reverse agent link on or off for one server. The
// panel then dials the agent instead of waiting for it to poll.
func (a *App) handleSetReverse(w http.ResponseWriter, r *http.Request) {
	srv, err := a.store.GetServer(idFrom(r))
	if err != nil {
		writeErr(w, 404, "server not found")
		return
	}
	var req struct {
		Enabled bool `json:"enabled"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	srv.Reverse = req.Enabled
	if err := a.store.UpdateServer(*srv); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	if !req.Enabled {
		_ = a.store.ClearReverseKey(srv.ID)
	}
	a.store.AddEvent(model.Event{Kind: "server", Level: "info", Subject: srv.ID,
		Message: "reverse agent " + map[bool]string{true: "enabled", false: "disabled"}[req.Enabled] + ": " + srv.Name})
	writeJSON(w, 200, map[string]any{"ok": true, "reverse": srv.Reverse})
}

// handleReconnect turns an offline server into the same server again: same
// name, tunnels and links, the old agent key revoked, a fresh enrollment token,
// and optionally a new name, address, port or link transport.
func (a *App) handleReconnect(w http.ResponseWriter, r *http.Request) {
	srv, err := a.store.GetServer(idFrom(r))
	if err != nil {
		writeErr(w, 404, "server not found")
		return
	}
	var req struct {
		Name          string `json:"name"`
		Address       string `json:"address"`
		AgentPort     int    `json:"agent_port"`
		LinkTransport string `json:"link_transport"`
	}
	_ = json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req)
	if req.Name != "" {
		srv.Name = strings.TrimSpace(req.Name)
	}
	if req.Address != "" {
		srv.Address = strings.TrimSpace(req.Address)
	}
	if req.AgentPort > 0 && req.AgentPort < 65536 {
		srv.AgentPort = req.AgentPort
	}
	if req.LinkTransport != "" {
		srv.LinkTransport = model.Transport(req.LinkTransport)
	}
	if err := a.store.UpdateServer(*srv); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	if _, err := a.store.ReplaceServerSecret(srv.ID); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	token, err := a.store.CreateEnrollment(srv.ID, 30*time.Minute)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	a.store.AddEvent(model.Event{Kind: "auth", Level: "warn", Subject: srv.ID, Message: "server reconnected, old agent key revoked: " + srv.Name})
	writeJSON(w, 200, map[string]any{
		"token":   token,
		"install": a.installCommand(r, token),
		"expires": "30m",
		"server":  srv,
	})
}

// ---- networks -----------------------------------------------------------

type networkReq struct {
	Name      string `json:"name"`
	Kind      string `json:"kind"`
	A         string `json:"a"`
	B         string `json:"b"`
	AAddress  string `json:"a_address"`
	BAddress  string `json:"b_address"`
	AEndpoint string `json:"a_endpoint"`
	BEndpoint string `json:"b_endpoint"`
	VNI       int    `json:"vni"`
	MTU       int    `json:"mtu"`
	Enabled   *bool  `json:"enabled"`
}

func (a *App) handleListNetworks(w http.ResponseWriter, r *http.Request) {
	list, err := a.store.ListNetworks()
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, list)
}

// validateNetwork checks the fields the agent's `ip` commands depend on.
func validateNetwork(n *model.Network) error {
	n.Name = strings.TrimSpace(n.Name)
	if n.Name == "" || len(n.Name) > 48 {
		return fmt.Errorf("name must be 1..48 characters")
	}
	if n.Kind != model.NetworkGRE && n.Kind != model.NetworkVXLAN {
		return fmt.Errorf("kind must be gre or vxlan")
	}
	if n.A == "" || n.B == "" || n.A == n.B {
		return fmt.Errorf("pick two different servers")
	}
	for label, addr := range map[string]string{"a_address": n.AAddress, "b_address": n.BAddress} {
		if ip := net.ParseIP(strings.TrimSuffix(addr, "/32")); ip == nil || ip.To4() == nil {
			return fmt.Errorf("%s must be an IPv4 address", label)
		}
	}
	for label, ep := range map[string]string{"a_endpoint": n.AEndpoint, "b_endpoint": n.BEndpoint} {
		if ep != "" && net.ParseIP(ep) == nil {
			return fmt.Errorf("%s must be an IP address", label)
		}
	}
	if n.Kind == model.NetworkVXLAN && (n.VNI < 1 || n.VNI > 16777215) {
		return fmt.Errorf("vxlan needs a VNI between 1 and 16777215")
	}
	if n.MTU == 0 {
		n.MTU = 1400
	}
	if n.MTU < 576 || n.MTU > 9000 {
		return fmt.Errorf("mtu must be 576..9000")
	}
	return nil
}

func (a *App) fillNetEndpoints(n *model.Network) {
	servers, _ := a.store.ListServers()
	byID := map[string]model.Server{}
	for _, s := range servers {
		byID[s.ID] = s
	}
	if n.AEndpoint == "" {
		n.AEndpoint = hostOf(byID[n.A].Address)
	}
	if n.BEndpoint == "" {
		n.BEndpoint = hostOf(byID[n.B].Address)
	}
}

func (a *App) handleCreateNetwork(w http.ResponseWriter, r *http.Request) {
	var req networkReq
	if err := readJSON(r, &req); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	n := model.Network{
		ID: RandomID(5), Name: req.Name, Kind: model.NetworkKind(req.Kind),
		A: req.A, B: req.B, AAddress: req.AAddress, BAddress: req.BAddress,
		AEndpoint: req.AEndpoint, BEndpoint: req.BEndpoint, VNI: req.VNI, MTU: req.MTU,
		Enabled: req.Enabled == nil || *req.Enabled,
	}
	if err := validateNetwork(&n); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	a.fillNetEndpoints(&n)
	if err := a.store.CreateNetwork(n); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	a.store.AddEvent(model.Event{Kind: "network", Level: "info", Subject: n.ID, Message: "network created: " + n.Name})
	a.hub.Bump()
	writeJSON(w, 201, n)
}

func (a *App) handleUpdateNetwork(w http.ResponseWriter, r *http.Request) {
	old, err := a.store.GetNetwork(idFrom(r))
	if err != nil {
		writeErr(w, 404, "network not found")
		return
	}
	var req networkReq
	if err := readJSON(r, &req); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	n := *old
	if req.Name != "" {
		n.Name = req.Name
	}
	if req.Kind != "" {
		n.Kind = model.NetworkKind(req.Kind)
	}
	if req.A != "" {
		n.A = req.A
	}
	if req.B != "" {
		n.B = req.B
	}
	if req.AAddress != "" {
		n.AAddress = req.AAddress
	}
	if req.BAddress != "" {
		n.BAddress = req.BAddress
	}
	n.AEndpoint, n.BEndpoint = req.AEndpoint, req.BEndpoint
	if req.VNI != 0 {
		n.VNI = req.VNI
	}
	if req.MTU != 0 {
		n.MTU = req.MTU
	}
	if req.Enabled != nil {
		n.Enabled = *req.Enabled
	}
	if err := validateNetwork(&n); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	a.fillNetEndpoints(&n)
	if err := a.store.UpdateNetwork(n); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	a.hub.Bump()
	writeJSON(w, 200, n)
}

func (a *App) handleToggleNetwork(w http.ResponseWriter, r *http.Request) {
	n, err := a.store.GetNetwork(idFrom(r))
	if err != nil {
		writeErr(w, 404, "network not found")
		return
	}
	if err := a.store.SetNetworkEnabled(n.ID, !n.Enabled); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	a.store.AddEvent(model.Event{Kind: "network", Level: "info", Subject: n.ID,
		Message: fmt.Sprintf("network %s %s", n.Name, map[bool]string{true: "disabled", false: "enabled"}[n.Enabled])})
	a.hub.Bump()
	writeJSON(w, 200, map[string]any{"id": n.ID, "enabled": !n.Enabled})
}

func (a *App) handleDeleteNetwork(w http.ResponseWriter, r *http.Request) {
	n, err := a.store.GetNetwork(idFrom(r))
	if err != nil {
		writeErr(w, 404, "network not found")
		return
	}
	// A link an agent is reached through must not be deleted out from
	// under it: refuse with a clear error naming the server.
	if srvName, inUse := a.store.NetworkInUseByServer(*n); inUse {
		writeJSON(w, 409, map[string]any{
			"error":  "network is in use",
			"detail": "server " + srvName + " is reached through this link; move the server to another address first",
		})
		return
	}
	if err := a.store.DeleteNetwork(n.ID); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	a.store.AddEvent(model.Event{Kind: "network", Level: "info", Subject: n.ID, Message: "network deleted: " + n.Name})
	a.hub.Bump()
	writeJSON(w, 200, map[string]any{"deleted": n.ID})
}

// ---- tunnels ------------------------------------------------------------

func (a *App) handleLinktest(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ServerID  string `json:"server_id"`
		Host      string `json:"host"`
		Port      int    `json:"port"`
		Count     int    `json:"count"`
		Transport string `json:"transport"`
	}
	if err := readJSON(r, &req); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	srv, err := a.store.GetServer(req.ServerID)
	if err != nil {
		writeErr(w, 404, "server not found")
		return
	}
	if !srv.Online {
		writeErr(w, 409, "server is offline")
		return
	}
	if strings.TrimSpace(req.Host) == "" {
		writeErr(w, 400, "host is required")
		return
	}
	if req.Transport != "" && !model.Transport(req.Transport).IsImplemented() {
		writeErr(w, 400, "unknown transport: "+req.Transport)
		return
	}
	if req.Count <= 0 {
		req.Count = 10
	}
	if req.Count > 30 {
		req.Count = 30
	}
	// The measurement itself stays a TCP/ICMP path probe (see linktest.Run):
	// no carrier is established for the requested transport. The transport
	// is recorded on the command so the UI can label one run per transport
	// and compare each run's recommendation with the transport asked for.
	id, err := a.store.EnqueueCommand(srv.ID, "linktest", map[string]any{
		"host": req.Host, "port": req.Port, "count": req.Count, "transport": req.Transport,
	})
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	// A queued command is a config change for the agent: wake its long
	// poll at once (heartbeats alone no longer bump the revision).
	a.hub.Bump()
	writeJSON(w, 202, map[string]any{"command": id})
}

func (a *App) handleTunnels(w http.ResponseWriter, r *http.Request) {
	st := a.buildState()
	writeJSON(w, 200, st.Tunnels)
}

func (a *App) handleTunnel(w http.ResponseWriter, r *http.Request) {
	t, err := a.store.GetTunnel(idFrom(r))
	if err != nil {
		writeErr(w, 404, "tunnel not found")
		return
	}
	st := a.buildState()
	for _, v := range st.Tunnels {
		if v.ID == t.ID {
			writeJSON(w, 200, v)
			return
		}
	}
	writeJSON(w, 200, tunnelView{Tunnel: *t})
}

// tunnelConflicts checks ports on both servers so two tunnels cannot fight
// over one listening port.
func (a *App) tunnelConflicts(t model.Tunnel) []string {
	var problems []string
	all, _ := a.store.ListTunnels()
	for _, other := range all {
		if other.ID == t.ID {
			continue
		}
		listener := t.CarrierListenerSide()
		otherListener := other.CarrierListenerSide()
		if listener == otherListener && other.CarrierPort == t.CarrierPort {
			problems = append(problems, fmt.Sprintf("carrier port %d is already used by tunnel %q on the same server", t.CarrierPort, other.Name))
		}
		if t.Entry != other.Entry {
			continue
		}
		used := map[int]string{}
		for _, f := range other.Forwards {
			used[f.ListenPort] = other.Name
		}
		for _, f := range t.Forwards {
			if name, ok := used[f.ListenPort]; ok && !(t.SmartGroup != "" && t.SmartGroup == other.SmartGroup) {
				problems = append(problems, fmt.Sprintf("entry port %d is already used by tunnel %q (use a Smart group to share ports)", f.ListenPort, name))
			}
		}
	}
	return problems
}

// assignCarrierPort picks a free port when the operator left it at zero.
func (a *App) assignCarrierPort(t *model.Tunnel) {
	if t.CarrierPort > 0 {
		return
	}
	used := map[int]bool{}
	all, _ := a.store.ListTunnels()
	for _, o := range all {
		used[o.CarrierPort] = true
	}
	for i := 0; i < 200; i++ {
		p := 20000 + int(time.Now().UnixNano()/1e6+int64(i*7919))%30000
		if !used[p] {
			t.CarrierPort = p
			return
		}
	}
	t.CarrierPort = 20000
}

// applyTunnelDefaults fills operator-level defaults into a tunnel draft:
// the WSS decoy host for wss transports and the global MSS clamp.
func (a *App) applyTunnelDefaults(t *model.Tunnel) {
	if (t.Transport == model.TransportWSS || t.Transport == model.TransportWSSMux) &&
		strings.TrimSpace(t.Options.WSHost) == "" {
		if decoy := strings.TrimSpace(a.store.Setting("wss_decoy_host")); decoy != "" {
			t.Options.WSHost = decoy
		}
	}
	if gm := a.globalMSS(); gm > 0 {
		if t.Options.MSS == 0 {
			t.Options.MSS = gm
		} else if t.Options.MSS > gm {
			t.Options.MSS = gm
		}
	}
}

func (a *App) handleCreateTunnel(w http.ResponseWriter, r *http.Request) {
	var t model.Tunnel
	if err := readJSON(r, &t); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	if t.Name == "" {
		writeErr(w, 400, "name is required")
		return
	}
	if t.Entry == "" || t.Exit == "" || t.Entry == t.Exit {
		writeErr(w, 400, "a tunnel needs two different servers")
		return
	}
	if _, err := a.store.GetServer(t.Entry); err != nil {
		writeErr(w, 400, "entry server not found")
		return
	}
	if _, err := a.store.GetServer(t.Exit); err != nil {
		writeErr(w, 400, "exit server not found")
		return
	}
	a.assignCarrierPort(&t)
	if t.Transport == "" {
		t.Transport = model.TransportTCPMux
	}
	t.Fallbacks = a.fallbackChain(t.Transport, t.Fallbacks)
	a.applyTunnelDefaults(&t)
	expanded, err := model.ExpandForwards(t.Forwards)
	if err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	t.Forwards = expanded
	problems := t.Validate()
	problems = append(problems, a.tunnelConflicts(t)...)
	if len(problems) > 0 {
		writeJSON(w, 400, map[string]any{"error": "tunnel has problems", "problems": problems})
		return
	}
	t.Enabled = true
	if err := a.store.CreateTunnel(t); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	saved, _ := a.store.ListTunnels()
	var created model.Tunnel
	for _, x := range saved {
		if x.Name == t.Name {
			created = x
		}
	}
	a.store.AddEvent(model.Event{Kind: "tunnel", Level: "info", Subject: created.ID, Message: "tunnel " + created.Name + " created", Detail: string(created.Transport)})
	a.hub.Bump()
	writeJSON(w, 201, created)
}

// fallbackChain offers a sensible automatic fallback when the operator did not
// choose one, and never includes the primary twice.
func (a *App) fallbackChain(primary model.Transport, given []model.Transport) []model.Transport {
	var chain []model.Transport
	seen := map[model.Transport]bool{primary: true}
	for _, f := range given {
		if !seen[f] && f.IsImplemented() {
			chain = append(chain, f)
			seen[f] = true
		}
	}
	if chain != nil {
		return chain
	}
	for _, f := range []model.Transport{model.TransportTCPMux, model.TransportWSSMux, model.TransportQUIC, model.TransportKCP} {
		if !seen[f] {
			chain = append(chain, f)
		}
	}
	return chain
}

func (a *App) handleUpdateTunnel(w http.ResponseWriter, r *http.Request) {
	old, err := a.store.GetTunnel(idFrom(r))
	if err != nil {
		writeErr(w, 404, "tunnel not found")
		return
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	var keys map[string]json.RawMessage
	if err := json.Unmarshal(raw, &keys); err != nil {
		writeErr(w, 400, "bad request body: "+err.Error())
		return
	}
	// Rename-only: a PUT that changes just the name restarts nothing.
	// The agents get the new name on their next sync and, because the name
	// is excluded from the agent's config fingerprint, keep the carrier up.
	if len(keys) == 1 {
		if nameRaw, ok := keys["name"]; ok {
			var name string
			if err := json.Unmarshal(nameRaw, &name); err != nil {
				writeErr(w, 400, "name must be a string")
				return
			}
			name = strings.TrimSpace(name)
			if name == "" {
				writeErr(w, 400, "name is required")
				return
			}
			if err := a.store.RenameTunnel(old.ID, name); err != nil {
				writeErr(w, 500, err.Error())
				return
			}
			a.store.AddEvent(model.Event{Kind: "tunnel", Level: "info", Subject: old.ID, Message: "tunnel renamed to " + name})
			a.hub.Bump()
			updated, _ := a.store.GetTunnel(old.ID)
			writeJSON(w, 200, updated)
			return
		}
	}
	var t model.Tunnel
	if err := json.Unmarshal(raw, &t); err != nil {
		writeErr(w, 400, "bad request body: "+err.Error())
		return
	}
	t.ID = old.ID
	t.Token = old.Token
	if t.CarrierPort == 0 {
		t.CarrierPort = old.CarrierPort
	}
	if t.EntryListen == "" {
		t.EntryListen = old.EntryListen
	}
	if t.Order == 0 {
		t.Order = old.Order
	}
	// Moving a tunnel to other servers: both must exist and differ.
	// A move restarts the tunnel on its new sides.
	moved := t.Entry != old.Entry || t.Exit != old.Exit
	if moved {
		if _, err := a.store.GetServer(t.Entry); err != nil {
			writeErr(w, 400, "entry server not found")
			return
		}
		if _, err := a.store.GetServer(t.Exit); err != nil {
			writeErr(w, 400, "exit server not found")
			return
		}
		if t.Entry == t.Exit {
			writeErr(w, 400, "a tunnel needs two different servers")
			return
		}
	}
	a.applyTunnelDefaults(&t)
	expanded, err := model.ExpandForwards(t.Forwards)
	if err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	t.Forwards = expanded
	problems := t.Validate()
	problems = append(problems, a.tunnelConflicts(t)...)
	if len(problems) > 0 {
		writeJSON(w, 400, map[string]any{"error": "tunnel has problems", "problems": problems})
		return
	}
	if err := a.store.UpdateTunnel(t); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	if moved {
		for _, srv := range []string{t.Entry, t.Exit} {
			_, _ = a.store.EnqueueCommand(srv, "restart_tunnel", map[string]string{"tunnel_id": t.ID})
		}
		a.store.AddEvent(model.Event{Kind: "tunnel", Level: "warn", Subject: t.ID, Message: "tunnel " + t.Name + " moved to new servers and restarted"})
	} else {
		a.store.AddEvent(model.Event{Kind: "tunnel", Level: "info", Subject: t.ID, Message: "tunnel " + t.Name + " updated"})
	}
	a.hub.Bump()
	writeJSON(w, 200, t)
}

// handleTunnelsOrder applies a full manual ordering: {"ids":[...]} must list
// every tunnel exactly once. GET /api/tunnels already returns ord order.
func (a *App) handleTunnelsOrder(w http.ResponseWriter, r *http.Request) {
	var body struct {
		IDs []string `json:"ids"`
	}
	if err := readJSON(r, &body); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	if err := a.store.ReorderTunnels(body.IDs); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	a.store.AddEvent(model.Event{Kind: "tunnel", Level: "info", Message: "tunnel order changed"})
	a.hub.Bump()
	st := a.buildState()
	writeJSON(w, 200, st.Tunnels)
}

func (a *App) handleDeleteTunnel(w http.ResponseWriter, r *http.Request) {
	id := idFrom(r)
	if err := a.store.DeleteTunnel(id); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	a.store.AddEvent(model.Event{Kind: "tunnel", Level: "warn", Subject: id, Message: "tunnel deleted"})
	a.hub.Bump()
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (a *App) handleToggleTunnel(w http.ResponseWriter, r *http.Request) {
	t, err := a.store.GetTunnel(idFrom(r))
	if err != nil {
		writeErr(w, 404, "tunnel not found")
		return
	}
	var body struct {
		Enabled *bool `json:"enabled"`
	}
	if err := readJSON(r, &body); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	want := !t.Enabled
	if body.Enabled != nil {
		want = *body.Enabled
	}
	if err := a.store.SetTunnelEnabled(t.ID, want); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	msg := "disabled"
	if want {
		msg = "enabled"
	}
	a.store.AddEvent(model.Event{Kind: "tunnel", Level: "info", Subject: t.ID, Message: "tunnel " + t.Name + " " + msg})
	a.hub.Bump()
	writeJSON(w, 200, map[string]bool{"enabled": want})
}

func (a *App) handleRestartTunnel(w http.ResponseWriter, r *http.Request) {
	t, err := a.store.GetTunnel(idFrom(r))
	if err != nil {
		writeErr(w, 404, "tunnel not found")
		return
	}
	var ids []string
	for _, srv := range []string{t.Entry, t.Exit} {
		id, err := a.store.EnqueueCommand(srv, "restart_tunnel", map[string]string{"tunnel_id": t.ID})
		if err == nil {
			ids = append(ids, id)
		}
	}
	a.store.AddEvent(model.Event{Kind: "tunnel", Level: "warn", Subject: t.ID, Message: "manual restart requested for " + t.Name})
	a.hub.Bump()
	writeJSON(w, 200, map[string]any{"commands": ids})
}

// handleSpeedtest queues a throughput test on the tunnel's entry agent. The
// test streams through the live carrier to the exit sink, so it measures the
// tunnel itself and not the panel link.
func (a *App) handleSpeedtest(w http.ResponseWriter, r *http.Request) {
	t, err := a.store.GetTunnel(idFrom(r))
	if err != nil {
		writeErr(w, 404, "tunnel not found")
		return
	}
	if v := a.store.Setting("speedtest_enabled"); v == "0" || v == "false" {
		writeErr(w, 403, "speed test is disabled in settings")
		return
	}
	srv, err := a.store.GetServer(t.Entry)
	if err != nil || !srv.Online {
		writeErr(w, 409, "entry server is offline")
		return
	}
	var req struct {
		Streams int `json:"streams"`
		Seconds int `json:"seconds"`
	}
	_ = readJSON(r, &req)
	if req.Streams <= 0 {
		req.Streams = 4
	}
	if req.Seconds <= 0 {
		req.Seconds = 10
	}
	if req.Streams > 16 {
		req.Streams = 16
	}
	if req.Seconds > 30 {
		req.Seconds = 30
	}
	id, err := a.store.EnqueueCommand(t.Entry, "speedtest", map[string]any{
		"tunnel_id": t.ID, "streams": req.Streams, "seconds": req.Seconds,
	})
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	// A queued command is a config change for the agent: wake its long
	// poll at once (heartbeats alone no longer bump the revision).
	a.hub.Bump()
	a.store.AddEvent(model.Event{Kind: "tunnel", Level: "info", Subject: t.ID,
		Message: fmt.Sprintf("speed test started (%d streams, %ds)", req.Streams, req.Seconds)})
	writeJSON(w, 202, map[string]any{"command": id})
}

func (a *App) handleTunnelLogs(w http.ResponseWriter, r *http.Request) {
	id := idFrom(r)
	lines := a.hub.TunnelLogs(id)
	writeJSON(w, 200, lines)
}

// handleServerLogs returns the panel-side log lines for one server: panel
// events about it plus the agent-reported tunnel log lines of its tunnels.
// Agents do not report server-level log lines yet, so there is no agent
// system log here — only what the panel itself recorded. Nothing is faked.
func (a *App) handleServerLogs(w http.ResponseWriter, r *http.Request) {
	id := idFrom(r)
	srv, err := a.store.GetServer(id)
	if err != nil {
		writeErr(w, 404, "server not found")
		return
	}
	events, _ := a.store.ListEvents(300, "", id)
	var lines []LogLine
	for _, ev := range events {
		lines = append(lines, LogLine{At: ev.At, Level: ev.Level, Source: "panel", Message: ev.Message})
	}
	tunnels, _ := a.store.ListTunnels()
	for _, t := range tunnels {
		if t.Entry != id && t.Exit != id {
			continue
		}
		for _, l := range a.hub.TunnelLogs(t.ID) {
			lines = append(lines, LogLine{At: l.At, Level: l.Level, Source: "tunnel " + t.Name, Message: l.Message})
		}
	}
	sort.Slice(lines, func(i, j int) bool { return lines[i].At.Before(lines[j].At) })
	if len(lines) > 300 {
		lines = lines[len(lines)-300:]
	}
	if lines == nil {
		lines = []LogLine{}
	}
	_ = srv
	writeJSON(w, 200, lines)
}

// ---- preflight ----------------------------------------------------------

// handlePreflight checks a tunnel draft before it is created: both agents
// online, ports free, transport implemented. The wizard uses it to warn the
// operator and, when a create fails afterwards, the panel deletes nothing
// because nothing was written yet (the rollback the spec asks for).
func (a *App) handlePreflight(w http.ResponseWriter, r *http.Request) {
	var t model.Tunnel
	if err := readJSON(r, &t); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	if expanded, err := model.ExpandForwards(t.Forwards); err == nil {
		t.Forwards = expanded
	}
	checks := []Check{}
	problems := t.Validate()
	if t.CarrierPort == 0 {
		problems = nil
	}
	checks = append(checks, Check{Name: "config", OK: len(problems) == 0, Level: "error", Detail: strings.Join(problems, "; ")})

	servers, _ := a.store.ListServers()
	byID := map[string]model.Server{}
	for _, s := range servers {
		byID[s.ID] = s
	}
	for _, role := range []string{"entry", "exit"} {
		id := t.Entry
		if role == "exit" {
			id = t.Exit
		}
		srv, ok := byID[id]
		online := ok && srv.Online
		detail := "unknown server"
		if ok {
			detail = srv.Name + " " + srv.Address
			if !online {
				detail += " is offline"
			}
		}
		checks = append(checks, Check{Name: role + ".online", OK: online, Level: "error", Detail: detail})
	}
	if c := a.tunnelConflicts(t); len(c) > 0 {
		checks = append(checks, Check{Name: "ports", OK: false, Level: "error", Detail: strings.Join(c, "; ")})
	} else {
		checks = append(checks, Check{Name: "ports", OK: true, Level: "error", Detail: "no port conflicts"})
	}
	ok := true
	for _, c := range checks {
		if !c.OK {
			ok = false
		}
	}
	writeJSON(w, 200, map[string]any{"ok": ok, "checks": checks})
}

// ---- health -------------------------------------------------------------

func (a *App) handleHealth(w http.ResponseWriter, r *http.Request) {
	st := a.buildState()
	out := make([]map[string]any, 0, len(st.Tunnels))
	for _, v := range st.Tunnels {
		out = append(out, map[string]any{
			"id": v.ID, "name": v.Name, "state": v.Status.State,
			"health": v.Health, "transport": v.Status.Transport, "active": v.Status.Active,
			"rtt_ms": v.Status.RTTms, "loss_pct": v.Status.LossPct,
		})
	}
	writeJSON(w, 200, map[string]any{"tunnels": out, "servers": st.Servers})
}

func (a *App) handleDiagnose(w http.ResponseWriter, r *http.Request) {
	var body struct {
		TunnelID string `json:"tunnel_id"`
		ServerID string `json:"server_id"`
	}
	if err := readJSON(r, &body); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	var targets []string
	if body.TunnelID != "" {
		t, err := a.store.GetTunnel(body.TunnelID)
		if err != nil {
			writeErr(w, 404, "tunnel not found")
			return
		}
		targets = []string{t.Entry, t.Exit}
	} else if body.ServerID != "" {
		targets = []string{body.ServerID}
	} else {
		servers, _ := a.store.ListServers()
		for _, s := range servers {
			targets = append(targets, s.ID)
		}
	}
	var cmds []string
	var offline []string
	for _, srvID := range targets {
		srv, err := a.store.GetServer(srvID)
		if err != nil {
			continue
		}
		if !srv.Online {
			// An offline agent never answers: say so now instead of
			// leaving a command pending forever.
			offline = append(offline, srv.Name)
			continue
		}
		id, err := a.store.EnqueueCommand(srvID, "diagnose", map[string]string{"tunnel_id": body.TunnelID})
		if err == nil {
			cmds = append(cmds, id)
		}
	}
	a.hub.Bump()
	writeJSON(w, 202, map[string]any{"commands": cmds, "offline": offline})
}

func (a *App) handleCommandResult(w http.ResponseWriter, r *http.Request) {
	c, err := a.store.CommandResult(idFrom(r))
	if err != nil {
		writeErr(w, 404, "command not found")
		return
	}
	resp := map[string]any{
		"id": c.ID, "server_id": c.ServerID, "kind": c.Kind, "payload": c.Payload,
		"created_at": c.CreatedAt, "done": c.Done, "result": c.Result,
	}
	if c.Kind == "diagnose" && c.Done {
		cause, fix := diagnoseSummary(c.Result)
		resp["diagnosis"] = map[string]string{"cause": cause, "fix": fix}
	}
	writeJSON(w, 200, resp)
}

// diagnoseSummary reads an agent diagnose report (plain text) and pulls out
// a cause and a suggested fix in plain English for the UI to render. When
// the report shows no problem it says so.
func diagnoseSummary(result string) (cause, fix string) {
	lower := strings.ToLower(result)
	switch {
	case strings.Contains(lower, "no live backend"):
		return "the exit has no live backend for a forwarded port",
			"check that the backend service is running on the exit server and that the backend host:port in the tunnel is right"
	case strings.Contains(lower, "not listening"):
		return "a forwarded port is not listening on the entry",
			"check that the entry agent is running and that no other service already uses the port"
	case strings.Contains(lower, "probe: failing"):
		return "the carrier is up but the end-to-end probe through the tunnel fails",
			"check the path between the two servers and the backend on the exit; try another transport in the tunnel settings"
	case strings.Contains(lower, "last carrier error"):
		return "the carrier keeps failing to establish",
			"check that the carrier port is reachable between the servers and that the peer agent is online; try a fallback transport"
	case strings.Contains(lower, "carrier established"), strings.Contains(lower, "listening"):
		return "no problem found: the carrier is established and the ports are listening",
			"no action needed"
	case strings.TrimSpace(result) == "":
		return "the agent returned no diagnose output",
			"run the diagnose again; if it stays empty, check that the agent is online"
	default:
		return "the diagnose output needs a human look",
			"read the full output below and check the tunnel's health checks"
	}
}

// ---- usage --------------------------------------------------------------

func (a *App) handleUsage(w http.ResponseWriter, r *http.Request) {
	tunnelID := r.URL.Query().Get("tunnel")
	hours, _ := strconv.Atoi(r.URL.Query().Get("hours"))
	days, _ := strconv.Atoi(r.URL.Query().Get("days"))
	series, _ := a.store.UsageSeries(tunnelID, hours)
	daily, _ := a.store.UsageDaily(tunnelID, days)
	totalTx, totalRx := a.store.UsageTotal(tunnelID)
	resp := map[string]any{"series": series, "daily": daily, "total_tx": totalTx, "total_rx": totalRx}
	if tunnelID != "" {
		if t, err := a.store.GetTunnel(tunnelID); err == nil {
			o := t.Options.Effective()
			monthTx, monthRx := a.store.UsagePeriod(tunnelID, o.QuotaRenewalDayEff())
			resp["month_tx"] = monthTx
			resp["month_rx"] = monthRx
			resp["quota_gb"] = o.QuotaGB
			resp["quota_direction"] = o.QuotaDirectionEff()
			resp["quota_renewal_day"] = o.QuotaRenewalDayEff()
			if o.QuotaGB > 0 {
				quotaBytes := int64(o.QuotaGB * 1e9)
				var used int64
				switch o.QuotaDirectionEff() {
				case "upload":
					used = monthTx
				case "download":
					used = monthRx
				default:
					used = monthTx + monthRx
				}
				resp["quota_bytes"] = quotaBytes
				resp["used_bytes"] = used
				resp["quota_pct"] = used * 100 / quotaBytes
				resp["quota_warn_pct"] = a.quotaWarnPct()
			}
		}
	}
	writeJSON(w, 200, resp)
}

// handleResetUsage deletes usage rows only — never tunnels or servers.
// DELETE /api/usage?tunnel=ID resets one tunnel; without ?tunnel it resets all.
func (a *App) handleResetUsage(w http.ResponseWriter, r *http.Request) {
	tunnelID := r.URL.Query().Get("tunnel")
	if tunnelID != "" {
		if _, err := a.store.GetTunnel(tunnelID); err != nil {
			writeErr(w, 404, "tunnel not found")
			return
		}
	}
	if err := a.store.ResetUsage(tunnelID); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	a.store.AddEvent(model.Event{Kind: "panel", Level: "warn", Subject: tunnelID, Message: "usage reset"})
	a.hub.Bump()
	writeJSON(w, 200, map[string]any{"ok": true, "tunnel": tunnelID})
}

// ---- settings -----------------------------------------------------------

// editableSettings is the allow-list of settings the UI may change.
var editableSettings = []string{
	"language", "panel_url", "panel_name", "alerts_enabled", "alert_down", "alert_up",
	"alert_down_after_sec", "alert_high_loss_pct", "quota_warn_pct",
	"telegram_token", "telegram_chat", "telegram_admins", "telegram_admin_ids", "telegram_proxy", "telegram_api_base",
	"backup_schedule", "retention_days", "update_channel", "speedtest_enabled",
	"update_manifest_url", "update_pubkey", "update_restart_tunnels",
	"panel_domain", "panel_email", "panel_acme",
	"panel_listen", "wss_decoy_host", "global_mss",
	"panel_tls_cert", "panel_tls_key",
}

// settingDefaults fills in a sane value when the operator never set a key.
var settingDefaults = map[string]string{
	"alert_down_after_sec": "60",
	"alert_high_loss_pct":  "20",
	"quota_warn_pct":       "80",
	"retention_days":       "30",
}

// settingOrDefault returns a setting or its default when unset.
func (a *App) settingOrDefault(k string) string {
	if v := a.store.Setting(k); v != "" {
		return v
	}
	return settingDefaults[k]
}

func atoiDefault(s string, def int) int {
	if n, err := strconv.Atoi(strings.TrimSpace(s)); err == nil {
		return n
	}
	return def
}

func (a *App) alertDownAfter() time.Duration {
	return time.Duration(atoiDefault(a.settingOrDefault("alert_down_after_sec"), 60)) * time.Second
}

func (a *App) quotaWarnPct() int {
	if n := atoiDefault(a.settingOrDefault("quota_warn_pct"), 80); n >= 1 && n <= 99 {
		return n
	}
	return 80
}

func (a *App) highLossPct() float64 {
	if n, err := strconv.ParseFloat(strings.TrimSpace(a.settingOrDefault("alert_high_loss_pct")), 64); err == nil && n >= 1 && n <= 100 {
		return n
	}
	return 20
}

func (a *App) globalMSS() int {
	if n := atoiDefault(a.store.Setting("global_mss"), 0); n >= 576 && n <= 1500 {
		return n
	}
	return 0
}

func (a *App) retentionDays() int {
	if n := atoiDefault(a.settingOrDefault("retention_days"), 30); n >= 1 && n <= 365 {
		return n
	}
	return 30
}

func (a *App) alertsEnabled() bool {
	return a.store.Setting("alerts_enabled") != "0"
}

func (a *App) alertKindEnabled(kind string) bool {
	if !a.alertsEnabled() {
		return false
	}
	if v := a.store.Setting(kind); v == "0" || v == "false" {
		return false
	}
	return true
}

// quietPeriod suppresses Telegram alerts for the first minute after the
// panel boots, so a restart does not spam the operator with stale downs.
func (a *App) inQuietPeriod() bool {
	return time.Since(a.started) < time.Minute
}

func (a *App) handleGetSettings(w http.ResponseWriter, r *http.Request) {
	all := a.store.AllSettings()
	out := map[string]string{}
	for _, k := range editableSettings {
		switch k {
		case "telegram_token", "telegram_proxy", "panel_tls_key":
			if v := all[k]; v != "" {
				out[k] = "saved:" + maskSecret(v)
			}
			continue
		case "panel_tls_cert":
			if v := all[k]; v != "" {
				out[k] = "saved:" + certFingerprint(v)
			}
			continue
		}
		if v := all[k]; v != "" {
			out[k] = v
		} else if d, ok := settingDefaults[k]; ok {
			out[k] = d
		} else {
			out[k] = ""
		}
	}
	out["version"] = a.cfg.Version
	out["panel_url_guess"] = a.panelURL(r)
	out["installer_url"] = "/install.sh"
	writeJSON(w, 200, out)
}

// maskSecret hides a secret, showing only its last four characters.
func maskSecret(s string) string {
	if len(s) <= 4 {
		return "****"
	}
	return "****" + s[len(s)-4:]
}

func (a *App) handlePutSettings(w http.ResponseWriter, r *http.Request) {
	var body map[string]string
	if err := readJSON(r, &body); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	allowed := map[string]bool{}
	for _, k := range editableSettings {
		allowed[k] = true
	}
	for k, v := range body {
		if !allowed[k] {
			writeErr(w, 400, "unknown setting: "+k)
			return
		}
		if (k == "telegram_token" || k == "telegram_proxy" || k == "panel_tls_key" || k == "panel_tls_cert") && strings.HasPrefix(v, "saved:") {
			continue // the UI sent the mask back unchanged
		}
		if err := validateSetting(k, v); err != nil {
			writeErr(w, 400, err.Error())
			return
		}
	}
	// A pasted panel certificate and key must form a valid pair before
	// either is stored.
	if err := a.validateOwnCertPair(body); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	for k, v := range body {
		if (k == "telegram_token" || k == "telegram_proxy" || k == "panel_tls_key" || k == "panel_tls_cert") && strings.HasPrefix(v, "saved:") {
			continue
		}
		if err := a.store.SetSetting(k, v); err != nil {
			writeErr(w, 500, err.Error())
			return
		}
	}
	tlsChanged := false
	for _, k := range []string{"panel_tls_cert", "panel_tls_key"} {
		if v, ok := body[k]; ok && !strings.HasPrefix(v, "saved:") {
			tlsChanged = true
		}
	}
	if tlsChanged {
		// Best effort: write the files so a restart (or SIGHUP when the
		// watcher already runs) picks the new certificate up.
		if err := a.writeOwnCertFiles(); err != nil {
			a.log.Printf("own cert: %v", err)
		} else if err := a.ReloadCertificates(); err != nil {
			a.log.Printf("own cert reload: %v", err)
		}
	}
	a.store.AddEvent(model.Event{Kind: "panel", Level: "info", Message: "settings updated"})
	a.hub.Bump()
	go a.reloadTelegram()
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// validateSetting checks one setting value; empty means "unset".
func validateSetting(k, v string) error {
	if v == "" {
		return nil
	}
	switch k {
	case "language":
		if v != "fa" && v != "en" {
			return fmt.Errorf("language must be fa or en")
		}
	case "update_channel":
		if v != "stable" && v != "beta" {
			return fmt.Errorf("update channel must be stable or beta")
		}
	case "panel_listen":
		if _, _, err := net.SplitHostPort(v); err != nil {
			return fmt.Errorf("panel_listen must be [host:]port, e.g. :8443")
		}
		_, port, _ := net.SplitHostPort(v)
		if n, err := strconv.Atoi(port); err != nil || n < 1 || n > 65535 {
			return fmt.Errorf("panel_listen port must be 1..65535")
		}
	case "alert_down_after_sec":
		if n, err := strconv.Atoi(v); err != nil || n < 0 || n > 3600 {
			return fmt.Errorf("alert_down_after_sec must be 0..3600 seconds")
		}
	case "alert_high_loss_pct":
		if n, err := strconv.ParseFloat(v, 64); err != nil || n < 1 || n > 100 {
			return fmt.Errorf("alert_high_loss_pct must be 1..100")
		}
	case "quota_warn_pct":
		if n, err := strconv.Atoi(v); err != nil || n < 1 || n > 99 {
			return fmt.Errorf("quota_warn_pct must be 1..99")
		}
	case "retention_days":
		if n, err := strconv.Atoi(v); err != nil || n < 1 || n > 365 {
			return fmt.Errorf("retention_days must be 1..365")
		}
	case "global_mss":
		if n, err := strconv.Atoi(v); err != nil || (n != 0 && (n < 576 || n > 1500)) {
			return fmt.Errorf("global_mss must be 0 (unset) or 576..1500")
		}
	case "wss_decoy_host":
		if strings.ContainsAny(v, " \t/") {
			return fmt.Errorf("wss_decoy_host must be a bare host name")
		}
	case "telegram_admin_ids":
		for _, part := range strings.Split(v, ",") {
			part = strings.TrimSpace(part)
			if part == "" {
				continue
			}
			if _, err := strconv.ParseInt(part, 10, 64); err != nil {
				return fmt.Errorf("telegram_admin_ids must be comma-separated chat IDs")
			}
		}
	case "panel_tls_cert", "panel_tls_key":
		if !strings.Contains(v, "-----BEGIN") {
			return fmt.Errorf("%s must be PEM text", k)
		}
	}
	return nil
}

func (a *App) handleChangePassword(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Current string `json:"current"`
		New     string `json:"new"`
	}
	if err := readJSON(r, &body); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	if !VerifyPassword(a.store.Setting("admin_hash"), body.Current) {
		writeErr(w, 403, "current password is wrong")
		return
	}
	hash, err := HashPassword(body.New)
	if err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	if err := a.store.SetSetting("admin_hash", hash); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	a.store.AddEvent(model.Event{Kind: "auth", Level: "warn", Message: "panel password changed"})
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (a *App) handleSessions(w http.ResponseWriter, r *http.Request) {
	list, err := a.store.ListSessions()
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	cur := a.currentSession(r)
	out := make([]model.UserAgent, 0, len(list))
	for _, s := range list {
		out = append(out, model.UserAgent{
			ID: s.ID, CreatedAt: s.CreatedAt, LastSeen: s.LastSeen, IP: s.IP, UA: s.UA,
			Current: cur != nil && cur.ID == s.ID,
		})
	}
	writeJSON(w, 200, out)
}

func (a *App) handleKillSession(w http.ResponseWriter, r *http.Request) {
	if err := a.store.DeleteSessionID(idFrom(r)); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}
