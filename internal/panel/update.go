package panel

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"ghost7x/internal/model"
	"ghost7x/internal/update"
	"ghost7x/internal/version"
)

// updateCheck is the answer of GET /api/update/check.
type updateCheck struct {
	Current   string          `json:"current"`
	Channel   string          `json:"channel"`
	Available bool            `json:"available"`
	Major     bool            `json:"major"`
	Manifest  update.Manifest `json:"manifest"`
	Body      []byte          `json:"-"` // raw manifest body (signature input)
	LastCheck string          `json:"last_check,omitempty"`
	Error     string          `json:"error,omitempty"`
}

func (a *App) updateChannel() string {
	if c := a.store.Setting("update_channel"); c == "beta" {
		return "beta"
	}
	return "stable"
}

func (a *App) checkUpdate(ctx context.Context) updateCheck {
	ch := a.updateChannel()
	out := updateCheck{Current: version.Version, Channel: ch, LastCheck: a.store.Setting("update_last_check")}
	m, body, err := update.Fetch(ctx, a.store.Setting("update_manifest_url"), ch)
	if err != nil {
		out.Error = err.Error()
		return out
	}
	if err := update.VerifySignature(a.store.Setting("update_pubkey"), body, m.Sig); err != nil {
		out.Error = err.Error()
		return out
	}
	out.Manifest = m
	out.Body = body
	out.Available = update.Compare(version.Version, m.Version) < 0
	out.Major = out.Available && update.MajorChanged(version.Version, m.Version)
	return out
}

func (a *App) handleUpdateCheck(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
	defer cancel()
	out := a.checkUpdate(ctx)
	if out.Error == "" {
		_ = a.store.SetSetting("update_last_check", time.Now().UTC().Format(time.RFC3339))
	}
	writeJSON(w, 200, out)
}

// handleUpdateApply runs an update. Panel updates are performed by a detached
// helper that swaps the binary and rolls back if the new build is unhealthy;
// agents are updated one at a time over their existing link.
//
// Two inputs are accepted:
//   - JSON {"target":"panel"|"agents","confirm_major":bool} — the normal flow,
//     which fetches the manifest and downloads the new build.
//   - multipart/form-data with a "file" part (the new binary) plus optional
//     "target", "version" and "sha256" fields — the offline install from a
//     file. A supplied sha256 is verified; without one the file is used as
//     given. For target=agents the file is placed in <data>/bin under its
//     release name so agents can download it from the panel.
func (a *App) handleUpdateApply(w http.ResponseWriter, r *http.Request) {
	if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
		a.handleUpdateApplyFile(w, r)
		return
	}
	var req struct {
		Target       string `json:"target"` // panel | agents
		ConfirmMajor bool   `json:"confirm_major"`
	}
	_ = json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req)
	ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
	defer cancel()
	chk := a.checkUpdate(ctx)
	if chk.Error != "" {
		writeErr(w, 400, chk.Error)
		return
	}
	if !chk.Available {
		writeJSON(w, 200, map[string]any{"ok": true, "message": "already up to date", "current": chk.Current})
		return
	}
	if chk.Major && !req.ConfirmMajor {
		writeJSON(w, 409, map[string]any{
			"error":       "major version update needs confirmation",
			"from":        chk.Current,
			"to":          chk.Manifest.Version,
			"confirm_key": "confirm_major",
		})
		return
	}
	switch req.Target {
	case "agents":
		ok, err := a.scheduleAgentUpdates(chk.Manifest, chk.Body)
		if err != nil {
			writeErr(w, 500, err.Error())
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true, "queued": ok})
	default:
		if err := a.startSelfUpdate(chk.Manifest); err != nil {
			writeErr(w, 500, err.Error())
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true, "restarting": true, "to": chk.Manifest.Version})
	}
}

// handleUpdateApplyFile installs an update from an uploaded binary file.
func (a *App) handleUpdateApplyFile(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(512 << 20); err != nil {
		writeErr(w, 400, "cannot read upload: "+err.Error())
		return
	}
	target := r.FormValue("target")
	ver := r.FormValue("version")
	wantSHA := strings.ToLower(strings.TrimSpace(r.FormValue("sha256")))
	f, hdr, err := r.FormFile("file")
	if err != nil {
		writeErr(w, 400, "upload a file in the \"file\" field")
		return
	}
	defer f.Close()
	dir := filepath.Join(a.cfg.DataDir, "updates")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	name := filepath.Base(hdr.Filename)
	if name == "" || name == "." {
		name = "ghost7x-upload"
	}
	tmp, err := os.CreateTemp(dir, ".upload-*")
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	h := sha256.New()
	if _, err := io.Copy(io.MultiWriter(tmp, h), io.LimitReader(f, 512<<20)); err != nil {
		_ = tmp.Close()
		writeErr(w, 500, err.Error())
		return
	}
	if err := tmp.Close(); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	gotSHA := hex.EncodeToString(h.Sum(nil))
	if wantSHA != "" && !strings.EqualFold(gotSHA, wantSHA) {
		writeErr(w, 400, "checksum mismatch: got "+gotSHA+" want "+wantSHA)
		return
	}
	if err := os.Chmod(tmpName, 0o755); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	if ver == "" {
		ver = strings.TrimSuffix(name, filepath.Ext(name))
	}
	switch target {
	case "agents":
		// Agents fetch the file from the panel's /download endpoint, which
		// only serves the known release names from <data>/bin.
		if !downloadAliases[name] {
			writeErr(w, 400, "agent file name must be one of the release binary names (e.g. ghost7x-agent-linux-amd64)")
			return
		}
		binDir := filepath.Join(a.cfg.DataDir, "bin")
		if err := os.MkdirAll(binDir, 0o755); err != nil {
			writeErr(w, 500, err.Error())
			return
		}
		dst := filepath.Join(binDir, name)
		if err := os.Rename(tmpName, dst); err != nil {
			writeErr(w, 500, err.Error())
			return
		}
		m := update.Manifest{Version: ver, Agent: update.Artifact{URL: a.panelURL(r) + "/download/" + name, SHA256: gotSHA}}
		if ok, err := a.scheduleAgentUpdates(m, nil); err != nil {
			writeErr(w, 500, err.Error())
			return
		} else {
			a.store.AddEvent(model.Event{Kind: "update", Level: "info", Message: "agent update from file queued: " + ver})
			writeJSON(w, 200, map[string]any{"ok": true, "queued": ok, "version": ver, "sha256": gotSHA})
			return
		}
	default:
		dst := filepath.Join(dir, name)
		if err := os.Rename(tmpName, dst); err != nil {
			writeErr(w, 500, err.Error())
			return
		}
		if err := a.startSelfUpdateFromFile(ver, dst); err != nil {
			writeErr(w, 500, err.Error())
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true, "restarting": true, "to": ver, "sha256": gotSHA})
	}
}

// startSelfUpdate downloads the new panel binary, writes the helper plan and
// starts the helper detached; the panel then stops so the swap can happen.
func (a *App) startSelfUpdate(m update.Manifest) error {
	if m.Panel.URL == "" {
		return errors.New("manifest carries no panel build")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	dir := filepath.Join(a.cfg.DataDir, "updates")
	newBin, err := update.Download(ctx, m.Panel, dir)
	if err != nil {
		return err
	}
	return a.startSelfUpdateFromFile(m.Version, newBin)
}

// startSelfUpdateFromFile runs the self-update helper with an already
// downloaded (or uploaded) binary.
func (a *App) startSelfUpdateFromFile(version string, newBin string) error {
	dir := filepath.Join(a.cfg.DataDir, "updates")
	bin, err := os.Executable()
	if err != nil {
		return err
	}
	plan := update.Plan{
		OldPID:    os.Getpid(),
		Binary:    bin,
		NewBinary: newBin,
		Args:      append([]string(nil), os.Args[1:]...),
		HealthURL: a.healthURL(),
		LogFile:   filepath.Join(a.cfg.DataDir, "update.log"),
	}
	raw, _ := json.Marshal(plan)
	planPath := filepath.Join(dir, "plan-"+strconv.FormatInt(time.Now().Unix(), 10)+".json")
	if err := os.WriteFile(planPath, raw, 0o600); err != nil {
		return err
	}
	cmd := exec.Command(bin, "-self-update", planPath)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return err
	}
	a.store.AddEvent(model.Event{Kind: "update", Level: "info", Message: "panel update to " + version + " starting; helper " + strconv.Itoa(cmd.Process.Pid)})
	// Give the HTTP answer time to reach the browser, then let the helper
	// see this process exit and swap the binary.
	time.AfterFunc(700*time.Millisecond, func() { os.Exit(0) })
	return nil
}

// healthURL is the address the helper probes before accepting a new build.
func (a *App) healthURL() string {
	listen := a.cfg.Listen
	if listen == "" {
		listen = ":8080"
	}
	host, port, err := net.SplitHostPort(listen)
	if err != nil {
		host, port = "", strings.TrimPrefix(listen, ":")
	}
	if host == "" || host == "0.0.0.0" || host == "::" {
		host = "127.0.0.1"
	}
	scheme := "http"
	if a.cfg.TLSCert != "" {
		scheme = "https"
	}
	return fmt.Sprintf("%s://%s/healthz", scheme, net.JoinHostPort(strings.Trim(host, "[]"), port))
}

// scheduleAgentUpdates queues the agent update on one server at a time and,
// when the setting is on, restarts each server's tunnels one at a time after
// its agent reported back. The manifest body and signature travel with the
// command so an agent that knows the release public key can re-verify the
// update itself before installing it (body may be nil for file uploads,
// which carry no signature).
func (a *App) scheduleAgentUpdates(m update.Manifest, body []byte) (int, error) {
	if m.Agent.URL == "" {
		return 0, errors.New("manifest carries no agent build")
	}
	servers, err := a.store.ListServers()
	if err != nil {
		return 0, err
	}
	payload := map[string]any{"url": m.Agent.URL, "sha256": m.Agent.SHA256, "version": m.Version}
	if len(body) > 0 {
		payload["manifest"] = string(body)
		payload["sig"] = m.Sig
	}
	restart := a.store.Setting("update_restart_tunnels") == "1"
	go func() {
		for _, srv := range servers {
			if !srv.Online && srv.Reverse {
				// Reverse servers still get the command through the reverse dial.
				if srv.Address == "" {
					continue
				}
			}
			id, err := a.store.EnqueueCommand(srv.ID, "update", payload)
			if err != nil {
				continue
			}
			// A queued command is a config change for the agent: wake its
			// long poll at once (heartbeats alone no longer bump the
			// revision).
			a.hub.Bump()
			a.store.AddEvent(model.Event{Kind: "update", Level: "info", Subject: srv.ID, Message: "agent update queued: " + srv.Name})
			deadline := time.Now().Add(3 * time.Minute)
			for time.Now().Before(deadline) {
				time.Sleep(2 * time.Second)
				c, err := a.store.CommandResult(id)
				if err == nil && c.Done {
					break
				}
			}
			if restart {
				tunnels, _ := a.store.ListTunnels()
				for _, t := range tunnels {
					if t.Entry != srv.ID && t.Exit != srv.ID {
						continue
					}
					if cid, err := a.store.EnqueueCommand(srv.ID, "restart_tunnel", map[string]any{"tunnel_id": t.ID}); err == nil {
						a.hub.Bump()
						for i := 0; i < 30; i++ {
							time.Sleep(2 * time.Second)
							if c, err := a.store.CommandResult(cid); err == nil && c.Done {
								break
							}
						}
					}
				}
			}
		}
	}()
	return len(servers), nil
}
