// Command ghost7x is the on-server launcher for the panel: a bare `ghost7x`
// opens the terminal menu when the panel is already running and starts the
// panel in the foreground when it is not, so `ghost7x` on a fresh box behaves
// exactly like `ghost7x-panel`.
//
//	ghost7x menu         open the terminal menu
//	ghost7x              menu if the panel runs, otherwise start the panel
//	ghost7x -listen ...  pass panel flags straight through to ghost7x-panel
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"ghost7x/internal/menu"
	"ghost7x/internal/version"
)

const (
	// defaultDataDir is where the panel keeps its state and the menu token.
	defaultDataDir = "/var/lib/ghost7x"
	// defaultListen is the panel's default listen address.
	defaultListen = ":8443"
)

func main() {
	args := os.Args[1:]
	if len(args) > 0 {
		switch args[0] {
		case "menu":
			os.Exit(runMenu(args[1:]))
		case "version", "-v", "--version", "-version":
			fmt.Printf("ghost7x %s\n", version.Version)
			return
		case "help", "-h", "--help":
			usage()
			return
		}
	}

	fs := flag.NewFlagSet("ghost7x", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	dataDir := fs.String("data-dir", envOr("GHOST7X_DATA_DIR", defaultDataDir), "panel data directory")
	api := fs.String("api", os.Getenv("GHOST7X_MENU_API"), "panel API base for the menu")
	noColor := fs.Bool("no-color", os.Getenv("NO_COLOR") != "", "no colour in the menu")
	list := fs.Bool("list", false, "print the menu once and exit")
	if err := fs.Parse(args); err != nil {
		// Unknown flags belong to the panel: start it with the original argv.
		execPanel(args)
		return
	}

	if running(*dataDir, *api) {
		os.Exit(runMenuWith(args, *dataDir, *api, *noColor, *list))
	}
	if *list {
		fmt.Fprintln(os.Stderr, "ghost7x: the panel is not running on this host; nothing to list.")
		os.Exit(1)
	}
	// The panel is not running: start it. fs.Parse consumed the menu flags,
	// so forward an explicitly given -data-dir (a panel flag too) instead of
	// silently dropping it and starting the panel on the default data dir.
	panelArgs := fs.Args()
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "data-dir" {
			panelArgs = append([]string{"-data-dir", f.Value.String()}, panelArgs...)
		}
	})
	execPanel(panelArgs)
}

func envOr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func usage() {
	fmt.Print(`ghost7x — on-server menu and panel launcher

  ghost7x menu           open the terminal menu (needs a running panel)
  ghost7x                menu when the panel runs, otherwise start the panel
  ghost7x -list          print the menu once, without interaction
  ghost7x -no-color      plain output (also honours NO_COLOR)
  ghost7x -api URL       talk to another panel API (default: from -data-dir)
  ghost7x -listen ...    any ghost7x-panel flag is passed to the panel

  menu flags: -data-dir DIR  -api URL  -no-color  -list
`)
}

// runMenu is the `ghost7x menu` entry point.
func runMenu(args []string) int {
	fs := flag.NewFlagSet("ghost7x menu", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	dataDir := fs.String("data-dir", envOr("GHOST7X_DATA_DIR", defaultDataDir), "panel data directory")
	api := fs.String("api", os.Getenv("GHOST7X_MENU_API"), "panel API base")
	noColor := fs.Bool("no-color", os.Getenv("NO_COLOR") != "", "no colour")
	list := fs.Bool("list", false, "print the menu once and exit")
	if err := fs.Parse(args); err != nil {
		usage()
		return 2
	}
	return runMenuWith(nil, *dataDir, *api, *noColor, *list)
}

// runMenuWith builds the app and runs it.
func runMenuWith(_ []string, dataDir, api string, noColor, list bool) int {
	endpoint, token, err := resolve(dataDir, api)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ghost7x: %v\n", err)
		if os.Geteuid() != 0 {
			fmt.Fprintln(os.Stderr, "  the menu reads the panel's local token; run it with sudo.")
		}
		fmt.Fprintln(os.Stderr, "  no panel on this host? start it with: ghost7x-panel -listen :8443 -data-dir "+dataDir)
		return 1
	}
	host, _ := os.Hostname()
	app := menu.NewApp(menu.NewClient(endpoint, token), menu.Theme{On: !noColor && colourOK()}, os.Stdin, os.Stdout, version.Version)
	app.Endpoint = endpoint
	app.Hostname = host
	// Secrets are read with terminal echo off; a piped stdin is not a
	// terminal, so the menu falls back to a plain prompt there.
	if fi, err := os.Stdin.Stat(); err == nil && fi.Mode()&os.ModeCharDevice != 0 {
		app.SecretFD = os.Stdin.Fd()
	}
	app.Client.HTTP.Timeout = 8 * time.Second

	if list {
		st, err := app.Client.State()
		if err != nil {
			fmt.Fprintf(os.Stderr, "ghost7x: %v\n", err)
			return 1
		}
		fmt.Fprint(os.Stdout, menu.RenderMenu(app.Theme, version.Version, st))
		return 0
	}
	if err := app.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "ghost7x: %v\n", err)
		return 1
	}
	return 0
}

// resolve finds the API endpoint and the local admin token.
func resolve(dataDir, api string) (string, string, error) {
	tok, err := os.ReadFile(filepath.Join(dataDir, "menu.token"))
	if err != nil {
		return "", "", fmt.Errorf("the panel's local token is not readable (%v); is the panel running with -data-dir %s?", err, dataDir)
	}
	token := strings.TrimSpace(string(tok))
	if token == "" {
		return "", "", errors.New("the panel's local token file is empty")
	}
	if api == "" {
		if b, err := os.ReadFile(filepath.Join(dataDir, "menu.addr")); err == nil {
			api, _ = menu.EndpointFor(strings.TrimSpace(string(b)))
		}
	}
	if api == "" {
		api, _ = menu.EndpointFor(envOr("GHOST7X_LISTEN", defaultListen))
	}
	return strings.TrimRight(api, "/"), token, nil
}

// running reports whether a panel answers on this host.
func running(dataDir, api string) bool {
	endpoint, token, err := resolve(dataDir, api)
	if err == nil {
		c := menu.NewClient(endpoint, token)
		c.HTTP.Timeout = 1500 * time.Millisecond
		if _, err := c.State(); err == nil {
			return true
		}
	}
	// systemd may still be starting the panel; it counts as running so the menu
	// (not a second panel) comes up.
	if _, err := exec.LookPath("systemctl"); err == nil {
		if err := exec.Command("systemctl", "is-active", "--quiet", "ghost7x-panel").Run(); err == nil {
			return true
		}
	}
	if envOr("GHOST7X_MENU_FORCE", "") == "1" {
		return true
	}
	return false
}

// execPanel replaces this process with the panel binary, passing the arguments.
func execPanel(args []string) {
	bin, err := panelBinary()
	if err != nil {
		fmt.Fprintf(os.Stderr, "ghost7x: %v\n", err)
		fmt.Fprintln(os.Stderr, "  install it with: sudo ./scripts/install.sh panel")
		os.Exit(1)
	}
	argv := append([]string{bin}, args...)
	if err := syscall.Exec(bin, argv, os.Environ()); err != nil {
		fmt.Fprintf(os.Stderr, "ghost7x: could not start %s: %v\n", bin, err)
		os.Exit(1)
	}
}

// panelBinary finds ghost7x-panel: an explicit path, a sibling of this binary,
// then PATH.
func panelBinary() (string, error) {
	if p := os.Getenv("GHOST7X_PANEL_BIN"); p != "" {
		return p, nil
	}
	if self, err := os.Executable(); err == nil {
		sib := filepath.Join(filepath.Dir(self), "ghost7x-panel")
		if fi, err := os.Stat(sib); err == nil && !fi.IsDir() {
			return sib, nil
		}
	}
	if p, err := exec.LookPath("ghost7x-panel"); err == nil {
		return p, nil
	}
	return "", errors.New("ghost7x-panel was not found next to ghost7x or in PATH")
}

// colourOK reports whether stdout is a terminal that wants ANSI colours.
func colourOK() bool {
	if os.Getenv("TERM") == "dumb" {
		return false
	}
	fi, err := os.Stdout.Stat()
	if err != nil {
		return false
	}
	return fi.Mode()&os.ModeCharDevice != 0
}
