package viewer

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/NhanAZ/BedrockEngineeringSuite/internal/capture"
)

func TestValidateDisplayFilter(t *testing.T) {
	h := (&Viewer{}).Handler("demo")
	for _, expr := range []string{"failed", "failed+and"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/demo/api/validate-filter?display_filter="+expr, nil))
		var result map[string]string
		if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil || w.Code != 200 || (result["error"] == "") != (expr == "failed") {
			t.Fatalf("validation %s: %d %s", expr, w.Code, w.Body.String())
		}
	}
}

func TestExactEventAndTrafficFilters(t *testing.T) {
	v := &Viewer{}
	for _, e := range []capture.Event{
		{Sequence: 1, Packet: &capture.PacketInfo{ID: 0}, Blob: &capture.BlobRef{}},
		{Sequence: 2, Packet: &capture.PacketInfo{ID: 0}},
		{Sequence: 3, Blob: &capture.BlobRef{}},
		{Sequence: 4, Hop: 2, Stage: "input", ConnectionID: "A&B", Packet: &capture.PacketInfo{ID: 10, DecodeStatus: "unknown"}, Blob: &capture.BlobRef{Size: 27}},
		{Sequence: 5, Hop: 1, Stage: "out", ConnectionID: "B", Packet: &capture.PacketInfo{ID: 10, DecodeStatus: "decoded"}, Blob: &capture.BlobRef{Size: 28}},
	} {
		e.Kind = "packet.raw"
		v.rows = append(v.rows, makeRow(e))
	}
	h := v.Handler("demo")
	for _, endpoint := range []string{"events", "traffic"} {
		for query, count := range map[string]int{
			"display_filter=frame.len%3E27+or+id%3D%3D0":                            3,
			"display_filter=frame.len%3E27+or+id%3D%3D0&hop=1":                      1,
			"display_filter=connection%3D%3D%22A%26B%22+and+stage%3D%3D%22input%22": 1,
			"display_filter=id": -1, "display_filter=failed&display_filter=sent": -1,
			"sequences=4,1,4": 2, "sequences=3,5&exclude_ids=0xa": 1, "exclude_connection=A%26B": 4,
			"exclude_ids=0,10": 1, "exclude_ids=4294967296": -1, "sequences=0": -1,
			"sequences=1,,2": -1, "sequences=1&sequences=2": -1,
			"packet_id=0": 2, "max_bytes=0": 2, "packet_id=0&min_bytes=0": 1,
			"packet_id=0xa": 2, "packet_id=010": 2, "hop=1": 1,
			"stage=input": 1, "decode_status=unknown": 1, "connection=A%26B": 1,
			"from_sequence=4&to_sequence=4": 1, "min_bytes=27&max_bytes=27": 1,
			"packet_id=0xa&hop=2&stage=input&decode_status=unknown&connection=A%26B&q=UNKNOWN": 1,
			"packet_id=0&hop=2": 0, "packet_id=4294967295": 0, "from_sequence=18446744073709551615": 0,
			"packet_id=0x": -1, "packet_id=4294967296": -1, "packet_id=-1": -1, "hop=-1": -1,
			"max_bytes=9223372036854775808": -1, "min_bytes=1&max_bytes=0": -1,
			"from_sequence=5&to_sequence=4": -1, "to_sequence=0": -1, "hop=0": -1, "min_bytes=0x1": -1,
		} {
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/demo/api/"+endpoint+"?"+query, nil))
			if count < 0 {
				if w.Code != http.StatusBadRequest {
					t.Errorf("%s %s: expected 400, got %d", endpoint, query, w.Code)
				}
				continue
			}
			var result struct {
				Total   int `json:"total"`
				Matched int `json:"matched"`
			}
			if err := json.Unmarshal(w.Body.Bytes(), &result); w.Code != 200 || err != nil || result.Total+result.Matched != count {
				t.Errorf("%s %s: want %d matches, got %d %+v %v", endpoint, query, count, w.Code, result, err)
			}
		}
	}
}

func TestDatagramTraffic(t *testing.T) {
	v := &Viewer{rows: []eventIndex{makeRow(capture.Event{Sequence: 1, Kind: "transport.datagram", Blob: &capture.BlobRef{Size: 19}})}}
	w := httptest.NewRecorder()
	v.Handler("demo").ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), "GET", "/demo/api/traffic?kind=transport.datagram", nil))
	var result struct {
		Observations int `json:"observations"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil || result.Observations != 1 {
		t.Fatalf("traffic: %s", w.Body.String())
	}
}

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
