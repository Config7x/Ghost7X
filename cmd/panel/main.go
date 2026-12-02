// Command ghost7x-panel serves the Ghost7X control panel: the web UI, the
// admin API and the agent sync API.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"ghost7x/internal/panel"
	"ghost7x/internal/update"
	"ghost7x/internal/version"
)

func main() {
	var (
		listen  = flag.String("listen", envOr("GHOST7X_LISTEN", ":8080"), "address to listen on")
		dataDir = flag.String("data-dir", envOr("GHOST7X_DATA_DIR", "/var/lib/ghost7x"), "data directory")
		dbPath  = flag.String("db", envOr("GHOST7X_DB", ""), "SQLite database path (default <data-dir>/panel.db)")
		prefix  = flag.String("secret-path", envOr("GHOST7X_SECRET_PATH", ""), "optional URL prefix, e.g. /a7f3c1")
		tlsCert = flag.String("tls-cert", envOr("GHOST7X_TLS_CERT", ""), "TLS certificate (enables HTTPS)")
		tlsKey  = flag.String("tls-key", envOr("GHOST7X_TLS_KEY", ""), "TLS private key")
		proxy   = flag.Bool("trust-proxy", os.Getenv("GHOST7X_TRUST_PROXY") == "1", "trust X-Forwarded-* from a reverse proxy")
		showVer = flag.Bool("version", false, "print the version and exit")
		selfUpd = flag.String("self-update", "", "internal: run the update helper with a plan file")
	)
	flag.Parse()

	if *selfUpd != "" {
		planRaw, err := os.ReadFile(*selfUpd)
		if err != nil {
			log.Fatalf("update plan: %v", err)
		}
		var plan update.Plan
		if err := json.Unmarshal(planRaw, &plan); err != nil {
			log.Fatalf("update plan: %v", err)
		}
		_ = os.Remove(*selfUpd)
		if err := update.RunHelper(plan); err != nil {
			log.Fatalf("update helper: %v", err)
		}
		return
	}

	if *showVer {
		fmt.Println("ghost7x-panel", version.Version)
		return
	}
	if err := os.MkdirAll(*dataDir, 0o750); err != nil {
		log.Fatalf("data dir: %v", err)
	}

	logger := log.New(os.Stderr, "panel ", log.LstdFlags|log.LUTC)
	app, err := panel.New(panel.Config{
		Listen:     *listen,
		DataDir:    *dataDir,
		DBPath:     *dbPath,
		SecretPath: *prefix,
		TLSCert:    *tlsCert,
		TLSKey:     *tlsKey,
		TrustProxy: *proxy,
		Version:    version.Version,
	}, logger)
	if err != nil {
		log.Fatalf("start: %v", err)
	}
	app.RegisterModule(panel.NewTelegramModule())

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	hup := make(chan os.Signal, 1)
	signal.Notify(hup, syscall.SIGHUP)
	go func() {
		for range hup {
			if err := app.ReloadCertificates(); err != nil {
				logger.Printf("reload certificates: %v", err)
				continue
			}
			logger.Println("certificates reloaded")
		}
	}()

	errCh := make(chan error, 1)
	go func() { errCh <- app.Serve() }()

	select {
	case err := <-errCh:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("serve: %v", err)
		}
	case <-ctx.Done():
		logger.Println("shutting down")
		shutCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := app.Shutdown(shutCtx); err != nil {
			logger.Printf("shutdown: %v", err)
		}
	}
}

func envOr(name, def string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return def
}
