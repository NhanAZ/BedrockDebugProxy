package capture

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestCursorLiveBoundaries(t *testing.T) {
	root := t.TempDir()
	m := Manifest{Schema: SchemaVersion, EventsPath: eventsName, CaptureID: "fixture", Status: "open"}
	write := func(name string, b []byte) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(root, name), b, 0600); err != nil {
			t.Fatal(err)
		}
	}
	manifest := func() {
		b, err := json.Marshal(m)
		if err != nil {
			t.Fatal(err)
		}
		write(manifestName, b)
	}
	manifest()
	c, err := OpenCursor(root)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = c.Close() }()
	line := func(seq uint64) []byte {
		b, err := json.Marshal(Event{Schema: SchemaVersion, CaptureID: m.CaptureID, Sequence: seq, Kind: "packet.raw"})
		if err != nil {
			t.Fatal(err)
		}
		return append(b, '\n')
	}
	scan := func(after, want uint64, fail bool) {
		t.Helper()
		var visited uint64
		_, last, err := c.Scan(t.Context(), after, func(e Event) bool { visited = e.Sequence; return true })
		if (err != nil) != fail || !fail && (last != want || visited != want) {
			t.Fatalf("last %d, visited %d, error %v", last, visited, err)
		}
	}
	first, second := line(1), line(2)
	write(eventsName, append(first, second[:12]...))
	scan(0, 1, false)
	write(eventsName, append(first, second...))
	scan(1, 2, false)
	scan(0, 2, false)
	write(eventsName, append(append(first, second...), '{'))
	m.Status = "closed"
	m.Counts.Events = 2
	manifest()
	scan(2, 0, true)
	write(eventsName, first)
	scan(0, 0, true)
	m.CaptureID = "changed"
	manifest()
	if _, err := c.Manifest(); err == nil {
		t.Fatal("accepted replaced manifest")
	}
}

func TestCursorRejectsGapAndTamperedBlob(t *testing.T) {
	root := t.TempDir()
	rec, err := New(root, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := rec.Record(t.Context(), Record{Event: Event{Kind: "packet.raw"}, Raw: []byte("test")}); err != nil {
		t.Fatal(err)
	}
	if err := rec.Close("closed", nil); err != nil {
		t.Fatal(err)
	}
	c, err := OpenCursor(root)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = c.Close() }()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, _, err := c.Scan(ctx, 0, func(Event) bool { return true }); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	var event Event
	if _, _, err := c.Scan(t.Context(), 0, func(e Event) bool { event = e; return true }); err != nil {
		t.Fatal(err)
	}
	ref := *event.Blob
	if _, err := c.Blob(ref, 3); err == nil {
		t.Fatal("oversized blob accepted")
	}
	if err := os.WriteFile(filepath.Join(root, ref.Path), []byte("fake"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Blob(ref, 4); err == nil {
		t.Fatal("invalid digest accepted")
	}
	ref.Path = "../outside"
	if _, err := c.Blob(ref, 4); err == nil {
		t.Fatal("non-canonical path accepted")
	}
	event.Sequence = 2
	raw, err := json.Marshal(event)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, eventsName), append(raw, '\n'), 0600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := c.Scan(t.Context(), 0, func(Event) bool { return true }); err == nil {
		t.Fatal("invalid first sequence accepted")
	}
}
