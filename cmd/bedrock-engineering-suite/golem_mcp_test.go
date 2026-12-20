package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/NhanAZ/BedrockEngineeringSuite/internal/capture"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/sandertv/gophertunnel/minecraft"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

func TestGolemMCPUsage(t *testing.T) {
	for _, args := range [][]string{{"help"}, {"help", "golem"}, {"help", "golem", "mcp"}, {"golem", "mcp", "-h"}} {
		var buf bytes.Buffer
		if run(args, &buf, &buf) != 0 || !strings.Contains(buf.String(), "golem mcp") {
			t.Fatalf("%v: %s", args, buf.String())
		}
	}
	for _, args := range [][]string{nil, {"--server", "localhost:1", "--capture-root", "x", "--capture", "y"}, {"--data", "x", "--capture", "x"}, {"--capture", "x", "--auth", "none"}, {"--data", "x", "--packet-data"}, {"--data", "x", "--timeout", "0s"}} {
		if run(append([]string{"golem", "mcp"}, args...), io.Discard, io.Discard) != 2 {
			t.Fatalf("accepted %v", args)
		}
	}
}

// Exercise real line framing, initialization, tool discovery and EOF.
func startMCPTest(t *testing.T, args ...string) *mcp.ClientSession {
	t.Helper()
	reader, input := io.Pipe()
	output, writer := io.Pipe()
	done := make(chan int, 1)
	var diagnostic bytes.Buffer
	go func() { code := runGolemMCP(args, reader, writer, &diagnostic); _ = writer.Close(); done <- code }()
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	t.Cleanup(cancel)
	client := mcp.NewClient(&mcp.Implementation{Name: "synthetic", Version: "1"}, nil)
	session, err := client.Connect(ctx, &mcp.IOTransport{Reader: output, Writer: input}, nil)
	if err != nil {
		_ = input.Close()
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := session.Close(); err != nil {
			t.Error(err)
		}
		select {
		case code := <-done:
			if code != 0 {
				t.Errorf("MCP exit %d: %s", code, diagnostic.String())
			}
		case <-time.After(8 * time.Second):
			t.Error("MCP did not stop")
		}
	})
	return session
}

func callTool(t *testing.T, s *mcp.ClientSession, name string, args map[string]any, wantErr bool) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 8*time.Second)
	defer cancel()
	if args == nil {
		args = map[string]any{}
	}
	result, err := s.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(result)
	if err != nil || result.IsError != wantErr || !wantErr && result.StructuredContent == nil {
		t.Fatalf("%s: %s (%v)", name, raw, err)
	}
	if wantErr {
		return string(raw)
	}
	raw, err = json.Marshal(result.StructuredContent)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func TestGolemMCPProxyQueries(t *testing.T) {
	root := t.TempDir()
	rec, err := capture.New(root, capture.Options{Limitations: []string{"private-limitation"}})
	if err != nil {
		t.Fatal(err)
	}
	for _, record := range []capture.Record{
		{Event: capture.Event{Kind: "session.spawned"}},
		{Event: capture.Event{Kind: "packet.raw", Channel: "downstream", Packet: &capture.PacketInfo{ID: packet.IDText}}, Raw: []byte{0xca, 0xfe}},
		{Event: capture.Event{Kind: "packet.decoded", Direction: capture.DirectionClientToServer, Hop: 2, Channel: "bridge", Packet: &capture.PacketInfo{ID: packet.IDText, Name: "Text"}, Data: json.RawMessage(`{"fields":{"Message":"private-text"}}`)}},
		{Event: capture.Event{Kind: "packet.decode_error", Channel: "upstream", Data: json.RawMessage(`{"message":"private-error"}`)}},
		{Event: capture.Event{Kind: "packet.unknown", Packet: &capture.PacketInfo{ID: 900}}},
		{Event: capture.Event{Kind: "packet.raw", Packet: &capture.PacketInfo{ID: packet.IDLogin}}, Raw: []byte("private-login")},
		{Event: capture.Event{Kind: "packet.decoded", Packet: &capture.PacketInfo{ID: packet.IDResourcePacksInfo, Name: "ResourcePacksInfo"}, Data: json.RawMessage(`{"fields":{"ContentKey":"synthetic"}}`)}},
	} {
		if _, err := rec.Record(t.Context(), record); err != nil {
			t.Fatal(err)
		}
	}
	if err := rec.Close("closed", nil); err != nil {
		t.Fatal(err)
	}
	s := startMCPTest(t, "--capture", root)
	list, err := s.ListTools(t.Context(), nil)
	if err != nil || len(list.Tools) != 5 {
		t.Fatalf("read-only tools: %+v %v", list, err)
	}
	check := func(got, want string) {
		t.Helper()
		if !strings.Contains(got, want) || strings.Contains(got, "private-") || strings.Contains(got, "ContentKey") {
			t.Fatalf("want %s in safe result %s", want, got)
		}
	}
	info := callTool(t, s, "packet_info", nil, false)
	for _, field := range []string{`"last_sequence":7`, `"manifest_complete":false`, `"limitation_count":1`, `"write_errors":0`, `"decode_errors":1`} {
		check(info, field)
	}
	check(callTool(t, s, "packet_find", map[string]any{"limit": 1}, false), `"next_after":2`)
	check(callTool(t, s, "packet_find", map[string]any{"name": "text", "after": 2, "through": 3, "id": packet.IDText, "direction": "client_to_server", "channel": "bridge", "hop": 2}, false), `"sequence":3`)
	check(callTool(t, s, "packet_failures", nil, false), `"sequence":4`)
	check(callTool(t, s, "packet_wait", map[string]any{"after": 7}, false), `"events":[]`)
	check(callTool(t, s, "packet_find", map[string]any{"kind": "packet.unknown"}, false), `"sequence":5`)
	check(callTool(t, s, "packet_get", map[string]any{"sequence": 3}, false), "withheld")
	callTool(t, s, "packet_find", map[string]any{"limit": 101}, true)
	callTool(t, s, "packet_get", map[string]any{"sequence": 1}, true)
	callTool(t, s, "packet_find", map[string]any{"path": "secret"}, true)
	detail := startMCPTest(t, "--capture", root, "--packet-data")
	check(callTool(t, detail, "packet_get", map[string]any{"sequence": 2}, false), `"hex":"cafe"`)
	if got := callTool(t, detail, "packet_get", map[string]any{"sequence": 3}, false); !strings.Contains(got, "private-text") {
		t.Fatal(got)
	}
	for _, seq := range []int{4, 6, 7} {
		check(callTool(t, detail, "packet_get", map[string]any{"sequence": seq}, false), "withheld")
	}
	if _, err := capture.Verify(root); err != nil {
		t.Fatal(err)
	}
}

func TestGolemMCPLiveWait(t *testing.T) {
	root := t.TempDir()
	rec, err := capture.New(root, capture.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rec.Close("closed", nil) }()
	s := startMCPTest(t, "--capture", root, "--timeout", "350ms")
	callTool(t, s, "packet_wait", map[string]any{"name": "absent"}, true)
	go func() {
		time.Sleep(35 * time.Millisecond)
		_, _ = rec.Record(t.Context(), capture.Record{Event: capture.Event{Kind: "packet.decoded", Packet: &capture.PacketInfo{Name: "Text", ID: packet.IDText}}})
	}()
	if got := callTool(t, s, "packet_wait", map[string]any{"name": "Text"}, false); !strings.Contains(got, `"sequence":1`) {
		t.Fatal(got)
	}
}

func TestGolemMCPSimulation(t *testing.T) {
	root := t.TempDir()
	s := startMCPTest(t, "--data", root)
	list, err := s.ListTools(t.Context(), nil)
	if err != nil || len(list.Tools) != 1 || list.Tools[0].Name != "simulate" {
		t.Fatalf("simulation tools: %+v %v", list, err)
	}
	if got := callTool(t, s, "simulate", map[string]any{"op": "script"}, true); !strings.Contains(got, "local simulation CLI") {
		t.Fatal(got)
	}
	if got := callTool(t, s, "simulate", map[string]any{"op": "capabilities"}, true); !strings.Contains(got, "readiness") {
		t.Fatal(got)
	}
}

func TestGolemMCPStartupFailure(t *testing.T) {
	root := t.TempDir()
	listener, err := (&net.ListenConfig{}).ListenPacket(t.Context(), "udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = listener.Close() }()
	// A silent loopback socket holds the port while login times out.
	s := startMCPTest(t, "--server", listener.LocalAddr().String(), "--auth", "none", "--capture-root", root, "--connect-timeout", "250ms")
	callTool(t, s, "connect_server", nil, true)
	if got := callTool(t, s, "packet_info", nil, false); !strings.Contains(got, "\"status\":\"failed\"") {
		t.Fatal(got)
	}
	dirs, err := os.ReadDir(root)
	if err != nil || len(dirs) != 1 {
		t.Fatalf("generated capture %v: %v", dirs, err)
	}
	path := filepath.Join(root, dirs[0].Name())
	if _, err := capture.Verify(path); err != nil {
		t.Fatal(err)
	}
	other := startMCPTest(t, "--server", listener.LocalAddr().String(), "--auth", "none", "--capture", path)
	callTool(t, other, "connect_server", nil, true)
	callTool(t, other, "packet_info", nil, true)
}

func TestGolemMCPNetwork(t *testing.T) {
	listener, err := (minecraft.ListenConfig{AuthenticationDisabled: true}).Listen("raknet", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = listener.Close() }()
	server := make(chan error, 1)
	go func() { server <- serveMCPFixture(listener) }()
	root := filepath.Join(t.TempDir(), "capture")
	s := startMCPTest(t, "--server", listener.Addr().String(), "--auth", "none", "--capture", root, "--connect-timeout", "5s", "--timeout", "3s")
	callTool(t, s, "packet_info", nil, true)
	callTool(t, s, "connect_server", map[string]any{"server": "other"}, true)
	if _, err := os.Stat(root); !os.IsNotExist(err) {
		t.Fatal("created capture before connection")
	}
	callTool(t, s, "connect_server", nil, false)
	callTool(t, s, "connect_server", nil, true)
	if got := callTool(t, s, "wait_form", nil, false); !strings.Contains(got, "Fixture") {
		t.Fatal(got)
	}
	callTool(t, s, "select_form", map[string]any{"index": 3}, true)
	callTool(t, s, "select_form", map[string]any{"index": 0}, false)
	callTool(t, s, "use_item", map[string]any{"slot": 9}, true)
	callTool(t, s, "send_chat", map[string]any{"message": "hello"}, false)
	got := callTool(t, s, "packet_wait", map[string]any{"kind": "packet.decoded", "name": "Text", "direction": "server_to_client"}, false)
	if !strings.Contains(got, `"channel":"upstream"`) {
		t.Fatal(got)
	}
	if got := callTool(t, s, "chat_log", nil, false); !strings.Contains(got, "ack") {
		t.Fatal(got)
	}
	callTool(t, s, "report", nil, false)
	callTool(t, s, "quit", nil, false)
	callTool(t, s, "send_chat", map[string]any{"message": "closed"}, true)
	if got := callTool(t, s, "packet_info", nil, false); !strings.Contains(got, `"status":"closed"`) {
		t.Fatal(got)
	}
	if _, err := capture.Verify(root); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-server:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("server did not close")
	}
}

func serveMCPFixture(listener *minecraft.Listener) error {
	accepted, err := listener.Accept()
	if err != nil {
		return err
	}
	defer func() { _ = accepted.Close() }()
	conn, ok := accepted.(*minecraft.Conn)
	if !ok {
		return fmt.Errorf("unexpected connection %T", accepted)
	}
	if err := conn.StartGame(minecraft.GameData{WorldName: "MCP", EntityUniqueID: 1, EntityRuntimeID: 1}); err != nil {
		return err
	}
	if err := conn.WritePacket(&packet.ModalFormRequest{FormID: 7, FormData: []byte(`{"type":"form","title":"Fixture","buttons":[{"text":"Confirm"}]}`)}); err != nil {
		return err
	}
	if err := conn.Flush(); err != nil {
		return err
	}
	selected, answered := false, false
	for {
		value, err := conn.ReadPacket()
		if err != nil {
			if answered {
				return nil
			}
			return err
		}
		switch v := value.(type) {
		case *packet.ModalFormResponse:
			response, ok := v.ResponseData.Value()
			selected = ok && v.FormID == 7 && string(response) == "0"
		case *packet.Text:
			if !selected || v.Message != "hello" {
				return fmt.Errorf("unexpected form selection or chat")
			}
			if err := conn.WritePacket(&packet.Text{TextType: packet.TextTypeRaw, Message: "ack"}); err != nil {
				return err
			}
			if err := conn.Flush(); err != nil {
				return err
			}
			answered = true
		}
	}
}
