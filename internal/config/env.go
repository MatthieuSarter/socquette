package config

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
)

// Environment variables overriding the keys of socquette.toml. An unset or empty variable leaves its key as is.
const (
	EnvHTTPEnabled    = "SOCQUETTE_HTTP_ENABLED"
	EnvHTTPListen     = "SOCQUETTE_HTTP_LISTEN"
	EnvHTTPPort       = "SOCQUETTE_HTTP_PORT"
	EnvHTTPAnonymous  = "SOCQUETTE_HTTP_ANONYMOUS"
	EnvSOCKSEnabled   = "SOCQUETTE_SOCKS_ENABLED"
	EnvSOCKSListen    = "SOCQUETTE_SOCKS_LISTEN"
	EnvSOCKSPort      = "SOCQUETTE_SOCKS_PORT"
	EnvSOCKSAnonymous = "SOCQUETTE_SOCKS_ANONYMOUS"
	EnvSOCKSAdvertise = "SOCQUETTE_SOCKS_ADVERTISE_ADDRESS"
	// EnvUser and EnvUserHash, set together, add a user allowed on both proxies (replacing a file user of the
	// same name).
	EnvUser     = "SOCQUETTE_USER"
	EnvUserHash = "SOCQUETTE_PASSWORD_HASH"
)

// ApplyEnv returns c with the keys set by the environment variables (read through lookup, e.g. os.LookupEnv)
// overridden. It doesn't validate the result: call Validate on it.
func ApplyEnv(c Config, lookup func(string) (string, bool)) (Config, error) {
	var errs []error
	get := func(name string) (string, bool) {
		v, ok := lookup(name)
		return v, ok && v != ""
	}
	str := func(name string, dst *string) {
		if v, ok := get(name); ok {
			*dst = v
		}
	}
	boolean := func(name string, dst *bool) {
		if v, ok := get(name); ok {
			b, err := strconv.ParseBool(v)
			if err != nil {
				errs = append(errs, fmt.Errorf("%s=%q: not a boolean (true or false)", name, v))
				return
			}
			*dst = b
		}
	}
	integer := func(name string, dst *int) {
		if v, ok := get(name); ok {
			n, err := strconv.Atoi(v)
			if err != nil {
				errs = append(errs, fmt.Errorf("%s=%q: not a number", name, v))
				return
			}
			*dst = n
		}
	}
	boolean(EnvHTTPEnabled, &c.HTTP.Enabled)
	str(EnvHTTPListen, &c.HTTP.Listen)
	integer(EnvHTTPPort, &c.HTTP.Port)
	boolean(EnvHTTPAnonymous, &c.HTTP.Anonymous)
	boolean(EnvSOCKSEnabled, &c.SOCKS.Enabled)
	str(EnvSOCKSListen, &c.SOCKS.Listen)
	integer(EnvSOCKSPort, &c.SOCKS.Port)
	boolean(EnvSOCKSAnonymous, &c.SOCKS.Anonymous)
	str(EnvSOCKSAdvertise, &c.SOCKS.AdvertiseAddress)

	name, hasName := get(EnvUser)
	hash, hasHash := get(EnvUserHash)
	switch {
	case hasName != hasHash:
		errs = append(errs, fmt.Errorf("%s and %s must be set together", EnvUser, EnvUserHash))
	case hasName:
		users := slices.DeleteFunc(slices.Clone(c.Users), func(u User) bool { return u.Name == name })
		c.Users = append(users, User{Name: name, PasswordHash: hash, HTTP: true, SOCKS: true})
	}
	return c, errors.Join(errs...)
}
