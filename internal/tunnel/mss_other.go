//go:build !linux

package tunnel

import (
	"crypto/tls"
	"net"
	"syscall"
)

// Non-Linux builds run the same tunnel logic without socket-level tuning.
func applyMSS(c net.Conn, mss int) {}

func mssControl(mss int) func(network, address string, c syscall.RawConn) error {
	return nil
}

func setDSCP(c net.Conn, dscp int) {}

var _ = tls.VersionTLS12
