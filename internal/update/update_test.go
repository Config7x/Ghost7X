package update

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestCompareAndMajor(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"0.1.0", "0.2.0", -1},
		{"0.2.0", "0.2.0", 0},
		{"1.0.0", "0.9.9", 1},
		{"0.2.0", "0.2.0-beta.1", 1},
		{"0.2.0-beta.2", "0.2.0-beta.10", -1},
		{"v0.3", "0.3.0", 0},
	}
	for _, c := range cases {
		if got := Compare(c.a, c.b); got != c.want {
			t.Errorf("Compare(%q,%q)=%d want %d", c.a, c.b, got, c.want)
		}
	}
	if !MajorChanged("0.9.9", "1.0.0") {
		t.Error("1.0.0 from 0.9.9 must count as major")
	}
	if MajorChanged("1.0.0", "1.1.0") {
		t.Error("minor update flagged as major")
	}
}

func TestFetchChannelAndSignature(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	section := []byte(`{"version":"0.3.0","panel":{"url":"http://x/p","sha256":"aa"},"agent":{"url":"http://x/a","sha256":"bb"}}`)
	sig := base64.StdEncoding.EncodeToString(ed25519.Sign(priv, section))
	body := `{"stable":` + string(section) + `,"sig":"` + sig + `"}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(body))
	}))
	defer srv.Close()

	m, _, err := Fetch(t.Context(), srv.URL, "stable")
	if err != nil {
		t.Fatal(err)
	}
	if m.Version != "0.3.0" || m.Channel != "stable" {
		t.Fatalf("manifest %+v", m)
	}
	pubB64 := base64.StdEncoding.EncodeToString(pub)
	if err := VerifySignature(pubB64, section, sig); err != nil {
		t.Fatalf("valid signature rejected: %v", err)
	}
	if err := VerifySignature(pubB64, []byte(`{"version":"9.9"}`), sig); err == nil {
		t.Fatal("tampered manifest accepted")
	}
	if err := VerifySignature(pubB64, section, ""); err == nil {
		t.Fatal("unsigned manifest accepted with a key configured")
	}
}

func TestDownloadVerifiesChecksum(t *testing.T) {
	payload := []byte("#!/bin/sh\necho hi\n")
	sum := sha256.Sum256(payload)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write(payload)
	}))
	defer srv.Close()
	dir := t.TempDir()
	good := Artifact{URL: srv.URL + "/agent", SHA256: hex.EncodeToString(sum[:])}
	path, err := Download(t.Context(), good, dir)
	if err != nil {
		t.Fatalf("good download: %v", err)
	}
	if fi, err := os.Stat(path); err != nil || fi.Mode().Perm()&0o100 == 0 {
		t.Fatalf("downloaded binary not executable: %v", err)
	}
	bad := Artifact{URL: srv.URL + "/agent", SHA256: "00" + hex.EncodeToString(sum[:])[2:]}
	if _, err := Download(t.Context(), bad, dir); err == nil {
		t.Fatal("checksum mismatch accepted")
	}
}

func TestSwapAndRevert(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "panel")
	newBin := filepath.Join(dir, "panel.new")
	os.WriteFile(bin, []byte("old"), 0o755)
	os.WriteFile(newBin, []byte("new"), 0o755)
	if err := Swap(bin, newBin); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(bin); string(b) != "new" {
		t.Fatalf("binary not swapped: %q", b)
	}
	if b, _ := os.ReadFile(bin + ".previous"); string(b) != "old" {
		t.Fatalf("previous not kept: %q", b)
	}
	if err := Revert(bin); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(bin); string(b) != "old" {
		t.Fatalf("revert failed: %q", b)
	}
}
