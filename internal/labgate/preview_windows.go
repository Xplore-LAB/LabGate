//go:build preview

package labgate

import (
	"golang.org/x/sys/windows"
	"os"
)

// Run starts the local demo without the account API, service or named pipe.
func Run() {
	if len(os.Args) != 1 {
		writeText("本程序仅用于演示，请直接运行，不需要参数。\r\n")
		os.Exit(2)
	}
	ok := runDemo()
	h := windows.Handle(os.Stdin.Fd())
	var mode uint32
	if windows.GetConsoleMode(h, &mode) == nil {
		writeText("\r\n按 Enter 退出演示。")
		var end [4]uint16
		var n uint32
		_ = windows.ReadConsole(h, &end[0], uint32(len(end)), &n, nil)
		clear(end[:])
	}
	if !ok {
		os.Exit(1)
	}
}
