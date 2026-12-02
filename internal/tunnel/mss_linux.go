//go:build linux

package tunnel

import (
	"net"
	"syscall"

	"golang.org/x/sys/unix"
)

// applyMSS clamps the advertised TCP maximum segment size on a socket, which
// keeps Path-MTU problems away from clients whose middleboxes eat ICMP.
func applyMSS(c net.Conn, mss int) {
	if mss <= 0 {
		return
	}
	type rawConner interface {
		SyscallConn() (syscall.RawConn, error)
	}
	rc, ok := c.(rawConner)
	if !ok {
		return
	}
	raw, err := rc.SyscallConn()
	if err != nil {
		return
	}
	_ = raw.Control(func(fd uintptr) {
		_ = unix.SetsockoptInt(int(fd), unix.IPPROTO_TCP, unix.TCP_MAXSEG, mss)
	})
}

// mssControl is a net.Dialer control hook that sets the MSS before connect.
func mssControl(mss int) func(network, address string, c syscall.RawConn) error {
	return func(network, address string, c syscall.RawConn) error {
		if mss <= 0 {
			return nil
		}
		var inner error
		if err := c.Control(func(fd uintptr) {
			if err := unix.SetsockoptInt(int(fd), unix.IPPROTO_TCP, unix.TCP_MAXSEG, mss); err != nil {
				inner = err
			}
		}); err != nil {
			return err
		}
		return inner
	}
}

// setDSCP marks packets with a DSCP value (gaming profile).
func setDSCP(c net.Conn, dscp int) {
	if dscp <= 0 {
		return
	}
	type rawConner interface {
		SyscallConn() (syscall.RawConn, error)
	}
	rc, ok := c.(rawConner)
	if !ok {
		return
	}
	raw, err := rc.SyscallConn()
	if err != nil {
		return
	}
	_ = raw.Control(func(fd uintptr) {
		_ = unix.SetsockoptInt(int(fd), unix.IPPROTO_IP, unix.IP_TOS, dscp<<2)
	})
}
