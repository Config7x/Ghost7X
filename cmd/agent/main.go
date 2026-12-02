// Command ghost7x-agent enrolls a host with a panel and runs its tunnels.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"ghost7x/internal/agent"
	"ghost7x/internal/model"
	"ghost7x/internal/version"
)

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "enroll":
			enroll(os.Args[2:])
			return
		case "version", "-version", "--version":
			fmt.Println("ghost7x-agent", version.Version)
			return
		}
	}
	run(os.Args[1:])
}

func enroll(args []string) {
	fs := flag.NewFlagSet("enroll", flag.ExitOnError)
	panelURL := fs.String("panel", "", "panel URL, e.g. https://panel.example.com")
	token := fs.String("token", "", "install token shown by the panel")
	name := fs.String("name", "", "server name shown in the panel")
	link := fs.String("link", string(model.TransportAuto), "carrier used to reach the panel (auto, ws, wss, quic, kcp)")
	cfgPath := fs.String("config", agent.DefaultConfig, "config file to write")
	stateDir := fs.String("state-dir", agent.DefaultStateDir, "state directory")
	logDir := fs.String("log-dir", agent.DefaultLogDir, "log directory")
	_ = fs.Parse(args)

	if *panelURL == "" || *token == "" {
		fmt.Fprintln(os.Stderr, "usage: ghost7x-agent enroll -panel URL -token TOKEN [-name NAME]")
		os.Exit(2)
	}
	if *name == "" {
		host, _ := os.Hostname()
		*name = host
	}
	if err := os.MkdirAll(*stateDir, 0o750); err != nil {
		log.Fatalf("state dir: %v", err)
	}
	if err := agent.Enroll(*panelURL, *token, *name, model.Transport(*link), *cfgPath, *stateDir, *logDir); err != nil {
		log.Fatalf("enroll: %v", err)
	}
	fmt.Printf("enrolled %s with %s; config written to %s\n", *name, *panelURL, *cfgPath)
	fmt.Println("start it with: ghost7x-agent -config " + *cfgPath)
}

func run(args []string) {
	fs := flag.NewFlagSet("run", flag.ExitOnError)
	cfgPath := fs.String("config", agent.DefaultConfig, "config file written by enroll")
	_ = fs.Parse(args)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := agent.Run(ctx, *cfgPath); err != nil {
		log.Fatalf("agent: %v", err)
	}
}
