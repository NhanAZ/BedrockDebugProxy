package bedrock

import (
	"bytes"
	"github.com/NhanAZ/BedrockEngineeringSuite/internal/capture"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
	"testing"
)

func traceFixture(id uint32, raw []byte) WireFields {
	m := capture.Manifest{Generator: capture.Generator{Name: "bedrock-engineering-suite"}, Options: capture.CaptureOptions{Values: map[string]string{"protocol_id": "2259"}}}
	e := capture.Event{Kind: "packet.raw", Packet: &capture.PacketInfo{ID: id}, Blob: &capture.BlobRef{Size: int64(len(raw)), Representation: "bedrock_packet_payload"}, Direction: capture.DirectionServerToClient}
	return TraceFields(m, e, raw)
}

func TestMeasuredFields(t *testing.T) {
	// Two equal values use different varuint widths. A re-encode would move the last field.
	raw := []byte{2, 1, 0, 0x81, 0, 1, 0}
	f := traceFixture(packet.IDUpdateBlock, raw)
	if f.Issue != "" || f.Linked != 7 || len(f.Spans) != 4 || f.Spans[1].Path != "/NewBlockRuntimeID" || f.Spans[1].Length != 2 || f.Spans[1].Offset != 3 || f.Spans[1].Value != "1" || f.Spans[2].Offset != 5 {
		t.Fatalf("%+v", f)
	}
	for cut := 0; cut < len(raw); cut++ {
		f = traceFixture(packet.IDUpdateBlock, raw[:cut])
		if f.Issue == "" || f.Linked > cut {
			t.Fatalf("short prefix %+v", f)
		}
	}
	f = traceFixture(packet.IDUpdateBlock, append(raw, 0))
	if f.Issue == "" || f.Linked != 7 {
		t.Fatal(f)
	}
	f = traceFixture(packet.IDNetworkSettings, make([]byte, 11))
	if len(f.Spans) != 6 || f.Spans[5].Offset != 10 || f.Linked != 11 {
		t.Fatal(f)
	}
	if f = traceFixture(4000, raw); f.Issue == "" || f.Linked != 0 {
		t.Fatal(f)
	}
}

func TestNativeProtocolKeepsPreviousProducerIdentity(t *testing.T) {
	for _, name := range []string{"bedrock-debug-proxy", "bedrock-debug-proxy-golem"} {
		m := capture.Manifest{Generator: capture.Generator{Name: name}, Options: capture.CaptureOptions{Values: map[string]string{"protocol_id": "2259"}}}
		if !NativeProtocol(m) {
			t.Fatalf("previous producer %q was not recognized", name)
		}
	}
}

func TestNestedFieldDestinations(t *testing.T) {
	// The count byte is a temporary. Presence, values and array indices have independent destinations.
	raw := append(make([]byte, 14), 2, 0, 0, 0, 6, 0, 0, 0, 0, 0, 0, 255, 1, 0, 1, 1, 2, 9, 0, 0, 0, 0, 0, 0)
	f := traceFixture(packet.IDSubChunk, raw)
	if f.Issue != "" || f.Limited || f.Linked != len(raw)-1 {
		t.Fatal(f)
	}
	check := func(f WireFields, path string, offset, length int, value string) {
		t.Helper()
		for _, s := range f.Spans {
			if s.Path == path && s.Offset == offset && s.Length == length && s.Value == value {
				return
			}
		}
		t.Fatalf("missing %s in %+v", path, f)
	}
	check(f, "/SubChunkEntries/0/Result", 18, 1, "6")
	check(f, "/SubChunkEntries/1/Offset/0", 25, 1, "-1")
	check(f, "/SubChunkEntries/1/RawPayload/$present", 29, 1, "true")
	check(f, "/SubChunkEntries/1/RawPayload", 30, 3, "2 bytes")
	cut := traceFixture(packet.IDSubChunk, raw[:32])
	if cut.Issue == "" {
		t.Fatal(cut)
	}
	check(cut, "/SubChunkEntries/1/RawPayload/$present", 29, 1, "true")
	f = traceFixture(packet.IDClientCacheMissResponse, []byte{1, 4, 0, 0, 0, 0, 0, 0, 0, 1, 42})
	check(f, "/Blobs/0/Hash", 1, 8, "4")
	check(f, "/Blobs/0/Payload", 9, 2, "1 bytes")
	f = traceFixture(packet.IDClientBoundMapItemData, append(make([]byte, 14), 1, 1, 1, 2, 3, 4))
	check(f, "/Pixels/0", 16, 4, "RGBA(3,2,1,4)")
	f = traceFixture(packet.IDClientCacheMissResponse, append([]byte{0x80, 2}, make([]byte, 256*9)...))
	if !f.Limited || len(f.Spans) > maxSpans || f.Issue != "" {
		t.Fatal("missing nested trace limit", f.Issue)
	}
}

func TestDatagramFields(t *testing.T) {
	raw := []byte{0x84, 3, 0, 0, 0x70, 0, 8, 1, 0, 0, 2, 0, 0, 0, 0, 0, 0, 4, 0, 9, 0, 0, 0, 2, 0xee}
	var f WireFields
	f.traceUDP(raw)
	if f.Issue != "" || f.Linked != len(raw) || len(f.Spans) != 11 || f.Spans[8].Path != "/Frames/0/SplitID" || f.Spans[8].Value != "9" || f.Spans[10].Offset != 24 {
		t.Fatal(f)
	}
	f = WireFields{}
	f.traceUDP([]byte{0xc0, 0, 1, 0, 1, 0, 0, 2, 0, 0})
	if f.Issue != "" || f.Linked != 10 || f.Spans[4].Value != "2" {
		t.Fatal(f)
	}
	f = WireFields{}
	f.traceUDP(append([]byte{0x84, 1, 0, 0}, bytes.Repeat([]byte{0, 0, 8, 1}, 100)...))
	if !f.Limited || len(f.Spans) != maxSpans {
		t.Fatal("missing span limit")
	}
}

func FuzzWireSpans(f *testing.F) {
	f.Add([]byte{0x84, 0, 0, 0, 0, 0, 8, 1})
	f.Add([]byte{0xc0, 0, 1, 0, 1, 0, 0, 2, 0, 0})
	f.Fuzz(func(t *testing.T, b []byte) {
		if len(b) > 65536 {
			return
		}
		var d WireFields
		d.traceUDP(b)
		for _, report := range []WireFields{d, traceFixture(packet.IDLevelChunk, b), traceFixture(packet.IDPlayerAuthInput, b), traceFixture(packet.IDSubChunk, b), traceFixture(packet.IDClientCacheMissResponse, b)} {
			end := 0
			for _, s := range report.Spans {
				if s.Offset < end || s.Length <= 0 || s.Offset+s.Length > len(b) {
					t.Fatal(s)
				}
				end = s.Offset + s.Length
			}
		}
	})
}
