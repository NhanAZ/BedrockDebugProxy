package main

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/NhanAZ/BedrockEngineeringSuite/internal/capture"
	"golang.org/x/sys/windows"
)

func TestCommandBoundary(t *testing.T) {
	d := Desktop{dir: t.TempDir()}
	for _, q := range []Request{{Command: "powershell"}, {Command: "run", Output: "override"}, {Command: "fetch", Args: []string{"-bedrock-engineering-suite=other"}}, {Command: "archive", Args: []string{"--bedrock-engineering-suite", "other"}}} {
		if _, err := d.command(q); err == nil {
			t.Errorf("accepted %v", q)
		}
	}
	verify, err := d.command(Request{Command: "archive", ExternalVerifier: true})
	if err != nil || len(verify.Args) != 4 || verify.Args[3] != d.binary(false) {
		t.Fatal("expected the packaged verifier")
	}
	arg := "--server=experience:Name with spaces & literal"
	cmd, err := d.command(Request{Command: "golem network", Args: []string{arg}})
	if err != nil || len(cmd.Args) != 4 || cmd.Args[3] != arg || cmd.Path != d.binary(false) {
		t.Fatalf("argument handling %v %v", cmd, err)
	}
	tmp, dest := filepath.Join(d.dir, "tmp"), filepath.Join(d.dir, "existing")
	for _, path := range []string{tmp, dest} {
		if err := os.WriteFile(path, []byte(path), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := publish(tmp, dest); err == nil {
		t.Fatal("replaced an existing file")
	}
	job := &task{}
	for _, chunk := range [][]byte{bytes.Repeat([]byte("z"), previewLimit+100), []byte("end")} {
		if _, err := job.Write(chunk); err != nil {
			t.Fatal(err)
		}
	}
	if !job.status.Clipped || len(job.tail) != previewLimit || !bytes.HasSuffix(job.tail, []byte("end")) {
		t.Fatal("preview limit or suffix lost")
	}
}

func TestReadOnlyWorkspace(t *testing.T) {
	root := t.TempDir()
	d := Desktop{library: root}
	path := filepath.Join(root, "synthetic")
	r, err := capture.New(path, capture.Options{CaptureID: "smoke"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = r.Record(t.Context(), capture.Record{Event: capture.Event{Kind: "packet.decoded", Direction: capture.DirectionInternal}}); err != nil {
		t.Fatal(err)
	}
	if err = r.Close("closed", nil); err != nil {
		t.Fatal(err)
	}
	list, err := d.Sessions(root)
	if err != nil || len(list.Sessions) != 1 || list.Sessions[0].Events != 1 {
		t.Fatal(list, err)
	}
	if err = d.OpenCapture(path, false); err != nil {
		t.Fatal(err)
	}
	check := func(method, path string, code int) {
		w := httptest.NewRecorder()
		d.api(w, httptest.NewRequestWithContext(t.Context(), method, path, nil))
		if w.Code != code || code == 200 && !json.Valid(w.Body.Bytes()) {
			t.Fatalf("%s %s returned %d", method, path, w.Code)
		}
	}
	check("GET", "/api/session", 200)
	check("GET", "/api/events", 200)
	check("POST", "/api/session", 405)
	check("GET", "/assets/app.js", 404)
	d.CloseCapture()
	check("GET", "/api/session", 404)
}

func waitFor(t *testing.T, d *Desktop, predicate func(Status) bool) Status {
	t.Helper()
	until := time.Now().Add(20 * time.Second)
	for time.Now().Before(until) {
		s := d.Status()
		if predicate(s) {
			return s
		}
		time.Sleep(30 * time.Millisecond)
	}
	t.Fatalf("task timed out: %s", d.Status().Log)
	return Status{}
}

func TestDesktopCLI(t *testing.T) {
	dir := os.Getenv("BDP_DESKTOP_BIN")
	if dir == "" {
		t.Skip("run tools/build-desktop.ps1 to exercise both packaged CLIs")
	}
	if os.Getenv("BDP_DETACHED_TEST") == "" {
		// Model the console-free GUI without detaching a developer's test runner.
		exe, err := os.Executable()
		if err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithTimeout(t.Context(), 80*time.Second)
		defer cancel()
		// #nosec G204 -- The same test binary is launched with a fixed selector.
		c := exec.CommandContext(ctx, exe, "-test.run=^TestDesktopCLI$")
		c.Env = append(os.Environ(), "BDP_DETACHED_TEST=1")
		c.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.DETACHED_PROCESS}
		if b, err := c.CombinedOutput(); err != nil {
			t.Fatalf("console-free integration %v: %s", err, b)
		}
		return
	}
	d := Desktop{dir: dir}
	root := t.TempDir()
	path := filepath.Join(root, "capture with spaces")
	if err := d.Start(Request{Command: "run", Args: []string{"--auth=none", "--upstream=127.0.0.1:19149", "--listen=127.0.0.1:0", "--capture=" + path}}); err != nil {
		t.Fatal(err)
	}
	waitFor(t, &d, func(s Status) bool { return strings.Contains(s.Log, "Listening on ") || !s.Running })
	if err := d.Start(Request{Command: "version"}); err == nil {
		t.Fatal("concurrent job admitted")
	}
	if err := d.OpenCapture(path, true); err != nil {
		t.Fatal(err)
	}
	d.CloseCapture()
	if err := d.Stop(); err != nil {
		t.Fatal(err)
	}
	done := func(s Status) bool { return !s.Running }
	if s := waitFor(t, &d, done); s.Failure != "" || !strings.Contains(s.Log, "Proxy stopped cleanly.") {
		t.Fatal(s)
	}
	if err := d.OpenCapture(path, false); err != nil {
		t.Fatal(err)
	}
	d.CloseCapture()
	if err := d.Start(Request{Command: "golem mcp", Args: []string{"--capture=" + path}}); err != nil {
		t.Fatal(err)
	}
	if err := d.Send(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"desktop-test","version":"1"}}}`); err != nil {
		t.Fatal(err)
	}
	waitFor(t, &d, func(s Status) bool { return strings.Contains(s.Log, "serverInfo") || !s.Running })
	if err := d.Send(`{"jsonrpc":"2.0","method":"notifications/initialized"}
{"jsonrpc":"2.0","id":2,"method":"tools/list"}`); err != nil {
		t.Fatal(err)
	}
	if s := waitFor(t, &d, func(s Status) bool { return strings.Contains(s.Log, "packet_find") || !s.Running }); !s.Running {
		t.Fatal(s)
	}
	if err := d.Stop(); err != nil {
		t.Fatal(err)
	}
	waitFor(t, &d, done)
	output := filepath.Join(root, "verification.json")
	q := Request{Command: "verify", Args: []string{path}, Output: output}
	if err := d.Start(q); err != nil {
		t.Fatal(err)
	}
	if s := waitFor(t, &d, done); s.Failure != "" {
		t.Fatal(s)
	}
	data, err := os.ReadFile(output)
	if err != nil || !json.Valid(data) {
		t.Fatal("no complete verification file", err)
	}
	if err := d.Start(q); err == nil {
		t.Fatal("existing output allowed")
	}
	q.Args = []string{path + "-absent"}
	q.Output = output + ".missing"
	if err := d.Start(q); err != nil {
		t.Fatal(err)
	}
	if s := waitFor(t, &d, done); s.Failure == "" {
		t.Fatal("missing capture accepted")
	}
	if _, err = os.Stat(q.Output); !os.IsNotExist(err) {
		t.Fatal("partial output published")
	}
	if err := d.Start(Request{Command: "archive", Args: []string{"--help"}}); err != nil {
		t.Fatal(err)
	}
	if s := waitFor(t, &d, done); s.Exit != 0 || !strings.Contains(s.Log, "--capture") {
		t.Fatal(s)
	}
}

func TestDesktopFileWorkflows(t *testing.T) {
	dir := os.Getenv("BDP_DESKTOP_BIN")
	if dir == "" {
		t.Skip("run tools/build-desktop.ps1 to test the packaged CLI")
	}
	d := Desktop{dir: dir}
	root := t.TempDir()
	input, session := filepath.Join(root, "source file.jsonl"), filepath.Join(root, "imported capture")
	sample := `{"proxypass":1,"start":"2026-01-02T00:00:00Z"}
{"direction":"client_bound","time":"2026-01-02T00:00:01Z","id":9,"name":"Example","bytes":"CQ==" }`
	if err := os.WriteFile(input, []byte(sample), 0600); err != nil {
		t.Fatal(err)
	}
	run := func(q Request) Status {
		t.Helper()
		if err := d.Start(q); err != nil {
			t.Fatal(err)
		}
		s := waitFor(t, &d, func(s Status) bool { return !s.Running })
		if s.Failure != "" || s.Exit != 0 {
			t.Fatal(q.Command, s.Failure, s.Log)
		}
		return s
	}
	if s := run(Request{Command: "import", Args: []string{"proxypass", input, session}}); s.Path != session {
		t.Fatal("wrong import destination")
	}
	if err := d.OpenCapture(session, false); err != nil {
		t.Fatal(err)
	}
	d.CloseCapture()
	raw := filepath.Join(root, "original.bin")
	run(Request{Command: "inspect", Args: []string{"--format=raw", "--sequence=1", session}, Output: raw})
	if b, err := os.ReadFile(raw); err != nil || string(b) != sample {
		t.Fatal("raw export lost source bytes", err)
	}
	if !json.Valid([]byte(run(Request{Command: "analyze", Args: []string{session}}).Log)) {
		t.Fatal("invalid analysis")
	}
	if run(Request{Command: "explain", Args: []string{session}}).Log == "" {
		t.Fatal("missing explanation")
	}
	out := filepath.Join(root, "session.bdpcap")
	run(Request{Command: "export", Args: []string{session, out}})
	r, err := zip.OpenReader(out)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.File) == 0 {
		t.Error("empty archive")
	}
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
}
