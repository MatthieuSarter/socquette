package config

import (
	"reflect"
	"strings"
	"testing"
)

func lookupIn(env map[string]string) func(string) (string, bool) {
	return func(name string) (string, bool) {
		v, ok := env[name]
		return v, ok
	}
}

func TestApplyEnvOverridesEveryKey(t *testing.T) {
	file := Defaults()
	file.Users = []User{{Name: "bob", PasswordHash: "h-bob", HTTP: true}, {Name: "alice", PasswordHash: "old"}}
	got, err := ApplyEnv(file, lookupIn(map[string]string{
		EnvHTTPEnabled:    "true",
		EnvHTTPListen:     "127.0.0.1",
		EnvHTTPPort:       "3128",
		EnvHTTPAnonymous:  "1",
		EnvSOCKSEnabled:   "TRUE",
		EnvSOCKSListen:    "::",
		EnvSOCKSPort:      "1081",
		EnvSOCKSAnonymous: "false",
		EnvSOCKSAdvertise: "home.example.org",
		EnvUser:           "alice",
		EnvUserHash:       "h-alice",
	}))
	if err != nil {
		t.Fatal(err)
	}
	want := Config{
		HTTP:  HTTP{Enabled: true, Listen: "127.0.0.1", Port: 3128, Anonymous: true},
		SOCKS: SOCKS{Enabled: true, Listen: "::", Port: 1081, AdvertiseAddress: "home.example.org"},
		Users: []User{
			{Name: "bob", PasswordHash: "h-bob", HTTP: true},
			{Name: "alice", PasswordHash: "h-alice", HTTP: true, SOCKS: true},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
	if file.Users[1].PasswordHash != "old" {
		t.Error("the input configuration was modified")
	}
}

func TestApplyEnvUnsetOrEmptyKeepsTheFile(t *testing.T) {
	file := Defaults()
	file.HTTP.Port = 3128
	file.Users = []User{{Name: "bob", PasswordHash: "h"}}
	got, err := ApplyEnv(file, lookupIn(map[string]string{EnvHTTPPort: "", EnvUser: "", EnvUserHash: ""}))
	if err != nil || !reflect.DeepEqual(got, file) {
		t.Errorf("got %+v, %v; want the file unchanged", got, err)
	}
}

func TestApplyEnvErrors(t *testing.T) {
	_, err := ApplyEnv(Defaults(), lookupIn(map[string]string{
		EnvHTTPEnabled: "yes",
		EnvSOCKSPort:   "10x",
		EnvUser:        "alice",
	}))
	if err == nil {
		t.Fatal("no error")
	}
	for _, part := range []string{EnvHTTPEnabled, EnvSOCKSPort, EnvUserHash} {
		if !strings.Contains(err.Error(), part) {
			t.Errorf("error %q doesn't mention %s", err, part)
		}
	}
	if _, err := ApplyEnv(Defaults(), lookupIn(map[string]string{EnvUserHash: "h"})); err == nil {
		t.Error("a password hash without user is accepted")
	}
}
