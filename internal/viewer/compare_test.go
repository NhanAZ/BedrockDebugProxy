package viewer

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/NhanAZ/BedrockEngineeringSuite/internal/capture"
)

func TestCompareMarkedEvents(t *testing.T) {
	root := t.TempDir()
	rec, err := capture.New(root, capture.Options{CaptureID: "comparison"})
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range []struct {
		data string
		raw  []byte
	}{
		{`{"a/b":[{"~":9007199254740992}],"gone":null,"keep":true}`, []byte{0, 1, 2, 3, 4}},
		{`{"keep":true,"a/b":[{"~":9007199254740993}],"added":null}`, []byte{0, 2, 2, 3, 5}},
		{`null`, []byte{}}, {"", nil}, {`null`, []byte{0, 1, 2, 3, 9}},
	} {
		var data json.RawMessage
		if item.data != "" {
			data = []byte(item.data)
		}
		if _, err := rec.Record(t.Context(), capture.Record{Event: capture.Event{Kind: "packet.raw", Data: data}, Raw: item.raw}); err != nil {
			t.Fatal(err)
		}
	}
	if err := rec.Close("closed", nil); err != nil {
		t.Fatal(err)
	}
	v, err := Open(root, Options{})
	if err != nil {
		t.Fatal(err)
	}
	v.blobPreviewBytes = 4
	request := func(query string, status int) comparison {
		t.Helper()
		w := httptest.NewRecorder()
		v.Handler("demo").ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/demo/api/compare?sequences="+query, nil))
		if w.Code != status {
			t.Fatal(w.Code, w.Body)
		}
		var result comparison
		if status == 200 {
			if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
				t.Fatal(err)
			}
		}
		return result
	}
	a := request("2,1", 200)
	if a.Sequences != [2]uint64{1, 2} || len(a.Fields) != 3 || a.Fields[0] != (difference{"/a~1b/0/~0", "9007199254740992", "9007199254740993"}) || a.Fields[1].Before != "absent" || a.Fields[2].After != "absent" || a.Fields[1].After != "null" || a.Limited {
		t.Fatal(a)
	}
	if a.Preview != [2]int{4, 4} || a.ByteChanges != 1 || a.Offsets[0] != (difference{"0x1", "01", "02"}) {
		t.Fatal(a)
	}
	if b := request("1,5", 200); b.ByteChanges != 0 || b.Digests[0] == b.Digests[1] || b.Sizes[0] != 5 {
		t.Fatal(b)
	}
	if b := request("3,4", 200); b.Digests[0] == "" || b.Digests[1] != "" || len(b.Fields) != 1 || b.Fields[0].After != "absent" {
		t.Fatal(b)
	}
	if b := request("2,3", 200); b.ByteChanges != 4 || b.Offsets[2].After != "absent" {
		t.Fatal(b)
	}
	request("1,1", 400)
	request("1,2,3", 400)
	request("1,8", 404)
	v.rows[0].length = 2<<20 + 1
	request("1,2", 413)
}

func TestComparisonLimits(t *testing.T) {
	var result comparison
	result.compareFields("", []any{}, make([]any, 129), 0)
	if !result.Limited || len(result.Fields) != 128 {
		t.Fatal("missing field limit")
	}
	for _, input := range []string{strings.Repeat("[", 98) + "0" + strings.Repeat("]", 98), `{"` + strings.Repeat("a", 1025) + `":1}`} {
		var tree any
		if err := json.Unmarshal([]byte(input), &tree); err != nil {
			t.Fatal(err)
		}
		var c comparison
		c.compareFields("", tree, tree, 0)
		if !c.Limited {
			t.Fatal("missing traversal limit")
		}
	}
	if !strings.Contains(displayValue(string(bytes.Repeat([]byte("x"), 300))), "[truncated]") {
		t.Fatal("missing value notice")
	}
}
