package panel

import (
	"crypto/tls"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"time"

	"golang.org/x/crypto/acme/autocert"
)

// certWatcher serves a certificate from disk and reloads it when the files
// change, so renewals apply without a restart (SIGHUP forces a check too).
type certWatcher struct {
	certPath, keyPath string
	mu                sync.Mutex
	cert              *tls.Certificate
	certMod, keyMod   time.Time
}

func newCertWatcher(certPath, keyPath string) (*certWatcher, error) {
	w := &certWatcher{certPath: certPath, keyPath: keyPath}
	if err := w.reload(); err != nil {
		return nil, err
	}
	return w, nil
}

func (w *certWatcher) reload() error {
	cert, err := tls.LoadX509KeyPair(w.certPath, w.keyPath)
	if err != nil {
		return err
	}
	w.mu.Lock()
	w.cert = &cert
	if st, err := os.Stat(w.certPath); err == nil {
		w.certMod = st.ModTime()
	}
	if st, err := os.Stat(w.keyPath); err == nil {
		w.keyMod = st.ModTime()
	}
	w.mu.Unlock()
	return nil
}

func (w *certWatcher) refreshIfChanged() {
	certStat, err1 := os.Stat(w.certPath)
	keyStat, err2 := os.Stat(w.keyPath)
	if err1 != nil || err2 != nil {
		return
	}
	w.mu.Lock()
	changed := !certStat.ModTime().Equal(w.certMod) || !keyStat.ModTime().Equal(w.keyMod)
	w.mu.Unlock()
	if changed {
		_ = w.reload()
	}
}

// GetCertificate is the tls.Config hook.
func (w *certWatcher) GetCertificate(*tls.ClientHelloInfo) (*tls.Certificate, error) {
	w.refreshIfChanged()
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.cert == nil {
		return nil, errors.New("no certificate loaded")
	}
	return w.cert, nil
}

// ReloadCertificates forces a certificate reload when file mode is used.
func (a *App) ReloadCertificates() error {
	if a.certWatch == nil {
		return nil
	}
	return a.certWatch.reload()
}

// tlsSetup returns the TLS config: files first, then ACME when a domain is
// configured, and nil when the panel is meant to run plain HTTP.
func (a *App) tlsSetup() (*tls.Config, error) {
	if a.cfg.TLSCert != "" && a.cfg.TLSKey != "" {
		w, err := newCertWatcher(a.cfg.TLSCert, a.cfg.TLSKey)
		if err != nil {
			return nil, err
		}
		a.certWatch = w
		return &tls.Config{MinVersion: tls.VersionTLS12, GetCertificate: w.GetCertificate, NextProtos: []string{"h2", "http/1.1"}}, nil
	}
	domain := a.store.Setting("panel_domain")
	if domain == "" || a.store.Setting("panel_acme") == "0" {
		return nil, nil
	}
	m := &autocert.Manager{
		Prompt:     autocert.AcceptTOS,
		HostPolicy: autocert.HostWhitelist(domain),
		Cache:      autocert.DirCache(filepath.Join(a.cfg.DataDir, "acme")),
		Email:      a.store.Setting("panel_email"),
	}
	a.acme = m
	return m.TLSConfig(), nil
}
