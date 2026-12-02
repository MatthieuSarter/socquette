// Socquette is an authenticated SOCKS5 and HTTP proxy with a desktop configuration window.
//
// Without argument it opens the configuration window; with --serve it runs the proxy server (what the service runs).
package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"

	"golang.org/x/term"

	"github.com/MatthieuSarter/socquette/internal/auth"
	"github.com/MatthieuSarter/socquette/internal/config"
	"github.com/MatthieuSarter/socquette/internal/control"
	"github.com/MatthieuSarter/socquette/internal/server"
	"github.com/MatthieuSarter/socquette/internal/version"
)

func main() {
	if len(os.Args) > 1 {
		attachConsole()
	}
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	fs := flag.NewFlagSet("socquette", flag.ContinueOnError)
	serve := fs.Bool("serve", false, "")
	showVersion := fs.Bool("version", false, "")
	hashPassword := fs.Bool("hash-password", false, "")
	// Hidden: used by the configuration window to run a service action with elevated rights.
	action := fs.String("service", "", "")
	conf := fs.String("conf", "", "")
	fs.Usage = func() {
		_, _ = fmt.Fprint(fs.Output(), "usage: socquette [--serve | --hash-password | --version]\n\n"+
			"  (no argument)    open the configuration window\n"+
			"  --serve          run the proxy server\n"+
			"  --hash-password  read a password (first line of the standard input) and print its password_hash\n"+
			"  --version        print the version\n\n"+
			"The configuration is socquette.toml, in $SOCQUETTE_CONF or else the current directory.\n")
	}
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() > 0 {
		fs.Usage()
		return 2
	}
	cwd, err := os.Getwd()
	if err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		return 1
	}
	dir := os.Getenv("SOCQUETTE_CONF")
	if *conf != "" {
		dir = *conf
	}
	paths := config.ResolvePaths(dir, cwd)

	switch {
	case *showVersion:
		fmt.Println("socquette", version.Version)
	case *hashPassword:
		h, err := readPassword()
		if err == nil {
			h, err = auth.HashPassword(h)
		}
		if err != nil {
			_, _ = fmt.Fprintln(os.Stderr, err)
			return 1
		}
		fmt.Println(h)
	case *action != "":
		if err := control.Do(control.Action(*action), paths); err != nil {
			if log, closer, lerr := server.NewLogger(paths.Log, os.Stderr); lerr == nil {
				log.Error("service action failed", "action", *action, "error", err)
				_ = closer.Close()
			}
			return 1
		}
	case *serve:
		if err := control.RunServe(paths); err != nil {
			_, _ = fmt.Fprintln(os.Stderr, err)
			return 1
		}
	default:
		return openWindow(paths)
	}
	return 0
}

// readPassword reads the password to hash: typed without echo on a terminal, else the first line of the standard input.
func readPassword() (string, error) {
	fd := int(os.Stdin.Fd()) //nolint:gosec // A file descriptor always fits in an int.
	if !term.IsTerminal(fd) {
		return auth.ReadPassword(os.Stdin)
	}
	_, _ = fmt.Fprint(os.Stderr, "Password: ")
	pw, err := term.ReadPassword(fd)
	_, _ = fmt.Fprintln(os.Stderr)
	if err != nil {
		return "", fmt.Errorf("read password: %w", err)
	}
	return auth.ReadPassword(bytes.NewReader(pw))
}
