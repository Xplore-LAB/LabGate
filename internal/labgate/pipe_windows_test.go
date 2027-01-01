//go:build !preview

package labgate

import (
	"context"
	"crypto/rand"
	"crypto/tls"
	"github.com/Microsoft/go-winio"
	"io"
	"net"
	"path/filepath"

	"testing"
	"time"
)

func TestPipeACL(t *testing.T) {
	name := channel + "-fixture-" + rand.Text()
	ln, e := listen(name, current())
	if e != nil {
		t.Fatal(e)
	}
	defer ln.Close()
	go func() {
		c, e := ln.Accept()
		if e == nil {
			c.Close()
		}
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	c, e := winio.DialPipeAccess(ctx, name, 0x12019b)
	if e != nil {
		t.Fatal(e)
	}
	c.Close()
}
func TestFlowIdentity(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "service.cer")
	key, e := instanceIdentity(file)
	if e != nil {
		t.Fatal(e)
	}
	other, e := instanceIdentity(filepath.Join(dir, "other.cer"))
	if e != nil {
		t.Fatal(e)
	}
	for _, tc := range []struct {
		hostname, expected string
		server             tls.Certificate
		allow              bool
	}{
		{channel, channel, key, true}, {"fixture-other-role", "fixture-other-role", key, true},
		{channel, channel, other, false}, {channel, "fixture-other-role", key, false},
	} {
		a, b := net.Pipe()
		a.SetDeadline(time.Now().Add(3 * time.Second))
		b.SetDeadline(time.Now().Add(3 * time.Second))
		done := make(chan struct{})
		go func() {
			defer close(done)
			defer a.Close()
			c := tls.Server(a, &tls.Config{MinVersion: tls.VersionTLS13, Certificates: []tls.Certificate{tc.server}, NextProtos: []string{pipeRole(tc.hostname)}})
			c.Write([]byte("live"))
		}()
		conn, err := checkEntry(b, file, tc.expected)
		if (err == nil) != tc.allow {
			t.Fatal("entry identity acceptance failed", tc.allow, err)
		}
		if err == nil {
			buf := make([]byte, 4)
			if _, err = io.ReadFull(conn, buf); err != nil || string(buf) != "live" {
				t.Fatal("response")
			}
		}
		b.Close()
		<-done
	}
}
func TestPipeExchange(t *testing.T) {
	path := filepath.Join(t.TempDir(), "entry.cer")
	key, e := instanceIdentity(path)
	if e != nil {
		t.Fatal(e)
	}
	name := channel + "-fixture-" + rand.Text()
	raw, e := listen(name, current())
	if e != nil {
		t.Fatal(e)
	}
	ln := secureListener(raw, key, channel)
	defer ln.Close()
	go func() {
		c, e := ln.Accept()
		if e != nil {
			return
		}
		defer c.Close()
		c.SetDeadline(time.Now().Add(3 * time.Second))
		c.Write([]byte("active"))
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	c, e := winio.DialPipeAccess(ctx, name, 0x12019b)
	if e != nil {
		t.Fatal(e)
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(3 * time.Second))
	connected, e := checkEntry(c, path, channel)
	if e != nil {
		t.Fatal(e)
	}
	buf := make([]byte, 6)
	if _, e = io.ReadFull(connected, buf); e != nil || string(buf) != "active" {
		t.Fatal("exchange failed")
	}
}
