package viewer

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/NhanAZ/BedrockEngineeringSuite/internal/capture"
)

const maxDifferences = 128

type difference struct {
	Path   string `json:"path"`
	Before string `json:"before"`
	After  string `json:"after"`
}

type comparison struct {
	Sequences   [2]uint64    `json:"sequences"`
	Digests     [2]string    `json:"digests"`
	Sizes       [2]int64     `json:"sizes"`
	Preview     [2]int       `json:"preview"`
	Fields      []difference `json:"fields"`
	Offsets     []difference `json:"offsets"`
	ByteChanges int          `json:"byte_changes"`
	Limited     bool         `json:"limited"`
}

func (v *Viewer) compareEvents(w http.ResponseWriter, left, right []byte) {
	var result comparison
	var previews [2][]byte
	var data [2]any
	for i, line := range [2][]byte{left, right} {
		var e capture.Event
		if err := json.Unmarshal(line, &e); err != nil {
			writeAPIError(w, http.StatusConflict, errors.New("cannot read selected event"))
			return
		}
		result.Sequences[i] = e.Sequence
		if e.Blob != nil {
			preview, _, err := v.readBlobPreview(*e.Blob)
			if err != nil || int64(len(preview)) != min(e.Blob.Size, v.blobPreviewBytes) {
				writeAPIError(w, http.StatusConflict, errors.New("cannot read selected byte preview"))
				return
			}
			previews[i] = preview
			result.Digests[i] = e.Blob.SHA256
			result.Sizes[i] = e.Blob.Size
			result.Preview[i] = len(preview)
		}
		if len(e.Data) == 0 {
			data[i] = absent{}
		} else {
			dec := json.NewDecoder(bytes.NewReader(e.Data))
			dec.UseNumber()
			if err := dec.Decode(&data[i]); err != nil {
				writeAPIError(w, http.StatusConflict, errors.New("cannot read event data"))
				return
			}
		}
	}
	result.compareFields("", data[0], data[1], 0)
	if result.Digests[0] != "" && result.Digests[1] != "" {
		for i := 0; i < max(len(previews[0]), len(previews[1])); i++ {
			if i < len(previews[0]) && i < len(previews[1]) && previews[0][i] == previews[1][i] {
				continue
			}
			result.ByteChanges++
			if len(result.Offsets) < maxDifferences {
				result.Offsets = append(result.Offsets, difference{Path: fmt.Sprintf("0x%X", i), Before: hexAt(previews[0], i), After: hexAt(previews[1], i)})
			}
		}
	}
	writeJSON(w, http.StatusOK, result)
}

func hexAt(b []byte, i int) string {
	if i >= len(b) {
		return "absent"
	}
	return fmt.Sprintf("%02X", b[i])
}

// Keep missing values distinct from JSON null. A newly added or removed
// subtree counts as a single change. Arrays compare by index.
type absent struct{}

func displayValue(value any) string {
	switch v := value.(type) {
	case absent:
		return "absent"
	case map[string]any:
		return fmt.Sprintf("object (%d keys)", len(v))
	case []any:
		return fmt.Sprintf("array (%d items)", len(v))
	}
	b, err := json.Marshal(value)
	if err != nil {
		return "unprintable"
	}
	if len(b) > 256 {
		return strings.ToValidUTF8(string(b[:256]), "") + "... [truncated]"
	}
	return string(b)
}

func (c *comparison) compareFields(path string, a, b any, depth int) {
	if depth > 96 || len(path) > 1024 {
		c.Limited = true
		return
	}
	switch x := a.(type) {
	case map[string]any:
		if y, ok := b.(map[string]any); ok {
			keys := slices.Collect(maps.Keys(x))
			for key := range y {
				if _, ok := x[key]; !ok {
					keys = append(keys, key)
				}
			}
			slices.Sort(keys)
			for _, key := range keys {
				if c.Limited {
					return
				}
				l, ok := x[key]
				if !ok {
					l = absent{}
				}
				r, ok := y[key]
				if !ok {
					r = absent{}
				}
				escaped := strings.ReplaceAll(strings.ReplaceAll(key, "~", "~0"), "/", "~1")
				c.compareFields(path+"/"+escaped, l, r, depth+1)
			}
			return
		}
	case []any:
		if y, ok := b.([]any); ok {
			for i := 0; i < max(len(x), len(y)) && !c.Limited; i++ {
				var l, r any = absent{}, absent{}
				if i < len(x) {
					l = x[i]
				}
				if i < len(y) {
					r = y[i]
				}
				c.compareFields(path+"/"+strconv.Itoa(i), l, r, depth+1)
			}
			return
		}
	default:
		if a == b {
			return
		}
	}
	if len(c.Fields) >= maxDifferences {
		c.Limited = true
		return
	}
	c.Fields = append(c.Fields, difference{Path: path, Before: displayValue(a), After: displayValue(b)})
}
