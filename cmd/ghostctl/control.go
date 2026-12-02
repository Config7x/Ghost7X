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
//
// status/tunnels exit 3 when the report shows a problem (a tunnel down or
// degraded) so scripts can tell "agent reachable but unhealthy" apart from
// "agent unreachable" (exit 1). --json prints the machine-readable answer;
// --watch re-polls status every 5 seconds until interrupted.
func ctl(command string, args []string) {
	fs := flag.NewFlagSet(command, flag.ExitOnError)
	sock := fs.String("socket", defaultSocket(), "agent control socket")
	streams := fs.Int("streams", 4, "parallel streams for speedtest")
	seconds := fs.Int("seconds", 10, "seconds for speedtest")
	host := fs.String("host", "", "peer host for linktest")
	port := fs.Int("port", 0, "peer TCP port for linktest")
	count := fs.Int("count", 10, "probe count for linktest")
	watch := fs.Bool("watch", false, "repeat status every 5s (status only)")
	jsonOut := fs.Bool("json", false, "print the machine-readable answer")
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

	if *watch && command == "status" {
		for {
			res, err := callCtl(*sock, req)
			if err != nil {
				fmt.Fprintf(os.Stderr, "status: %v\n", err)
				os.Exit(1)
			}
			printCtlResult(command, res, *jsonOut)
			time.Sleep(5 * time.Second)
		}
	}
	res, err := callCtl(*sock, req)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s: %v\n", command, err)
		os.Exit(1)
	}
	printCtlResult(command, res, *jsonOut)
	if (command == "status" || command == "tunnels") && reportHasProblems(res.Output) {
		os.Exit(3)
	}
}

// callCtl performs one control-socket round-trip.
func callCtl(sock string, req ctlRequest) (ctlResponse, error) {
	var res ctlResponse
	conn, err := net.DialTimeout("unix", sock, 3*time.Second)
	if err != nil {
		return res, fmt.Errorf("cannot reach the agent at %s: %w", sock, err)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(90 * time.Second))
	if err := json.NewEncoder(conn).Encode(req); err != nil {
		return res, err
	}
	if err := json.NewDecoder(conn).Decode(&res); err != nil {
		return res, err
	}
	if !res.OK {
		return res, fmt.Errorf("%s", res.Error)
	}
	return res, nil
}

// printCtlResult prints one answer, as JSON when --json was given.
func printCtlResult(command string, res ctlResponse, jsonOut bool) {
	if jsonOut {
		raw, _ := json.Marshal(res)
		fmt.Println(string(raw))
		return
	}
	fmt.Println(res.Output)
}

// reportHasProblems reports whether a status/tunnels answer lists a tunnel
// that is down or degraded.
func reportHasProblems(output string) bool {
	var rep struct {
		Tunnels []struct {
			State string `json:"state"`
		} `json:"tunnels"`
	}
	if err := json.Unmarshal([]byte(output), &rep); err == nil && rep.Tunnels != nil {
		for _, t := range rep.Tunnels {
			if t.State == "down" || t.State == "degraded" {
				return true
			}
		}
		return false
	}
	var list []struct {
		State string `json:"state"`
	}
	if err := json.Unmarshal([]byte(output), &list); err != nil {
		return false
	}
	for _, t := range list {
		if t.State == "down" || t.State == "degraded" {
			return true
		}
	}
	return false
}
