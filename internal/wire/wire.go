// Package wire defines the small framing Ghost7X uses on top of a carrier
// stream: the per-stream open header and the datagram framing for UDP flows.
package wire

import (
	"bufio"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
)

// Stream kinds.
const (
	KindTCP   byte = 't'
	KindUDP   byte = 'u'
	KindProbe byte = 'p'
)

// MaxDatagram is the largest UDP payload carried in one frame.
const MaxDatagram = 65535

// Header opens one stream and tells the exit where the traffic must go.
type Header struct {
	Kind       byte
	Target     string // host:port on the exit side
	Src        string // client address as seen by the entry
	ProxyProto string // "", "v1", "v2"
	Forward    int    // entry listen port, for stats
}

// WriteHeader serialises the header.
func (h Header) WriteHeader(w io.Writer) error {
	if len(h.Target) > 0xffff || len(h.Src) > 0xffff {
		return errors.New("ghost7x: header field too long")
	}
	pp := byte(0)
	switch h.ProxyProto {
	case "v1":
		pp = 1
	case "v2":
		pp = 2
	}
	var b [1 + 1 + 2 + 2 + 2]byte
	b[0] = h.Kind
	b[1] = pp
	binary.BigEndian.PutUint16(b[2:], uint16(h.Forward))
	binary.BigEndian.PutUint16(b[4:], uint16(len(h.Target)))
	binary.BigEndian.PutUint16(b[6:], uint16(len(h.Src)))
	if _, err := w.Write(b[:]); err != nil {
		return err
	}
	if _, err := io.WriteString(w, h.Target); err != nil {
		return err
	}
	_, err := io.WriteString(w, h.Src)
	return err
}

// ReadHeader reads and validates a stream header.
func ReadHeader(r io.Reader) (Header, error) {
	var h Header
	var b [8]byte
	if _, err := io.ReadFull(r, b[:]); err != nil {
		return h, err
	}
	h.Kind = b[0]
	switch b[1] {
	case 1:
		h.ProxyProto = "v1"
	case 2:
		h.ProxyProto = "v2"
	case 0:
	default:
		return h, fmt.Errorf("ghost7x: unknown proxy protocol %d", b[1])
	}
	h.Forward = int(binary.BigEndian.Uint16(b[2:]))
	tl := int(binary.BigEndian.Uint16(b[4:]))
	sl := int(binary.BigEndian.Uint16(b[6:]))
	if tl == 0 || tl > 512 || sl > 128 {
		return h, errors.New("ghost7x: bad header lengths")
	}
	tb := make([]byte, tl)
	if _, err := io.ReadFull(r, tb); err != nil {
		return h, err
	}
	h.Target = string(tb)
	if sl > 0 {
		sb := make([]byte, sl)
		if _, err := io.ReadFull(r, sb); err != nil {
			return h, err
		}
		h.Src = string(sb)
	}
	switch h.Kind {
	case KindTCP, KindUDP, KindProbe:
	default:
		return h, fmt.Errorf("ghost7x: unknown stream kind %q", h.Kind)
	}
	return h, nil
}

// WriteDatagram writes a length-prefixed UDP payload.
func WriteDatagram(w io.Writer, p []byte) error {
	if len(p) > MaxDatagram {
		return errors.New("ghost7x: datagram too large")
	}
	var h [2]byte
	binary.BigEndian.PutUint16(h[:], uint16(len(p)))
	if _, err := w.Write(h[:]); err != nil {
		return err
	}
	_, err := w.Write(p)
	return err
}

// ReadDatagram reads one length-prefixed UDP payload. The buffer is reused by
// the caller and must not be retained.
func ReadDatagram(r io.Reader, buf []byte) ([]byte, error) {
	var h [2]byte
	if _, err := io.ReadFull(r, h[:]); err != nil {
		return nil, err
	}
	n := int(binary.BigEndian.Uint16(h[:]))
	if n == 0 {
		return buf[:0], nil
	}
	if cap(buf) < n {
		buf = make([]byte, n)
	}
	buf = buf[:n]
	if _, err := io.ReadFull(r, buf); err != nil {
		return nil, err
	}
	return buf, nil
}

// Reader is a buffered reader used once per stream so a header and the first
// payload byte cannot be lost between two reads.
func Reader(c io.Reader) *bufio.Reader { return bufio.NewReaderSize(c, 4096) }
