package tunnel

import (
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"strconv"
)

// writeProxyHeader speaks PROXY protocol v1 or v2 to the backend so it sees
// the real client address (needed for per-account IP limits, logs, fail2ban).
func writeProxyHeader(src net.Conn, backend net.Conn, version, clientAddr, backendLocal string) error {
	cHost, cPort, err := net.SplitHostPort(clientAddr)
	if err != nil {
		return nil // reported by the caller as a missing header, not a broken conn
	}
	sHost, sPort := "", ""
	if host, port, err := net.SplitHostPort(src.LocalAddr().String()); err == nil {
		// The tunnel's own peer is not the user; keep it as the proxy side.
		sHost, sPort = host, port
	}
	if bHost, bPort, err := net.SplitHostPort(backendLocal); err == nil {
		_ = bHost
		_ = bPort
	}
	switch version {
	case "v1":
		line := fmt.Sprintf("PROXY TCP4 %s %s %s %s\r\n", cHost, firstNonEmpty(sHost, "0.0.0.0"), cPort, firstNonEmpty(sPort, "0"))
		_, err := io.WriteString(backend, line)
		return err
	case "v2":
		return writeProxyV2(backend, cHost, cPort, firstNonEmpty(sHost, "0.0.0.0"), firstNonEmpty(sPort, "0"))
	}
	return nil
}

func writeProxyV2(w io.Writer, srcHost, srcPort, dstHost, dstPort string) error {
	ip := net.ParseIP(srcHost)
	dip := net.ParseIP(dstHost)
	if ip == nil || dip == nil {
		return fmt.Errorf("proxy v2: not an address")
	}
	sp, _ := strconv.Atoi(srcPort)
	dp, _ := strconv.Atoi(dstPort)
	var fam byte
	var addrs []byte
	if ip.To4() != nil && dip.To4() != nil {
		fam = 0x11
		addrs = append(append([]byte{}, ip.To4()...), dip.To4()...)
	} else {
		fam = 0x21
		addrs = append(append([]byte{}, ip.To16()...), dip.To16()...)
	}
	body := binary.BigEndian.AppendUint16(addrs, uint16(sp))
	body = binary.BigEndian.AppendUint16(body, uint16(dp))
	sig := []byte{0x0D, 0x0A, 0x0D, 0x0A, 0x00, 0x0D, 0x0A, 0x51, 0x55, 0x49, 0x54, 0x0A}
	hdr := append(append([]byte{}, sig...), 0x21, fam)
	hdr = binary.BigEndian.AppendUint16(hdr, uint16(len(body)))
	_, err := w.Write(append(hdr, body...))
	return err
}
