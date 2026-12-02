// Package panel is the Ghost7X control plane: the web app, the store, the
// agent API, the health monitor and the module registry.
package panel

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	_ "modernc.org/sqlite"

	"ghost7x/internal/model"
)

// Store is the SQLite-backed state of the panel.
type Store struct {
	db *sql.DB
}

// ErrNotFound is returned when a row does not exist.
var ErrNotFound = errors.New("not found")

const schema = `
PRAGMA journal_mode=WAL;
PRAGMA foreign_keys=ON;

CREATE TABLE IF NOT EXISTS settings (k TEXT PRIMARY KEY, v TEXT NOT NULL);

CREATE TABLE IF NOT EXISTS servers (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  role TEXT NOT NULL DEFAULT 'both',
  address TEXT NOT NULL,
  agent_port INTEGER NOT NULL DEFAULT 8080,
  link_transport TEXT NOT NULL DEFAULT 'auto',
  reverse INTEGER NOT NULL DEFAULT 0,
  token_hash TEXT NOT NULL,
  key_hash TEXT NOT NULL DEFAULT '',
  reverse_key TEXT NOT NULL DEFAULT '',
  version TEXT NOT NULL DEFAULT '',
  os TEXT NOT NULL DEFAULT '',
  arch TEXT NOT NULL DEFAULT '',
  online INTEGER NOT NULL DEFAULT 0,
  last_seen INTEGER NOT NULL DEFAULT 0,
  created_at INTEGER NOT NULL,
  notes TEXT NOT NULL DEFAULT '',
  public_ip TEXT NOT NULL DEFAULT '',
  cpu REAL NOT NULL DEFAULT 0,
  ram REAL NOT NULL DEFAULT 0,
  load1 REAL NOT NULL DEFAULT 0,
  uptime INTEGER NOT NULL DEFAULT 0,
  agent_link TEXT NOT NULL DEFAULT '',
  mem_total INTEGER NOT NULL DEFAULT 0,
  disk REAL NOT NULL DEFAULT 0,
  disk_total REAL NOT NULL DEFAULT 0,
  swap REAL NOT NULL DEFAULT 0,
  swap_total INTEGER NOT NULL DEFAULT 0,
  ord INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS tunnels (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  ord INTEGER NOT NULL DEFAULT 0,
  entry TEXT NOT NULL,
  exit TEXT NOT NULL,
  transport TEXT NOT NULL,
  fallbacks TEXT NOT NULL DEFAULT '[]',
  direction TEXT NOT NULL DEFAULT 'direct',
  entry_listen TEXT NOT NULL DEFAULT '',
  carrier_port INTEGER NOT NULL,
  token TEXT NOT NULL,
  forwards TEXT NOT NULL DEFAULT '[]',
  options TEXT NOT NULL DEFAULT '{}',
  enabled INTEGER NOT NULL DEFAULT 0,
  smart_group TEXT NOT NULL DEFAULT '',
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS events (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  at INTEGER NOT NULL,
  kind TEXT NOT NULL,
  level TEXT NOT NULL,
  subject TEXT NOT NULL DEFAULT '',
  message TEXT NOT NULL,
  detail TEXT NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS events_at ON events(at DESC);

CREATE TABLE IF NOT EXISTS sessions (
  id TEXT PRIMARY KEY,
  created_at INTEGER NOT NULL,
  last_seen INTEGER NOT NULL,
  ip TEXT NOT NULL DEFAULT '',
  ua TEXT NOT NULL DEFAULT '',
  csrf TEXT NOT NULL,
  expires INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS usage (
  tunnel_id TEXT NOT NULL,
  minute INTEGER NOT NULL,
  tx INTEGER NOT NULL DEFAULT 0,
  rx INTEGER NOT NULL DEFAULT 0,
  PRIMARY KEY (tunnel_id, minute)
);
CREATE TABLE IF NOT EXISTS usage_daily (
  tunnel_id TEXT NOT NULL,
  day TEXT NOT NULL,
  tx INTEGER NOT NULL DEFAULT 0,
  rx INTEGER NOT NULL DEFAULT 0,
  PRIMARY KEY (tunnel_id, day)
);

CREATE TABLE IF NOT EXISTS commands (
  id TEXT PRIMARY KEY,
  server_id TEXT NOT NULL,
  kind TEXT NOT NULL,
  payload TEXT NOT NULL DEFAULT '{}',
  created_at INTEGER NOT NULL,
  done INTEGER NOT NULL DEFAULT 0,
  result TEXT NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS commands_server ON commands(server_id, done);

CREATE TABLE IF NOT EXISTS networks (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  kind TEXT NOT NULL DEFAULT 'gre',
  a TEXT NOT NULL,
  b TEXT NOT NULL,
  a_address TEXT NOT NULL DEFAULT '',
  b_address TEXT NOT NULL DEFAULT '',
  a_endpoint TEXT NOT NULL DEFAULT '',
  b_endpoint TEXT NOT NULL DEFAULT '',
  vni INTEGER NOT NULL DEFAULT 0,
  mtu INTEGER NOT NULL DEFAULT 1400,
  enabled INTEGER NOT NULL DEFAULT 1,
  created_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS enrollments (
  id TEXT PRIMARY KEY,
  token_hash TEXT NOT NULL,
  server_id TEXT NOT NULL,
  expires INTEGER NOT NULL,
  used_at INTEGER NOT NULL DEFAULT 0,
  created_at INTEGER NOT NULL
);
`

// Open opens (and migrates) the database at path.
func Open(path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", path+"?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(schema); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("schema: %w", err)
	}
	// The database holds agent secrets and session ids: it must never be
	// readable by other users on a shared host.
	_ = os.Chmod(path, 0o600)
	// Databases created before reverse agents existed lack this column; the
	// error is "duplicate column name" for every newer database.
	_, _ = db.Exec(`ALTER TABLE servers ADD COLUMN reverse_key TEXT NOT NULL DEFAULT ''`)
	// 0.3.6: Disk/Swap/memory-total stats for the panel's SERVER strip.
	_, _ = db.Exec(`ALTER TABLE servers ADD COLUMN mem_total INTEGER NOT NULL DEFAULT 0`)
	_, _ = db.Exec(`ALTER TABLE servers ADD COLUMN disk REAL NOT NULL DEFAULT 0`)
	_, _ = db.Exec(`ALTER TABLE servers ADD COLUMN disk_total REAL NOT NULL DEFAULT 0`)
	_, _ = db.Exec(`ALTER TABLE servers ADD COLUMN swap REAL NOT NULL DEFAULT 0`)
	_, _ = db.Exec(`ALTER TABLE servers ADD COLUMN swap_total INTEGER NOT NULL DEFAULT 0`)
	return &Store{db: db}, nil
}

// Close closes the database.
func (s *Store) Close() error { return s.db.Close() }

// RandomID returns a URL-safe random identifier of n bytes.
func RandomID(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic("ghost7x: no entropy: " + err.Error())
	}
	return hex.EncodeToString(b)
}

// HashToken is the one-way hash used for agent secrets and session ids.
func HashToken(t string) string {
	h := sha256.Sum256([]byte(t))
	return hex.EncodeToString(h[:])
}

// NewServerSecret returns the secret handed to an agent and its stored hash.
func NewServerSecret(serverID string) (secret, hash string) {
	secret = "g7x_" + serverID + "_" + base64.RawURLEncoding.EncodeToString(randomBytes(24))
	return secret, HashToken(secret)
}

func randomBytes(n int) []byte {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic("ghost7x: no entropy: " + err.Error())
	}
	return b
}

// ---- settings -----------------------------------------------------------

// Setting returns one setting or "".
func (s *Store) Setting(k string) string {
	var v string
	if err := s.db.QueryRow(`SELECT v FROM settings WHERE k=?`, k).Scan(&v); err != nil {
		return ""
	}
	return v
}

// SetSetting writes one setting.
func (s *Store) SetSetting(k, v string) error {
	_, err := s.db.Exec(`INSERT INTO settings(k,v) VALUES(?,?) ON CONFLICT(k) DO UPDATE SET v=excluded.v`, k, v)
	return err
}

// AllSettings returns every setting.
func (s *Store) AllSettings() map[string]string {
	out := map[string]string{}
	rows, err := s.db.Query(`SELECT k,v FROM settings`)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err == nil {
			out[k] = v
		}
	}
	return out
}

// ---- servers ------------------------------------------------------------

func scanServer(sc interface{ Scan(...any) error }) (*model.Server, error) {
	var srv model.Server
	var online, reverse int
	var lastSeen, created int64
	err := sc.Scan(&srv.ID, &srv.Name, &srv.Role, &srv.Address, &srv.AgentPort,
		&srv.LinkTransport, &reverse, &srv.Version, &srv.OS, &srv.Arch, &online,
		&lastSeen, &created, &srv.Notes, &srv.PublicIP, &srv.CPUPct, &srv.RAMPct,
		&srv.Load1, &srv.UptimeSec, &srv.AgentLink,
		&srv.MemTotalMB, &srv.DiskPct, &srv.DiskTotalGB, &srv.SwapPct, &srv.SwapTotalMB)
	if err != nil {
		return nil, err
	}
	srv.Reverse = reverse == 1
	srv.Online = online == 1
	srv.LastSeen = time.Unix(lastSeen, 0)
	srv.CreatedAt = time.Unix(created, 0)
	return &srv, nil
}

const serverCols = `id,name,role,address,agent_port,link_transport,reverse,version,os,arch,online,last_seen,created_at,notes,public_ip,cpu,ram,load1,uptime,agent_link,mem_total,disk,disk_total,swap,swap_total`

// ListServers returns every server ordered by position.
func (s *Store) ListServers() ([]model.Server, error) {
	rows, err := s.db.Query(`SELECT ` + serverCols + ` FROM servers ORDER BY ord, name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Server
	for rows.Next() {
		srv, err := scanServer(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *srv)
	}
	return out, rows.Err()
}

// GetServer returns one server.
func (s *Store) GetServer(id string) (*model.Server, error) {
	row := s.db.QueryRow(`SELECT `+serverCols+` FROM servers WHERE id=?`, id)
	srv, err := scanServer(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return srv, err
}

// ServerByHash finds the server owning a presented secret.
func (s *Store) ServerByHash(hash string) (*model.Server, error) {
	row := s.db.QueryRow(`SELECT `+serverCols+` FROM servers WHERE token_hash=? OR key_hash=?`, hash, hash)
	srv, err := scanServer(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return srv, err
}

// CreateServer inserts a server with a freshly generated secret.
func (s *Store) CreateServer(srv model.Server) (secret string, err error) {
	if srv.ID == "" {
		srv.ID = RandomID(5)
	}
	secret, hash := NewServerSecret(srv.ID)
	if srv.Role == "" {
		srv.Role = "both"
	}
	if srv.LinkTransport == "" {
		srv.LinkTransport = model.TransportAuto
	}
	if srv.AgentPort == 0 {
		srv.AgentPort = 8080
	}
	rev := 0
	if srv.Reverse {
		rev = 1
	}
	var ord int
	_ = s.db.QueryRow(`SELECT COALESCE(MAX(ord),0)+1 FROM servers`).Scan(&ord)
	_, err = s.db.Exec(`INSERT INTO servers(id,name,role,address,agent_port,link_transport,reverse,version,os,arch,online,last_seen,created_at,notes,public_ip,cpu,ram,load1,uptime,agent_link,mem_total,disk,disk_total,swap,swap_total,token_hash,key_hash,ord)
		VALUES(?,?,?,?,?,?,?,?,?,?,0,0,?,?,?,0,0,0,0,'',0,0,0,0,0,?,?,?)`, srv.ID, srv.Name, srv.Role, srv.Address, srv.AgentPort, string(srv.LinkTransport), rev, srv.Version, srv.OS, srv.Arch, time.Now().Unix(), srv.Notes, srv.PublicIP, hash, hash, ord)
	return secret, err
}

// UpdateServer writes the editable fields and keeps the position.
func (s *Store) UpdateServer(srv model.Server) error {
	_, err := s.db.Exec(`UPDATE servers SET name=?, role=?, address=?, agent_port=?, link_transport=?, reverse=?, notes=? WHERE id=?`,
		srv.Name, srv.Role, srv.Address, srv.AgentPort, string(srv.LinkTransport), boolInt(srv.Reverse), srv.Notes, srv.ID)
	if err == nil {
		return nil
	}
	return err
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// DeleteServer removes a server and its tunnels.
func (s *Store) DeleteServer(id string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM tunnels WHERE entry=? OR exit=?`, id, id); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM servers WHERE id=?`, id); err != nil {
		return err
	}
	return tx.Commit()
}

// RotateServerSecret issues a new secret and keeps the old one valid for one
// reconnect window so a running agent is not locked out by a rotation.
func (s *Store) RotateServerSecret(id string) (string, error) {
	var old string
	if err := s.db.QueryRow(`SELECT token_hash FROM servers WHERE id=?`, id).Scan(&old); err != nil {
		return "", ErrNotFound
	}
	secret, hash := NewServerSecret(id)
	_, err := s.db.Exec(`UPDATE servers SET token_hash=?, key_hash=? WHERE id=?`, hash, old, id)
	return secret, err
}

// ReplaceServerSecret issues a new secret and revokes every old one: used when
// a server is re-enrolled as the same server, so a lost key cannot come back.
func (s *Store) ReplaceServerSecret(id string) (string, error) {
	if _, err := s.GetServer(id); err != nil {
		return "", err
	}
	secret, hash := NewServerSecret(id)
	_, err := s.db.Exec(`UPDATE servers SET token_hash=?, key_hash='' WHERE id=?`, hash, id)
	return secret, err
}

// ReverseKey returns the secret the panel presents to a reverse agent,
// generating and storing one on first use.
func (s *Store) ReverseKey(id string) (string, error) {
	var key string
	if err := s.db.QueryRow(`SELECT reverse_key FROM servers WHERE id=?`, id).Scan(&key); err != nil {
		return "", ErrNotFound
	}
	if key != "" {
		return key, nil
	}
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	key = base64.RawURLEncoding.EncodeToString(buf)
	if _, err := s.db.Exec(`UPDATE servers SET reverse_key=? WHERE id=?`, key, id); err != nil {
		return "", err
	}
	return key, nil
}

// ClearReverseKey forgets the reverse secret (called when reverse is turned off).
func (s *Store) ClearReverseKey(id string) error {
	_, err := s.db.Exec(`UPDATE servers SET reverse_key='' WHERE id=?`, id)
	return err
}

// RecordReport stores the heartbeat numbers and returns true when the server
// was offline before (so the caller can emit an "up" event).
func (s *Store) RecordReport(rep model.AgentReport) (wasOffline bool, err error) {
	srv, err := s.GetServer(rep.ServerID)
	if err != nil {
		return false, err
	}
	wasOffline = !srv.Online
	_, err = s.db.Exec(`UPDATE servers SET online=1, last_seen=?, version=?, os=?, arch=?, cpu=?, ram=?, load1=?, uptime=?, agent_link=?, mem_total=?, disk=?, disk_total=?, swap=?, swap_total=? WHERE id=?`,
		rep.At.Unix(), rep.Version, rep.OS, rep.Arch, rep.CPUPct, rep.RAMPct, rep.Load1, rep.UptimeSec, rep.AgentLink, rep.MemTotalMB, rep.DiskPct, rep.DiskTotalGB, rep.SwapPct, rep.SwapTotalMB, rep.ServerID)
	return wasOffline, err
}

// SetOffline marks a server offline.
func (s *Store) SetOffline(id string) error {
	_, err := s.db.Exec(`UPDATE servers SET online=0 WHERE id=? AND online=1`, id)
	return err
}

// OfflineSince returns servers that have not reported within window.
func (s *Store) OfflineSince(window time.Duration) ([]model.Server, error) {
	rows, err := s.db.Query(`SELECT `+serverCols+` FROM servers WHERE online=1 AND last_seen < ?`, time.Now().Add(-window).Unix())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Server
	for rows.Next() {
		srv, err := scanServer(rows)
		if err == nil {
			out = append(out, *srv)
		}
	}
	return out, rows.Err()
}

// ---- tunnels ------------------------------------------------------------

func scanTunnel(sc interface{ Scan(...any) error }) (*model.Tunnel, error) {
	var t model.Tunnel
	var fallbacks, forwards, options string
	var enabled int
	var created, updated int64
	err := sc.Scan(&t.ID, &t.Name, &t.Order, &t.Entry, &t.Exit, &t.Transport, &fallbacks,
		&t.Direction, &t.EntryListen, &t.CarrierPort, &t.Token, &forwards, &options,
		&enabled, &t.SmartGroup, &created, &updated)
	if err != nil {
		return nil, err
	}
	t.Enabled = enabled == 1
	t.CreatedAt = time.Unix(created, 0)
	t.UpdatedAt = time.Unix(updated, 0)
	_ = json.Unmarshal([]byte(fallbacks), &t.Fallbacks)
	_ = json.Unmarshal([]byte(forwards), &t.Forwards)
	_ = json.Unmarshal([]byte(options), &t.Options)
	return &t, nil
}

const tunnelCols = `id,name,ord,entry,exit,transport,fallbacks,direction,entry_listen,carrier_port,token,forwards,options,enabled,smart_group,created_at,updated_at`

// ListTunnels returns every tunnel.
func (s *Store) ListTunnels() ([]model.Tunnel, error) {
	rows, err := s.db.Query(`SELECT ` + tunnelCols + ` FROM tunnels ORDER BY ord, name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Tunnel
	for rows.Next() {
		t, err := scanTunnel(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *t)
	}
	return out, rows.Err()
}

// GetTunnel returns one tunnel.
func (s *Store) GetTunnel(id string) (*model.Tunnel, error) {
	row := s.db.QueryRow(`SELECT `+tunnelCols+` FROM tunnels WHERE id=?`, id)
	t, err := scanTunnel(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return t, err
}

func tunnelValues(t model.Tunnel) (fallbacks, forwards, options string) {
	fb, _ := json.Marshal(t.Fallbacks)
	fw, _ := json.Marshal(t.Forwards)
	op, _ := json.Marshal(t.Options)
	return string(fb), string(fw), string(op)
}

// CreateTunnel inserts a tunnel.
func (s *Store) CreateTunnel(t model.Tunnel) error {
	if t.ID == "" {
		t.ID = RandomID(5)
	}
	if t.Token == "" {
		t.Token = base64.RawURLEncoding.EncodeToString(randomBytes(24))
	}
	if t.Direction == "" {
		t.Direction = model.Direct
	}
	if t.EntryListen == "" {
		t.EntryListen = "0.0.0.0"
	}
	if t.Order == 0 {
		_ = s.db.QueryRow(`SELECT COALESCE(MAX(ord),0)+1 FROM tunnels`).Scan(&t.Order)
	}
	fb, fw, op := tunnelValues(t)
	now := time.Now().Unix()
	_, err := s.db.Exec(`INSERT INTO tunnels(id,name,ord,entry,exit,transport,fallbacks,direction,entry_listen,carrier_port,token,forwards,options,enabled,smart_group,created_at,updated_at)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		t.ID, t.Name, t.Order, t.Entry, t.Exit, string(t.Transport), fb, string(t.Direction), t.EntryListen,
		t.CarrierPort, t.Token, fw, op, boolInt(t.Enabled), t.SmartGroup, now, now)
	return err
}

// UpdateTunnel writes a tunnel, keeping its token when the caller left it
// empty (the token is never sent to the browser).
func (s *Store) UpdateTunnel(t model.Tunnel) error {
	var token string
	if err := s.db.QueryRow(`SELECT token FROM tunnels WHERE id=?`, t.ID).Scan(&token); err != nil {
		return ErrNotFound
	}
	if t.Token == "" {
		t.Token = token
	}
	fb, fw, op := tunnelValues(t)
	_, err := s.db.Exec(`UPDATE tunnels SET name=?, ord=?, entry=?, exit=?, transport=?, fallbacks=?, direction=?, entry_listen=?, carrier_port=?, token=?, forwards=?, options=?, enabled=?, smart_group=?, updated_at=? WHERE id=?`,
		t.Name, t.Order, t.Entry, t.Exit, string(t.Transport), fb, string(t.Direction), t.EntryListen,
		t.CarrierPort, t.Token, fw, op, boolInt(t.Enabled), t.SmartGroup, time.Now().Unix(), t.ID)
	return err
}

// SetTunnelEnabled flips the operator's switch.
func (s *Store) SetTunnelEnabled(id string, enabled bool) error {
	res, err := s.db.Exec(`UPDATE tunnels SET enabled=?, updated_at=? WHERE id=?`, boolInt(enabled), time.Now().Unix(), id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// DeleteTunnel removes a tunnel.
func (s *Store) DeleteTunnel(id string) error {
	_, err := s.db.Exec(`DELETE FROM tunnels WHERE id=?`, id)
	return err
}

// TunnelsForServer returns the tunnels an agent must run.
func (s *Store) TunnelsForServer(id string) ([]model.Tunnel, error) {
	all, err := s.ListTunnels()
	if err != nil {
		return nil, err
	}
	var out []model.Tunnel
	for _, t := range all {
		if t.Entry == id || t.Exit == id {
			out = append(out, t)
		}
	}
	return out, nil
}

// ---- events -------------------------------------------------------------

// AddEvent appends one event.
func (s *Store) AddEvent(ev model.Event) {
	if ev.At.IsZero() {
		ev.At = time.Now()
	}
	if ev.Level == "" {
		ev.Level = "info"
	}
	_, _ = s.db.Exec(`INSERT INTO events(at,kind,level,subject,message,detail) VALUES(?,?,?,?,?,?)`,
		ev.At.Unix(), ev.Kind, ev.Level, ev.Subject, ev.Message, ev.Detail)
}

// ListEvents returns the newest events, optionally filtered.
func (s *Store) ListEvents(limit int, kind, subject string) ([]model.Event, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	q := `SELECT id,at,kind,level,subject,message,detail FROM events`
	var args []any
	var where []string
	if kind != "" {
		where = append(where, "kind=?")
		args = append(args, kind)
	}
	if subject != "" {
		where = append(where, `(subject=? OR subject=(SELECT name FROM tunnels WHERE id=?) OR subject=(SELECT name FROM servers WHERE id=?))`)
		args = append(args, subject, subject, subject)
	}
	if len(where) > 0 {
		q += " WHERE " + strings.Join(where, " AND ")
	}
	q += " ORDER BY id DESC LIMIT ?"
	args = append(args, limit)
	rows, err := s.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Event
	for rows.Next() {
		var ev model.Event
		var at int64
		if err := rows.Scan(&ev.ID, &at, &ev.Kind, &ev.Level, &ev.Subject, &ev.Message, &ev.Detail); err != nil {
			return nil, err
		}
		ev.At = time.Unix(at, 0)
		out = append(out, ev)
	}
	return out, rows.Err()
}

// PruneEvents drops events older than days.
func (s *Store) PruneEvents(days int) {
	if days <= 0 {
		return
	}
	_, _ = s.db.Exec(`DELETE FROM events WHERE at < ?`, time.Now().AddDate(0, 0, -days).Unix())
}

// ---- sessions -----------------------------------------------------------

// Session is an operator login.
type Session struct {
	ID        string
	CreatedAt time.Time
	LastSeen  time.Time
	IP        string
	UA        string
	CSRF      string
	Expires   time.Time
}

// CreateSession stores a session and returns its cookie value.
func (s *Store) CreateSession(ip, ua string) (cookie string, sess *Session, err error) {
	token := base64.RawURLEncoding.EncodeToString(randomBytes(32))
	csrf := base64.RawURLEncoding.EncodeToString(randomBytes(24))
	now := time.Now()
	exp := now.Add(14 * 24 * time.Hour)
	_, err = s.db.Exec(`INSERT INTO sessions(id,created_at,last_seen,ip,ua,csrf,expires) VALUES(?,?,?,?,?,?,?)`,
		HashToken(token), now.Unix(), now.Unix(), ip, truncate(ua, 200), csrf, exp.Unix())
	if err != nil {
		return "", nil, err
	}
	return token, &Session{ID: HashToken(token), CreatedAt: now, LastSeen: now, IP: ip, UA: ua, CSRF: csrf, Expires: exp}, nil
}

// GetSession looks up a cookie value.
func (s *Store) GetSession(cookie string) (*Session, error) {
	var sess Session
	var created, seen, exp int64
	err := s.db.QueryRow(`SELECT id,created_at,last_seen,ip,ua,csrf,expires FROM sessions WHERE id=?`, HashToken(cookie)).
		Scan(&sess.ID, &created, &seen, &sess.IP, &sess.UA, &sess.CSRF, &exp)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	sess.CreatedAt = time.Unix(created, 0)
	sess.LastSeen = time.Unix(seen, 0)
	sess.Expires = time.Unix(exp, 0)
	if time.Now().After(sess.Expires) {
		_ = s.DeleteSession(cookie)
		return nil, ErrNotFound
	}
	return &sess, nil
}

// TouchSession updates the last-seen time at most once a minute.
func (s *Store) TouchSession(id string) {
	_, _ = s.db.Exec(`UPDATE sessions SET last_seen=? WHERE id=? AND last_seen < ?`, time.Now().Unix(), id, time.Now().Add(-time.Minute).Unix())
}

// DeleteSession removes a session by cookie value.
func (s *Store) DeleteSession(cookie string) error {
	_, err := s.db.Exec(`DELETE FROM sessions WHERE id=?`, HashToken(cookie))
	return err
}

// DeleteSessionID removes a session by stored id.
func (s *Store) DeleteSessionID(id string) error {
	_, err := s.db.Exec(`DELETE FROM sessions WHERE id=?`, id)
	return err
}

// ListSessions returns active sessions.
func (s *Store) ListSessions() ([]Session, error) {
	rows, err := s.db.Query(`SELECT id,created_at,last_seen,ip,ua,csrf,expires FROM sessions WHERE expires > ? ORDER BY last_seen DESC`, time.Now().Unix())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Session
	for rows.Next() {
		var sess Session
		var created, seen, exp int64
		if err := rows.Scan(&sess.ID, &created, &seen, &sess.IP, &sess.UA, &sess.CSRF, &exp); err != nil {
			return nil, err
		}
		sess.CreatedAt = time.Unix(created, 0)
		sess.LastSeen = time.Unix(seen, 0)
		sess.Expires = time.Unix(exp, 0)
		out = append(out, sess)
	}
	return out, rows.Err()
}

// PruneSessions deletes expired sessions.
func (s *Store) PruneSessions() {
	_, _ = s.db.Exec(`DELETE FROM sessions WHERE expires < ?`, time.Now().Unix())
}

// ---- networks -----------------------------------------------------------

func scanNetwork(sc interface{ Scan(...any) error }) (*model.Network, error) {
	var n model.Network
	var kind string
	var created int64
	var enabled int
	err := sc.Scan(&n.ID, &n.Name, &kind, &n.A, &n.B, &n.AAddress, &n.BAddress,
		&n.AEndpoint, &n.BEndpoint, &n.VNI, &n.MTU, &enabled, &created)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	n.Kind, n.Enabled, n.CreatedAt = model.NetworkKind(kind), enabled != 0, time.Unix(created, 0)
	return &n, nil
}

const networkCols = `id, name, kind, a, b, a_address, b_address, a_endpoint, b_endpoint, vni, mtu, enabled, created_at`

// ListNetworks returns all private links, oldest first.
func (s *Store) ListNetworks() ([]model.Network, error) {
	rows, err := s.db.Query(`SELECT ` + networkCols + ` FROM networks ORDER BY created_at, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Network
	for rows.Next() {
		n, err := scanNetwork(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *n)
	}
	return out, rows.Err()
}

// GetNetwork returns one private link.
func (s *Store) GetNetwork(id string) (*model.Network, error) {
	return scanNetwork(s.db.QueryRow(`SELECT `+networkCols+` FROM networks WHERE id=?`, id))
}

// CreateNetwork stores a new private link.
func (s *Store) CreateNetwork(n model.Network) error {
	if n.ID == "" {
		n.ID = RandomID(5)
	}
	if n.CreatedAt.IsZero() {
		n.CreatedAt = time.Now()
	}
	if n.MTU == 0 {
		n.MTU = 1400
	}
	if n.Kind == "" {
		n.Kind = model.NetworkGRE
	}
	_, err := s.db.Exec(`INSERT INTO networks(`+networkCols+`) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		n.ID, n.Name, string(n.Kind), n.A, n.B, n.AAddress, n.BAddress, n.AEndpoint, n.BEndpoint,
		n.VNI, n.MTU, boolInt(n.Enabled), n.CreatedAt.Unix())
	return err
}

// UpdateNetwork replaces the editable fields of a link.
func (s *Store) UpdateNetwork(n model.Network) error {
	if n.MTU == 0 {
		n.MTU = 1400
	}
	_, err := s.db.Exec(`UPDATE networks SET name=?, kind=?, a=?, b=?, a_address=?, b_address=?,
		a_endpoint=?, b_endpoint=?, vni=?, mtu=?, enabled=? WHERE id=?`,
		n.Name, string(n.Kind), n.A, n.B, n.AAddress, n.BAddress, n.AEndpoint, n.BEndpoint,
		n.VNI, n.MTU, boolInt(n.Enabled), n.ID)
	return err
}

// SetNetworkEnabled toggles a link without deleting it.
func (s *Store) SetNetworkEnabled(id string, enabled bool) error {
	_, err := s.db.Exec(`UPDATE networks SET enabled=? WHERE id=?`, boolInt(enabled), id)
	return err
}

// DeleteNetwork removes a link.
func (s *Store) DeleteNetwork(id string) error {
	_, err := s.db.Exec(`DELETE FROM networks WHERE id=?`, id)
	return err
}

// ---- usage --------------------------------------------------------------

// AddUsage stores bytes into the minute and day buckets.
func (s *Store) AddUsage(tunnelID string, tx, rx int64) {
	if tx == 0 && rx == 0 {
		return
	}
	now := time.Now()
	minute := now.Unix() / 60 * 60
	day := now.Format("2006-01-02")
	_, _ = s.db.Exec(`INSERT INTO usage(tunnel_id,minute,tx,rx) VALUES(?,?,?,?)
		ON CONFLICT(tunnel_id,minute) DO UPDATE SET tx=tx+excluded.tx, rx=rx+excluded.rx`, tunnelID, minute, tx, rx)
	_, _ = s.db.Exec(`INSERT INTO usage_daily(tunnel_id,day,tx,rx) VALUES(?,?,?,?)
		ON CONFLICT(tunnel_id,day) DO UPDATE SET tx=tx+excluded.tx, rx=rx+excluded.rx`, tunnelID, day, tx, rx)
}

// UsagePoint is one point of the usage chart.
type UsagePoint struct {
	At int64 `json:"at"`
	Tx int64 `json:"tx"`
	Rx int64 `json:"rx"`
}

// UsageSeries returns per-minute usage for the last hours.
func (s *Store) UsageSeries(tunnelID string, hours int) ([]UsagePoint, error) {
	if hours <= 0 {
		hours = 24
	}
	since := time.Now().Add(-time.Duration(hours) * time.Hour).Unix()
	q := `SELECT minute,SUM(tx),SUM(rx) FROM usage WHERE minute>=?`
	args := []any{since}
	if tunnelID != "" {
		q += ` AND tunnel_id=?`
		args = append(args, tunnelID)
	}
	q += ` GROUP BY minute ORDER BY minute`
	rows, err := s.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []UsagePoint
	for rows.Next() {
		var p UsagePoint
		if err := rows.Scan(&p.At, &p.Tx, &p.Rx); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// UsageDaily returns the per-day totals for the last days.
func (s *Store) UsageDaily(tunnelID string, days int) ([]UsagePoint, error) {
	if days <= 0 {
		days = 7
	}
	since := time.Now().AddDate(0, 0, -days).Format("2006-01-02")
	q := `SELECT day,SUM(tx),SUM(rx) FROM usage_daily WHERE day>=?`
	args := []any{since}
	if tunnelID != "" {
		q += ` AND tunnel_id=?`
		args = append(args, tunnelID)
	}
	q += ` GROUP BY day ORDER BY day`
	rows, err := s.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []UsagePoint
	for rows.Next() {
		var day string
		var p UsagePoint
		if err := rows.Scan(&day, &p.Tx, &p.Rx); err != nil {
			return nil, err
		}
		if t, err := time.Parse("2006-01-02", day); err == nil {
			p.At = t.Unix()
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// UsageMonth returns the calendar-month totals for one tunnel.
func (s *Store) UsageMonth(tunnelID string) (tx, rx int64) {
	month := time.Now().Format("2006-01") + "-%"
	_ = s.db.QueryRow(`SELECT COALESCE(SUM(tx),0), COALESCE(SUM(rx),0) FROM usage_daily
		WHERE tunnel_id=? AND day LIKE ?`, tunnelID, month).Scan(&tx, &rx)
	return tx, rx
}

// UsageTotal returns the all-time totals for one tunnel ("" = all tunnels).
func (s *Store) UsageTotal(tunnelID string) (tx, rx int64) {
	q := `SELECT COALESCE(SUM(tx),0), COALESCE(SUM(rx),0) FROM usage_daily`
	var args []any
	if tunnelID != "" {
		q += ` WHERE tunnel_id=?`
		args = append(args, tunnelID)
	}
	_ = s.db.QueryRow(q, args...).Scan(&tx, &rx)
	return tx, rx
}

// quotaPeriod returns the [start, end) day bounds of the quota period that
// contains today for the given renewal day (1..28; 1 = calendar month).
func quotaPeriod(renewalDay int, now time.Time) (string, string) {
	if renewalDay < 1 || renewalDay > 28 {
		renewalDay = 1
	}
	start := time.Date(now.Year(), now.Month(), renewalDay, 0, 0, 0, 0, time.Local)
	if now.Day() < renewalDay {
		start = start.AddDate(0, -1, 0)
	}
	return start.Format("2006-01-02"), start.AddDate(0, 1, 0).Format("2006-01-02")
}

// UsagePeriod returns the totals for the quota period containing today.
func (s *Store) UsagePeriod(tunnelID string, renewalDay int) (tx, rx int64) {
	from, to := quotaPeriod(renewalDay, time.Now())
	_ = s.db.QueryRow(`SELECT COALESCE(SUM(tx),0), COALESCE(SUM(rx),0) FROM usage_daily
		WHERE tunnel_id=? AND day>=? AND day<?`, tunnelID, from, to).Scan(&tx, &rx)
	return tx, rx
}

// ResetUsage deletes every usage row for one tunnel ("" = all tunnels) and
// clears its quota-warning flags so a fresh period can warn again. Tunnels,
// servers and events are untouched.
func (s *Store) ResetUsage(tunnelID string) error {
	if tunnelID == "" {
		if _, err := s.db.Exec(`DELETE FROM usage`); err != nil {
			return err
		}
		if _, err := s.db.Exec(`DELETE FROM usage_daily`); err != nil {
			return err
		}
		_, err := s.db.Exec(`DELETE FROM settings WHERE k LIKE 'quota_warn_%'`)
		return err
	}
	if _, err := s.db.Exec(`DELETE FROM usage WHERE tunnel_id=?`, tunnelID); err != nil {
		return err
	}
	if _, err := s.db.Exec(`DELETE FROM usage_daily WHERE tunnel_id=?`, tunnelID); err != nil {
		return err
	}
	_, err := s.db.Exec(`DELETE FROM settings WHERE k LIKE ?`, "quota_warn_"+tunnelID+"_%")
	return err
}

// RenameTunnel changes only a tunnel's name. It never touches anything else,
// so the agents keep running the tunnel unchanged.
func (s *Store) RenameTunnel(id, name string) error {
	res, err := s.db.Exec(`UPDATE tunnels SET name=?, updated_at=? WHERE id=?`, name, time.Now().Unix(), id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// ReorderTunnels assigns positions 1..N to the given tunnel IDs, in order.
// The list must contain every tunnel exactly once.
func (s *Store) ReorderTunnels(ids []string) error {
	all, err := s.ListTunnels()
	if err != nil {
		return err
	}
	if len(ids) != len(all) {
		return fmt.Errorf("order must list all %d tunnels", len(all))
	}
	seen := map[string]bool{}
	for _, id := range ids {
		if seen[id] {
			return fmt.Errorf("tunnel %s listed twice", id)
		}
		seen[id] = true
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for i, id := range ids {
		res, err := tx.Exec(`UPDATE tunnels SET ord=?, updated_at=? WHERE id=?`, i+1, time.Now().Unix(), id)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return fmt.Errorf("tunnel %s not found", id)
		}
	}
	return tx.Commit()
}

// NetworkInUseByServer reports whether deleting a network would cut the
// address a server is reached at: true when a server's address is one of the
// network's own tunnel addresses (the /32s). The peer endpoints are the
// servers' public addresses by design and do not count.
func (s *Store) NetworkInUseByServer(n model.Network) (string, bool) {
	servers, err := s.ListServers()
	if err != nil {
		return "", false
	}
	addrs := map[string]bool{}
	for _, a := range []string{n.AAddress, n.BAddress} {
		if h := strings.TrimSpace(strings.TrimSuffix(a, "/32")); h != "" {
			addrs[h] = true
		}
	}
	for _, srv := range servers {
		if host := hostOf(srv.Address); addrs[host] {
			return srv.Name, true
		}
	}
	return "", false
}

// PruneUsage drops minute buckets older than days.
func (s *Store) PruneUsage(days int) {
	_, _ = s.db.Exec(`DELETE FROM usage WHERE minute < ?`, time.Now().AddDate(0, 0, -days).Unix())
}

// ---- commands -----------------------------------------------------------

// Command is a one-off instruction queued for one agent.
type Command struct {
	ID        string          `json:"id"`
	ServerID  string          `json:"server_id"`
	Kind      string          `json:"kind"`
	Payload   json.RawMessage `json:"payload,omitempty"`
	CreatedAt time.Time       `json:"created_at"`
	Done      bool            `json:"done"`
	Result    string          `json:"result,omitempty"`
}

// EnqueueCommand queues a command and returns its ID.
func (s *Store) EnqueueCommand(serverID, kind string, payload any) (string, error) {
	id := RandomID(8)
	pj, _ := json.Marshal(payload)
	_, err := s.db.Exec(`INSERT INTO commands(id,server_id,kind,payload,created_at) VALUES(?,?,?,?,?)`,
		id, serverID, kind, string(pj), time.Now().Unix())
	return id, err
}

// PendingCommands returns the commands an agent has not answered yet.
func (s *Store) PendingCommands(serverID string) ([]Command, error) {
	rows, err := s.db.Query(`SELECT id,server_id,kind,payload,created_at FROM commands WHERE server_id=? AND done=0 ORDER BY created_at LIMIT 20`, serverID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Command
	for rows.Next() {
		var c Command
		var at int64
		var payload string
		if err := rows.Scan(&c.ID, &c.ServerID, &c.Kind, &payload, &at); err != nil {
			return nil, err
		}
		c.Payload = json.RawMessage(payload)
		c.CreatedAt = time.Unix(at, 0)
		out = append(out, c)
	}
	return out, rows.Err()
}

// CompleteCommand stores a result.
func (s *Store) CompleteCommand(id, result string) error {
	_, err := s.db.Exec(`UPDATE commands SET done=1, result=? WHERE id=?`, truncate(result, 20000), id)
	return err
}

// CommandResult returns a finished command.
func (s *Store) CommandResult(id string) (*Command, error) {
	var c Command
	var at int64
	var payload, result string
	var done int
	err := s.db.QueryRow(`SELECT id,server_id,kind,payload,created_at,done,result FROM commands WHERE id=?`, id).
		Scan(&c.ID, &c.ServerID, &c.Kind, &payload, &at, &done, &result)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	c.Payload = json.RawMessage(payload)
	c.Done = done == 1
	c.Result = result
	c.CreatedAt = time.Unix(at, 0)
	return &c, nil
}

// ---- enrollment ---------------------------------------------------------

// CreateEnrollment makes a one-time install token bound to one server.
func (s *Store) CreateEnrollment(serverID string, ttl time.Duration) (string, error) {
	token := "g7e_" + base64.RawURLEncoding.EncodeToString(randomBytes(18))
	_, err := s.db.Exec(`INSERT INTO enrollments(id,token_hash,server_id,expires,created_at) VALUES(?,?,?,?,?)`,
		RandomID(6), HashToken(token), serverID, time.Now().Add(ttl).Unix(), time.Now().Unix())
	return token, err
}

// ConsumeEnrollment validates and burns a one-time token, returning the
// server it was issued for.
func (s *Store) ConsumeEnrollment(token string) (string, error) {
	var hint string
	var id string
	err := s.db.QueryRow(`SELECT id,server_id FROM enrollments WHERE token_hash=? AND used_at=0 AND expires>?`, HashToken(token), time.Now().Unix()).
		Scan(&id, &hint)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", err
	}
	res, err := s.db.Exec(`UPDATE enrollments SET used_at=? WHERE id=? AND used_at=0`, time.Now().Unix(), id)
	if err != nil {
		return "", err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return "", ErrNotFound
	}
	return hint, nil
}

// ---- misc ---------------------------------------------------------------

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}

// sortedKeys is used by the backup module for deterministic output.
func sortedKeys(m map[string]string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
