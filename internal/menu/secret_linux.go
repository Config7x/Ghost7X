//go:build linux

package menu

import (
	"golang.org/x/sys/unix"
)

// secretEchoOff disables terminal echo on fd and returns a restore function.
// It reports false when fd is not a terminal, so callers fall back to a
// plain prompt instead of failing the whole operation.
func secretEchoOff(fd uintptr) (func(), bool) {
	old, err := unix.IoctlGetTermios(int(fd), unix.TCGETS)
	if err != nil {
		return nil, false
	}
	next := *old
	next.Lflag &^= unix.ECHO
	next.Lflag |= unix.ECHONL
	if err := unix.IoctlSetTermios(int(fd), unix.TCSETS, &next); err != nil {
		return nil, false
	}
	return func() { _ = unix.IoctlSetTermios(int(fd), unix.TCSETS, old) }, true
}
