package tunnel

import (
	"bytes"
	"io"
	"net"
	"testing"
	"time"

	"ghost7x/internal/model"
)

func securePair(t *testing.T, token string, opts SecureOptions) (net.Conn, net.Conn) {
	t.Helper()
	a, b := net.Pipe()
	opts.Token = []byte(token)
	done := make(chan *SecureConn, 1)
	go func() {
		sc, err := ServerHandshake(b, opts)
		if err != nil {
			done <- nil
			return
		}
		done <- sc
	}()
	c, err := ClientHandshake(a, opts)
	if err != nil {
		t.Fatalf("client handshake: %v", err)
	}
	server := <-done
	if server == nil {
		t.Fatalf("server handshake failed")
	}
	return c, server
}

func TestSecureRoundTrip(t *testing.T) {
	c, s := securePair(t, "correct-horse", SecureOptions{Encryption: model.EncryptionAuto})
	defer c.Close()
	defer s.Close()

	msg := bytes.Repeat([]byte("ghost7x"), 500)
	go func() {
		if _, err := c.Write(msg); err != nil {
			t.Errorf("write: %v", err)
		}
	}()
	got := make([]byte, len(msg))
	if _, err := io.ReadFull(s, got); err != nil {
		t.Fatalf("read: %v", err)
	}
	if !bytes.Equal(got, msg) {
		t.Fatalf("payload mismatch: got %d bytes", len(got))
	}
}

func TestSecureRejectsWrongToken(t *testing.T) {
	a, b := net.Pipe()
	defer a.Close()
	defer b.Close()
	go func() {
		if _, err := ServerHandshake(b, SecureOptions{Token: []byte("right")}); err != nil {
			_ = b.Close()
		}
	}()
	if _, err := ClientHandshake(a, SecureOptions{Token: []byte("wrong")}); err == nil {
		t.Fatal("handshake with a different token must fail")
	}
}

func TestSecureBothCiphers(t *testing.T) {
	for _, mode := range []model.EncryptionMode{model.EncryptionAES, model.EncryptionChaCha, model.EncryptionNone} {
		t.Run(string(mode), func(t *testing.T) {
			c, s := securePair(t, "tok", SecureOptions{Encryption: mode})
			defer c.Close()
			defer s.Close()
			go func() { _, _ = c.Write([]byte("ping")) }()
			buf := make([]byte, 4)
			if _, err := io.ReadFull(s, buf); err != nil {
				t.Fatalf("read: %v", err)
			}
			if string(buf) != "ping" {
				t.Fatalf("got %q", buf)
			}
		})
	}
}

func TestTimeKeyRotation(t *testing.T) {
	// Two keys one window apart must differ, and the same window must match.
	k1 := TimeKey([]byte("secret"), "rec", 100)
	k2 := TimeKey([]byte("secret"), "rec", 101)
	if bytes.Equal(k1, k2) {
		t.Fatal("keys for different windows must differ")
	}
	if !bytes.Equal(k1, TimeKey([]byte("secret"), "rec", 100)) {
		t.Fatal("key derivation is not deterministic")
	}
	if len(k1) != 32 {
		t.Fatalf("want 32-byte key, got %d", len(k1))
	}
}

func TestSecureWithReKeying(t *testing.T) {
	c, s := securePair(t, "tok", SecureOptions{Encryption: model.EncryptionAuto, TimeKeySeconds: 1})
	defer c.Close()
	defer s.Close()
	for i := 0; i < 3; i++ {
		msg := []byte{'a' + byte(i)}
		go func() { _, _ = c.Write(msg) }()
		buf := make([]byte, 1)
		if _, err := io.ReadFull(s, buf); err != nil {
			t.Fatalf("read %d: %v", i, err)
		}
		if buf[0] != msg[0] {
			t.Fatalf("read %d: got %q", i, buf)
		}
		time.Sleep(1200 * time.Millisecond)
	}
}
