package main

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/NhanAZ/BedrockEngineeringSuite/internal/bedrock"
	"github.com/NhanAZ/BedrockEngineeringSuite/internal/capture"
)

func TestInspectFrames(t *testing.T) {
	root := filepath.Join(t.TempDir(), "frames")
	r, err := capture.New(root, capture.Options{CaptureID: "frame-test", GeneratorName: "bedrock-engineering-suite", Values: map[string]string{"protocol_id": "2259"}})
	if err != nil {
		t.Fatal(err)
	}
	event := capture.Event{SessionID: "s", ConnectionID: "one", Kind: "transport.datagram", Channel: "upstream", Direction: capture.DirectionServerToClient, Source: &capture.Endpoint{Address: "src"}, Destination: &capture.Endpoint{Address: "dst"}, Data: json.RawMessage(`{"bytes":25}`)}
	add := func(index, b byte) {
		t.Helper()
		raw := []byte{0x84, 3, 0, 0, 0x70, 0, 8, index, 0, 0, 2, 0, 0, 0, 0, 0, 0, 2, 0, 9, 0, 0, 0, index, b}
		if _, err := r.Record(t.Context(), capture.Record{Event: event, Raw: raw, Representation: bedrock.DatagramLayer}); err != nil {
			t.Fatal(err)
		}
	}
	add(1, 'B')
	add(1, 'B')
	add(0, 'A')
	add(0, 'C')
	event.Hop = 2
	add(0, 'D')
	event.Source = &capture.Endpoint{Address: "another"}
	add(1, 'E')
	event.ConnectionID = ""
	add(0, 'F')
	event.Data = json.RawMessage(`{"bytes":11}`)
	add(1, 'G')
	if err := r.Close("closed", nil); err != nil {
		t.Fatal(err)
	}
	report := string(inspectOutput(t, root, 0, "--format", "frames", "--to-sequence", "3"))
	for _, want := range []string{`"issues":[]`, `"frames":3`, `"messages":1`, `"payload_base64":"QUI="`, `"sha256":"38164fbd17603d73f696b8b4d72664d735bb6a7c88577687fd2ae33fd6964153"`, `"index":1,"offset":24,"bytes":1,"sequence":1`, `"sequence":2`, `"index":0,"offset":24,"bytes":1,"sequence":3`} {
		if !strings.Contains(report, want) {
			t.Fatalf("missing %s in %s", want, report)
		}
	}
	for _, tc := range []struct{ format, end, diagnostic string }{
		{"frames", "1", "Frame report has 1 issue."},
		{"frames", "0", "No datagrams selected."},
		{"world", "1", "No world observations selected."},
	} {
		var result, diagnostics bytes.Buffer
		args := []string{"inspect", "--format", tc.format, "--to-sequence", tc.end}
		if tc.end == "0" {
			args = append(args, "--channel", "downstream")
		}
		if run(append(args, root), &result, &diagnostics) != 0 || !strings.Contains(diagnostics.String(), tc.diagnostic) || !json.Valid(bytes.Split(result.Bytes(), []byte("\n"))[0]) {
			t.Fatalf("%s %s", diagnostics.String(), result.String())
		}
	}
	var out, diag bytes.Buffer
	if run([]string{"inspect", "--format", "frames", root}, &out, &diag) != 0 || !strings.Contains(diag.String(), "5 issues") {
		t.Fatalf("%s %s", diag.String(), out.String())
	}
	for _, want := range []string{"incomplete split", "conflicting fragment bytes", "lacks connection", "unconfirmed socket", `"messages":4`} {
		if !strings.Contains(out.String(), want) {
			t.Fatal(out.String())
		}
	}
	if strings.Contains(out.String(), "payload_base64") || strings.Contains(out.String(), "sha256") {
		t.Fatal("claimed completion despite ambiguity")
	}
}
