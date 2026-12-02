//go:build !nogui

package main

import (
	"github.com/MatthieuSarter/socquette/internal/config"
	"github.com/MatthieuSarter/socquette/internal/gui"
)

// openWindow opens the configuration window.
func openWindow(paths config.Paths) int {
	gui.Run(paths)
	return 0
}
