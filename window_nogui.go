//go:build nogui

package main

import (
	"fmt"
	"os"

	"github.com/MatthieuSarter/socquette/internal/config"
)

// openWindow stands in for the configuration window in builds without it (the nogui tag: no Fyne, no CGO), such as
// the Docker image.
func openWindow(config.Paths) int {
	_, _ = fmt.Fprintln(os.Stderr, "this build has no configuration window: run socquette --serve")
	return 2
}
