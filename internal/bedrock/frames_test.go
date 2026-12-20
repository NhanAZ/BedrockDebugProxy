package bedrock

import (
	"bytes"
	"github.com/NhanAZ/BedrockEngineeringSuite/internal/capture"
	"io"
	"strings"
	"testing"
)

func TestFrameBoundaries(t *testing.T) {
	var report FrameReport
	e := capture.Event{Sequence: 1, SessionID: "s", ConnectionID: "one", Direction: capture.DirectionClientToServer, Source: &capture.Endpoint{Address: "a"}, Destination: &capture.Endpoint{Address: "b"}}
	multi := []byte{0x84, 1, 0, 0, 0, 0, 8, 'A', 0, 0, 8, 'B'}
	split := []byte{0x84, 3, 0, 0, 0x70, 0, 8, 1, 0, 0, 2, 0, 0, 0, 0, 0, 0, 2, 0, 9, 0, 0, 0, 1, 'X'}
	badCount := bytes.Clone(split)
	badCount[17] = 3
	large := bytes.Clone(split)
	large[10], large[16] = 3, 3
	for _, raw := range [][]byte{multi, multi[:11], {0x84, 0, 0, 0}, {0x84, 0, 0, 0, 0, 0, 1, 1}, {0xc0, 0, 0}, {0x05}, split, badCount, large} {
		if err := report.observe(e, raw); err != nil {
			t.Fatal(err)
		}
		e.Sequence++
	}
	var out bytes.Buffer
	if err := report.Write(&out, "test"); err != nil {
		t.Fatal(err)
	}
	if len(report.messages) != 4 || report.IssueCount() != 5 {
		t.Fatal(out.String())
	}
	for _, want := range []string{`"payload_base64":"QQ=="`, `"payload_base64":"Qg=="`, "conflicting split counts", "exceeds 512", "without frames", "non-byte", "invalid or short"} {
		if !strings.Contains(out.String(), want) {
			t.Fatal(out.String())
		}
	}
	report.budget = 64 << 20
	if report.observe(e, multi) == nil {
		t.Fatal("missing budget error")
	}
}
func FuzzFrameReport(f *testing.F) {
	f.Add([]byte{0x84, 1, 0, 0, 0, 0, 8, 1})
	f.Add([]byte{0x84, 3, 0, 0, 0x70, 0, 8, 1, 0, 0, 2, 0, 0, 0, 0, 0, 0, 2, 0, 9, 0, 0, 0, 1, 65})
	f.Fuzz(func(t *testing.T, b []byte) {
		if len(b) > 65535 {
			return
		}
		var report FrameReport
		if err := report.observe(capture.Event{Sequence: 1}, b); err != nil {
			t.Fatal(err)
		}
		if err := report.Write(io.Discard, "test"); err != nil {
			t.Fatal(err)
		}
	})
}
