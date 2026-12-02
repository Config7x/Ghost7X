// Command ghostctl is the offline companion to the panel: it checks configs,
// lists transports, mints tokens and reports whether this host can run a given
// carrier.
package main

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"net"
	"os"
	"strings"

	"ghost7x/internal/model"
	"ghost7x/internal/version"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "version":
		fmt.Printf("ghostctl %s (%s)\n", version.Version, version.Channel)
	case "transports":
		transports()
	case "check":
		check(os.Args[2:])
	case "token":
		token(os.Args[2:])
	case "pin":
		pin(os.Args[2:])
	case "keygen":
		keygen(os.Args[2:])
	case "doctor":
		doctor()
	case "status":
		ctl("status", os.Args[2:])
	case "tunnels":
		ctl("tunnels", os.Args[2:])
	case "restart":
		ctl("restart", os.Args[2:])
	case "diagnose":
		ctl("diagnose", os.Args[2:])
	case "speedtest":
		ctl("speedtest", os.Args[2:])
	case "linktest":
		ctl("linktest", os.Args[2:])
	case "help", "-h", "--help":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n", os.Args[1])
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Print(`ghostctl — Ghost7X offline tools

  version              print the build version
  transports           list carriers and whether this build can run them
  check [-config FILE] validate a tunnel config (JSON object or array;
                        - or no -config reads stdin; -json prints the
                        values in effect; unknown keys are rejected)
  keygen [-n BYTES]    print a random base64 token
  token [-config FILE] print a config's tunnel tokens (masked; -show, -json)
  pin -host H          print the TLS pins of a host (-port 443, -json)
  doctor               report whether this host can run the raw carriers
  status               live report from the local agent (JSON)
                        [-watch] [-json] (exit 3 when a tunnel is down/degraded)
  tunnels              tunnel states from the local agent (JSON)
  restart ID            restart one tunnel on the local agent
  diagnose ID           show the last health samples of a tunnel
  speedtest ID          measure the real throughput of a tunnel
                        [-streams 4] [-seconds 10]
  linktest -host H      measure RTT/jitter/loss and recommend a carrier
                        [-port 443] [-count 10]

Agent commands use the local control socket (default /var/lib/ghost7x/agent.sock,
override with -socket or GHOST7X_AGENT_SOCK).
`)
}

func transports() {
	fmt.Printf("%-12s %-12s %-6s %s\n", "TRANSPORT", "IMPLEMENTED", "RAW", "NAME")
	for _, t := range model.AllTransports {
		raw := "no"
		if t.IsRaw() {
			raw = "yes"
		}
		impl := "yes"
		if !t.IsImplemented() {
			impl = "no"
		}
		fmt.Printf("%-12s %-12s %-6s %s\n", t, impl, raw, t.Label("en"))
	}
}

func check(args []string) {
	fs := flag.NewFlagSet("check", flag.ExitOnError)
	path := fs.String("config", "-", "path to a JSON tunnel config, - for stdin")
	jsonOut := fs.Bool("json", false, "print the config with the values in effect as JSON")
	_ = fs.Parse(args)
	data, err := readConfig(*path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "check: %v\n", err)
		os.Exit(1)
	}
	tunnels, err := parseTunnels(data)
	if err != nil {
		fmt.Fprintf(os.Stderr, "check: %v\n", err)
		os.Exit(1)
	}
	// Show the values in effect, not just the ones written down.
	for i := range tunnels {
		tunnels[i].Options = tunnels[i].Options.Effective()
	}
	if *jsonOut {
		raw, _ := json.MarshalIndent(tunnels, "", "  ")
		fmt.Println(string(raw))
	}
	bad := 0
	for i, t := range tunnels {
		problems := t.Validate()
		if len(problems) == 0 {
			if !*jsonOut {
				fmt.Printf("ok    %s (%s)\n", nameOr(t.Name, i), t.Transport)
			}
			continue
		}
		bad++
		fmt.Printf("FAIL  %s\n", nameOr(t.Name, i))
		for _, p := range problems {
			fmt.Printf("        - %s\n", p)
		}
	}
	if bad > 0 {
		os.Exit(1)
	}
}

func nameOr(n string, i int) string {
	if strings.TrimSpace(n) == "" {
		return fmt.Sprintf("#%d", i+1)
	}
	return n
}

func parseTunnels(data []byte) ([]model.Tunnel, error) {
	dec := func(v any) error {
		d := json.NewDecoder(bytes.NewReader(data))
		d.DisallowUnknownFields()
		return d.Decode(v)
	}
	var list []model.Tunnel
	if err := dec(&list); err == nil {
		return list, nil
	}
	var one model.Tunnel
	if err := dec(&one); err != nil {
		return nil, err
	}
	return []model.Tunnel{one}, nil
}

func keygen(args []string) {
	fs := flag.NewFlagSet("keygen", flag.ExitOnError)
	n := fs.Int("n", 32, "number of random bytes")
	_ = fs.Parse(args)
	if *n < 16 || *n > 128 {
		fmt.Fprintln(os.Stderr, "keygen: -n must be between 16 and 128")
		os.Exit(2)
	}
	buf := make([]byte, *n)
	if _, err := rand.Read(buf); err != nil {
		fmt.Fprintf(os.Stderr, "keygen: %v\n", err)
		os.Exit(1)
	}
	fmt.Println(base64.RawURLEncoding.EncodeToString(buf))
}

func doctor() {
	ok := true
	report := func(good bool, format string, args ...any) {
		mark := "ok  "
		if !good {
			mark = "WARN"
			ok = false
		}
		fmt.Printf("%s %s\n", mark, fmt.Sprintf(format, args...))
	}

	report(true, "ghostctl %s", version.Version)
	report(os.Geteuid() != 0, "not running as root (needed only for paqet, xdi and ip-spoof)")

	probe, err := net.ListenPacket("ip4:tcp", "127.0.0.1")
	if err == nil {
		_ = probe.Close()
	}
	report(err == nil, "raw TCP sockets available (paqet)")

	icmpProbe, icmpErr := net.ListenPacket("ip4:icmp", "127.0.0.1")
	if icmpErr == nil {
		_ = icmpProbe.Close()
	}
	report(icmpErr == nil, "raw ICMP sockets available (xdi)")

	ln, lnErr := net.Listen("tcp", "127.0.0.1:0")
	if lnErr == nil {
		_ = ln.Close()
	}
	report(lnErr == nil, "can open listening sockets")

	if !ok {
		fmt.Println("\nSome carriers will not run on this host; the others are unaffected.")
	}
}
