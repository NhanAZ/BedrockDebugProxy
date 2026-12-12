package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"testing"
	"time"
)

// Query the synthetic offer through the real producer before importing it.
func checkMCPBeforeImport(t *testing.T, binary, root string, sequence uint64, hop int) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	// #nosec G204 G702 -- the test operator selects the producer binary.
	cmd := exec.CommandContext(ctx, binary, "golem", "mcp", "--capture", root, "--packet-data")
	input, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	output, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	var diagnostics bytes.Buffer
	cmd.Stderr = &diagnostics
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if cmd.ProcessState == nil {
			cancel()
			_ = cmd.Wait()
		}
	}()
	encoder, decoder := json.NewEncoder(input), json.NewDecoder(output)
	send := func(request string) {
		t.Helper()
		if err := encoder.Encode(json.RawMessage(request)); err != nil {
			t.Fatal(err)
		}
	}
	send(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"synthetic-import","version":"1"}}}`)
	var init struct {
		ID     int             `json:"id"`
		Result json.RawMessage `json:"result"`
	}
	if err := decoder.Decode(&init); err != nil || init.ID != 1 || len(init.Result) == 0 {
		t.Fatalf("MCP initialize failed: %v", err)
	}
	send(`{"jsonrpc":"2.0","method":"notifications/initialized"}`)
	send(fmt.Sprintf(`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"packet_get","arguments":{"sequence":%d}}}`, sequence))
	var reply struct {
		ID     int `json:"id"`
		Result struct {
			IsError           bool `json:"isError"`
			StructuredContent struct {
				Event struct {
					Sequence uint64 `json:"sequence"`
					Hop      int    `json:"hop"`
					Packet   struct {
						Name string `json:"name"`
					} `json:"packet"`
				} `json:"event"`
				Withheld string          `json:"withheld"`
				Hex      string          `json:"hex"`
				Data     json.RawMessage `json:"data"`
			} `json:"structuredContent"`
		} `json:"result"`
	}
	if err := decoder.Decode(&reply); err != nil {
		t.Fatal(err)
	}
	result := reply.Result.StructuredContent
	if reply.ID != 2 || reply.Result.IsError || result.Event.Sequence != sequence || result.Event.Hop != hop || result.Event.Packet.Name != "ResourcePacksInfo" || result.Withheld == "" || result.Hex != "" || len(result.Data) != 0 {
		t.Fatal("expected only offer metadata at the original sequence and hop")
	}
	if err := input.Close(); err != nil {
		t.Fatal(err)
	}
	if err := cmd.Wait(); err != nil {
		t.Fatalf("MCP shutdown: %v (%s)", err, diagnostics.String())
	}
}
