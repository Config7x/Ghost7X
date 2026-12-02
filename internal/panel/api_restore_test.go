package panel

import (
	"encoding/json"
	"net/http"
	"testing"
)

// TestPanelBackupExportImportRoundTrip walks the journey the settings page
// performs: export with a passphrase, download the JSON envelope, then restore
// it by posting the file text back as "file".
func TestPanelBackupExportImportRoundTrip(t *testing.T) {
	srv, app := testPanel(t)
	c := newClient(t, srv.URL)
	c.setup("correct-horse-battery")

	code, body := c.do("POST", "/api/servers", map[string]any{"name": "edge-1", "address": "203.0.113.10", "role": "entry"}, nil)
	if code != http.StatusCreated {
		t.Fatalf("create server: got %d (%v)", code, body)
	}

	const pass = "correct horse battery staple"
	code, env := c.do("POST", "/api/backup/export", map[string]string{"passphrase": pass}, nil)
	if code != http.StatusOK {
		t.Fatalf("export: got %d (%v)", code, env)
	}
	for _, k := range []string{"format", "salt", "nonce", "data"} {
		if s, _ := env[k].(string); s == "" {
			t.Fatalf("export envelope missing %q: %v", k, env)
		}
	}
	fileText, err := json.Marshal(env)
	if err != nil {
		t.Fatalf("marshal backup: %v", err)
	}

	// Lose the data the way an operator would: delete the server, then restore.
	var serverID string
	if err := app.store.db.QueryRow(`SELECT id FROM servers WHERE name = 'edge-1'`).Scan(&serverID); err != nil {
		t.Fatalf("lookup server: %v", err)
	}
	if code, body := c.do("DELETE", "/api/servers/"+serverID, nil, nil); code != 200 && code != 204 {
		t.Fatalf("delete server: %d %v", code, body)
	}

	// A wrong passphrase must be refused, not silently ignored.
	code, body = c.do("POST", "/api/backup/import", map[string]any{"passphrase": "wrong passphrase here", "file": string(fileText)}, nil)
	if code != http.StatusBadRequest {
		t.Fatalf("import with wrong passphrase: got %d, want 400 (%v)", code, body)
	}

	code, body = c.do("POST", "/api/backup/import", map[string]any{"passphrase": pass, "file": string(fileText)}, nil)
	if code != http.StatusOK {
		t.Fatalf("import: got %d (%v)", code, body)
	}
	if n, _ := body["servers"].(float64); n != 1 {
		t.Fatalf("import restored %v servers, want 1 (%v)", body["servers"], body)
	}
	var name string
	if err := app.store.db.QueryRow(`SELECT name FROM servers WHERE id = ?`, serverID).Scan(&name); err != nil {
		t.Fatalf("restored server missing: %v", err)
	}
	if name != "edge-1" {
		t.Fatalf("restored server name = %q, want edge-1", name)
	}
}

// TestPanelPasswordChange checks the settings-page journey: the current
// password is required, the new one takes effect for the next login.
func TestPanelPasswordChange(t *testing.T) {
	srv, _ := testPanel(t)
	c := newClient(t, srv.URL)
	c.setup("correct-horse-battery")

	code, body := c.do("POST", "/api/password", map[string]string{"current": "wrong", "new": "new-password-123"}, nil)
	if code != http.StatusForbidden {
		t.Fatalf("wrong current password: got %d, want 403 (%v)", code, body)
	}

	code, body = c.do("POST", "/api/password", map[string]string{"current": "correct-horse-battery", "new": "new-password-123"}, nil)
	if code != http.StatusOK {
		t.Fatalf("change password: got %d (%v)", code, body)
	}

	fresh := newClient(t, srv.URL)
	if code, _ := fresh.do("POST", "/api/login", map[string]string{"password": "correct-horse-battery"}, nil); code != http.StatusUnauthorized && code != http.StatusForbidden {
		t.Fatalf("login with old password: got %d, want 401/403", code)
	}
	code, body = fresh.do("POST", "/api/login", map[string]string{"password": "new-password-123"}, nil)
	if code != http.StatusOK {
		t.Fatalf("login with new password: got %d (%v)", code, body)
	}
	if csrf, _ := body["csrf"].(string); csrf == "" {
		t.Fatalf("login after password change returned no csrf: %v", body)
	}
}
