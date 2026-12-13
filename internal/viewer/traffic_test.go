package viewer

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/NhanAZ/BedrockDebugProxy/internal/capture"
)

func TestFilteredTraffic(t *testing.T) {
	v := &Viewer{}
	raw := capture.Event{
		Kind: "packet.raw", Channel: "upstream", Hop: 1, ConnectionID: "c1",
		Direction: capture.DirectionServerToClient,
		Packet:    &capture.PacketInfo{ID: 0, Name: "Example", DecodeStatus: "not_yet_decoded"},
		Blob:      &capture.BlobRef{Size: 4},
	}
	add := func(e capture.Event) {
		e.Sequence = uint64(len(v.rows) + 1)
		v.rows = append(v.rows, makeRow(e))
	}
	add(raw)
	add(raw)
	raw.ElapsedNano = 1000000000
	raw.Blob.Size = 0
	add(raw)
	raw.Blob = nil
	add(raw)
	raw.Hop++
	add(raw)
	raw.ConnectionID = "c2"
	add(raw)
	raw.Kind = "transport.payload"
	raw.Packet = nil
	raw.Blob = &capture.BlobRef{Size: 11}
	add(raw)
	raw.Kind = "session.close"
	add(raw)
	read := func(query string) trafficSnapshot {
		t.Helper()
		w := httptest.NewRecorder()
		v.Handler("demo").ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/demo/api/traffic?"+query, nil))
		var result trafficSnapshot
		if err := json.Unmarshal(w.Body.Bytes(), &result); w.Code != http.StatusOK || err != nil {
			t.Fatalf("%s: %d %s", query, w.Code, w.Body)
		}
		return result
	}
	all := read("")
	if all.Matched != 8 || all.Observations != 7 || len(all.Series) != 4 || all.Series[3].Bytes != 11 {
		t.Fatalf("all groups %+v", all)
	}
	filtered := read("channel=upstream&direction=server_to_client&q=EXAMPLE&kind=packet.raw&packet=Example&problems=true&limit=1&offset=2")
	if len(filtered.Series) != 3 || filtered.Matched != 6 {
		t.Fatalf("filtered groups %+v", filtered)
	}
	first := filtered.Series[0]
	if first.Events != 4 || first.Blobs != 3 || first.Bytes != 8 || first.Min == nil || first.Max == nil || *first.Min != 0 || *first.Max != 4 || first.Lengths[0] != 1 || first.Lengths[3] != 2 {
		t.Fatalf("sizes %+v", first)
	}
	if len(first.Packets) != 1 || first.Packets[0].ID != 0 || first.Packets[0].Name != "Example" || first.Packets[0].Events != 4 || first.Packets[0].Bytes != 8 {
		t.Fatalf("packets %+v", first.Packets)
	}
	if len(first.Buckets) < 2 || len(first.Buckets) > 48 || first.Buckets[0].Bytes != 8 || first.Buckets[0].Events != 2 {
		t.Fatalf("buckets %+v", first.Buckets)
	}
	if end := first.Buckets[len(first.Buckets)-1]; end.Events != 2 || end.Bytes != 0 || end.First != 3 || end.Offset != 2 || end.Last != 4 {
		t.Fatalf("last %+v", end)
	}
	if empty := read("direction=client_to_server"); empty.Matched != 0 || len(empty.Series) != 0 {
		t.Fatal(empty)
	}
}

func TestTrafficJumpsAndInvalidData(t *testing.T) {
	v := &Viewer{}
	for i := 1; i <= 261; i++ {
		kind := "session.open"
		if i == 261 {
			kind = "packet.raw"
		}
		v.rows = append(v.rows, makeRow(capture.Event{Sequence: uint64(i), Kind: kind, Channel: strconv.Itoa(i % 2), Packet: &capture.PacketInfo{ID: 31}}))
	}
	server := httptest.NewServer(v.Handler("demo"))
	defer server.Close()
	var result trafficSnapshot
	decodeURL(t, server.URL+"/demo/api/traffic?channel=1", &result)
	if len(result.Series) != 1 || len(result.Series[0].Packets) != 1 {
		t.Fatal(result)
	}
	if b := result.Series[0].Buckets[0]; b.First != 261 || b.Offset != 130 || result.Series[0].Packets[0].Offset != 130 {
		t.Fatal(b)
	}
	for _, e := range []capture.Event{{Kind: "packet.raw", ElapsedNano: -1}, {Kind: "transport.payload", Blob: &capture.BlobRef{Size: -1}}} {
		w := httptest.NewRecorder()
		view := &Viewer{rows: []eventIndex{makeRow(e)}}
		view.Handler("demo").ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/demo/api/traffic", nil))
		if w.Code != http.StatusUnprocessableEntity {
			t.Fatal(w.Code)
		}
	}
}

func TestTrafficGroupLimit(t *testing.T) {
	v := &Viewer{}
	for i := 1; i <= 1025; i++ {
		v.rows = append(v.rows, makeRow(capture.Event{Sequence: uint64(i), Kind: "packet.raw", Hop: i}))
	}
	w := httptest.NewRecorder()
	v.Handler("demo").ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/demo/api/traffic", nil))
	if w.Code != http.StatusUnprocessableEntity {
		t.Fatal(w.Code)
	}
}

func TestFilteredTailOrder(t *testing.T) {
	v := &Viewer{}
	for i := 1; i <= 39; i++ {
		v.rows = append(v.rows, makeRow(capture.Event{Sequence: uint64(i), Kind: "example", Channel: strconv.Itoa(i % 2)}))
	}
	for _, limit := range []int{1, 2, 3, 6, 10, 19, 20, 21, 50} {
		w := httptest.NewRecorder()
		v.Handler("demo").ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/demo/api/events?channel=1&tail=true&limit="+strconv.Itoa(limit), nil))
		var result eventsResponse
		if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil || result.Total != 20 || result.Offset != max(0, 20-limit) || len(result.Rows) != min(limit, 20) {
			t.Fatalf("limit %d: %#v %v", limit, result, err)
		}
		for i, row := range result.Rows {
			if row.Sequence != v.rows[2*(result.Offset+i)].Sequence {
				t.Fatalf("limit %d row %d sequence %d", limit, i, row.Sequence)
			}
		}
	}
}

func BenchmarkFilteredTail(b *testing.B) {
	v := &Viewer{rows: make([]eventIndex, 30000)}
	for i := range v.rows {
		v.rows[i].Row = Row{Sequence: uint64(i + 1), Kind: "packet.raw"}
	}
	handler := v.Handler("demo")
	req := httptest.NewRequestWithContext(b.Context(), http.MethodGet, "/demo/api/events?kind=packet.raw&tail=true&limit=500", nil)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		handler.ServeHTTP(httptest.NewRecorder(), req)
	}
}
