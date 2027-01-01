package labgate

import (
	"os"
	"strings"

	"golang.org/x/sys/windows"
)

// Keep keyboard input in the console. Plain pipes cannot control local echo.
func runForm(server string, submit func(input) result, demo bool) bool {
	h := windows.Handle(os.Stdin.Fd())
	var mode, outputMode uint32
	if windows.GetConsoleMode(h, &mode) != nil || windows.GetConsoleMode(windows.Handle(os.Stdout.Fd()), &outputMode) != nil {
		if demo {
			writeText("请在 Windows 交互终端中打开演示。\r\n")
			return false
		}
		writeText("请用交互终端注册。请去掉 -T 并重新连接，不要在这里输入密码。\r\nssh labjoin@" + server + "\r\n")
		return false
	}
	defer windows.SetConsoleMode(h, mode)
	received := "已输入"
	prompt := func(label string, hidden bool) string {
		if hidden {
			return readPrivate(h, label, received)
		}
		if windows.SetConsoleMode(h, mode|windows.ENABLE_LINE_INPUT|windows.ENABLE_PROCESSED_INPUT|windows.ENABLE_ECHO_INPUT) != nil {
			return ""
		}
		writeText(label)
		var raw [256]uint16
		defer clear(raw[:])
		var n uint32
		if windows.ReadConsole(h, &raw[0], uint32(len(raw)-1), &n, nil) != nil || n == 0 || n >= uint32(len(raw)-1) {
			return ""
		}
		return strings.TrimSpace(windows.UTF16ToString(raw[:n]))
	}
	var info windows.ConsoleScreenBufferInfo
	width := 64
	out := windows.Handle(os.Stdout.Fd())
	if windows.GetConsoleScreenBufferInfo(out, &info) == nil && info.Window.Right > info.Window.Left {
		width = int(info.Window.Right-info.Window.Left) + 1
	}
	color := os.Getenv("NO_COLOR") == "" && os.Getenv("TERM") != "dumb" &&
		windows.SetConsoleMode(out, outputMode|windows.ENABLE_PROCESSED_OUTPUT|windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING) == nil
	if color {
		defer windows.SetConsoleMode(out, outputMode)
		received = palette(true).muted + received + palette(true).reset
	}
	return renderForm(prompt, writeText, submit, width, color, server, demo)
}
