package panel

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// The on-server terminal menu (`ghost7x menu`) needs to read the panel's state
// and act on it without asking for the admin password. The panel therefore
// keeps a random local token in its data directory (mode 0600, root only) and
// accepts it only from a loopback address, with no CSRF and no cookie. Holding
// that file is equivalent to root on the box, which is the same trust level the
// menu already runs with.
const (
	// menuTokenFile is the local admin token the menu reads.
	menuTokenFile = "menu.token"
	// menuAddrFile records the listen address the menu should dial.
	menuAddrFile = "menu.addr"
)

// loadLocalAdmin prepares the menu credentials in the data directory.
func (a *App) loadLocalAdmin() {
	tok, err := ensureMenuToken(filepath.Join(a.cfg.DataDir, menuTokenFile))
	if err != nil {
		a.log.Printf("menu token: %v", err)
		return
	}
	a.menuToken = tok
	addr := filepath.Join(a.cfg.DataDir, menuAddrFile)
	if err := os.WriteFile(addr, []byte(a.cfg.Listen+"\n"), 0o600); err != nil {
		a.log.Printf("menu address: %v", err)
	}
}

// ensureMenuToken reads the token file or creates it with 32 random bytes.
func ensureMenuToken(path string) (string, error) {
	if b, err := os.ReadFile(path); err == nil {
		tok := strings.TrimSpace(string(b))
		if len(tok) >= 32 {
			return tok, nil
		}
	}
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	tok := hex.EncodeToString(buf)
	if err := os.WriteFile(path, []byte(tok+"\n"), 0o600); err != nil {
		return "", err
	}
	if err := os.Chmod(path, 0o600); err != nil {
		return "", err
	}
	return tok, nil
}

// localAdmin reports whether the request carries the menu token from loopback.
func (a *App) localAdmin(r *http.Request) bool {
	if a.menuToken == "" {
		return false
	}
	if !isLoopback(r.RemoteAddr) {
		return false
	}
	h := r.Header.Get("Authorization")
	const prefix = "Bearer "
	if !strings.HasPrefix(h, prefix) {
		return false
	}
	got := strings.TrimSpace(strings.TrimPrefix(h, prefix))
	return subtle.ConstantTimeCompare([]byte(got), []byte(a.menuToken)) == 1
}

// isLoopback reports whether an address in host:port form is local.
func isLoopback(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		host = addr
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
