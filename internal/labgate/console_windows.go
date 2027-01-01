package labgate

import (
	"golang.org/x/sys/windows"
	"io"
	"os"
	"strings"
)

func writeText(s string) {
	b := windows.StringToUTF16(s)
	var n uint32
	if windows.WriteConsole(windows.Handle(os.Stdout.Fd()), &b[0], uint32(len(b)-1), &n, nil) != nil {
		io.WriteString(os.Stdout, s)
	}
}
func readPrivate(h windows.Handle, prompt, status string) string {
	var mode uint32
	if windows.GetConsoleMode(h, &mode) != nil {
		return ""
	}
	if windows.SetConsoleMode(h, (mode|windows.ENABLE_LINE_INPUT|windows.ENABLE_PROCESSED_INPUT)&^windows.ENABLE_ECHO_INPUT) != nil {
		return ""
	}
	defer windows.SetConsoleMode(h, mode)
	writeText(prompt)
	out := windows.Handle(os.Stdout.Fd())
	var before, after windows.ConsoleScreenBufferInfo
	mark := status != "" && windows.GetConsoleScreenBufferInfo(out, &before) == nil && before.CursorPosition.X > 0 && before.CursorPosition.X+7 < before.Size.X
	// Leave room for line endings and the full-buffer guard.
	var buf [256 + 4]uint16
	defer clear(buf[:])
	var count uint32
	e := windows.ReadConsole(h, &buf[0], uint32(len(buf)-1), &count, nil)
	newline := true
	if mark && windows.GetConsoleScreenBufferInfo(out, &after) == nil && before.Size == after.Size {
		p := after.CursorPosition
		newline = p.X != 0
		if e == nil && count > 0 && count < uint32(len(buf)-1) && buf[0] != '\r' && buf[0] != '\n' {
			// Some Windows consoles advance to the next row even with echo disabled.
			if p.X == 0 && p.Y > 0 && (p.Y == before.CursorPosition.Y+1 || (p.Y == before.CursorPosition.Y && p.Y == before.Size.Y-1)) {
				target := windows.Coord{X: before.CursorPosition.X, Y: p.Y - 1}
				if windows.SetConsoleCursorPosition(out, target) == nil {
					p = target
					newline = true
				}
			}
			if p.X == before.CursorPosition.X && newline {
				writeText(status)
			}
		}
	}
	if newline {
		writeText("\r\n")
	}
	if e != nil || count == 0 || count >= uint32(len(buf)-1) {
		return ""
	}
	return strings.TrimRight(windows.UTF16ToString(buf[:count]), "\r\n")
}
