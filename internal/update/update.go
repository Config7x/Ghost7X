// Package update implements Ghost7X self-update: manifest fetch, version
// comparison, checksum (and optional signature) verification, binary swaps with
// a stored .previous copy, and the rollback helper that restores the previous
// build when the new one does not come up healthy.
package update

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// Artifact is one downloadable binary.
type Artifact struct {
	URL    string `json:"url"`
	SHA256 string `json:"sha256"`
	Size   int64  `json:"size,omitempty"`
}

// Manifest is what an update feed serves, one section per channel.
type Manifest struct {
	Version string   `json:"version"`
	Channel string   `json:"channel"`
	Notes   string   `json:"notes,omitempty"`
	Panel   Artifact `json:"panel"`
	Agent   Artifact `json:"agent"`
	// Sig is an optional base64 ed25519 signature over the manifest body by
	// the release key; checked when the panel has an update_pubkey setting.
	Sig string `json:"sig,omitempty"`
}

// ErrNoManifest is returned when no update feed is configured.
var ErrNoManifest = errors.New("no update manifest URL configured")

// Fetch downloads and decodes a manifest for one channel. The channel section
// replaces the top level when the feed is keyed by channel:
// {"stable": {...}, "beta": {...}}.
func Fetch(ctx context.Context, url, channel string) (Manifest, []byte, error) {
	if url == "" {
		return Manifest{}, nil, ErrNoManifest
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return Manifest{}, nil, err
	}
	client := &http.Client{Timeout: 20 * time.Second}
	res, err := client.Do(req)
	if err != nil {
		return Manifest{}, nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return Manifest{}, nil, fmt.Errorf("manifest: %s", res.Status)
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, 4<<20))
	if err != nil {
		return Manifest{}, nil, err
	}
	var byChannel map[string]json.RawMessage
	if err := json.Unmarshal(body, &byChannel); err == nil {
		if raw, ok := byChannel[channel]; ok {
			var m Manifest
			if err := json.Unmarshal(raw, &m); err != nil {
				return Manifest{}, body, err
			}
			m.Channel = channel
			return m, raw, nil
		}
	}
	var m Manifest
	if err := json.Unmarshal(body, &m); err != nil {
		return Manifest{}, body, err
	}
	if m.Channel == "" {
		m.Channel = channel
	}
	return m, body, nil
}

// VerifySignature checks the manifest signature when a public key is
// configured (base64, 32 bytes).
func VerifySignature(pubkeyB64 string, body []byte, sigB64 string) error {
	if pubkeyB64 == "" {
		return nil
	}
	if sigB64 == "" {
		return errors.New("manifest is not signed")
	}
	pub, err := base64.StdEncoding.DecodeString(pubkeyB64)
	if err != nil || len(pub) != ed25519.PublicKeySize {
		return errors.New("update_pubkey is not a valid ed25519 public key")
	}
	sig, err := base64.StdEncoding.DecodeString(sigB64)
	if err != nil {
		return errors.New("manifest signature is not base64")
	}
	if !ed25519.Verify(ed25519.PublicKey(pub), body, sig) {
		return errors.New("manifest signature does not verify")
	}
	return nil
}

// Compare returns -1, 0 or 1 comparing dotted numeric versions ("0.2.0").
// A pre-release suffix (-beta.1) makes the same core version newer than the
// release only when both have suffixes; otherwise the plain release wins.
func Compare(a, b string) int {
	ap, apre := splitPre(a)
	bp, bpre := splitPre(b)
	an, bn := numbers(ap), numbers(bp)
	for i := 0; i < len(an) || i < len(bn); i++ {
		var x, y int
		if i < len(an) {
			x = an[i]
		}
		if i < len(bn) {
			y = bn[i]
		}
		if x != y {
			if x < y {
				return -1
			}
			return 1
		}
	}
	switch {
	case apre == "" && bpre != "":
		return 1
	case apre != "" && bpre == "":
		return -1
	}
	return comparePre(apre, bpre)
}

// comparePre compares two pre-release strings token by token so beta.2 sorts
// before beta.10.
func comparePre(a, b string) int {
	at, bt := strings.FieldsFunc(a, func(r rune) bool { return r == '.' || r == '-' }), strings.FieldsFunc(b, func(r rune) bool { return r == '.' || r == '-' })
	for i := 0; i < len(at) || i < len(bt); i++ {
		if i >= len(at) {
			return -1
		}
		if i >= len(bt) {
			return 1
		}
		an, aerr := strconv.Atoi(at[i])
		bn, berr := strconv.Atoi(bt[i])
		if aerr == nil && berr == nil {
			if an != bn {
				if an < bn {
					return -1
				}
				return 1
			}
			continue
		}
		if at[i] != bt[i] {
			if at[i] < bt[i] {
				return -1
			}
			return 1
		}
	}
	return 0
}

func splitPre(v string) (string, string) {
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	if i := strings.IndexAny(v, "-+"); i >= 0 {
		return v[:i], v[i+1:]
	}
	return v, ""
}

func numbers(v string) []int {
	parts := strings.Split(v, ".")
	out := make([]int, len(parts))
	for i, p := range parts {
		n, _ := strconv.Atoi(strings.TrimFunc(p, func(r rune) bool { return r < '0' || r > '9' }))
		out[i] = n
	}
	return out
}

// MajorChanged reports whether moving from `from` to `to` is a major-version
// jump, which the panel requires an explicit confirmation for.
func MajorChanged(from, to string) bool {
	a, _ := splitPre(from)
	b, _ := splitPre(to)
	an, bn := numbers(a), numbers(b)
	if len(an) == 0 || len(bn) == 0 {
		return false
	}
	return bn[0] > an[0]
}

// Download fetches an artifact into dir and verifies its SHA-256. The file is
// created with mode 0755 and renamed into place only after the check passes.
func Download(ctx context.Context, art Artifact, dir string) (string, error) {
	if art.URL == "" || art.SHA256 == "" {
		return "", errors.New("artifact has no URL or checksum")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, art.URL, nil)
	if err != nil {
		return "", err
	}
	client := &http.Client{Timeout: 10 * time.Minute}
	res, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return "", fmt.Errorf("download: %s", res.Status)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	tmp, err := os.CreateTemp(dir, ".download-*")
	if err != nil {
		return "", err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	h := sha256.New()
	if _, err := io.Copy(io.MultiWriter(tmp, h), io.LimitReader(res.Body, 512<<20)); err != nil {
		tmp.Close()
		return "", err
	}
	if err := tmp.Close(); err != nil {
		return "", err
	}
	got := hex.EncodeToString(h.Sum(nil))
	if !strings.EqualFold(got, art.SHA256) {
		return "", fmt.Errorf("checksum mismatch: got %s want %s", got, art.SHA256)
	}
	if err := os.Chmod(tmpName, 0o755); err != nil {
		return "", err
	}
	dst := filepath.Join(dir, filepath.Base(art.URL))
	if dst == dir {
		dst = filepath.Join(dir, "ghost7x-download")
	}
	if err := os.Rename(tmpName, dst); err != nil {
		return "", err
	}
	return dst, nil
}

// Swap installs newBin over bin, keeping the previous build beside it as
// <bin>.previous.
func Swap(bin, newBin string) error {
	prev := bin + ".previous"
	_ = os.Remove(prev)
	if err := os.Rename(bin, prev); err != nil && !os.IsNotExist(err) {
		return err
	}
	if err := copyFile(newBin, bin, 0o755); err != nil {
		_ = os.Rename(prev, bin)
		return err
	}
	return nil
}

// Revert restores <bin>.previous over bin.
func Revert(bin string) error {
	prev := bin + ".previous"
	if _, err := os.Stat(prev); err != nil {
		return err
	}
	return copyFile(prev, bin, 0o755)
}

func copyFile(src, dst string, mode os.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.CreateTemp(filepath.Dir(dst), "."+filepath.Base(dst)+"-*")
	if err != nil {
		return err
	}
	tmp := out.Name()
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		os.Remove(tmp)
		return err
	}
	if err := out.Chmod(mode); err != nil {
		out.Close()
		os.Remove(tmp)
		return err
	}
	if err := out.Close(); err != nil {
		os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, dst); err != nil {
		os.Remove(tmp)
		return err
	}
	return nil
}

// Plan is what the helper process is told to do.
type Plan struct {
	OldPID     int      `json:"old_pid"`
	Binary     string   `json:"binary"`
	NewBinary  string   `json:"new_binary"`
	Args       []string `json:"args"`
	HealthURL  string   `json:"health_url"`
	RollbackIn int      `json:"rollback_seconds"` // default 30
	LogFile    string   `json:"log_file,omitempty"`
}

// RunHelper is the update helper: it waits for the old panel to exit, swaps the
// binary, starts the new one and rolls back when health does not answer within
// the rollback window. It is meant to run detached from the panel.
func RunHelper(plan Plan) error {
	logf := func(format string, args ...any) {
		line := fmt.Sprintf(format, args...)
		if plan.LogFile != "" {
			if f, err := os.OpenFile(plan.LogFile, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600); err == nil {
				fmt.Fprintf(f, "%s update-helper: %s\n", time.Now().UTC().Format(time.RFC3339), line)
				f.Close()
				return
			}
		}
		fmt.Fprintln(os.Stderr, "update-helper:", line)
	}
	deadline := time.Now().Add(15 * time.Second)
	for plan.OldPID > 0 && time.Now().Before(deadline) {
		if processGone(plan.OldPID) {
			break
		}
		time.Sleep(200 * time.Millisecond)
	}
	if err := Swap(plan.Binary, plan.NewBinary); err != nil {
		return fmt.Errorf("swap: %w", err)
	}
	logf("installed %s", plan.NewBinary)
	cmd := exec.Command(plan.Binary, plan.Args...)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		logf("start new binary: %v, rolling back", err)
		return rollbackAndRestart(plan, logf)
	}
	wait := plan.RollbackIn
	if wait <= 0 {
		wait = 30
	}
	deadline = time.Now().Add(time.Duration(wait) * time.Second)
	for time.Now().Before(deadline) {
		if healthy(plan.HealthURL) {
			logf("new binary is healthy")
			return nil
		}
		time.Sleep(time.Second)
	}
	logf("new binary did not become healthy in %ds, rolling back", wait)
	_ = cmd.Process.Kill()
	return rollbackAndRestart(plan, logf)
}

func rollbackAndRestart(plan Plan, logf func(string, ...any)) error {
	if err := Revert(plan.Binary); err != nil {
		return fmt.Errorf("rollback: %w", err)
	}
	logf("restored previous binary")
	cmd := exec.Command(plan.Binary, plan.Args...)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	return cmd.Start()
}

func healthy(url string) bool {
	if url == "" {
		return true
	}
	client := &http.Client{Timeout: 3 * time.Second}
	res, err := client.Get(url)
	if err != nil {
		return false
	}
	defer res.Body.Close()
	return res.StatusCode == http.StatusOK
}

func processGone(pid int) bool {
	proc, err := os.FindProcess(pid)
	if err != nil {
		return true
	}
	return proc.Signal(syscall.Signal(0)) != nil
}
