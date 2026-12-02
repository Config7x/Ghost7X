package panel

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestEnsureMenuTokenCreatesRootOnlyFileAndIsStable(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, menuTokenFile)
	tok, err := ensureMenuToken(path)
	if err != nil {
		t.Fatalf("ensureMenuToken: %v", err)
	}
	if len(tok) < 32 {
		t.Fatalf("token too short: %q", tok)
	}
	fi, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if fi.Mode().Perm() != 0o600 {
		t.Fatalf("mode = %v, want 0600", fi.Mode().Perm())
	}
	again, err := ensureMenuToken(path)
	if err != nil || again != tok {
		t.Fatalf("token changed on second call: %q vs %q (%v)", again, tok, err)
	}
}

func TestLocalAdminRequiresLoopbackAndToken(t *testing.T) {
	a := &App{menuToken: "secret-token"}
	mk := func(remote, header string) *http.Request {
		r := httptest.NewRequest(http.MethodGet, "/api/state", nil)
		r.RemoteAddr = remote
		if header != "" {
			r.Header.Set("Authorization", header)
		}
		return r
	}
	if !a.localAdmin(mk("127.0.0.1:5000", "Bearer secret-token")) {
		t.Fatal("loopback with the right token was rejected")
	}
	if !a.localAdmin(mk("[::1]:5000", "Bearer secret-token")) {
		t.Fatal("IPv6 loopback with the right token was rejected")
	}
	if a.localAdmin(mk("127.0.0.1:5000", "Bearer wrong")) {
		t.Fatal("a wrong token was accepted")
	}
	if a.localAdmin(mk("10.0.0.5:5000", "Bearer secret-token")) {
		t.Fatal("a remote address was accepted")
	}
	if a.localAdmin(mk("127.0.0.1:5000", "")) {
		t.Fatal("a request without a token was accepted")
	}
}

func TestLocalAdminDisabledWithoutToken(t *testing.T) {
	a := &App{}
	r := httptest.NewRequest(http.MethodGet, "/api/state", nil)
	r.RemoteAddr = "127.0.0.1:5000"
	r.Header.Set("Authorization", "Bearer anything")
	if a.localAdmin(r) {
		t.Fatal("an app without a menu token accepted a bearer header")
	}
}

func TestRequireAuthLetsTheMenuInWithoutASession(t *testing.T) {
	a := &App{menuToken: "tok"}
	h := a.requireAuth(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("ok"))
	})
	r := httptest.NewRequest(http.MethodGet, "/api/state", nil)
	r.RemoteAddr = "127.0.0.1:5000"
	r.Header.Set("Authorization", "Bearer tok")
	rec := httptest.NewRecorder()
	h(rec, r)
	if rec.Code != 200 || rec.Body.String() != "ok" {
		t.Fatalf("menu request = %d %q", rec.Code, rec.Body.String())
	}

	// The same request from a remote address gets the normal auth failure.
	remote := httptest.NewRequest(http.MethodGet, "/api/state", nil)
	remote.RemoteAddr = "203.0.113.9:5000"
	remote.Header.Set("Authorization", "Bearer tok")
	rec = httptest.NewRecorder()
	h(rec, remote)
	if rec.Code == 200 {
		t.Fatal("a remote request with the menu token was let through")
	}
}
