package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

const consoleReport = "MCPD_TEST_CONSOLE_REPORT"

// TestMain lets the test binary stand in for both the OAuth helper and the client it runs.
func TestMain(m *testing.M) {
	if report := os.Getenv(consoleReport); report != "" && len(os.Args) > 1 {
		if os.Args[1] == "--oauth-terminal" {
			os.Exit(runOAuthHelper(os.Args[2:]))
		}
		var result []string
		for _, stream := range []*os.File{os.Stdin, os.Stdout, os.Stderr} {
			var mode uint32
			state := "console"
			if windows.GetConsoleMode(windows.Handle(stream.Fd()), &mode) != nil {
				state = "detached"
			}
			result = append(result, state)
		}
		if os.WriteFile(report+".tmp", []byte(strings.Join(result, " ")), 0600) != nil || os.Rename(report+".tmp", report) != nil {
			os.Exit(1)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func TestOAuthHelperConnectsClientToItsConsole(t *testing.T) {
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	report := filepath.Join(t.TempDir(), "report")
	cmd := exec.Command(self, "--oauth-terminal", self, "login", "docs")
	cmd.Env = append(os.Environ(), consoleReport+"="+report)
	configureConsole(cmd)
	// Give the helper a real console without displaying a window.
	cmd.SysProcAttr.CreationFlags = cmd.SysProcAttr.CreationFlags&^windows.CREATE_NEW_CONSOLE | windows.CREATE_NO_WINDOW
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	}()
	for deadline := time.Now().Add(30 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		if data, err := os.ReadFile(report); err == nil {
			if string(data) != "console console console" {
				t.Fatalf("client stdin, stdout, stderr = %s, want console console console", data)
			}
			return
		}
	}
	t.Fatal("the client did not report its streams")
}
