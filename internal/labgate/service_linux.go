//go:build !preview

package labgate

import (
	"encoding/json"
	"io"
	"net"
	"os"
	"time"

	"golang.org/x/sys/unix"
)

// Authenticate the kernel-reported identity at both ends, before sending
// credentials to the broker or accepting a request from the login shell.
func peerIs(c *net.UnixConn, uid int) bool {
	raw, err := c.SyscallConn()
	if err != nil {
		return false
	}
	ok := false
	err = raw.Control(func(fd uintptr) {
		cred, e := unix.GetsockoptUcred(int(fd), unix.SOL_SOCKET, unix.SO_PEERCRED)
		ok = e == nil && int(cred.Uid) == uid
	})
	return err == nil && ok
}

func submit(q input) result {
	bad := failure("注册服务未确认，请联系管理员核实后再试。")
	c, e := net.DialTimeout("unix", socketPath, 3*time.Second)
	if e != nil {
		return bad
	}
	defer c.Close()
	if !peerIs(c.(*net.UnixConn), 0) {
		return bad
	}
	c.SetDeadline(time.Now().Add(50 * time.Second))
	var r result
	if json.NewEncoder(c).Encode(q) != nil || json.NewDecoder(io.LimitReader(c, 2048)).Decode(&r) != nil {
		return bad
	}
	return r
}

func serveLinux(cfg config) error {
	if !trusted(socketDir, true) {
		return errConfig
	}
	unix.Umask(0077)
	ln, e := net.ListenUnix("unix", &net.UnixAddr{Name: socketPath, Net: "unix"})
	if e != nil {
		return e
	}
	defer ln.Close()
	if os.Chown(socketPath, 0, cfg.gid) != nil || os.Chmod(socketPath, 0660) != nil {
		return errConfig
	}
	b := broker{create: func(q Request) Response {
		if !cfg.matches() {
			return failure("入口配置已改变，请联系管理员。")
		}
		return addLinux(q, cfg.members, execute)
	}}
	slots := make(chan struct{}, 6)
	for {
		conn, err := ln.AcceptUnix()
		if err != nil {
			return err
		}
		if !peerIs(conn, cfg.uid) {
			conn.Close()
			continue
		}
		select {
		case slots <- struct{}{}:
			go func() { defer func() { <-slots }(); b.serve(conn) }()
		default:
			conn.Close()
		}
	}
}
