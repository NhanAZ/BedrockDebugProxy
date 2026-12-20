package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"io"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/NhanAZ/BedrockEngineeringSuite/internal/golem"
	"github.com/NhanAZ/BedrockEngineeringSuite/internal/terminal"
)

func runGolem(args []string, stdout, stderr io.Writer) int {
	if len(args) > 0 && args[0] == "mcp" {
		return runGolemMCP(args[1:], os.Stdin, stdout, stderr)
	}
	if len(args) > 0 && (args[0] == "network" || args[0] == "join") {
		return runGolemNetwork(args[1:], stdout, stderr)
	}
	flags := flag.NewFlagSet("golem", flag.ContinueOnError)
	directory := flags.String("data", "", "GolemAgent plugin data directory `DIR` on the server")
	input := flags.String("input", "-", "read a JSON Lines `file` or use - for stdin")
	request := flags.String("request", "", "send one `JSON` request instead of using --input")
	timeout := flags.Duration("timeout", 30*time.Second, "wall-clock deadline per request, maximum 10m")
	if code, done := parseOptions(flags, args, stdout, stderr); done {
		return code
	}
	inputSet := false
	requestSet := false
	flags.Visit(func(f *flag.Flag) {
		if f.Name == "input" {
			inputSet = true
		}
		if f.Name == "request" {
			requestSet = true
		}
	})
	switch {
	case flags.NArg() != 0 || *directory == "":
		return usageError(stderr, flags.Name(), "Set --data to the GolemAgent directory. Use named options only.")
	case *timeout <= 0 || *timeout > 10*time.Minute:
		return usageError(stderr, flags.Name(), "--timeout must be positive and at most 10m.")
	case requestSet && (inputSet || *request == ""):
		return usageError(stderr, flags.Name(), "Use a nonempty --request or an --input file, one at a time.")
	}
	var reader io.Reader = os.Stdin
	if *request != "" {
		reader = bytes.NewBufferString(*request)
	} else if *input != "-" {
		file, err := os.Open(*input)
		if err != nil {
			terminal.Log(stderr, "ERROR", "%v", err)
			return 2
		}
		defer func() { _ = file.Close() }()
		reader = file
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if closer, ok := reader.(io.Closer); ok {
		stopRead := context.AfterFunc(ctx, func() { _ = closer.Close() })
		defer stopRead()
	}
	return runGolemInput(ctx, *directory, reader, stdout, stderr, *timeout)
}

func runGolemInput(ctx context.Context, directory string, input io.Reader, stdout, stderr io.Writer, timeout time.Duration) int {
	scanner := bufio.NewScanner(input)
	scanner.Buffer(make([]byte, 4096), golem.MaxMessageBytes)
	encoder := json.NewEncoder(stdout)
	count := 0
	for scanner.Scan() {
		line := bytes.TrimSpace(scanner.Bytes())
		if len(line) == 0 {
			continue
		}
		var request golem.Request
		decoder := json.NewDecoder(bytes.NewReader(line))
		decoder.UseNumber()
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&request); err != nil {
			terminal.Log(stderr, "ERROR", "Invalid Golem request - %v", err)
			return 2
		}
		var extra any
		if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) || request.Op == "" {
			terminal.Log(stderr, "ERROR", "Each line must contain exactly one request with an op.")
			return 2
		}
		callCtx, cancel := context.WithTimeout(ctx, timeout)
		response, err := golem.Call(callCtx, directory, request)
		cancel()
		if err != nil {
			terminal.Log(stderr, "ERROR", "Golem request %q - %v", request.ID, err)
			return 1
		}
		if err := encoder.Encode(response); err != nil {
			terminal.Log(stderr, "ERROR", "%v", err)
			return 1
		}
		count++
		if !response.OK {
			return 1
		}
	}
	if err := scanner.Err(); err != nil {
		terminal.Log(stderr, "ERROR", "Read Golem scenario (1 MiB per line limit) - %v", err)
		return 2
	}
	if count == 0 {
		terminal.Log(stderr, "ERROR", "No Golem requests supplied.")
		return 2
	}
	return 0
}
