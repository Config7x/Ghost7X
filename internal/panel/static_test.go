package panel

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestPanelServesUIAssets pins the contract the browser needs: the index page
// loads /static/style.css and /static/app.js, and the favicon must resolve.
func TestPanelServesUIAssets(t *testing.T) {
	srv, _ := testPanel(t)

	cases := []struct{ path, ctype, marker string }{
		{"/static/app.js", "text/javascript", "Ghost7X"},
		{"/static/style.css", "text/css", "--"},
		{"/favicon.ico", "image/svg+xml", "<svg"},
	}
	for _, tc := range cases {
		resp, err := http.Get(srv.URL + tc.path)
		if err != nil {
			t.Fatalf("%s: %v", tc.path, err)
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("%s: got %d, want 200", tc.path, resp.StatusCode)
		}
		if ct := resp.Header.Get("Content-Type"); !strings.Contains(ct, tc.ctype) {
			t.Fatalf("%s: content-type %q, want %q", tc.path, ct, tc.ctype)
		}
		if !strings.Contains(string(body), tc.marker) {
			t.Fatalf("%s: body does not contain %q", tc.path, tc.marker)
		}
	}

	resp, err := http.Get(srv.URL + "/index.html")
	if err != nil {
		t.Fatalf("index: %v", err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(body), "/static/app.js") {
		t.Fatalf("index page: %d, body lacks app.js", resp.StatusCode)
	}

	for _, bad := range []string{"/static/", "/static/nope.js"} {
		resp, err := http.Get(srv.URL + bad)
		if err != nil {
			t.Fatalf("%s: %v", bad, err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusNotFound {
			t.Fatalf("%s: got %d, want 404", bad, resp.StatusCode)
		}
	}

	// Path traversal is rejected by the handler itself, before any lookup.
	req := httptest.NewRequest("GET", "/static/app.js", nil)
	req.URL.Path = "/static/../panel.db"
	rec := httptest.NewRecorder()
	(&App{}).serveStatic(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("traversal path: got %d, want 404", rec.Code)
	}
}
