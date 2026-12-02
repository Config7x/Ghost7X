package panel

import (
	"bytes"
	"context"
	"crypto/rand"
	"embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"ghost7x/internal/model"
	"ghost7x/internal/version"

	"golang.org/x/crypto/acme/autocert"
)

//go:embed all:web
var webFS embed.FS

// Config is the panel's runtime configuration.
type Config struct {
	Listen     string
	DataDir    string
	DBPath     string
	SecretPath string // optional path prefix, e.g. "/a7f3c1"
	TLSCert    string
	TLSKey     string
	TrustProxy bool
	Version    string
}

// App is the panel application: HTTP handlers plus the background monitors.
type App struct {
	cfg   Config
	store *Store
	hub   *Hub
	limit *loginLimiter
	log   *log.Logger

	srv       *http.Server
	started   time.Time
	certWatch *certWatcher
	acme      *autocert.Manager
	stopOnce  sync.Once
	cancel    context.CancelFunc

	modulesMu sync.RWMutex
	modules   map[string]Module

	usageLast map[string]usagePair

	// Alert state: first-seen down time per tunnel/server, whether the
	// delayed down alert already fired for the current episode, down
	// timestamps in the last hour (unstable detection) and streams-full
	// warnings already sent.
	alertMu         sync.Mutex
	downSince       map[string]time.Time
	downAlerted     map[string]bool
	downHistory     map[string][]time.Time
	unstableAlerted map[string]time.Time
	streamFullWarn  map[string]bool

	// restartLast records the last scheduled auto-restart per tunnel.
	restartMu   sync.Mutex
	restartLast map[string]time.Time

	// menuToken authorises the on-server terminal menu from loopback.
	menuToken string
}

// Module is a panel module (for example the Telegram bot). A module failing
// must never take the panel or the tunnels down, so modules are started in
// their own goroutines and their panics are recovered.
type Module interface {
	Name() string
	Start(ctx context.Context, app *App) error
	Stop()
}

// New builds the panel.
func New(cfg Config, logger *log.Logger) (*App, error) {
	if cfg.Listen == "" {
		cfg.Listen = ":8080"
	}
	if cfg.DataDir == "" {
		cfg.DataDir = "."
	}
	if cfg.DBPath == "" {
		cfg.DBPath = filepath.Join(cfg.DataDir, "panel.db")
	}
	if cfg.Version == "" {
		cfg.Version = version.Version
	}
	if logger == nil {
		logger = log.New(os.Stdout, "panel ", log.LstdFlags|log.Lmsgprefix)
	}
	st, err := Open(cfg.DBPath)
	if err != nil {
		return nil, err
	}
	// The panel listen address can come from a setting (applied on the next
	// panel restart): it only applies when the listen address is still the
	// default — an explicit -listen flag or GHOST7X_LISTEN wins.
	if cfg.Listen == ":8080" {
		if v := st.Setting("panel_listen"); v != "" {
			cfg.Listen = v
		}
	}
	a := &App{
		cfg:     cfg,
		store:   st,
		hub:     NewHub(),
		limit:   newLoginLimiter(),
		log:     logger,
		started: time.Now(),
		modules: map[string]Module{},
	}
	a.loadLocalAdmin()
	return a, nil
}

// Store exposes the store to modules.
func (a *App) Store() *Store { return a.store }

// Hub exposes the live hub to modules.
func (a *App) Hub() *Hub { return a.hub }

// Logger returns the panel logger.
func (a *App) Logger() *log.Logger { return a.log }

// RegisterModule adds a module before Serve starts it.
func (a *App) RegisterModule(m Module) {
	a.modulesMu.Lock()
	a.modules[m.Name()] = m
	a.modulesMu.Unlock()
}

// Handler builds the HTTP handler (routes, auth, static files).
func (a *App) Handler() http.Handler {
	mux := http.NewServeMux()
	a.routes(mux)
	var h http.Handler = mux
	if a.cfg.SecretPath != "" {
		prefix := "/" + strings.Trim(a.cfg.SecretPath, "/")
		inner := h
		h = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == prefix || strings.HasPrefix(r.URL.Path, prefix+"/") {
				r2 := r.Clone(r.Context())
				r2.URL.Path = strings.TrimPrefix(r.URL.Path, prefix)
				if r2.URL.Path == "" {
					r2.URL.Path = "/"
				}
				inner.ServeHTTP(w, r2)
				return
			}
			http.NotFound(w, r)
		})
	}
	return a.securityHeaders(h)
}

func (a *App) securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy",
			"default-src 'self'; img-src 'self' data:; style-src 'self' 'unsafe-inline'; script-src 'self'; connect-src 'self'; font-src 'self' data:; base-uri 'none'; form-action 'self'")
		if a.tlsActive() {
			w.Header().Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}
		next.ServeHTTP(w, r)
	})
}

// Serve starts the HTTP server and the background monitors and blocks.
func (a *App) Serve() error {
	ctx, cancel := context.WithCancel(context.Background())
	a.cancel = cancel
	a.startModules(ctx)
	go a.monitor(ctx)
	go a.reverseLoop(ctx)

	addr := a.cfg.Listen
	a.srv = &http.Server{
		Addr:              addr,
		Handler:           a.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       120 * time.Second,
		ErrorLog:          a.log,
	}
	var err error
	tlsCfg, terr := a.tlsSetup()
	if terr != nil {
		return terr
	}
	if tlsCfg != nil {
		a.srv.TLSConfig = tlsCfg
		if a.acme != nil {
			// ACME HTTP-01 challenges and HTTPS redirects on :80.
			go func() {
				if err := http.ListenAndServe(":80", a.acme.HTTPHandler(nil)); err != nil {
					a.log.Printf("acme http listener: %v", err)
				}
			}()
		}
		err = a.srv.ListenAndServeTLS("", "")
	} else {
		err = a.srv.ListenAndServe()
	}
	if err == http.ErrServerClosed {
		return nil
	}
	return err
}

// Shutdown stops the server and every module.
func (a *App) Shutdown(ctx context.Context) error {
	a.stopOnce.Do(func() {
		if a.cancel != nil {
			a.cancel()
		}
		a.modulesMu.RLock()
		for _, m := range a.modules {
			m.Stop()
		}
		a.modulesMu.RUnlock()
		if a.srv != nil {
			_ = a.srv.Shutdown(ctx)
		}
		_ = a.store.Close()
	})
	return nil
}

func (a *App) startModules(ctx context.Context) {
	a.modulesMu.RLock()
	defer a.modulesMu.RUnlock()
	for _, m := range a.modules {
		m := m
		go func() {
			defer func() {
				if r := recover(); r != nil {
					a.log.Printf("module %s panicked: %v (panel keeps running)", m.Name(), r)
				}
			}()
			if err := m.Start(ctx, a); err != nil {
				a.log.Printf("module %s: %v (panel keeps running)", m.Name(), err)
			}
		}()
	}
}

// monitor runs the health ticks: offline detection, tunnel transitions,
// usage flush and retention pruning.
func (a *App) monitor(ctx context.Context) {
	offline := time.NewTicker(10 * time.Second)
	tunnelTick := time.NewTicker(15 * time.Second)
	quotaTick := time.NewTicker(60 * time.Second)
	restartTick := time.NewTicker(60 * time.Second)
	updateTick := time.NewTicker(24 * time.Hour)
	prune := time.NewTicker(6 * time.Hour)
	defer offline.Stop()
	defer tunnelTick.Stop()
	defer quotaTick.Stop()
	defer restartTick.Stop()
	defer updateTick.Stop()
	defer prune.Stop()

	lastStates := map[string]model.TunnelState{}
	for {
		select {
		case <-ctx.Done():
			return
		case <-offline.C:
			a.checkOffline()
		case <-tunnelTick.C:
			a.checkTunnels(lastStates)
			a.flushUsage()
		case <-quotaTick.C:
			a.enforceQuotas()
		case <-restartTick.C:
			a.checkRestartTimers()
		case <-updateTick.C:
			a.checkUpdateDaily()
		case <-prune.C:
			days := a.retentionDays()
			a.store.PruneEvents(days)
			a.store.PruneSessions()
			a.store.PruneUsage(days)
		}
	}
}

// checkUpdateDaily runs the update check once a day and tells the operator
// once per version when an update is available.
func (a *App) checkUpdateDaily() {
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	chk := a.checkUpdate(ctx)
	if chk.Error != "" || !chk.Available {
		return
	}
	if a.store.Setting("update_notified_version") == chk.Manifest.Version {
		return
	}
	_ = a.store.SetSetting("update_notified_version", chk.Manifest.Version)
	a.store.AddEvent(model.Event{Kind: "update", Level: "info", Message: "update available: " + chk.Manifest.Version})
	a.notifyTelegram("⬆️ به‌روزرسانی " + chk.Manifest.Version + " در دسترس است")
}

func (a *App) checkOffline() {
	list, err := a.store.OfflineSince(25 * time.Second)
	if err != nil {
		return
	}
	for _, srv := range list {
		_ = a.store.SetOffline(srv.ID)
		a.store.AddEvent(model.Event{Kind: "server", Level: "error", Subject: srv.ID, Message: srv.Name + " went offline"})
		a.hub.Publish("event", map[string]any{"kind": "server", "level": "error", "message": srv.Name + " went offline"})
		if a.alertKindEnabled("alert_down") && !a.inQuietPeriod() {
			a.notifyTelegram(fmt.Sprintf("⚠️ سرور %s آفلاین شد", srv.Name))
		}
	}
}

// checkRestartTimers restarts tunnels whose RestartEveryMinutes interval
// has elapsed. The timer is per tunnel, counts from the last restart (or
// from creation on the first run), and only fires for enabled tunnels.
func (a *App) checkRestartTimers() {
	tunnels, err := a.store.ListTunnels()
	if err != nil {
		return
	}
	now := time.Now()
	for _, t := range tunnels {
		mins := t.Options.RestartEveryMinutes
		if mins <= 0 || !t.Enabled {
			continue
		}
		a.restartMu.Lock()
		if a.restartLast == nil {
			a.restartLast = map[string]time.Time{}
		}
		last, ok := a.restartLast[t.ID]
		if !ok {
			last = t.CreatedAt
		}
		next := last.Add(time.Duration(mins) * time.Minute)
		if now.Before(next) {
			a.restartMu.Unlock()
			continue
		}
		a.restartLast[t.ID] = now
		a.restartMu.Unlock()
		for _, srv := range []string{t.Entry, t.Exit} {
			_, _ = a.store.EnqueueCommand(srv, "restart_tunnel", map[string]string{"tunnel_id": t.ID})
		}
		a.store.AddEvent(model.Event{Kind: "tunnel", Level: "info", Subject: t.ID,
			Message: fmt.Sprintf("tunnel %s auto-restarted (every %d minutes)", t.Name, mins)})
		a.hub.Bump()
	}
}

// restartTimes returns the last and next scheduled auto-restart for a tunnel.
func (a *App) restartTimes(t model.Tunnel) (last, next time.Time) {
	mins := t.Options.RestartEveryMinutes
	if mins <= 0 {
		return time.Time{}, time.Time{}
	}
	a.restartMu.Lock()
	defer a.restartMu.Unlock()
	if a.restartLast != nil {
		if v, ok := a.restartLast[t.ID]; ok {
			last = v
		}
	}
	if last.IsZero() {
		last = t.CreatedAt
	}
	return last, last.Add(time.Duration(mins) * time.Minute)
}

// enforceQuotas turns a tunnel off when its quota-period traffic passes the
// configured quota and warns once at the configured percentage.
func (a *App) enforceQuotas() {
	tunnels, err := a.store.ListTunnels()
	if err != nil {
		return
	}
	for _, t := range tunnels {
		o := t.Options.Effective()
		if o.QuotaGB <= 0 || !t.Enabled {
			continue
		}
		tx, rx := a.store.UsagePeriod(t.ID, o.QuotaRenewalDayEff())
		var used int64
		switch o.QuotaDirectionEff() {
		case "upload":
			used = tx
		case "download":
			used = rx
		default:
			used = tx + rx
		}
		quota := int64(o.QuotaGB * 1e9)
		if quota <= 0 {
			continue
		}
		pct := used * 100 / quota
		day := o.QuotaRenewalDayEff()
		warnKey := fmt.Sprintf("quota_warn_%s_%d_%s", t.ID, day, time.Now().Format("2006-01"))
		switch {
		case used >= quota:
			if err := a.store.SetTunnelEnabled(t.ID, false); err != nil {
				continue
			}
			// The tunnel's desired state changed: wake the agents' long
			// poll at once (heartbeats alone no longer bump the revision).
			a.hub.Bump()
			a.store.AddEvent(model.Event{Kind: "tunnel", Level: "error", Subject: t.ID,
				Message: fmt.Sprintf("%s reached its monthly quota (%.1f GB) and was turned off", t.Name, o.QuotaGB)})
			a.hub.Publish("event", map[string]any{"kind": "tunnel", "level": "error",
				"message": t.Name + " به سقف مصرف ماهانه رسید و خاموش شد"})
			a.notifyTelegram(fmt.Sprintf("⛔️ تونل «%s» به سقف مصرف ماهانه (%.1f گیگابایت) رسید و خاموش شد", t.Name, o.QuotaGB))
		case pct >= int64(a.quotaWarnPct()):
			if a.store.Setting(warnKey) == "1" {
				continue
			}
			_ = a.store.SetSetting(warnKey, "1")
			a.store.AddEvent(model.Event{Kind: "tunnel", Level: "warn", Subject: t.ID,
				Message: fmt.Sprintf("%s is at %d%% of its monthly quota", t.Name, pct)})
			a.notifyTelegram(fmt.Sprintf("⚠️ تونل «%s» به %d%% سهمیه ماهانه رسید", t.Name, pct))
		}
	}
}

// ---- HTTP helpers -------------------------------------------------------

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	enc := json.NewEncoder(w)
	_ = enc.Encode(v)
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}

func marshalJSON(v any) ([]byte, bool) {
	b, err := json.Marshal(v)
	return b, err == nil
}

func readJSON(r *http.Request, v any) error {
	defer r.Body.Close()
	dec := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return fmt.Errorf("bad request body: %w", err)
	}
	return nil
}

func clientIP(r *http.Request, trustProxy bool) string {
	if trustProxy {
		if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
			parts := strings.Split(xff, ",")
			return strings.TrimSpace(parts[0])
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// tlsActive reports whether this panel is actually serving TLS right now:
// flag files, a settings (own) certificate already loaded by tlsSetup, or
// ACME. The old check looked only at the -tls-cert flag, so a panel on ACME
// or an own certificate served Secure cookies as if it were plain HTTP.
// It deliberately does NOT look at the panel_tls_cert setting itself: the
// setting only takes effect on the next restart (when tlsSetup loads it),
// and reading it here would flip the session cookie name the moment the
// operator pastes a certificate, logging them out mid-session.
func (a *App) tlsActive() bool {
	if a.cfg.TLSCert != "" && a.cfg.TLSKey != "" {
		return true
	}
	if a.certWatch != nil || a.acme != nil {
		return true
	}
	return false
}

func (a *App) secureCookie() bool {
	return a.tlsActive()
}

func (a *App) cookieName() string {
	if a.secureCookie() {
		return "__Host-g7x_session"
	}
	return "g7x_session"
}

func (a *App) setSessionCookie(w http.ResponseWriter, token string, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name:     a.cookieName(),
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		Secure:   a.secureCookie(),
		MaxAge:   maxAge,
	})
}

// currentSession returns the logged-in session or nil.
func (a *App) currentSession(r *http.Request) *Session {
	c, err := r.Cookie(a.cookieName())
	if err != nil || c.Value == "" {
		return nil
	}
	sess, err := a.store.GetSession(c.Value)
	if err != nil {
		return nil
	}
	a.store.TouchSession(sess.ID)
	return sess
}

// requireAuth wraps a handler with the session and CSRF checks. The terminal
// menu authenticates with the local token instead of a session.
func (a *App) requireAuth(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if a.localAdmin(r) {
			h(w, r)
			return
		}
		sess := a.currentSession(r)
		if sess == nil {
			writeErr(w, http.StatusUnauthorized, "login required")
			return
		}
		switch r.Method {
		case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
			if r.Header.Get("X-CSRF") != sess.CSRF {
				writeErr(w, http.StatusForbidden, "invalid CSRF token")
				return
			}
		}
		h(w, r)
	}
}

// ---- routing ------------------------------------------------------------

func (a *App) routes(mux *http.ServeMux) {
	// Static assets and the single-page app.
	mux.HandleFunc("GET /static/", a.serveStatic)
	mux.HandleFunc("GET /", a.serveIndex)
	mux.HandleFunc("GET /favicon.ico", a.serveFavicon)

	// Public auth endpoints.
	mux.HandleFunc("GET /api/session", a.handleSession)
	mux.HandleFunc("POST /api/setup", a.handleSetup)
	mux.HandleFunc("POST /api/login", a.handleLogin)
	mux.HandleFunc("POST /api/logout", a.requireAuth(a.handleLogout))

	// Authenticated panel API.
	mux.HandleFunc("GET /api/state", a.requireAuth(a.handleState))
	mux.HandleFunc("GET /api/stream", a.requireAuth(a.handleStream))
	mux.HandleFunc("GET /api/events", a.requireAuth(a.handleEvents))

	mux.HandleFunc("GET /api/servers", a.requireAuth(a.handleServers))
	mux.HandleFunc("POST /api/servers", a.requireAuth(a.handleCreateServer))
	mux.HandleFunc("PUT /api/servers/{id}", a.requireAuth(a.handleUpdateServer))
	mux.HandleFunc("DELETE /api/servers/{id}", a.requireAuth(a.handleDeleteServer))
	mux.HandleFunc("POST /api/servers/{id}/enroll", a.requireAuth(a.handleEnrollCommand))
	mux.HandleFunc("POST /api/servers/{id}/reconnect", a.requireAuth(a.handleReconnect))
	mux.HandleFunc("POST /api/servers/{id}/reverse", a.requireAuth(a.handleSetReverse))
	mux.HandleFunc("POST /api/servers/{id}/rotate", a.requireAuth(a.handleRotateSecret))
	mux.HandleFunc("GET /api/servers/{id}/logs", a.requireAuth(a.handleServerLogs))
	mux.HandleFunc("GET /api/update/check", a.requireAuth(a.handleUpdateCheck))
	mux.HandleFunc("POST /api/update/apply", a.requireAuth(a.handleUpdateApply))

	mux.HandleFunc("GET /api/tunnels", a.requireAuth(a.handleTunnels))
	mux.HandleFunc("POST /api/tunnels", a.requireAuth(a.handleCreateTunnel))
	mux.HandleFunc("POST /api/tunnels/order", a.requireAuth(a.handleTunnelsOrder))
	mux.HandleFunc("POST /api/tunnels/preflight", a.requireAuth(a.handlePreflight))
	mux.HandleFunc("PUT /api/tunnels/{id}", a.requireAuth(a.handleUpdateTunnel))
	mux.HandleFunc("DELETE /api/tunnels/{id}", a.requireAuth(a.handleDeleteTunnel))
	mux.HandleFunc("POST /api/tunnels/{id}/toggle", a.requireAuth(a.handleToggleTunnel))
	mux.HandleFunc("POST /api/tunnels/{id}/restart", a.requireAuth(a.handleRestartTunnel))
	mux.HandleFunc("POST /api/tunnels/{id}/speedtest", a.requireAuth(a.handleSpeedtest))
	mux.HandleFunc("GET /api/networks", a.requireAuth(a.handleListNetworks))
	mux.HandleFunc("POST /api/networks", a.requireAuth(a.handleCreateNetwork))
	mux.HandleFunc("PUT /api/networks/{id}", a.requireAuth(a.handleUpdateNetwork))
	mux.HandleFunc("DELETE /api/networks/{id}", a.requireAuth(a.handleDeleteNetwork))
	mux.HandleFunc("POST /api/networks/{id}/toggle", a.requireAuth(a.handleToggleNetwork))
	mux.HandleFunc("POST /api/linktest", a.requireAuth(a.handleLinktest))
	mux.HandleFunc("GET /api/tunnels/{id}/logs", a.requireAuth(a.handleTunnelLogs))
	mux.HandleFunc("GET /api/tunnels/{id}", a.requireAuth(a.handleTunnel))

	mux.HandleFunc("GET /api/health", a.requireAuth(a.handleHealth))
	mux.HandleFunc("POST /api/health/diagnose", a.requireAuth(a.handleDiagnose))
	mux.HandleFunc("GET /api/commands/{id}", a.requireAuth(a.handleCommandResult))

	mux.HandleFunc("GET /api/usage", a.requireAuth(a.handleUsage))
	mux.HandleFunc("DELETE /api/usage", a.requireAuth(a.handleResetUsage))

	mux.HandleFunc("GET /api/settings", a.requireAuth(a.handleGetSettings))
	mux.HandleFunc("PUT /api/settings", a.requireAuth(a.handlePutSettings))
	mux.HandleFunc("POST /api/password", a.requireAuth(a.handleChangePassword))
	mux.HandleFunc("GET /api/sessions", a.requireAuth(a.handleSessions))
	mux.HandleFunc("DELETE /api/sessions/{id}", a.requireAuth(a.handleKillSession))
	mux.HandleFunc("POST /api/backup/export", a.requireAuth(a.handleBackupExport))
	mux.HandleFunc("POST /api/backup/import", a.requireAuth(a.handleBackupImport))
	mux.HandleFunc("GET /api/telegram", a.requireAuth(a.handleTelegramStatus))
	mux.HandleFunc("POST /api/telegram/pair", a.requireAuth(a.handleTelegramPair))
	mux.HandleFunc("POST /api/telegram/test", a.requireAuth(a.handleTelegramTest))

	// Agent API (token authenticated, no cookies, no CSRF).
	mux.HandleFunc("POST /api/agent/enroll", a.handleAgentEnroll)
	mux.HandleFunc("POST /api/agent/sync", a.handleAgentSync)

	// Installer and agent binaries for one-command setup.
	mux.HandleFunc("GET /install.sh", a.handleInstallScript)
	mux.HandleFunc("GET /download/{file}", a.handleDownload)
}

func (a *App) serveStatic(w http.ResponseWriter, r *http.Request) {
	p := strings.TrimPrefix(r.URL.Path, "/static/")
	if p == "" || strings.Contains(p, "..") || strings.ContainsAny(p, "/\\") {
		http.NotFound(w, r)
		return
	}
	data, err := webFS.ReadFile("web/" + p)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", staticType(p))
	w.Header().Set("Cache-Control", "no-cache")
	http.ServeContent(w, r, p, a.started, bytes.NewReader(data))
}

func staticType(name string) string {
	switch filepath.Ext(name) {
	case ".js":
		return "text/javascript; charset=utf-8"
	case ".css":
		return "text/css; charset=utf-8"
	case ".svg":
		return "image/svg+xml"
	case ".json":
		return "application/json"
	case ".woff2":
		return "font/woff2"
	default:
		return "application/octet-stream"
	}
}

func (a *App) serveIndex(w http.ResponseWriter, r *http.Request) {
	if strings.HasPrefix(r.URL.Path, "/api/") {
		http.NotFound(w, r)
		return
	}
	data, err := webFS.ReadFile("web/index.html")
	if err != nil {
		http.Error(w, "panel assets missing", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	_, _ = w.Write(data)
}

func (a *App) serveFavicon(w http.ResponseWriter, r *http.Request) {
	data, err := webFS.ReadFile("web/favicon.svg")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "image/svg+xml")
	_, _ = w.Write(data)
}

// ---- auth handlers ------------------------------------------------------

func (a *App) handleSession(w http.ResponseWriter, r *http.Request) {
	sess := a.currentSession(r)
	settings := a.store.AllSettings()
	resp := map[string]any{
		"setup_needed":  a.store.Setting("admin_hash") == "",
		"authenticated": sess != nil,
		"version":       a.cfg.Version,
		"lang":          settingOr(settings, "language", "fa"),
		"csrf":          "",
	}
	if sess != nil {
		resp["csrf"] = sess.CSRF
		resp["ip"] = sess.IP
	}
	writeJSON(w, 200, resp)
}

func settingOr(m map[string]string, k, def string) string {
	if v := m[k]; v != "" {
		return v
	}
	return def
}

func (a *App) handleSetup(w http.ResponseWriter, r *http.Request) {
	if a.store.Setting("admin_hash") != "" {
		writeErr(w, http.StatusConflict, "the panel is already set up")
		return
	}
	var body struct {
		Password string `json:"password"`
		Language string `json:"language"`
	}
	if err := readJSON(r, &body); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	hash, err := HashPassword(body.Password)
	if err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	if err := a.store.SetSetting("admin_hash", hash); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	if body.Language == "fa" || body.Language == "en" {
		_ = a.store.SetSetting("language", body.Language)
	}
	a.store.AddEvent(model.Event{Kind: "auth", Level: "info", Message: "panel set up"})
	cookie, sess, err := a.store.CreateSession(clientIP(r, a.cfg.TrustProxy), r.UserAgent())
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	a.setSessionCookie(w, cookie, 14*24*3600)
	writeJSON(w, 200, map[string]any{"csrf": sess.CSRF})
}

func (a *App) handleLogin(w http.ResponseWriter, r *http.Request) {
	ip := clientIP(r, a.cfg.TrustProxy)
	if !a.limit.allowed(ip) {
		w.Header().Set("Retry-After", strconv.Itoa(int(a.limit.retryAfter(ip).Seconds())))
		writeErr(w, http.StatusTooManyRequests, "too many attempts, try again later")
		return
	}
	var body struct {
		Password string `json:"password"`
	}
	if err := readJSON(r, &body); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	hash := a.store.Setting("admin_hash")
	if hash == "" {
		writeErr(w, http.StatusPreconditionFailed, "setup required")
		return
	}
	if !VerifyPassword(hash, body.Password) {
		a.limit.fail(ip)
		a.store.AddEvent(model.Event{Kind: "auth", Level: "warn", Message: "failed login from " + ip})
		writeErr(w, http.StatusUnauthorized, "wrong password")
		return
	}
	a.limit.reset(ip)
	cookie, sess, err := a.store.CreateSession(ip, r.UserAgent())
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	a.setSessionCookie(w, cookie, 14*24*3600)
	writeJSON(w, 200, map[string]any{"csrf": sess.CSRF})
}

func (a *App) handleLogout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(a.cookieName()); err == nil {
		_ = a.store.DeleteSession(c.Value)
	}
	a.setSessionCookie(w, "", -1)
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// ---- state --------------------------------------------------------------

type tunnelView struct {
	model.Tunnel
	Status  model.TunnelStatus            `json:"status"`
	Sides   map[string]model.TunnelStatus `json:"sides"`
	Health  TunnelHealth                  `json:"health"`
	TodayTx int64                         `json:"today_tx"`
	TodayRx int64                         `json:"today_rx"`
	MonthTx int64                         `json:"month_tx"`
	MonthRx int64                         `json:"month_rx"`
	// QuotaBytes is the quota-period cap in bytes (0 = no quota);
	// UsedBytes is the period usage counted toward it, QuotaPct its share.
	QuotaBytes int64 `json:"quota_bytes"`
	UsedBytes  int64 `json:"used_bytes"`
	QuotaPct   int64 `json:"quota_pct"`
	// LastRestart / NextRestart are the scheduled auto-restart times
	// (zero when no restart interval is set).
	LastRestart time.Time `json:"last_restart,omitempty"`
	NextRestart time.Time `json:"next_restart,omitempty"`
	Problems    []string  `json:"problems,omitempty"`
}

type networkView struct {
	model.Network
	AName  string              `json:"a_name,omitempty"`
	BName  string              `json:"b_name,omitempty"`
	Status model.NetworkStatus `json:"status"`
}

type stateResponse struct {
	Servers  []model.Server `json:"servers"`
	Tunnels  []tunnelView   `json:"tunnels"`
	Networks []networkView  `json:"networks"`
	Events   []model.Event  `json:"events"`
	Usage    UsageSummary   `json:"usage"`
	Info     map[string]any `json:"info"`
}

// UsageSummary is the dashboard's traffic strip.
type UsageSummary struct {
	TodayTx int64        `json:"today_tx"`
	TodayRx int64        `json:"today_rx"`
	Series  []UsagePoint `json:"series"`
}

func (a *App) buildState() stateResponse {
	servers, _ := a.store.ListServers()
	tunnels, _ := a.store.ListTunnels()
	events, _ := a.store.ListEvents(40, "", "")
	reports := a.hub.Reports()

	srvByID := map[string]model.Server{}
	for _, s := range servers {
		srvByID[s.ID] = s
	}
	// Attach the agent process memory from the last report (not stored).
	for id, rep := range reports {
		if s, ok := srvByID[id]; ok {
			s.AgentRSSMB = rep.AgentRSSMB
			srvByID[id] = s
		}
	}
	for i := range servers {
		if s, ok := srvByID[servers[i].ID]; ok {
			servers[i] = s
		}
	}

	var out []tunnelView
	var todayTx, todayRx int64
	for _, t := range tunnels {
		v := tunnelView{Tunnel: t, Sides: map[string]model.TunnelStatus{}}
		v.Problems = t.Validate()
		for _, side := range []string{t.Entry, t.Exit} {
			if r, ok := reports[side]; ok {
				for _, ts := range r.Tunnels {
					if ts.ID == t.ID {
						ts.Name = t.Name
						v.Sides[side] = ts
					}
				}
			}
		}
		v.Status = aggregateStatus(t, srvByID, v.Sides)
		if daily, err := a.store.UsageDaily(t.ID, 1); err == nil && len(daily) > 0 {
			v.TodayTx, v.TodayRx = daily[len(daily)-1].Tx, daily[len(daily)-1].Rx
		}
		v.MonthTx, v.MonthRx = a.store.UsageMonth(t.ID)
		if o := t.Options.Effective(); o.QuotaGB > 0 {
			v.QuotaBytes = int64(o.QuotaGB * 1e9)
			periodTx, periodRx := a.store.UsagePeriod(t.ID, o.QuotaRenewalDayEff())
			switch o.QuotaDirectionEff() {
			case "upload":
				v.UsedBytes = periodTx
			case "download":
				v.UsedBytes = periodRx
			default:
				v.UsedBytes = periodTx + periodRx
			}
			if v.QuotaBytes > 0 {
				v.QuotaPct = v.UsedBytes * 100 / v.QuotaBytes
			}
		}
		v.LastRestart, v.NextRestart = a.restartTimes(t)
		todayTx += v.TodayTx
		todayRx += v.TodayRx
		v.Health = a.computeTunnelHealth(t, srvByID, v.Sides)
		out = append(out, v)
	}
	series, _ := a.store.UsageSeries("", 24)
	nets, _ := a.store.ListNetworks()
	var netViews []networkView
	for _, n := range nets {
		nv := networkView{Network: n, Status: model.NetworkStatus{ID: n.ID, State: "down"}}
		nv.AName, nv.BName = srvByID[n.A].Name, srvByID[n.B].Name
		for _, rep := range reports {
			for _, ns := range rep.Networks {
				if ns.ID == n.ID && srvByID[rep.ServerID].ID != "" &&
					(rep.ServerID == n.A || rep.ServerID == n.B) {
					nv.Status = ns
				}
			}
		}
		netViews = append(netViews, nv)
	}
	return stateResponse{
		Servers:  servers,
		Tunnels:  out,
		Networks: netViews,
		Events:   events,
		Usage:    UsageSummary{TodayTx: todayTx, TodayRx: todayRx, Series: series},
		Info: map[string]any{
			"version":     a.cfg.Version,
			"uptime_sec":  int64(time.Since(a.started).Seconds()),
			"secret_path": a.cfg.SecretPath != "",
			"modules":     a.moduleNames(),
			"panel_tls":   a.secureCookie(),
		},
	}
}

func (a *App) moduleNames() []string {
	a.modulesMu.RLock()
	defer a.modulesMu.RUnlock()
	out := make([]string, 0, len(a.modules))
	for name, m := range a.modules {
		if ms, ok := m.(interface{ Enabled() bool }); ok && !ms.Enabled() {
			continue
		}
		out = append(out, name)
	}
	return out
}

func (a *App) handleState(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, a.buildState())
}

// handleStream pushes state snapshots over Server-Sent Events.
func (a *App) handleStream(w http.ResponseWriter, r *http.Request) {
	fl, ok := w.(http.Flusher)
	if !ok {
		writeErr(w, 500, "streaming unsupported")
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Accel-Buffering", "no")
	ch, unsub := a.hub.Subscribe()
	defer unsub()

	sendState := func() bool {
		b, err := json.Marshal(a.buildState())
		if err != nil {
			return false
		}
		if _, err := fmt.Fprintf(w, "event: state\ndata: %s\n\n", b); err != nil {
			return false
		}
		fl.Flush()
		return true
	}
	if !sendState() {
		return
	}
	tick := time.NewTicker(3 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-tick.C:
			if !sendState() {
				return
			}
		case msg, ok := <-ch:
			if !ok {
				return
			}
			if _, err := w.Write(msg); err != nil {
				return
			}
			fl.Flush()
		}
	}
}

func (a *App) handleEvents(w http.ResponseWriter, r *http.Request) {
	kind := r.URL.Query().Get("kind")
	subject := r.URL.Query().Get("subject")
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	ev, err := a.store.ListEvents(limit, kind, subject)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, ev)
}

// notifyTelegram is implemented by the Telegram module through this hook so
// the panel has no hard dependency on it.
var (
	telegramMu   sync.RWMutex
	telegramHook func(msg string)
)

// setTelegramHook installs the alert sink; nil turns alerting off.
func setTelegramHook(f func(msg string)) {
	telegramMu.Lock()
	telegramHook = f
	telegramMu.Unlock()
}

func (a *App) notifyTelegram(msg string) {
	telegramMu.RLock()
	h := telegramHook
	telegramMu.RUnlock()
	if h != nil {
		h(msg)
	}
}

func (a *App) telegramAlerting() bool {
	telegramMu.RLock()
	defer telegramMu.RUnlock()
	return telegramHook != nil
}

func randomHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "0000"
	}
	return hex.EncodeToString(b)
}
