package main

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/NhanAZ/BedrockEngineeringSuite/internal/capture"
	"golang.org/x/sys/windows"
)

// CTRL_C_EVENT goes to the whole console. Only the child in its own hidden
// console may send it. Observe the child's exit directly, without a shell.
func TestWindowsProxyInterrupt(t *testing.T) {
	const key = "BDP_TEST_PRIVATE_CONSOLE_CAPTURE"
	if root := os.Getenv(key); root != "" {
		code := run([]string{"run", "--listen", "127.0.0.1:0", "--upstream", "127.0.0.1:19149", "--auth", "none", "--capture", root}, interruptOnListen{}, os.Stderr)
		os.Exit(code)
	}

	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	root := filepath.Join(t.TempDir(), "session")
	binary, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	// #nosec G204 -- Re-execute this test binary from os.Executable with one fixed test selector.
	cmd := exec.CommandContext(ctx, binary, "-test.run=^TestWindowsProxyInterrupt$")
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.CREATE_NEW_CONSOLE, HideWindow: true}
	cmd.Env = append(os.Environ(), key+"="+root)
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("interrupted proxy exited with %v\n%s", err, output)
	}
	for _, want := range []string{"Listening on ", "Integrity verified", "Proxy stopped cleanly."} {
		if !bytes.Contains(output, []byte(want)) {
			t.Errorf("missing %q in %s", want, output)
		}
	}
	result, err := capture.Verify(root)
	if err != nil || len(result.Issues) != 0 || result.Manifest.Status != "closed" || result.Manifest.Completeness.Complete {
		t.Fatalf("unexpected interrupted capture: %v, status %q, %d issues, complete %v", err, result.Manifest.Status, len(result.Issues), result.Manifest.Completeness.Complete)
	}
}

type interruptOnListen struct{}

func (interruptOnListen) Write(p []byte) (int, error) {
	n, err := os.Stdout.Write(p)
	if bytes.Contains(p, []byte("Listening on ")) {
		if signalErr := windows.GenerateConsoleCtrlEvent(windows.CTRL_C_EVENT, 0); signalErr != nil {
			panic(signalErr)
		}
	}
	return n, err
}
