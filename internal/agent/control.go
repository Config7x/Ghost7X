package agent

import (
	"bufio"
	"context"
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"time"
)

// ControlPath is the unix socket ghostctl talks to on the agent host.
func ControlPath(stateDir string) string {
	if stateDir == "" {
		stateDir = DefaultStateDir
	}
	return filepath.Join(stateDir, "agent.sock")
}

type controlReq struct {
	Cmd       string `json:"cmd"`
	Tunnel    string `json:"tunnel,omitempty"`
	Host      string `json:"host,omitempty"`
	Port      int    `json:"port,omitempty"`
	Count     int    `json:"count,omitempty"`
	Transport string `json:"transport,omitempty"`
	Streams   int    `json:"streams,omitempty"`
	Seconds   int    `json:"seconds,omitempty"`
}

type controlResp struct {
	OK     bool   `json:"ok"`
	Output string `json:"output,omitempty"`
	Error  string `json:"error,omitempty"`
}

// ServeControl answers local ghostctl requests on a unix socket. The socket is
// 0660 root:ghost7x so only local operators can drive the agent.
func ServeControl(ctx context.Context, m *Manager, path string) error {
	_ = os.MkdirAll(filepath.Dir(path), 0o750)
	_ = os.Remove(path)
	ln, err := net.Listen("unix", path)
	if err != nil {
		return err
	}
	_ = os.Chmod(path, 0o660)
	go func() {
		<-ctx.Done()
		_ = ln.Close()
		_ = os.Remove(path)
	}()
	for {
		c, err := ln.Accept()
		if err != nil {
			return nil
		}
		go handleControl(m, c)
	}
}

func handleControl(m *Manager, c net.Conn) {
	defer c.Close()
	_ = c.SetDeadline(time.Now().Add(90 * time.Second))
	var req controlReq
	if err := json.NewDecoder(bufio.NewReader(c)).Decode(&req); err != nil {
		return
	}
	resp := dispatchControl(m, req)
	_ = json.NewEncoder(c).Encode(resp)
}

func dispatchControl(m *Manager, req controlReq) controlResp {
	ctx := context.Background()
	switch req.Cmd {
	case "status":
		b, _ := json.MarshalIndent(m.Report(), "", "  ")
		return controlResp{OK: true, Output: string(b)}
	case "tunnels":
		b, _ := json.MarshalIndent(m.Status(), "", "  ")
		return controlResp{OK: true, Output: string(b)}
	case "restart":
		if err := m.Restart(req.Tunnel); err != nil {
			return controlResp{Error: err.Error()}
		}
		return controlResp{OK: true, Output: "restarted " + req.Tunnel}
	case "diagnose":
		return controlResp{OK: true, Output: m.Diagnose(req.Tunnel)}
	case "speedtest":
		out, err := m.SpeedTest(ctx, req.Tunnel, req.Streams, req.Seconds)
		if err != nil {
			return controlResp{Error: err.Error()}
		}
		return controlResp{OK: true, Output: out}
	case "linktest":
		out, err := m.LinkTest(ctx, req.Host, req.Port, req.Count, req.Transport)
		if err != nil {
			return controlResp{Error: err.Error()}
		}
		return controlResp{OK: true, Output: out}
	default:
		return controlResp{Error: "unknown command " + req.Cmd}
	}
}
