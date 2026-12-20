package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/csv"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/NhanAZ/BedrockEngineeringSuite/internal/analysis"
	"github.com/NhanAZ/BedrockEngineeringSuite/internal/capture"
)

func inspectionFixture(t *testing.T) (string, []byte) {
	t.Helper()
	root := filepath.Join(t.TempDir(), "capture")
	r, err := capture.New(root, capture.Options{CaptureID: "offline-test"})
	if err != nil {
		t.Fatal(err)
	}
	payload := append(bytes.Repeat([]byte{0xaa}, 128*1024-2), []byte("needle")...)
	payload = append(payload, bytes.Repeat([]byte{0xbb}, 140*1024)...)
	raw := capture.Event{Kind: "packet.raw", Direction: capture.DirectionServerToClient, Channel: "upstream", Hop: 2, ConnectionID: "c2", Packet: &capture.PacketInfo{ID: 0, DecodeStatus: "not_yet_decoded"}}
	for _, record := range []capture.Record{
		{Event: raw, Raw: payload}, {Event: raw, Raw: payload},
		{Event: capture.Event{Kind: "packet.decoded", Packet: &capture.PacketInfo{ID: 0, Name: " =1+1", DecodeStatus: "decoded"}, Data: json.RawMessage(`{"nested":[{"a/b":9007199254740993}],"secret":"PRIVATE"}`)}},
		{Event: capture.Event{Kind: "transport.payload", Channel: "upstream"}, Raw: []byte("needle")},
		{Event: raw, Raw: []byte{}},
		{Event: capture.Event{Kind: "packet.decode_error", Severity: capture.SeverityError, Packet: &capture.PacketInfo{ID: 15, DecodeStatus: "decode_error"}}},
	} {
		if _, err := r.Record(context.Background(), record); err != nil {
			t.Fatal(err)
		}
	}
	if err := r.Close("closed", nil); err != nil {
		t.Fatal(err)
	}
	return root, payload
}

func inspectOutput(t *testing.T, root string, want int, args ...string) []byte {
	t.Helper()
	var out, diagnostics bytes.Buffer
	if code := run(append(append([]string{"inspect"}, args...), root), &out, &diagnostics); code != want {
		t.Fatalf("%v exit %d, want %d, diagnostics %s", args, code, want, &diagnostics)
	}
	return out.Bytes()
}

func TestInspectSelection(t *testing.T) {
	root, payload := inspectionFixture(t)
	matches := inspectOutput(t, root, 0, "--display-filter", "failed or (received and frame.len > 128)", "--exclude-ids", "15")
	if bytes.Count(matches, []byte("\n")) != 2 || !bytes.Contains(matches, []byte(`"sequence":2`)) {
		t.Fatal("unexpected display selection")
	}
	inspectOutput(t, root, 2, "--display-filter", "failed and")
	inspectOutput(t, root, 2, "--display-filter", "failed", "--display-filter", "sent")
	got := inspectOutput(t, root, 0, "--packet-id", "0", "--hop", "2", "--connection", "c2", "--from-sequence", "2", "--to-sequence", "4", "--min-bytes", "10", "--contains-hex", "6e6565646c65", "--format", "summary")
	if !bytes.Contains(got, []byte(`"sequence":2`)) || bytes.Count(got, []byte("\n")) != 1 {
		t.Fatalf("rows %s", got)
	}
	got = inspectOutput(t, root, 0, "--contains-text", "needle", "--max-bytes", "6", "--format", "text")
	if !bytes.Contains(got, []byte("transport.payload")) || bytes.Count(got, []byte("\n")) != 1 {
		t.Fatalf("text %s", got)
	}
	got = inspectOutput(t, root, 0, "--format", "raw", "--sequence", "2")
	if !bytes.Equal(got, payload) {
		t.Fatalf("raw bytes %d", len(got))
	}
	if got := inspectOutput(t, root, 0, "--max-bytes", "0"); !bytes.Contains(got, []byte(`"sequence":5`)) || bytes.Count(got, []byte("\n")) != 1 {
		t.Fatalf("empty blob %s", got)
	}
	got = inspectOutput(t, root, 0, "--field", "/nested/0/a~1b=9007199254740993", "--format", "csv")
	rows, err := csv.NewReader(bytes.NewReader(got)).ReadAll()
	if err != nil || len(rows) != 2 || !bytes.Contains(got, []byte("' =1+1")) || bytes.Contains(got, []byte("PRIVATE")) {
		t.Fatalf("CSV %s %v", got, err)
	}
	if got := inspectOutput(t, root, 0, "--field", "/nested/0/a~1b=9007199254740992"); len(got) != 0 {
		t.Fatalf("precision lost %s", got)
	}
	if got := inspectOutput(t, root, 0, "--decode-status", "decode_error", "--packet-id", "0xf"); !bytes.Contains(got, []byte(`"sequence":6`)) {
		t.Fatalf("status %s", got)
	}
	for _, args := range [][]string{{"--format", "raw"}, {"--format", "pcapng"}, {"--format", "foo"}, {"--packet-id", "-1"}, {"--packet-id", "4294967296"}, {"--min-bytes", "-1"}, {"--min-bytes", "9", "--max-bytes", "8"}, {"--contains-hex", "a"}, {"--contains-text", "a", "--contains-hex", "00"}, {"--from-sequence", "2", "--to-sequence", "1"}, {"--field", "/~2=1"}, {"--field", "/f=invalid"}, {"--interval", "1s"}, {"--interval", "-1s", "--format", "stats"}} {
		inspectOutput(t, root, 2, args...)
	}
	inspectOutput(t, root, 1, "--sequence", "3", "--format", "raw")
	inspectOutput(t, root, 1, "--sequence", "55", "--format", "raw")
}

func TestInspectUpperPDU(t *testing.T) {
	root, payload := inspectionFixture(t)
	got := inspectOutput(t, root, 0, "--kind", "packet.raw", "--format", "pcapng", "--limit", "1")
	if !bytes.Equal(got, inspectOutput(t, root, 0, "--kind", "packet.raw", "--format", "pcapng", "--limit", "1")) {
		t.Fatal("non-deterministic export")
	}
	var recovered []byte
	var event capture.Event
	if err := json.Unmarshal(inspectOutput(t, root, 0, "--sequence", "1"), &event); err != nil {
		t.Fatal(err)
	}
	le := binary.LittleEndian
	frames := 0
	for len(got) > 0 {
		if len(got) < 12 {
			t.Fatal("short block")
		}
		n := int(le.Uint32(got[4:]))
		if n < 12 || n%4 != 0 || n > len(got) || int(le.Uint32(got[n-4:])) != n {
			t.Fatal("invalid block size")
		}
		block := got[:n]
		got = got[n:]
		switch le.Uint32(block) {
		case 0x0a0d0d0a:
			if le.Uint32(block[8:]) != 0x1a2b3c4d {
				t.Fatal("byte order")
			}
		case 1:
			if le.Uint16(block[8:]) != 252 || le.Uint16(block[16:]) != 9 || block[20] != 9 {
				t.Fatal("interface or resolution")
			}
		case 6:
			frames++
			if int64(le.Uint32(block[12:]))<<32|int64(le.Uint32(block[16:])) != event.UnixNano {
				t.Fatal("lost timestamp")
			}
			size := int(le.Uint32(block[20:]))
			if size > 262144 || size != int(le.Uint32(block[24:])) || !bytes.Equal(block[28:40], []byte{0, 12, 0, 4, 'd', 'a', 't', 'a', 0, 0, 0, 0}) {
				t.Fatal("upper PDU header")
			}
			start := 28 + ((size + 3) &^ 3)
			var comment struct {
				Sequence   uint64 `json:"sequence"`
				Offset     int    `json:"offset"`
				Hop        int    `json:"hop"`
				Connection string `json:"connection_id"`
			}
			if le.Uint16(block[start:]) != 1 || json.Unmarshal(block[start+4:start+4+int(le.Uint16(block[start+2:]))], &comment) != nil || comment.Sequence != 1 || comment.Offset != len(recovered) || comment.Hop != 2 || comment.Connection != "c2" {
				t.Fatal("missing provenance")
			}
			recovered = append(recovered, block[40:28+size]...)
		default:
			t.Fatal("unexpected block")
		}
	}
	if frames < 2 || !bytes.Equal(recovered, payload) {
		t.Fatal("payload mismatch")
	}
	if err := os.WriteFile(filepath.Join(root, filepath.FromSlash(event.Blob.Path)), []byte("changed"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"--kind", "packet.raw", "--format", "pcapng"}, {"--sequence", "1", "--format", "raw"}, {"--contains-text", "changed"}} {
		if got := inspectOutput(t, root, 1, args...); len(got) > 0 {
			t.Fatal("unverified output")
		}
	}
}

func TestInspectDisjointSelection(t *testing.T) {
	root, _ := inspectionFixture(t)
	got := inspectOutput(t, root, 0, "--sequences", "6,4,2,2,1", "--exclude-ids", "0x0")
	if bytes.Count(got, []byte("\n")) != 2 || !bytes.HasPrefix(got, []byte(`{"schema":"bedrockdebugproxy.capture.v1","sequence":4,`)) || !bytes.Contains(got, []byte(`"sequence":6`)) {
		t.Fatal(string(got))
	}
	if got := inspectOutput(t, root, 0, "--sequences", "1,2,4", "--exclude-connection", "c2", "--format", "summary"); bytes.Count(got, []byte("\n")) != 1 || !bytes.Contains(got, []byte(`"sequence":4`)) {
		t.Fatal(string(got))
	}
	for _, bad := range [][]string{{"--sequences", "0"}, {"--sequences", "1,,3"}, {"--sequences", "0x1"}, {"--exclude-ids", "0x"}, {"--sequences", strings.Repeat("1,", 512) + "1"}, {"--sequences", "1", "--sequences", "2"}} {
		inspectOutput(t, root, 2, bad...)
	}
}

func TestInspectHelp(t *testing.T) {
	for _, args := range [][]string{{"help"}, {"help", "inspect"}} {
		var out, diagnostics bytes.Buffer
		if run(args, &out, &diagnostics) != 0 || !strings.Contains(out.String(), "display-filter") || !strings.Contains(out.String(), "pcapng") || !strings.Contains(out.String(), "nested") || !strings.Contains(out.String(), "frames") || !strings.Contains(out.String(), "summary issues") || !strings.Contains(out.String(), "block-palette") || !strings.Contains(out.String(), "mcworld") || !strings.Contains(out.String(), "MORE_CAPTURES") || !strings.Contains(out.String(), "entities, inventory, equipment, attributes, effects, links, transactions") || !strings.Contains(out.String(), "biomes") || !strings.Contains(out.String(), "world") || !strings.Contains(out.String(), "fields") || !strings.Contains(out.String(), "maps") || !strings.Contains(out.String(), "stats") || !strings.Contains(out.String(), "sequences") || !strings.Contains(out.String(), "exclude-ids") || !strings.Contains(out.String(), "exclude-connection") {
			t.Fatalf("help %s", &out)
		}
	}
}

func TestInspectTrafficAndFilters(t *testing.T) {
	root, payload := inspectionFixture(t)
	got := inspectOutput(t, root, 0, "--kind", "packet.raw", "--format", "stats", "--interval", "1h", "--contains-text", "needle")
	var r analysis.TrafficReport
	if err := json.Unmarshal(got, &r); err != nil || r.CaptureID != "offline-test" || r.Events != 2 || len(r.Groups) != 1 || r.Groups[0].Bytes != int64(2*len(payload)) || r.Groups[0].First != 1 || r.Groups[0].Last != 2 {
		t.Fatalf("stats %s %v", got, err)
	}
	got = inspectOutput(t, root, 0, "--format", "summary", "--exclude-packet", " =1+1", "--from-sequence", "3", "--to-sequence", "4")
	if bytes.Count(got, []byte("\n")) != 1 || !bytes.Contains(got, []byte(`"sequence":4`)) {
		t.Fatalf("excluded %s", got)
	}
	var o inspectOptions
	f := inspectFlags(&bytes.Buffer{}, &o)
	if err := f.Parse([]string{"--parent-sequence", "2", "--stage", "write", "--since", "1s", "--until", "2s", "--field", "/value=null", "--field", `/list/0="ok"`}); err != nil {
		t.Fatal(err)
	}
	e := capture.Event{ElapsedNano: 1e9, Stage: "write", ParentSequence: new(uint64(2)), Data: json.RawMessage(`{"value":null,"list":["ok"]}`)}
	if !o.matches(e) {
		t.Fatal("missed inclusive start")
	}
	e.ElapsedNano = 2e9
	if o.matches(e) {
		t.Fatal("inclusive end")
	}
	e.ElapsedNano = 1e9
	e.Data = json.RawMessage(`{"list":["ok"]}`)
	if o.matches(e) {
		t.Fatal("missing key matched null")
	}
	inspectOutput(t, root, 2, "--since", "2s", "--until", "2s")
}
