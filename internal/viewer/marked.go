package viewer

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"strconv"

	"github.com/NhanAZ/BedrockEngineeringSuite/internal/analysis"
)

// Serve original JSON lines, preserving integer precision, whitespace and
// unknown fields. Never include referenced blobs or reserialize in the browser.
func (v *Viewer) serveMarked(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	if len(q) != 1 || len(q["sequences"]) != 1 {
		writeAPIError(w, http.StatusBadRequest, errors.New("expected one sequences list"))
		return
	}
	set, err := analysis.ParseNumbers(q.Get("sequences"), false)
	if err != nil {
		writeAPIError(w, http.StatusBadRequest, err)
		return
	}
	ids := set.Sorted()
	compare := r.URL.Path == "/api/compare"
	if compare && len(ids) != 2 {
		writeAPIError(w, http.StatusBadRequest, errors.New("mark exactly two different events"))
		return
	}
	v.mu.RLock()
	rows, id := v.rows, v.verification.Manifest.CaptureID
	v.mu.RUnlock()
	const limit = 16 << 20
	total := 0
	for _, n := range ids {
		if n > uint64(len(rows)) || rows[n-1].Sequence != n {
			writeAPIError(w, http.StatusNotFound, errors.New("event is not indexed"))
			return
		}
		size := rows[n-1].length
		if size > limit-total {
			writeAPIError(w, http.StatusRequestEntityTooLarge, errors.New("selection exceeds 16 MiB. Use inspect --sequences for larger exports"))
			return
		}
		if compare && size > 2<<20 {
			writeAPIError(w, http.StatusRequestEntityTooLarge, errors.New("comparison requires event JSON lines up to 2 MiB each"))
			return
		}
		total += size
	}
	file, err := os.Open(v.eventsPath)
	if err != nil {
		writeAPIError(w, http.StatusInternalServerError, errors.New("cannot open event stream"))
		return
	}
	defer func() { _ = file.Close() }()
	output := make([]byte, total)
	pos := 0
	for _, n := range ids {
		if r.Context().Err() != nil {
			return
		}
		index := rows[n-1]
		line := output[pos : pos+index.length]
		var identity struct {
			ID       string `json:"capture_id"`
			Sequence uint64 `json:"sequence"`
		}
		if _, err := file.ReadAt(line, index.offset); err != nil || len(line) == 0 || line[len(line)-1] != '\n' || json.Unmarshal(line, &identity) != nil || identity.ID != id || identity.Sequence != n {
			writeAPIError(w, http.StatusConflict, errors.New("indexed event changed or could not be read"))
			return
		}
		pos += len(line)
	}
	if compare {
		boundary := rows[ids[0]-1].length
		v.compareEvents(w, output[:boundary], output[boundary:])
		return
	}
	w.Header().Set("Content-Type", "application/x-ndjson")
	w.Header().Set("Content-Disposition", `attachment; filename="marked-events.jsonl"`)
	w.Header().Set("Content-Length", strconv.Itoa(total))
	_, _ = w.Write(output)
}
