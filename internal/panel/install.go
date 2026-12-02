package panel

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// handleInstallScript serves the one-command installer.
func (a *App) handleInstallScript(w http.ResponseWriter, r *http.Request) {
	data, err := webFS.ReadFile("web/install.sh")
	if err != nil {
		http.Error(w, "installer missing from this build", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/x-shellscript; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(data)
}

// downloadAliases maps the public file names to the names the release
// pipeline writes into <data>/bin.
var downloadAliases = map[string]bool{
	"ghost7x-agent-linux-amd64":       true,
	"ghost7x-agent-linux-arm64":       true,
	"ghost7x-agent-linux-armv7":       true,
	"ghost7x-agent-linux-386":         true,
	"ghost7x-panel-linux-amd64":       true,
	"ghost7x-panel-linux-arm64":       true,
	"ghost7x-agent-windows-amd64.exe": true,
}

// handleDownload serves an agent or panel binary placed by the operator in
// <data>/bin. Nothing is ever read outside that directory.
func (a *App) handleDownload(w http.ResponseWriter, r *http.Request) {
	name := filepath.Base(r.PathValue("file"))
	if !downloadAliases[name] {
		http.NotFound(w, r)
		return
	}
	path := filepath.Join(a.cfg.DataDir, "bin", name)
	f, err := os.Open(path)
	if err != nil {
		writeErr(w, http.StatusNotFound, "this binary is not on the panel; build it and put it in "+filepath.Join(a.cfg.DataDir, "bin")+"/ or pass --binary to install.sh")
		return
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
	if strings.HasSuffix(name, ".exe") {
		w.Header().Set("Content-Type", "application/vnd.microsoft.portable-executable")
	}
	http.ServeContent(w, r, name, st.ModTime(), f)
}
