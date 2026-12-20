package viewer

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/NhanAZ/BedrockEngineeringSuite/internal/capture"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

func TestDatagramAndNestedDetailSpans(t *testing.T) {
	root := t.TempDir()
	rec, err := capture.New(root, capture.Options{GeneratorName: "bedrock-engineering-suite", Values: map[string]string{"protocol_id": "2259"}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := rec.Record(t.Context(), capture.Record{Event: capture.Event{Kind: "transport.datagram"}, Raw: []byte{0x84, 1, 2, 3}, Representation: "raknet_udp_payload"}); err != nil {
		t.Fatal(err)
	}
	if _, err := rec.Record(t.Context(), capture.Record{Event: capture.Event{Kind: "packet.raw", Packet: &capture.PacketInfo{ID: packet.IDClientCacheMissResponse}, Direction: capture.DirectionServerToClient}, Raw: []byte{1, 4, 0, 0, 0, 0, 0, 0, 0, 1, 42}, Representation: "bedrock_packet_payload"}); err != nil {
		t.Fatal(err)
	}
	if err := rec.Close("closed", nil); err != nil {
		t.Fatal(err)
	}
	v, err := Open(root, Options{})
	if err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	v.Handler("demo").ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), "GET", "/demo/api/events/1", nil))
	if w.Code != 200 || !bytes.Contains(w.Body.Bytes(), []byte(`"path":"/Sequence"`)) {
		t.Fatal(w.Body.String())
	}
	w = httptest.NewRecorder()
	v.Handler("demo").ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), "GET", "/demo/api/events/2", nil))
	if w.Code != 200 || !bytes.Contains(w.Body.Bytes(), []byte(`"path":"/Blobs/0/Payload","offset":9,"length":2`)) {
		t.Fatal(w.Body.String())
	}
}

func TestMarkedExport(t *testing.T) {
	root := t.TempDir()
	rec, err := capture.New(root, capture.Options{CaptureID: "sample"})
	if err != nil {
		t.Fatal(err)
	}
	for range 3 {
		if _, err := rec.Record(t.Context(), capture.Record{Event: capture.Event{Kind: "packet.raw", Data: []byte(`{"n":9007199254740993}`)}, Raw: []byte("BLOB_ONLY")}); err != nil {
			t.Fatal(err)
		}
	}
	if err := rec.Close("closed", nil); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "events.jsonl")
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	lines := bytes.SplitAfter(b, []byte("\n"))
	v, err := Open(root, Options{})
	if err != nil {
		t.Fatal(err)
	}
	request := func(query string, code int) *httptest.ResponseRecorder {
		t.Helper()
		w := httptest.NewRecorder()
		v.Handler("demo").ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/demo/api/marked?"+query, nil))
		if w.Code != code {
			t.Fatalf("%s got %d %s", query, w.Code, w.Body)
		}
		return w
	}
	w := request("sequences=3,1,3", 200)
	if !bytes.Equal(w.Body.Bytes(), bytes.Join([][]byte{lines[0], lines[2]}, nil)) || w.Header().Get("Content-Disposition") == "" || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatal(w.Header(), w.Body)
	}
	for _, q := range []string{"", "sequences=0", "sequences=1&q=hidden", "sequences=2&sequences=1"} {
		request(q, 400)
	}
	request("sequences=1,4", 404)
	v.rows[2].length = 16 << 20
	request("sequences=1,3", 413)
	if err := os.Truncate(path, 0); err != nil {
		t.Fatal(err)
	}
	request("sequences=1", 409)
}
