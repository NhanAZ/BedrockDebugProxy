package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/NhanAZ/BedrockEngineeringSuite/internal/capture"
	"golang.org/x/sys/windows"
)

const previewLimit = 96 << 10

type Request struct {
	Command          string
	Args             []string
	Output           string
	ExternalVerifier bool
}
type Status struct {
	Command, Log, Path, Output, Failure, ScanError     string
	Events, Packets, Payload                           uint64
	Running, Stopping, Clipped, Interactive, PacksOnly bool
	Started, Finished                                  int64
	Exit                                               int
}
type task struct {
	cmd    *exec.Cmd
	stdin  io.WriteCloser
	cursor *capture.Cursor
	mu     sync.Mutex
	status Status
	tail   []byte
}

func (d *Desktop) binary(archive bool) string {
	name := "bedrock-engineering-suite.exe"
	if archive {
		name = "bedrock-pack-archive.exe"
	}
	return filepath.Join(d.dir, name)
}

func (d *Desktop) command(q Request) (*exec.Cmd, error) {
	archive := false
	switch q.Command {
	case "run", "login", "accounts", "use", "rename", "logout", "view", "verify", "analyze", "explain", "inspect", "import", "export", "golem", "golem network", "golem mcp", "version", "help":
	case "fetch help", "archive help":
		archive = true
		q.Command = strings.TrimSuffix(q.Command, " help")
		q.Args = []string{"--help"}
	case "fetch", "archive":
		archive = true
		for _, a := range q.Args {
			if strings.SplitN(strings.TrimLeft(a, "-"), "=", 2)[0] == "bedrock-engineering-suite" {
				return nil, errors.New("the workspace chooses the trusted producer")
			}
		}
		if q.Command == "fetch" || q.ExternalVerifier {
			q.Args = append([]string{"--bedrock-engineering-suite", d.binary(false)}, q.Args...)
		}
	default:
		return nil, errors.New("unsupported command")
	}
	if q.Output != "" {
		switch q.Command {
		case "inspect", "verify", "analyze", "explain", "golem", "golem network":
		default:
			return nil, errors.New("this command manages its own files")
		}
	}
	args := append(strings.Fields(q.Command), q.Args...)
	// #nosec G204 -- Only the two bundled executables can run. No shell parses arguments.
	cmd := exec.CommandContext(context.Background(), d.binary(archive), args...)
	cmd.Dir = d.dir
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: windows.CREATE_NEW_CONSOLE}
	return cmd, nil
}

func (t *task) Write(p []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if len(t.tail)+len(p) > previewLimit {
		t.status.Clipped = true
		if len(p) >= previewLimit {
			t.tail = append(t.tail[:0], p[len(p)-previewLimit:]...)
			return len(p), nil
		}
		t.tail = append(t.tail[:0], t.tail[len(t.tail)+len(p)-previewLimit:]...)
	}
	t.tail = append(t.tail, p...)
	return len(p), nil
}

func (d *Desktop) Start(q Request) error {
	cmd, err := d.command(q)
	if err != nil {
		return err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.closing || (d.job != nil && d.job.status.Running) {
		return errors.New("finish the current task first")
	}
	t := &task{cmd: cmd, status: Status{Command: q.Command, Running: true, Started: time.Now().UnixMilli(), Exit: -1}}
	if q.Command == "run" || q.Command == "golem network" || q.Command == "import" {
		for _, a := range q.Args {
			if a == "--packs-only" {
				t.status.PacksOnly = true
			}
			if path, ok := strings.CutPrefix(a, "--capture="); ok {
				t.status.Path = path
			}
		}
		if q.Command == "import" && len(q.Args) == 3 {
			t.status.Path = q.Args[2]
		}
	}
	if t.status.Path != "" && !filepath.IsAbs(t.status.Path) {
		t.status.Path = filepath.Join(cmd.Dir, t.status.Path)
	}
	cmd.Stdout = t
	cmd.Stderr = t
	var output *os.File
	if q.Output != "" {
		if !filepath.IsAbs(q.Output) {
			return errors.New("choose an absolute output path")
		}
		if _, e := os.Lstat(q.Output); !errors.Is(e, os.ErrNotExist) {
			return errors.New("choose a new file in a writable folder")
		}
		output, err = os.CreateTemp(filepath.Dir(q.Output), ".bdp-*.partial")
		if err != nil {
			return err
		}
		cmd.Stdout = output
	}
	interactive := strings.HasPrefix(q.Command, "golem")
	for _, arg := range q.Args {
		if strings.HasPrefix(arg, "--request=") || strings.HasPrefix(arg, "--input=") && arg != "--input=-" {
			interactive = false
		}
	}
	if interactive {
		t.stdin, err = cmd.StdinPipe()
		t.status.Interactive = err == nil
	} else {
		// An inherited Windows NUL handle looks like an interactive console.
		cmd.Stdin = strings.NewReader("")
	}
	if err == nil {
		err = cmd.Start()
	}
	if err != nil {
		if output != nil {
			_ = output.Close()
			_ = os.Remove(output.Name())
		}
		return err
	}
	d.job = t
	go func() {
		result := cmd.Wait()
		if output != nil {
			result = errors.Join(result, output.Close())
			if result == nil {
				result = publish(output.Name(), q.Output)
			}
			if result != nil {
				result = errors.Join(result, os.Remove(output.Name()))
			}
		}
		d.mu.Lock()
		defer d.mu.Unlock()
		if t.cursor != nil {
			_ = t.cursor.Close()
			t.cursor = nil
		}
		t.status.Running = false
		t.status.Interactive = false
		t.status.Stopping = false
		t.status.Exit = cmd.ProcessState.ExitCode()
		t.status.Finished = time.Now().UnixMilli()
		if result != nil {
			t.status.Failure = result.Error()
		} else {
			t.status.Output = q.Output
		}
	}()
	return nil
}

// A same-directory move without MOVEFILE_REPLACE_EXISTING never overwrites a file.
func publish(source, target string) error {
	from, err := windows.UTF16PtrFromString(source)
	if err != nil {
		return err
	}
	to, err := windows.UTF16PtrFromString(target)
	if err != nil {
		return err
	}
	return windows.MoveFileEx(from, to, 0)
}

func (d *Desktop) Status() Status {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.job == nil {
		return Status{}
	}
	t := d.job
	if t.status.Running && t.status.Path != "" && t.status.Command != "import" {
		t.progress()
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	s := t.status
	s.Log = strings.ToValidUTF8(string(t.tail), "�")
	return s
}

// Read at most one bounded batch per UI poll. The capture remains authoritative.
func (t *task) progress() {
	if t.cursor == nil {
		c, err := capture.OpenCursor(t.status.Path)
		if err != nil {
			if !errors.Is(err, os.ErrNotExist) {
				t.status.ScanError = err.Error()
			}
			return
		}
		t.cursor = c
	}
	deadline := time.Now().Add(25 * time.Millisecond)
	limit := t.status.Events + 2048
	_, _, err := t.cursor.Scan(context.Background(), t.status.Events, func(e capture.Event) bool {
		t.status.Events = e.Sequence
		if e.Kind == "packet.raw" {
			t.status.Packets++
			if e.Blob != nil && e.Blob.Size > 0 {
				t.status.Payload += uint64(e.Blob.Size)
			}
		}
		return e.Sequence < limit && time.Now().Before(deadline)
	})
	t.status.ScanError = ""
	if err != nil {
		t.status.ScanError = err.Error()
	}
}

func (d *Desktop) Send(line string) error {
	if len(line) > 2<<20 || strings.ContainsRune(line, 0) {
		return errors.New("send up to 2 MiB of text at a time")
	}
	d.mu.Lock()
	t := d.job
	if t == nil || !t.status.Running || t.stdin == nil || t.status.Stopping {
		d.mu.Unlock()
		return errors.New("no open input stream")
	}
	input := t.stdin
	d.mu.Unlock()
	_, err := io.WriteString(input, strings.TrimRight(line, "\r\n")+"\n")
	return err
}

func (d *Desktop) Stop() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	t := d.job
	if t == nil || !t.status.Running || t.status.Stopping {
		return nil
	}
	if t.stdin != nil {
		_ = t.stdin.Close()
	}
	if err := interrupt(t.cmd.Process.Pid); err != nil {
		return err
	}
	t.status.Stopping = true
	return nil
}

// Each child owns a new hidden console. Never broadcast to an inherited console.
// The GUI attaches just long enough to send the normal CLI stop signal.
func interrupt(pid int) (result error) {
	kernel := windows.NewLazySystemDLL("kernel32.dll")
	if ok, _, err := kernel.NewProc("AttachConsole").Call(uintptr(pid)); ok == 0 {
		return fmt.Errorf("attach to task console: %w", err)
	}
	defer func() {
		if ok, _, err := kernel.NewProc("FreeConsole").Call(); ok == 0 {
			result = errors.Join(result, fmt.Errorf("detach from task console: %w", err))
		}
	}()
	if ok, _, err := kernel.NewProc("SetConsoleCtrlHandler").Call(0, 1); ok == 0 {
		return err
	}
	return windows.GenerateConsoleCtrlEvent(windows.CTRL_C_EVENT, 0)
}
