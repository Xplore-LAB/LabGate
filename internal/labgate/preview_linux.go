//go:build preview

package labgate

import "os"

// This build contains no registration service or account management code.
func Run() {
	if len(os.Args) != 1 || !runDemo() {
		os.Exit(1)
	}
}
