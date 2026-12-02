//go:build !windows

package main

// attachConsole is only needed on Windows.
func attachConsole() {
	// No-op: outside Windows, a process always inherits its parent's terminal.
}
