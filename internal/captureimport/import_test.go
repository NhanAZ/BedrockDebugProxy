package captureimport

import (
	"bytes"
	"compress/flate"
	"context"
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/NhanAZ/BedrockEngineeringSuite/internal/capture"
	"github.com/klauspost/compress/s2"
)

func containerBytes(t *testing.T, version uint32) []byte {
	t.Helper()
	le := binary.LittleEndian
	head := le.AppendUint32([]byte("BTCP"), version)
	head = append(le.AppendUint64(head, 3), 1, 2, 3)
	var records []byte
	for i, raw := range [][]byte{{0x89, 0x48, 1, 2}, {0}, {0x80}, {0x89, 0x48, 1, 2}} {
		if version == 5 {
			raw = s2.EncodeBetter(nil, raw)
		}
		records = le.AppendUint32(records, 0xaaaaaaaa)
		if len(raw) > maxRecord {
			t.Fatal("test record exceeds size limit")
		}
		// #nosec G115 -- the preceding size check caps each fixture at 16 MiB.
		records = le.AppendUint32(records, uint32(len(raw)))
		records = append(records, byte(i%2))
		records = le.AppendUint64(records, []uint64{1000, 1001, 999, 1001}[i])
		records = append(records, raw...)
		records = le.AppendUint32(records, 0xbbbbbbbb)
	}
	if version == 4 {
		var z bytes.Buffer
		w, err := flate.NewWriter(&z, flate.BestSpeed)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = w.Write(records); err != nil {
			t.Fatal(err)
		}
		if err = w.Close(); err != nil {
			t.Fatal(err)
		}
		records = z.Bytes()
	}
	return append(head, records...)
}

func TestPCAP2Import(t *testing.T) {
	for _, v := range []uint32{4, 5} {
		dir := t.TempDir()
		input, root := filepath.Join(dir, "file"), filepath.Join(dir, "capture")
		source := containerBytes(t, v)
		if err := os.WriteFile(input, source, 0600); err != nil {
			t.Fatal(err)
		}
		result, err := Import(t.Context(), "pcap2", input, root)
		if err != nil || result.Packets != 4 || result.HeaderErrors != 1 || result.ClockAdjustments != 1 {
			t.Fatalf("v%d %+v %v", v, result, err)
		}
		if _, err := Import(t.Context(), "pcap2", input, root); !errors.Is(err, os.ErrExist) {
			t.Fatal(err)
		}
		cur, err := capture.OpenCursor(root)
		if err != nil {
			t.Fatal(err)
		}
		var events []capture.Event
		m, _, err := cur.Scan(t.Context(), 0, func(e capture.Event) bool { events = append(events, e); return true })
		if err != nil || m.Completeness.Complete || m.Counts.Blobs != 4 || m.Status != "closed" || len(events) != 5 || m.Counts.DecodeErrors != 1 {
			t.Fatalf("%+v %v", m, err)
		}
		for i, want := range [][]byte{source, {1, 2}, {}, {0x80}, {1, 2}} {
			e := events[i]
			if e.Blob == nil || e.Sequence != uint64(i+1) || i != 0 && (e.ParentSequence == nil || *e.ParentSequence != 1) {
				t.Fatal(e)
			}
			data, err := cur.Blob(*e.Blob, maxRecord)
			if err != nil || !bytes.Equal(data, want) {
				t.Fatalf("%d %x %v", i, data, err)
			}
		}
		if err := cur.Close(); err != nil {
			t.Fatal(err)
		}
		if e := events[1]; e.Packet.ID != 9 || e.Packet.SenderSubClient != 1 || e.Packet.TargetSubClient != 2 || e.Direction != capture.DirectionServerToClient || e.ElapsedNano != 0 {
			t.Fatal(e)
		}
		if e := events[2]; e.Packet.ID != 0 || e.Direction != capture.DirectionClientToServer || e.ElapsedNano != 1000000 {
			t.Fatal(e)
		}
		if e := events[3]; e.Error == nil || e.ElapsedNano != 1000000 || !bytes.Contains(e.Data, []byte("00:00:00.999Z")) || len(e.Annotations) != 1 {
			t.Fatal(e)
		}
	}
}

func TestPreflight(t *testing.T) {
	dir := t.TempDir()
	input, root := filepath.Join(dir, "file"), filepath.Join(dir, "capture")
	for _, version := range []uint32{4, 5} {
		src := containerBytes(t, version)
		for _, bad := range [][]byte{src[:8], src[:17], src[:len(src)-1], append(bytes.Clone(src), 1)} {
			if err := os.WriteFile(input, bad, 0600); err != nil {
				t.Fatal(err)
			}
			if _, err := Import(t.Context(), "pcap2", input, root); err == nil {
				t.Fatal("invalid container accepted")
			}
			if _, err := os.Stat(root); !errors.Is(err, os.ErrNotExist) {
				t.Fatal(err)
			}
		}
	}
	src := containerBytes(t, 5)
	for _, offset := range []int{0, 4, 15, 19, 26, 27, 35, 36, len(src) - 1} {
		bad := bytes.Clone(src)
		bad[offset] = 255
		if _, err := scan(t.Context(), bytes.NewReader(bad), "pcap2", nil); err == nil {
			t.Errorf("invalid byte at %d accepted", offset)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := scan(ctx, bytes.NewReader(src), "pcap2", nil); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func FuzzContainer(f *testing.F) {
	f.Add([]byte("BTCP\x05\x00\x00\x00"))
	f.Add([]byte("{\"proxypass\":1,\"start\":\"2026-01-01T00:00:00Z\"}\n{}"))
	f.Fuzz(func(t *testing.T, data []byte) {
		for _, kind := range []string{"pcap2", "proxypass"} {
			_, _ = scan(t.Context(), bytes.NewReader(data), kind, func(o observation) error { splitPacket(o); return nil })
		}
	})
}
