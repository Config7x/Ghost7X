//go:build !linux

package tunnel

import (
	"context"
	"fmt"
	"net"
	"runtime"
)

func rawUnsupported(name string) error {
	return fmt.Errorf("%s needs raw sockets and is only implemented on Linux (this is %s)", name, runtime.GOOS)
}

func listenPaqet(cfg CarrierConfig) (rawListener, error) { return nil, rawUnsupported("paqet") }

func dialPaqet(ctx context.Context, cfg CarrierConfig) (net.Conn, error) {
	return nil, rawUnsupported("paqet")
}

func listenIPSpoof(cfg CarrierConfig) (rawListener, error) { return nil, rawUnsupported("ip-spoof") }

func dialIPSpoof(ctx context.Context, cfg CarrierConfig) (net.Conn, error) {
	return nil, rawUnsupported("ip-spoof")
}
