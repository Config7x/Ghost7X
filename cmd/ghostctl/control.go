package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net"
	"os"
	"time"

	"ghost7x/internal/agent"
)

type ctlRequest struct {
	Cmd     string `json:"cmd"`
	Tunnel  string `json:"tunnel,omitempty"`
	Host    string `json:"host,omitempty"`
	Port    int    `json:"port,omitempty"`
	Count   int    `json:"count,omitempty"`
	Streams int    `json:"streams,omitempty"`
	Seconds int    `json:"seconds,omitempty"`
}

type ctlResponse struct {
	OK     bool   `json:"ok"`
	Output string `json:"output"`
	Error  string `json:"error"`
}

func defaultSocket() string {
	if p := os.Getenv("GHOST7X_AGENT_SOCK"); p != "" {
		return p
	}
	return agent.ControlPath(agent.DefaultStateDir)
}

// ctl talks to a running agent over its local unix socket.
func ctl(command string, args []string) {
	fs := flag.NewFlagSet(command, flag.ExitOnError)
	sock := fs.String("socket", defaultSocket(), "agent control socket")
	streams := fs.Int("streams", 4, "parallel streams for speedtest")
	seconds := fs.Int("seconds", 10, "seconds for speedtest")
	host := fs.String("host", "", "peer host for linktest")
	port := fs.Int("port", 0, "peer TCP port for linktest")
	count := fs.Int("count", 10, "probe count for linktest")
	_ = fs.Parse(args)

	req := ctlRequest{Cmd: command, Streams: *streams, Seconds: *seconds,
		Host: *host, Port: *port, Count: *count}
	if command != "status" && command != "linktest" && command != "tunnels" {
		if fs.NArg() < 1 {
			fmt.Fprintf(os.Stderr, "%s: tunnel ID or name is required\n", command)
			os.Exit(2)
		}
		req.Tunnel = fs.Arg(0)
	}
	if command == "linktest" && req.Host == "" && fs.NArg() > 0 {
		req.Host = fs.Arg(0)
	}

	conn, err := net.DialTimeout("unix", *sock, 3*time.Second)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s: cannot reach the agent at %s: %v\n", command, *sock, err)
		os.Exit(1)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(90 * time.Second))
	if err := json.NewEncoder(conn).Encode(req); err != nil {
		fmt.Fprintf(os.Stderr, "%s: %v\n", command, err)
		os.Exit(1)
	}
	var res ctlResponse
	if err := json.NewDecoder(conn).Decode(&res); err != nil {
		fmt.Fprintf(os.Stderr, "%s: %v\n", command, err)
		os.Exit(1)
	}
	if !res.OK {
		fmt.Fprintf(os.Stderr, "%s: %s\n", command, res.Error)
		os.Exit(1)
	}
	fmt.Println(res.Output)
}
