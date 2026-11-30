package main

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/simtabi/osaat/src/internal/paths"
)

// testHome is the throwaway home directory every test in this package runs
// under. osaat keeps its config and daily logs under $HOME/.config/osaat, so a
// test that runs a command without this would write into the developer's real
// home, and fails wherever that is not writable.
var testHome string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "osaat-cmd-test-home-")
	if err != nil {
		fmt.Fprintln(os.Stderr, "create test home:", err)
		os.Exit(1)
	}
	testHome = dir
	// os.UserHomeDir reads HOME on Unix and USERPROFILE on Windows.
	for _, key := range []string{"HOME", "USERPROFILE"} {
		if err := os.Setenv(key, dir); err != nil {
			fmt.Fprintln(os.Stderr, "set", key+":", err)
			os.Exit(1)
		}
	}
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

// TestCommandsUseTheTestHome fails if TestMain stops isolating the package:
// the config and log directories must resolve inside the throwaway home.
func TestCommandsUseTheTestHome(t *testing.T) {
	logs, err := paths.LogsDir()
	if err != nil {
		t.Fatal(err)
	}
	if testHome == "" || !strings.HasPrefix(logs, testHome) {
		t.Fatalf("logs resolve to %q, outside the test home %q: tests would write to the real home", logs, testHome)
	}
}
