package panel

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func writeSelfSigned(t *testing.T, dir, name string, serial int64) (string, string) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("key: %v", err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(serial),
		Subject:      pkix.Name{CommonName: name},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
		DNSNames:     []string{name},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatalf("cert: %v", err)
	}
	certPath := filepath.Join(dir, name+".crt")
	keyPath := filepath.Join(dir, name+".key")
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	keyDER, _ := x509.MarshalECPrivateKey(key)
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER})
	if err := os.WriteFile(certPath, certPEM, 0o600); err != nil {
		t.Fatalf("write cert: %v", err)
	}
	if err := os.WriteFile(keyPath, keyPEM, 0o600); err != nil {
		t.Fatalf("write key: %v", err)
	}
	return certPath, keyPath
}

// TestCertWatcherReloads proves a renewed certificate on disk is served
// without restarting the panel.
func TestCertWatcherReloads(t *testing.T) {
	dir := t.TempDir()
	certPath, keyPath := writeSelfSigned(t, dir, "panel", 1)
	w, err := newCertWatcher(certPath, keyPath)
	if err != nil {
		t.Fatalf("newCertWatcher: %v", err)
	}
	first, err := w.GetCertificate(&tls.ClientHelloInfo{})
	if err != nil {
		t.Fatalf("GetCertificate: %v", err)
	}
	if first.Leaf != nil && first.Leaf.SerialNumber.Int64() == 2 {
		t.Fatalf("unexpected serial before reload")
	}

	time.Sleep(20 * time.Millisecond)
	writeSelfSigned(t, dir, "panel", 2)
	second, err := w.GetCertificate(&tls.ClientHelloInfo{})
	if err != nil {
		t.Fatalf("GetCertificate after reload: %v", err)
	}
	leaf, err := x509.ParseCertificate(second.Certificate[0])
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if leaf.SerialNumber.Int64() != 2 {
		t.Fatalf("certificate was not reloaded, serial %s", leaf.SerialNumber)
	}
}

func TestCertWatcherMissingFiles(t *testing.T) {
	if _, err := newCertWatcher(filepath.Join(t.TempDir(), "nope.crt"), filepath.Join(t.TempDir(), "nope.key")); err == nil {
		t.Fatalf("a missing certificate must fail at startup")
	}
}
