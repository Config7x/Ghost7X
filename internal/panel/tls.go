package panel

import (
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"os"
	"path/filepath"
	"strings"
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

// tlsSetup returns the TLS config: flag files first, then the operator's
// own certificate pasted into settings, then ACME when a domain is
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
	if a.store.Setting("panel_tls_cert") != "" && a.store.Setting("panel_tls_key") != "" {
		if err := a.writeOwnCertFiles(); err != nil {
			return nil, err
		}
		w, err := newCertWatcher(a.ownCertPath(), a.ownKeyPath())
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

// ownCertPath / ownKeyPath are where a pasted own certificate lives on disk.
func (a *App) ownCertPath() string { return filepath.Join(a.cfg.DataDir, "tls", "own-cert.pem") }
func (a *App) ownKeyPath() string  { return filepath.Join(a.cfg.DataDir, "tls", "own-key.pem") }

// writeOwnCertFiles writes the settings certificate/key to disk (0600) when
// both are set. Files are only rewritten when the content changed, so the
// watcher does not reload spuriously.
func (a *App) writeOwnCertFiles() error {
	certPEM := a.store.Setting("panel_tls_cert")
	keyPEM := a.store.Setting("panel_tls_key")
	if certPEM == "" || keyPEM == "" {
		return nil
	}
	if _, err := tls.X509KeyPair([]byte(certPEM), []byte(keyPEM)); err != nil {
		return err
	}
	dir := filepath.Join(a.cfg.DataDir, "tls")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	for _, item := range []struct{ path, data string }{
		{a.ownCertPath(), certPEM},
		{a.ownKeyPath(), keyPEM},
	} {
		if old, err := os.ReadFile(item.path); err == nil && string(old) == item.data {
			continue
		}
		if err := os.WriteFile(item.path, []byte(item.data), 0o600); err != nil {
			return err
		}
	}
	return nil
}

// validateOwnCertPair checks a settings update that touches the own
// certificate: the effective pair must parse, and exactly one half set is
// an error. Masked ("saved:…") values mean "keep what is stored".
func (a *App) validateOwnCertPair(body map[string]string) error {
	cert, key := a.store.Setting("panel_tls_cert"), a.store.Setting("panel_tls_key")
	if v, ok := body["panel_tls_cert"]; ok && !strings.HasPrefix(v, "saved:") {
		cert = v
	}
	if v, ok := body["panel_tls_key"]; ok && !strings.HasPrefix(v, "saved:") {
		key = v
	}
	if cert == "" && key == "" {
		return nil
	}
	if cert == "" || key == "" {
		return errors.New("panel_tls_cert and panel_tls_key must be set together")
	}
	if _, err := tls.X509KeyPair([]byte(cert), []byte(key)); err != nil {
		return errors.New("panel certificate and key do not form a valid pair: " + err.Error())
	}
	return nil
}

// certFingerprint returns a short fingerprint of a PEM certificate for the
// settings view, so the UI can show "a certificate is set" without ever
// echoing the certificate itself.
func certFingerprint(certPEM string) string {
	block, _ := pem.Decode([]byte(certPEM))
	if block == nil {
		return "set"
	}
	sum := sha256.Sum256(block.Bytes)
	return hex.EncodeToString(sum[:8])
}
