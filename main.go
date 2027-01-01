//go:build windows || linux

package main

import "github.com/Xplore-LAB/LabGate/internal/labgate"

func main() {
	labgate.Run()
}
