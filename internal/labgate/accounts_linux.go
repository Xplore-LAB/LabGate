//go:build !preview

package labgate

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

type runner func(stdin, command string, args ...string) (string, int)

// Use fixed executable paths, a minimal environment and no shell. Credentials
// go only to chpasswd on stdin. Never echo subprocess errors to the terminal.
func execute(stdin, command string, args ...string) (string, int) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, command, args...)
	cmd.Env = []string{"PATH=/usr/sbin:/usr/bin:/sbin:/bin", "LANG=C.UTF-8"}
	cmd.Stdin = strings.NewReader(stdin)
	out, err := cmd.Output()
	if err == nil {
		return strings.TrimSpace(string(out)), 0
	}
	var status *exec.ExitError
	if errors.As(err, &status) {
		return "", status.ExitCode()
	}
	return "", -1
}

// Stage accounts expired. Any failure leaves an administrative review item,
// never an automatic deletion, overwrite of an existing user, or retry of PAM.
func addLinux(q Request, members int, run runner) Response {
	bad := failure("注册未完成，请联系管理员核对账号和系统密码策略。")
	taken := failure("用户名已被占用，请换一个用户名。")
	if validate(q) != "" || len(q.Password) > 511 || members <= 0 {
		return bad
	}
	for _, db := range []string{"passwd", "group"} {
		_, code := run("", "/usr/bin/getent", db, q.User)
		if code == 0 {
			return taken
		}
		if code != 2 {
			return bad
		}
	}
	home := "/home/" + q.User
	if _, err := os.Lstat(home); !os.IsNotExist(err) {
		return taken
	}
	_, code := run("", "/usr/sbin/useradd", "--create-home", "--home-dir", home, "--key", "HOME_MODE=0700", "--user-group", "--groups", group, "--shell", "/bin/bash", "--expiredate", "1970-01-02", "--comment", q.Name, "--", q.User)
	if code != 0 {
		return bad
	}
	entry, code := run("", "/usr/bin/getent", "passwd", q.User)
	fields := strings.Split(entry, ":")
	if code != 0 || len(fields) != 7 || fields[0] != q.User || fields[4] != q.Name || fields[5] != home || fields[6] != "/bin/bash" {
		return bad
	}
	uid, e := strconv.Atoi(fields[2])
	gid, e2 := strconv.Atoi(fields[3])
	if e != nil || e2 != nil || uid < 1000 || uid > 60000 || gid < 1000 || gid > 60000 || gid == members {
		return bad
	}
	ids, code := run("", "/usr/bin/id", "-G", "--", q.User)
	allowed := map[string]bool{fields[3]: true, strconv.Itoa(members): true}
	if code != 0 {
		return bad
	}
	for _, s := range strings.Fields(ids) {
		if !allowed[s] {
			return bad
		}
		delete(allowed, s)
	}
	if len(allowed) != 0 {
		return bad
	}
	if _, code = run(q.User+":"+q.Password+"\n", "/usr/sbin/chpasswd"); code != 0 {
		return bad
	}
	if _, code = run("", "/usr/sbin/usermod", "--expiredate", "", "--", q.User); code != 0 {
		return bad
	}
	return Response{OK: true}
}
