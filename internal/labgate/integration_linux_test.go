//go:build !preview

package labgate

import (
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestPlan(t *testing.T) {
	for _, bad := range [][2]string{
		{"127.0.0.1", "10.0.0.0/8"}, {"10.0.0.1", "10.0.0.0/7"}, {"10.0.0.1", "0.0.0.0/0"},
		{"10.0.0.1", "192.168.1.1/24"}, {"10.0.0.1", "192.168.0.0/15"}, {"10.0.0.1", "::/0"},
		{"10.0.0.1", "192.168.1.0/24\nMatch All"},
	} {
		if _, e := addresses(bad[0], bad[1]); e == nil {
			t.Fatal(bad)
		}
	}
	cfg, e := addresses("192.168.33.8", "172.16.1.0/24")
	if e != nil || !cfg.permits("172.16.1.4 42000 192.168.33.8 22") {
		t.Fatal("valid private connection rejected")
	}
	for _, s := range []string{"", "172.16.2.0 90 192.168.33.8 22", "172.16.1.4 90 192.168.33.1 22", "172.16.1.4 90 192.168.33.8 2222"} {
		if cfg.permits(s) {
			t.Fatal(s)
		}
	}
	for _, s := range []string{"ForceCommand " + forced, "DisableForwarding yes", "PermitUserRC no", "PermitTunnel no", "DenyUsers labjoin", "DenyGroups labmembers", "Address *,!172.16.1.0/24", "LocalAddress *,!192.168.33.8"} {
		if !strings.Contains(cfg.rules(), s) {
			t.Fatal(s)
		}
	}
}

func TestPeerUID(t *testing.T) {
	addr := &net.UnixAddr{Name: filepath.Join(t.TempDir(), "test.sock"), Net: "unix"}
	ln, err := net.ListenUnix("unix", addr)
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	client, err := net.DialUnix("unix", nil, addr)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	server, err := ln.AcceptUnix()
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	for _, c := range []*net.UnixConn{client, server} {
		if !peerIs(c, os.Getuid()) || peerIs(c, os.Getuid()+1) {
			t.Fatal("peer mismatch")
		}
	}
}

func TestLocalAccount(t *testing.T) {
	q := Request{"测试用户", "lgunitfixture", "abc:890!"}
	for _, scenario := range []string{"ok", "existing", "group", "lookup", "create", "extra", "pam", "expire"} {
		t.Run(scenario, func(t *testing.T) {
			created, set, activated := false, false, false
			invoke := func(stdin, cmd string, args ...string) (string, int) {
				if strings.Contains(strings.Join(args, " "), q.Password) {
					t.Fatal("secret in argv")
				}
				if stdin != "" && cmd != "/usr/sbin/chpasswd" {
					t.Fatal("secret outside chpasswd")
				}
				switch cmd {
				case "/usr/bin/getent":
					if scenario == "existing" || (scenario == "group" && args[0] == "group") {
						return "present", 0
					}
					if scenario == "lookup" {
						return "", 3
					}
					if !created {
						return "", 2
					}
					return q.User + ":x:1002:1002:" + q.Name + ":/home/" + q.User + ":/bin/bash", 0
				case "/usr/sbin/useradd":
					if !slices.Contains(args, group) || !slices.Contains(args, "1970-01-02") || !slices.Contains(args, "HOME_MODE=0700") {
						t.Fatal("unsafe defaults")
					}
					if scenario == "create" {
						return "", 1
					}
					created = true
				case "/usr/bin/id":
					if scenario == "extra" {
						return "1002 999 27", 0
					}
					return "1002 999", 0
				case "/usr/sbin/chpasswd":
					if !created || stdin != q.User+":"+q.Password+"\n" {
						t.Fatal("incorrect password transfer")
					}
					if scenario == "pam" {
						return "", 1
					}
					set = true
				case "/usr/sbin/usermod":
					if !set || !slices.Equal(args, []string{"--expiredate", "", "--", q.User}) {
						t.Fatal("premature activation")
					}
					if scenario == "expire" {
						return "", 1
					}
					activated = true
				default:
					t.Fatal("unexpected command", cmd)
				}
				return "", 0
			}
			result := addLinux(q, 999, invoke)
			if result.OK != (scenario == "ok") || activated != result.OK || strings.Contains(result.Message, q.Password) {
				t.Fatal("wrong outcome")
			}
			if scenario != "ok" && scenario != "expire" && set {
				t.Fatal("unexpected password change")
			}
			if slices.Contains([]string{"existing", "group", "lookup"}, scenario) && created {
				t.Fatal("overwrote existing account")
			}
		})
	}
}
