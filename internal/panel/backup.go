package panel

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"time"

	"golang.org/x/crypto/argon2"
	"golang.org/x/crypto/chacha20poly1305"

	"ghost7x/internal/model"
)

// backupDoc is the plaintext snapshot; it is only ever written encrypted.
//
// Secrets are NEVER written here: no telegram token, no admin password hash,
// no tunnel tokens, no panel TLS private key. A restored panel re-issues
// tunnel tokens (agents re-enroll on next sync through the new token) and the
// operator re-pairs Telegram and re-sets the panel password if needed.
// Server token/key hashes ARE kept: they are one-way hashes, and without them
// every agent would need re-enrolling after a restore.
type backupDoc struct {
	Format    string            `json:"format"`
	Version   int               `json:"version"`
	CreatedAt time.Time         `json:"created_at"`
	Settings  map[string]string `json:"settings"`
	Servers   []backupServer    `json:"servers"`
	Tunnels   []backupTunnel    `json:"tunnels"`
	Networks  []model.Network   `json:"networks"`
}

// backupSecrets lists the settings keys that must never reach a backup file.
var backupSecrets = map[string]bool{
	"telegram_token": true,
	"telegram_proxy": true, // may embed proxy credentials
	"admin_hash":     true,
	"panel_tls_key":  true,
}

// stripBackupSecrets removes secret settings from a snapshot copy.
func stripBackupSecrets(all map[string]string) map[string]string {
	out := make(map[string]string, len(all))
	for k, v := range all {
		if backupSecrets[k] {
			continue
		}
		out[k] = v
	}
	return out
}

type backupTunnel struct {
	model.Tunnel
	// Token is intentionally NOT stored: tunnel tokens are re-issued on
	// restore (see restore). The field stays for reading old backups,
	// whose tokens are ignored.
	Token string `json:"token,omitempty"`
}

// backupServer keeps the credential hashes so restored agents keep working
// without re-enrolling.
type backupServer struct {
	model.Server
	TokenHash string `json:"token_hash"`
	KeyHash   string `json:"key_hash"`
}

// handleBackupExport writes an encrypted backup: the body must carry a
// passphrase of at least 12 characters.
func (a *App) handleBackupExport(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Passphrase string `json:"passphrase"`
	}
	if err := readJSON(r, &body); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	if len(body.Passphrase) < 12 {
		writeErr(w, 400, "passphrase must be at least 12 characters")
		return
	}
	doc, err := a.snapshot()
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	plain, _ := json.Marshal(doc)
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	nonce := make([]byte, chacha20poly1305.NonceSize)
	if _, err := rand.Read(nonce); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	key := argon2.IDKey([]byte(body.Passphrase), salt, 3, 64*1024, 2, 32)
	aead, err := chacha20poly1305.New(key)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	ct := aead.Seal(nil, nonce, plain, []byte("ghost7x-backup-v1"))
	out := map[string]string{
		"format": "ghost7x-backup-v1",
		"salt":   base64.StdEncoding.EncodeToString(salt),
		"nonce":  base64.StdEncoding.EncodeToString(nonce),
		"data":   base64.StdEncoding.EncodeToString(ct),
	}
	filename := "ghost7x-backup-" + time.Now().Format("20060102-1504") + ".json"
	w.Header().Set("Content-Disposition", `attachment; filename="`+filename+`"`)
	a.store.AddEvent(model.Event{Kind: "panel", Level: "info", Message: "backup exported"})
	writeJSON(w, 200, out)
}

func (a *App) snapshot() (*backupDoc, error) {
	doc := &backupDoc{
		Format:    "ghost7x-backup-v1",
		Version:   1,
		CreatedAt: time.Now(),
		Settings:  stripBackupSecrets(a.store.AllSettings()),
	}
	servers, err := a.store.ListServers()
	if err != nil {
		return nil, err
	}
	for _, s := range servers {
		bs := backupServer{Server: s}
		_ = a.store.db.QueryRow(`SELECT token_hash,key_hash FROM servers WHERE id=?`, s.ID).Scan(&bs.TokenHash, &bs.KeyHash)
		doc.Servers = append(doc.Servers, bs)
	}
	tunnels, err := a.store.ListTunnels()
	if err != nil {
		return nil, err
	}
	for _, t := range tunnels {
		t.Token = "" // never export tunnel tokens
		doc.Tunnels = append(doc.Tunnels, backupTunnel{Tunnel: t})
	}
	networks, err := a.store.ListNetworks()
	if err != nil {
		return nil, err
	}
	doc.Networks = networks
	return doc, nil
}

// handleBackupImport restores a backup, replacing settings, servers and
// tunnels (usage and events are kept).
func (a *App) handleBackupImport(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Passphrase string `json:"passphrase"`
		File       string `json:"file"`
	}
	if err := readJSON(r, &body); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	var env map[string]string
	if err := json.Unmarshal([]byte(body.File), &env); err != nil {
		writeErr(w, 400, "backup file is not valid JSON")
		return
	}
	salt, err1 := base64.StdEncoding.DecodeString(env["salt"])
	nonce, err2 := base64.StdEncoding.DecodeString(env["nonce"])
	ct, err3 := base64.StdEncoding.DecodeString(env["data"])
	if err1 != nil || err2 != nil || err3 != nil {
		writeErr(w, 400, "backup file is malformed")
		return
	}
	key := argon2.IDKey([]byte(body.Passphrase), salt, 3, 64*1024, 2, 32)
	aead, err := chacha20poly1305.New(key)
	if err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	plain, err := aead.Open(nil, nonce, ct, []byte("ghost7x-backup-v1"))
	if err != nil {
		writeErr(w, 400, "wrong passphrase or corrupted backup")
		return
	}
	var doc backupDoc
	if err := json.Unmarshal(plain, &doc); err != nil || doc.Format != "ghost7x-backup-v1" {
		writeErr(w, 400, "backup content is not a Ghost7X backup")
		return
	}
	if err := a.restore(&doc); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	a.store.AddEvent(model.Event{Kind: "panel", Level: "warn", Message: "backup restored"})
	a.hub.Bump()
	writeJSON(w, 200, map[string]any{"ok": true, "servers": len(doc.Servers), "tunnels": len(doc.Tunnels), "networks": len(doc.Networks), "note": "tunnel tokens were re-issued; agents pick them up on next sync"})
}

func (a *App) restore(doc *backupDoc) error {
	tx, err := a.store.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM tunnels`); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM servers`); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM networks`); err != nil {
		return err
	}
	for k, v := range doc.Settings {
		if k == "admin_hash" {
			continue // the current panel password always wins
		}
		if backupSecrets[k] {
			continue // never restore a secret from a backup
		}
		if _, err := tx.Exec(`INSERT INTO settings(k,v) VALUES(?,?) ON CONFLICT(k) DO UPDATE SET v=excluded.v`, k, v); err != nil {
			return err
		}
	}
	for i, s := range doc.Servers {
		if _, err := tx.Exec(`INSERT INTO servers(id,name,role,address,agent_port,link_transport,reverse,version,os,arch,online,last_seen,created_at,notes,public_ip,cpu,ram,load1,uptime,agent_link,mem_total,disk,disk_total,swap,swap_total,token_hash,key_hash,ord)
			VALUES(?,?,?,?,?,?,?,?,?,?,0,?,?,?,?,0,0,0,0,'',?,?,?,?,?,?,?,?)`,
			s.ID, s.Name, s.Role, s.Address, s.AgentPort, string(s.LinkTransport), boolInt(s.Reverse), s.Version, s.OS, s.Arch,
			s.LastSeen.Unix(), s.CreatedAt.Unix(), s.Notes, s.PublicIP, s.MemTotalMB, s.DiskPct, s.DiskTotalGB, s.SwapPct, s.SwapTotalMB, s.TokenHash, s.KeyHash, i); err != nil {
			return err
		}
	}
	for i, t := range doc.Tunnels {
		// Tunnel tokens are never in a backup: re-issue a fresh one. The
		// agents pick the new token up on their next sync.
		t.Token = ""
		if t.Token == "" {
			t.Token = base64.RawURLEncoding.EncodeToString(randomBytes(24))
		}
		fb, fw, op := tunnelValues(t.Tunnel)
		if _, err := tx.Exec(`INSERT INTO tunnels(id,name,ord,entry,exit,transport,fallbacks,direction,entry_listen,carrier_port,token,forwards,options,enabled,smart_group,created_at,updated_at)
			VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
			t.ID, t.Name, i, t.Entry, t.Exit, string(t.Transport), fb, string(t.Direction), t.EntryListen,
			t.CarrierPort, t.Token, fw, op, boolInt(t.Enabled), t.SmartGroup, t.CreatedAt.Unix(), t.UpdatedAt.Unix()); err != nil {
			return err
		}
	}
	for _, n := range doc.Networks {
		if _, err := tx.Exec(`INSERT INTO networks(id,name,kind,a,b,a_address,b_address,a_endpoint,b_endpoint,vni,mtu,enabled,created_at)
			VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?)`,
			n.ID, n.Name, string(n.Kind), n.A, n.B, n.AAddress, n.BAddress, n.AEndpoint, n.BEndpoint,
			n.VNI, n.MTU, boolInt(n.Enabled), n.CreatedAt.Unix()); err != nil {
			return err
		}
	}
	return tx.Commit()
}
