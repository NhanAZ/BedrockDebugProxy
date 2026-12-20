package analysis

import (
	"io"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/NhanAZ/BedrockEngineeringSuite/internal/capture"
)

func TestTrafficDimensionsAndBoundaries(t *testing.T) {
	stats := NewTraffic(time.Second)
	e := capture.Event{Kind: "packet.raw", ConnectionID: "a", Hop: 1, Packet: &capture.PacketInfo{ID: 0}, Direction: capture.DirectionServerToClient, Blob: &capture.BlobRef{Size: 7}}
	add := func() {
		t.Helper()
		e.Sequence++
		if err := stats.Add(e); err != nil {
			t.Fatal(err)
		}
	}
	add()
	add()
	e.ElapsedNano = 999999999
	e.Blob.Size = 8
	add()
	e.ElapsedNano++
	e.Blob.Size = 0
	add()
	e.Blob = nil
	e.Kind = "packet.decode_error"
	e.Packet.UnreadBytes = 3
	e.Error = &capture.ErrorInfo{Message: "private"}
	add()
	e.ConnectionID = "b"
	add()
	e.Hop++
	add()
	e.Direction = capture.DirectionClientToServer
	add()
	e.Packet = nil
	add()
	r := stats.Report("demo")
	if len(r.Groups) != 7 || r.Events != 9 || r.Interval != 1e9 {
		t.Fatalf("report %#v", r)
	}
	g := r.Groups[0]
	if g.ID == nil || *g.ID != 0 || g.First != 1 || g.Last != 3 || g.Events != 3 || g.Bytes != 22 || *g.Min != 7 || *g.Max != 8 || g.Lengths[3] != 2 || g.Lengths[4] != 1 {
		t.Fatalf("totals %#v", g)
	}
	if g = r.Groups[1]; g.Start != 1e9 || g.Lengths[0] != 1 || g.Blobs != 1 || *g.Min != 0 {
		t.Fatalf("empty %#v", g)
	}
	if g = r.Groups[2]; g.Min != nil || g.Blobs != 0 || g.Errors != 1 || g.UnreadBytes != 3 {
		t.Fatalf("absent %#v", g)
	}
	if r.Groups[6].ID != nil {
		t.Fatal("invented packet ID")
	}
}
func TestTrafficFailureBoundaries(t *testing.T) {
	stats := NewTraffic(time.Second)
	if stats.Add(capture.Event{ElapsedNano: -1}) == nil {
		t.Fatal("negative elapsed time")
	}
	e := capture.Event{Blob: &capture.BlobRef{Size: math.MaxInt64}}
	if err := stats.Add(e); err != nil {
		t.Fatal(err)
	}
	if stats.Add(e) == nil {
		t.Fatal("overflow")
	}
	if WritePcapngFrame(io.Discard, e, 0, make([]byte, 262144)) == nil {
		t.Fatal("oversize frame")
	}
	e.CaptureID = strings.Repeat("a", 65536)
	if WritePcapngFrame(io.Discard, e, 0, nil) == nil {
		t.Fatal("oversize provenance")
	}
}
