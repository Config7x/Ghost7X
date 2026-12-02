//go:build !linux

package menu

// secretEchoOff is a no-op off Linux: there is no terminal to silence, so
// callers fall back to a plain prompt.
func secretEchoOff(fd uintptr) (func(), bool) { return nil, false }
