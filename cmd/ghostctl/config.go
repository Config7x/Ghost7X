package main

import (
	"crypto/sha256"
	"crypto/tls"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"strconv"
	"time"

	"ghost7x/internal/model"
)

// cfgTunnel reads a tunnel from a config file, including the token field the
// panel API never serialises.
type cfgTunnel struct {
	model.Tunnel
	Token string `json:"token"`
}

func readConfig(path string) ([]byte, error) {
	if path == "" || path == "-" {
		return io.ReadAll(os.Stdin)
	}
	return os.ReadFile(path)
}

func parseConfigTunnels(data []byte) ([]cfgTunnel, error) {
	var list []cfgTunnel
	if err := json.Unmarshal(data, &list); err == nil {
		return list, nil
	}
	var one cfgTunnel
	if err := json.Unmarshal(data, &one); err != nil {
		return nil, err
	}
	return []cfgTunnel{one}, nil
}

// token prints the tunnel tokens of a config (masked unless -show), for moving
// a tunnel to another panel or checking what a config carries.
func token(args []string) {
	fs := flag.NewFlagSet("token", flag.ExitOnError)
	path := fs.String("config", "-", "path to a JSON tunnel config, - for stdin")
	show := fs.Bool("show", false, "print the full token")
	asJSON := fs.Bool("json", false, "print JSON")
	_ = fs.Parse(args)
	data, err := readConfig(*path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "token: %v\n", err)
		os.Exit(1)
	}
	tunnels, err := parseConfigTunnels(data)
	if err != nil {
		fmt.Fprintf(os.Stderr, "token: %v\n", err)
		os.Exit(1)
	}
	type row struct {
		Name  string `json:"name"`
		Token string `json:"token"`
		End   string `json:"port"`
	}
	rows := make([]row, 0, len(tunnels))
	for _, t := range tunnels {
		val := t.Token
		if val != "" && !*show {
			val = maskToken(val)
		}
		rows = append(rows, row{Name: t.Name, Token: val, End: fmt.Sprintf("%d", t.CarrierPort)})
	}
	if *asJSON {
		out, _ := json.MarshalIndent(rows, "", "  ")
		fmt.Println(string(out))
		return
	}
	if len(rows) == 0 {
		fmt.Fprintln(os.Stderr, "token: config carries no tunnels")
		os.Exit(1)
	}
	for _, r := range rows {
		name := r.Name
		if name == "" {
			name = "(unnamed)"
		}
		fmt.Printf("%-20s %-10s %s\n", name, r.End, r.Token)
	}
}

func maskToken(t string) string {
	if len(t) <= 10 {
		return "••••"
	}
	return t[:4] + "••••" + t[len(t)-4:]
}

// pin prints the TLS identity of a host so an operator can pin it: the
// SHA-256 of the leaf certificate's public key (base64) and of the whole
// certificate (hex). It reads the chain without trusting it.
func pin(args []string) {
	fs := flag.NewFlagSet("pin", flag.ExitOnError)
	host := fs.String("host", "", "host to inspect")
	port := fs.Int("port", 443, "TCP port")
	timeout := fs.Duration("timeout", 8*time.Second, "dial timeout")
	asJSON := fs.Bool("json", false, "print JSON")
	_ = fs.Parse(args)
	if *host == "" {
		fmt.Fprintln(os.Stderr, "pin: -host is required")
		os.Exit(2)
	}
	addr := net.JoinHostPort(*host, strconv.Itoa(*port))
	d := &net.Dialer{Timeout: *timeout}
	conn, err := tls.DialWithDialer(d, "tcp", addr, &tls.Config{
		ServerName:         *host,
		InsecureSkipVerify: true, // we report the identity, we do not trust it here
		MinVersion:         tls.VersionTLS12,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "pin: %v\n", err)
		os.Exit(1)
	}
	defer conn.Close()
	certs := conn.ConnectionState().PeerCertificates
	if len(certs) == 0 {
		fmt.Fprintln(os.Stderr, "pin: the peer sent no certificate")
		os.Exit(1)
	}
	leaf := certs[0]
	spki := sha256.Sum256(leaf.RawSubjectPublicKeyInfo)
	der := sha256.Sum256(leaf.Raw)
	out := map[string]any{
		"host":      *host,
		"port":      *port,
		"subject":   leaf.Subject.String(),
		"issuer":    leaf.Issuer.String(),
		"not_after": leaf.NotAfter.UTC().Format(time.RFC3339),
		"spki_pin":  base64.StdEncoding.EncodeToString(spki[:]),
		"cert_pin":  hex.EncodeToString(der[:]),
		"chain":     len(certs),
	}
	if *asJSON {
		b, _ := json.MarshalIndent(out, "", "  ")
		fmt.Println(string(b))
		return
	}
	fmt.Printf("host       %s:%d\n", *host, *port)
	fmt.Printf("subject    %s\n", leaf.Subject)
	fmt.Printf("issuer     %s\n", leaf.Issuer)
	fmt.Printf("expires    %s\n", leaf.NotAfter.UTC().Format(time.RFC3339))
	fmt.Printf("chain      %d certificate(s)\n", len(certs))
	fmt.Printf("spki-pin   sha256/%s\n", base64.StdEncoding.EncodeToString(spki[:]))
	fmt.Printf("cert-pin   %s\n", hex.EncodeToString(der[:]))
}
