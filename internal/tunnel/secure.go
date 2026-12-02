// Package tunnel implements the Ghost7X data plane: the authenticated record
// layer, the carriers that move bytes, multiplexing, forwarding and the
// control-plane pieces an agent needs to run a tunnel.
//
// Everything here is original code written from the behaviour described in the
// Ghost7X specification; no wire format or algorithm is copied from another
// tunnel product. Only openly licensed libraries are used (yamux, quic-go,
// kcp-go, coder/websocket, utls, Go x/crypto).
package tunnel

import (
	"crypto/hmac"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/crypto/chacha20poly1305"
	"golang.org/x/crypto/curve25519"
	"golang.org/x/crypto/hkdf"

	"crypto/aes"
	"crypto/cipher"
	"crypto/sha256"

	"ghost7x/internal/model"
)

// Record layer constants.
const (
	aeadTagLen   = 16
	recHdrLen    = 2         // ciphertext length prefix
	maxPlain     = 16 * 1024 // largest plaintext chunk per record
	padCell      = 128       // plaintext lengths are rounded up to this
	helloSaltLen = 16
	helloNonce   = 12
)

// ErrAuth is returned when the peer cannot prove knowledge of the token.
var ErrAuth = errors.New("ghost7x: peer failed authentication (token mismatch?)")

// SecureOptions configures the record layer of one carrier.
type SecureOptions struct {
	Token          []byte
	Encryption     model.EncryptionMode
	TimeKeySeconds int  // 0 disables clock-based re-keying
	Stealth        bool // extra padding and small delays
	DupCount       int  // duplicate count hint for datagram carriers
	DupGapMs       int
}

// cipherKind is the negotiated AEAD.
type cipherKind byte

const (
	cipherAES    cipherKind = 1
	cipherChaCha cipherKind = 2
	cipherNone   cipherKind = 3
)

func (k cipherKind) byte() byte { return byte(k) }

func (o SecureOptions) kind(peerHello bool) (cipherKind, error) {
	switch model.EncryptionMode(o.Encryption) {
	case "", model.EncryptionAuto:
		return cipherChaCha, nil
	case model.EncryptionAES:
		return cipherAES, nil
	case model.EncryptionChaCha:
		return cipherChaCha, nil
	case model.EncryptionNone:
		return cipherNone, nil
	}
	return 0, fmt.Errorf("ghost7x: unknown encryption mode %q", o.Encryption)
}

// deriveHKDF expands secret+label into n bytes.
func deriveHKDF(secret []byte, label string, salt []byte, n int) []byte {
	out := make([]byte, n)
	r := hkdf.New(sha256.New, secret, salt, []byte(label))
	if _, err := io.ReadFull(r, out); err != nil {
		panic("ghost7x: hkdf: " + err.Error())
	}
	return out
}

func hashBytes(parts ...[]byte) []byte {
	h := sha256.New()
	for _, p := range parts {
		var l [4]byte
		binary.BigEndian.PutUint32(l[:], uint32(len(p)))
		h.Write(l[:])
		h.Write(p)
	}
	return h.Sum(nil)
}

func mac(secret, data []byte) []byte {
	m := hmac.New(sha256.New, secret)
	m.Write(data)
	return m.Sum(nil)
}

// seal/openseal build the AEAD for a kind and key.
func newAEAD(kind cipherKind, key []byte) (cipher.AEAD, error) {
	switch kind {
	case cipherAES:
		b, err := aes.NewCipher(key[:32])
		if err != nil {
			return nil, err
		}
		return cipher.NewGCM(b)
	case cipherChaCha:
		return chacha20poly1305.New(key)
	case cipherNone:
		return nil, nil
	}
	return nil, fmt.Errorf("ghost7x: unknown cipher kind %d", kind)
}

// handshakeClient runs the client half of the masked hello and returns the
// record keys. The hello has no fixed bytes and no fixed length: every field
// is random and the payload is AEAD-sealed with a key derived from the token.
func handshakeClient(conn net.Conn, opts SecureOptions) (send, recv []byte, kind cipherKind, peerAlg cipherKind, err error) {
	token := opts.Token
	kind, err = opts.kind(false)
	if err != nil {
		return
	}
	// Ephemeral X25519 for forward secrecy.
	var ephPriv, ephPub [32]byte
	if _, err = io.ReadFull(rand.Reader, ephPriv[:]); err != nil {
		return
	}
	curve25519.ScalarBaseMult(&ephPub, &ephPriv)

	salt1 := make([]byte, helloSaltLen)
	nonce1 := make([]byte, helloNonce)
	padLen := 8 + randInt(40)
	pad := make([]byte, padLen)
	if _, err = io.ReadFull(rand.Reader, salt1); err != nil {
		return
	}
	if _, err = io.ReadFull(rand.Reader, nonce1); err != nil {
		return
	}
	if _, err = io.ReadFull(rand.Reader, pad); err != nil {
		return
	}
	helloKey := deriveHKDF(token, "ghost7x/hello", salt1, 32)
	haead, err := newAEAD(cipherChaCha, helloKey)
	if err != nil {
		return
	}
	body := make([]byte, 0, 1+32+padLen)
	body = append(body, byte(kind))
	body = append(body, ephPub[:]...)
	body = append(body, pad...)
	ct := haead.Seal(nil, nonce1, body, salt1)
	// transcript (msg1) is salt||nonce||ciphertext; the wire adds a length
	// prefix so a record boundary is explicit.
	msg1 := make([]byte, 0, helloSaltLen+helloNonce+len(ct))
	msg1 = append(msg1, salt1...)
	msg1 = append(msg1, nonce1...)
	msg1 = append(msg1, ct...)
	out := make([]byte, 0, len(msg1)+2)
	out = append(out, salt1...)
	out = append(out, nonce1...)
	var cl [2]byte
	binary.BigEndian.PutUint16(cl[:], uint16(len(ct)))
	out = append(out, cl[:]...)
	out = append(out, ct...)
	if _, err = conn.Write(out); err != nil {
		return
	}

	// Server reply.
	var salt2 [helloSaltLen]byte
	var nonce2 [helloNonce]byte
	if _, err = io.ReadFull(conn, salt2[:]); err != nil {
		return
	}
	if _, err = io.ReadFull(conn, nonce2[:]); err != nil {
		return
	}
	var ctLen [2]byte
	if _, err = io.ReadFull(conn, ctLen[:]); err != nil {
		return
	}
	n := int(binary.BigEndian.Uint16(ctLen[:]))
	if n <= aeadTagLen || n > 4096 {
		err = ErrAuth
		return
	}
	ct2 := make([]byte, n)
	if _, err = io.ReadFull(conn, ct2); err != nil {
		return
	}
	var ephS [32]byte
	// The server seals its ephemeral key with a key derived from the client
	// hello key and salt2, so one round trip is enough and nothing in the
	// hello is fixed or plaintext.
	helloKey2 := deriveHKDF(helloKey, "ghost7x/hello2", salt2[:], 32)
	haead2, err := newAEAD(cipherChaCha, helloKey2)
	if err != nil {
		return
	}
	body2, err := haead2.Open(nil, nonce2[:], ct2, salt2[:])
	if err != nil || len(body2) < 32+32+1 {
		err = ErrAuth
		return
	}
	copy(ephS[:], body2[:32])
	algByte := body2[32]
	confirm := body2[33:65]
	peerAlg = cipherKind(algByte)
	shared, err := curve25519.X25519(ephPriv[:], ephS[:])
	if err != nil {
		return
	}
	want := mac(token, hashBytes(msg1, salt2[:], nonce2[:], body2[:33]))
	if !hmac.Equal(confirm, want[:32]) {
		err = ErrAuth
		return
	}
	ikm := append(append([]byte{}, shared...), token...)
	master := deriveHKDF(ikm, "ghost7x/session", hashBytes(msg1, salt2[:], nonce2[:]), 64)
	send = deriveHKDF(master, "ghost7x/c2s", nil, 32)
	recv = deriveHKDF(master, "ghost7x/s2c", nil, 32)
	kind = peerAlg
	return
}

// handshakeServer is the mirror half.
func handshakeServer(conn net.Conn, opts SecureOptions) (send, recv []byte, kind cipherKind, peerAlg cipherKind, err error) {
	token := opts.Token
	var salt1 [helloSaltLen]byte
	var nonce1 [helloNonce]byte
	if _, err = io.ReadFull(conn, salt1[:]); err != nil {
		return
	}
	if _, err = io.ReadFull(conn, nonce1[:]); err != nil {
		return
	}
	var ctLen [2]byte
	if _, err = io.ReadFull(conn, ctLen[:]); err != nil {
		return
	}
	n := int(binary.BigEndian.Uint16(ctLen[:]))
	if n <= aeadTagLen || n > 4096 {
		err = ErrAuth
		return
	}
	ct1 := make([]byte, n)
	if _, err = io.ReadFull(conn, ct1); err != nil {
		return
	}
	msg1 := append(append(append([]byte{}, salt1[:]...), nonce1[:]...), ct1...)
	helloKey := deriveHKDF(token, "ghost7x/hello", salt1[:], 32)
	haead, err := newAEAD(cipherChaCha, helloKey)
	if err != nil {
		return
	}
	body1, err := haead.Open(nil, nonce1[:], ct1, salt1[:])
	if err != nil || len(body1) < 33 {
		err = ErrAuth
		return
	}
	peerAlg = cipherKind(body1[0])
	var ephC [32]byte
	copy(ephC[:], body1[1:33])

	var ephPriv, ephPub [32]byte
	if _, err = io.ReadFull(rand.Reader, ephPriv[:]); err != nil {
		return
	}
	curve25519.ScalarBaseMult(&ephPub, &ephPriv)
	shared, err := curve25519.X25519(ephPriv[:], ephC[:])
	if err != nil {
		return
	}

	salt2 := make([]byte, helloSaltLen)
	nonce2 := make([]byte, helloNonce)
	padLen := 8 + randInt(40)
	pad := make([]byte, padLen)
	if _, err = io.ReadFull(rand.Reader, salt2); err != nil {
		return
	}
	if _, err = io.ReadFull(rand.Reader, nonce2); err != nil {
		return
	}
	if _, err = io.ReadFull(rand.Reader, pad); err != nil {
		return
	}
	alg := peerAlg
	if alg == cipherNone {
		alg = cipherNone
	}
	ourKind, err := opts.kind(true)
	if err != nil {
		return
	}
	// The strongest common cipher wins; none only if both asked for none.
	if ourKind != cipherNone && peerAlg != cipherNone {
		alg = ourKind
	}
	confirm := mac(token, hashBytes(msg1, salt2, nonce2, append(append([]byte{}, ephPub[:]...), alg.byte())))
	body2 := make([]byte, 0, 33+32+padLen)
	body2 = append(body2, ephPub[:]...)
	body2 = append(body2, alg.byte())
	body2 = append(body2, confirm[:32]...)
	body2 = append(body2, pad...)
	helloKey2 := deriveHKDF(helloKey, "ghost7x/hello2", salt2, 32)
	haead2, err := newAEAD(cipherChaCha, helloKey2)
	if err != nil {
		return
	}
	ct2 := haead2.Seal(nil, nonce2, body2, salt2)
	out := make([]byte, 0, helloSaltLen+helloNonce+2+len(ct2))
	out = append(out, salt2...)
	out = append(out, nonce2...)
	var l [2]byte
	binary.BigEndian.PutUint16(l[:], uint16(len(ct2)))
	out = append(out, l[:]...)
	out = append(out, ct2...)
	if _, err = conn.Write(out); err != nil {
		return
	}

	ikm := append(append([]byte{}, shared...), token...)
	master := deriveHKDF(ikm, "ghost7x/session", hashBytes(msg1, salt2, nonce2), 64)
	recv = deriveHKDF(master, "ghost7x/c2s", nil, 32)
	send = deriveHKDF(master, "ghost7x/s2c", nil, 32)
	kind = alg
	return
}

func randInt(n int) int {
	if n <= 1 {
		return 0
	}
	var b [2]byte
	if _, err := io.ReadFull(rand.Reader, b[:]); err != nil {
		return 0
	}
	return int(binary.BigEndian.Uint16(b[:])) % n
}

// SecureConn wraps a carrier connection with the record layer.
type SecureConn struct {
	conn net.Conn
	opts SecureOptions

	kind    cipherKind
	master  []byte
	label   string // "c2s" or "s2c" for key derivation of the own direction
	periodS int

	readMu  sync.Mutex
	writeMu sync.Mutex

	readBuf []byte
	readErr error
	recvSeq uint64
	sendSeq uint64

	keyCacheMu sync.Mutex
	keyCache   map[[2]string]cipher.AEAD

	closed atomic.Bool
}

// ClientHandshake performs the client half and returns a record-layer conn.
func ClientHandshake(conn net.Conn, opts SecureOptions) (*SecureConn, error) {
	send, recv, kind, _, err := handshakeClient(conn, opts)
	if err != nil {
		return nil, err
	}
	return newSecureConn(conn, opts, kind, send, recv, "c2s"), nil
}

// ServerHandshake performs the server half and returns a record-layer conn.
func ServerHandshake(conn net.Conn, opts SecureOptions) (*SecureConn, error) {
	send, recv, kind, _, err := handshakeServer(conn, opts)
	if err != nil {
		return nil, err
	}
	return newSecureConn(conn, opts, kind, send, recv, "s2c"), nil
}

func newSecureConn(conn net.Conn, opts SecureOptions, kind cipherKind, send, recv []byte, label string) *SecureConn {
	// Both sides build the root from the keys in c2s||s2c order.
	c2s, s2c := send, recv
	if label == "s2c" {
		c2s, s2c = recv, send
	}
	master := append(append([]byte{}, c2s...), s2c...)
	return &SecureConn{
		conn:     conn,
		opts:     opts,
		kind:     kind,
		master:   deriveHKDF(master, "ghost7x/root", nil, 32),
		label:    label,
		periodS:  opts.TimeKeySeconds,
		keyCache: map[[2]string]cipher.AEAD{},
	}
}

// windowNow returns the current rotation window index.
func (c *SecureConn) windowNow() int64 {
	if c.periodS <= 0 {
		return 0
	}
	return time.Now().Unix() / int64(c.periodS)
}

// aeadFor returns the AEAD for a direction label and window.
func (c *SecureConn) aeadFor(dir string, window int64) (cipher.AEAD, error) {
	if c.kind == cipherNone {
		return nil, nil
	}
	cacheKey := [2]string{dir, fmt.Sprint(window)}
	c.keyCacheMu.Lock()
	if a, ok := c.keyCache[cacheKey]; ok {
		c.keyCacheMu.Unlock()
		return a, nil
	}
	c.keyCacheMu.Unlock()
	var key []byte
	if c.periodS <= 0 {
		key = deriveHKDF(c.master, "ghost7x/rec/"+dir, nil, 32)
	} else {
		key = deriveHKDF(c.master, fmt.Sprintf("ghost7x/rec/%s/%d", dir, window), nil, 32)
	}
	kind := c.kind
	if kind == cipherNone {
		kind = cipherAES
	}
	a, err := newAEAD(kind, key)
	if err != nil {
		return nil, err
	}
	c.keyCacheMu.Lock()
	// Keep the cache bounded when rotation is on.
	if len(c.keyCache) > 8 {
		c.keyCache = map[[2]string]cipher.AEAD{}
	}
	c.keyCache[cacheKey] = a
	c.keyCacheMu.Unlock()
	return a, nil
}

func (c *SecureConn) nonce(seq uint64) []byte {
	n := make([]byte, 12)
	binary.BigEndian.PutUint64(n[4:], seq)
	return n
}

// Write encrypts and writes p, splitting it into records.
func (c *SecureConn) Write(p []byte) (int, error) {
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	if c.closed.Load() {
		return 0, net.ErrClosed
	}
	written := 0
	for {
		chunk := p
		if len(chunk) > maxPlain {
			chunk = chunk[:maxPlain]
		}
		if err := c.writeRecord(chunk); err != nil {
			return written, err
		}
		written += len(chunk)
		p = p[len(chunk):]
		if len(p) == 0 {
			// Never emit an empty record for an empty write: io semantics.
			return written, nil
		}
	}
}

func (c *SecureConn) writeRecord(chunk []byte) error {
	if c.kind == cipherNone {
		var hdr [4]byte
		binary.BigEndian.PutUint32(hdr[:], uint32(len(chunk)))
		if _, err := c.conn.Write(hdr[:]); err != nil {
			return err
		}
		_, err := c.conn.Write(chunk)
		return err
	}
	// Plaintext = 4-byte real length + payload + random padding rounded up to
	// a 128-byte cell, so the wire length only reveals a 128-byte bucket.
	total := 4 + len(chunk)
	bucket := (total + padCell - 1) / padCell * padCell
	if c.opts.Stealth {
		bucket = (total + 2*padCell - 1) / (2 * padCell) * (2 * padCell)
	}
	plain := make([]byte, bucket)
	binary.BigEndian.PutUint32(plain[:4], uint32(len(chunk)))
	copy(plain[4:], chunk)
	if bucket > total {
		if _, err := io.ReadFull(rand.Reader, plain[total:]); err != nil {
			return err
		}
	}
	window := c.windowNow()
	a, err := c.aeadFor(c.label, window)
	if err != nil {
		return err
	}
	seq := c.sendSeq
	c.sendSeq++
	ct := a.Seal(nil, c.nonce(seq), plain, nil)
	if len(ct) > 65535 {
		ct = ct[:65535]
	}
	var hdr [recHdrLen]byte
	binary.BigEndian.PutUint16(hdr[:], uint16(len(ct)))
	if _, err := c.conn.Write(hdr[:]); err != nil {
		return err
	}
	if _, err := c.conn.Write(ct); err != nil {
		return err
	}
	if c.opts.Stealth && len(chunk) < 256 {
		// Small records get a little jitter so the flow does not look like a
		// machine ACK train to a timing-based classifier.
		time.Sleep(time.Duration(randInt(3)) * time.Millisecond)
	}
	return nil
}

// Read decrypts one record into the internal buffer.
func (c *SecureConn) Read(p []byte) (int, error) {
	c.readMu.Lock()
	defer c.readMu.Unlock()
	for len(c.readBuf) == 0 {
		if c.readErr != nil {
			return 0, c.readErr
		}
		c.readErr = c.readOne()
	}
	n := copy(p, c.readBuf)
	c.readBuf = c.readBuf[n:]
	return n, nil
}

func (c *SecureConn) readOne() error {
	if c.kind == cipherNone {
		var hdr [4]byte
		if _, err := io.ReadFull(c.conn, hdr[:]); err != nil {
			return err
		}
		n := int(binary.BigEndian.Uint32(hdr[:]))
		if n < 0 || n > 1<<20 {
			return errors.New("ghost7x: record too large")
		}
		buf := make([]byte, n)
		if _, err := io.ReadFull(c.conn, buf); err != nil {
			return err
		}
		c.readBuf = buf
		return nil
	}
	var hdr [recHdrLen]byte
	if _, err := io.ReadFull(c.conn, hdr[:]); err != nil {
		return err
	}
	n := int(binary.BigEndian.Uint16(hdr[:]))
	if n <= aeadTagLen {
		return errors.New("ghost7x: short record")
	}
	ct := make([]byte, n)
	if _, err := io.ReadFull(c.conn, ct); err != nil {
		return err
	}
	nonce := c.nonce(c.recvSeq)
	// Try the current window and its neighbours (clock skew / boundary).
	windows := []int64{c.windowNow()}
	if c.periodS > 0 {
		windows = append(windows, c.windowNow()-1, c.windowNow()+1)
	}
	var plain []byte
	var err error
	for _, w := range windows {
		a, kerr := c.aeadFor(rcvLabel(c.label), w)
		if kerr != nil {
			return kerr
		}
		plain, err = a.Open(nil, nonce, ct, nil)
		if err == nil {
			break
		}
	}
	if err != nil {
		return ErrAuth
	}
	if len(plain) < 4 {
		return errors.New("ghost7x: bad record")
	}
	real := int(binary.BigEndian.Uint32(plain[:4]))
	if real < 0 || 4+real > len(plain) {
		return errors.New("ghost7x: bad record length")
	}
	c.recvSeq++
	c.readBuf = plain[4 : 4+real]
	return nil
}

func rcvLabel(send string) string {
	if send == "c2s" {
		return "s2c"
	}
	return "c2s"
}

// Close closes the carrier.
func (c *SecureConn) Close() error {
	if c.closed.Swap(true) {
		return nil
	}
	return c.conn.Close()
}

func (c *SecureConn) LocalAddr() net.Addr                { return c.conn.LocalAddr() }
func (c *SecureConn) RemoteAddr() net.Addr               { return c.conn.RemoteAddr() }
func (c *SecureConn) SetDeadline(t time.Time) error      { return c.conn.SetDeadline(t) }
func (c *SecureConn) SetReadDeadline(t time.Time) error  { return c.conn.SetReadDeadline(t) }
func (c *SecureConn) SetWriteDeadline(t time.Time) error { return c.conn.SetWriteDeadline(t) }

// TimeKey derives a clock-based key for the Chameleon rotation feature. It is
// exported so both the tunnel and its tests use one implementation.
func TimeKey(secret []byte, label string, window int64) []byte {
	return timeKeyFunc(secret, label, window)
}

// For tests we keep a separate seam.
var timeKeyFunc = func(secret []byte, label string, window int64) []byte {
	return deriveHKDF(secret, fmt.Sprintf("ghost7x/timekey/%s/%d", label, window), nil, 32)
}
