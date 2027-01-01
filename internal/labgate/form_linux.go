package labgate

import (
	"fmt"
	"os"
	"os/signal"
	"strings"

	"golang.org/x/sys/unix"
)

func writeText(s string) {
	fmt.Print(strings.ReplaceAll(s, "\r\n", "\n"))
}

// Read one canonical line at a time. Disable echo before showing the
// password prompt, discard type-ahead and restore the terminal on exit.
func runForm(server string, send func(input) result, demo bool) bool {
	fd := int(os.Stdin.Fd())
	saved, err := unix.IoctlGetTermios(fd, unix.TCGETS)
	size, e := unix.IoctlGetWinsize(int(os.Stdout.Fd()), unix.TIOCGWINSZ)
	if err != nil || e != nil {
		writeText("需要交互终端。请去掉 -T，不要在这里输入密码。\n")
		return false
	}
	color := os.Getenv("NO_COLOR") == "" && os.Getenv("TERM") != "dumb"
	stop := make(chan os.Signal, 1)
	done := make(chan struct{})
	signal.Notify(stop, unix.SIGINT, unix.SIGHUP, unix.SIGTERM, unix.SIGQUIT, unix.SIGTSTP)
	restore := func() { _ = unix.IoctlSetTermios(fd, unix.TCSETSF, saved) }
	defer func() { signal.Stop(stop); close(done); restore() }()
	go func() {
		select {
		case <-stop:
			restore()
			os.Exit(1)
		case <-done:
		}
	}()
	ask := func(label string, hidden bool) string {
		mode := *saved
		mode.Lflag |= unix.ICANON | unix.ISIG | unix.ECHO | unix.ECHOCTL
		if hidden {
			mode.Lflag &^= unix.ECHO | unix.ECHONL
		}
		if unix.IoctlSetTermios(fd, unix.TCSETSF, &mode) != nil {
			return ""
		}
		writeText(label)
		var raw [513]byte
		defer clear(raw[:])
		n, err := os.Stdin.Read(raw[:])
		if err != nil || n < 2 || raw[n-1] != '\n' || n == len(raw) {
			if hidden {
				writeText("\n")
			}
			return ""
		}
		line := string(raw[:n-1])
		if !hidden {
			return strings.TrimSpace(line)
		}
		c := palette(color)
		writeText(c.muted + "已输入" + c.reset + "\n")
		return line
	}
	width := int(size.Col)
	if width == 0 {
		width = 64
	}
	return renderForm(ask, writeText, send, width, color, server, demo)
}
