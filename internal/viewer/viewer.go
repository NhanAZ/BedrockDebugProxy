package viewer

import (
	"bufio"
	"crypto/rand"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/NhanAZ/BedrockEngineeringSuite/internal/analysis"
	"github.com/NhanAZ/BedrockEngineeringSuite/internal/bedrock"
	"github.com/NhanAZ/BedrockEngineeringSuite/internal/capture"
)

const (
	defaultBlobPreviewBytes = 64 << 10
	maxPageSize             = 500
	eventsFileName          = "events.jsonl"
)

//go:embed assets/*
var assets embed.FS

type Options struct {
	BlobPreviewBytes     int64
	ExternalVerification bool
}

type Viewer struct {
	mu                   sync.RWMutex
	root                 string
	resolvedRoot         string
	eventsPath           string
	verification         capture.Verification
	verificationDone     bool
	tailing              bool
	externalVerification bool
	verificationProgress *capture.VerificationProgress
	verificationError    string
	indexedOffset        int64
	rows                 []eventIndex
	bySequence           map[uint64]int
	filters              filterValues
	directions           map[string]struct{}
	kinds                map[string]struct{}
	packets              map[string]struct{}
	channels             map[string]struct{}
	seenBlobs            map[string]struct{}
	blobPreviewBytes     int64
}

type eventIndex struct {
	Row
	connection string
	offset     int64
	length     int
	search     string
}

type Row struct {
	Sequence    uint64              `json:"sequence"`
	Time        string              `json:"time"`
	ElapsedNano int64               `json:"elapsed_nano,string"`
	Hop         int                 `json:"hop,omitempty"`
	Direction   capture.Direction   `json:"direction,omitempty"`
	Kind        string              `json:"kind"`
	Severity    capture.Severity    `json:"severity,omitempty"`
	Channel     string              `json:"channel,omitempty"`
	Stage       string              `json:"stage,omitempty"`
	Packet      *capture.PacketInfo `json:"packet,omitempty"`
	Blob        *blobSummary        `json:"blob,omitempty"`
	Error       *capture.ErrorInfo  `json:"error,omitempty"`
	Problem     bool                `json:"problem"`
	Summary     string              `json:"summary"`
}

type blobSummary struct {
	Size           int64  `json:"size"`
	MediaType      string `json:"media_type,omitempty"`
	Representation string `json:"representation,omitempty"`
}

type filterValues struct {
	Directions []string `json:"directions"`
	Kinds      []string `json:"kinds"`
	Packets    []string `json:"packets"`
	Channels   []string `json:"channels"`
}

type sessionResponse struct {
	Manifest             capture.Manifest              `json:"manifest"`
	Events               uint64                        `json:"events"`
	Blobs                uint64                        `json:"blobs"`
	Filters              filterValues                  `json:"filters"`
	PreviewBytes         int64                         `json:"blob_preview_bytes"`
	Mode                 string                        `json:"mode"`
	Verification         string                        `json:"verification"`
	VerificationIssues   []string                      `json:"verification_issues,omitempty"`
	VerificationProgress *capture.VerificationProgress `json:"verification_progress,omitempty"`
}

type eventsResponse struct {
	Offset int   `json:"offset"`
	Limit  int   `json:"limit"`
	Total  int   `json:"total"`
	Rows   []Row `json:"rows"`
}

type eventResponse struct {
	Fields      *bedrock.WireFields `json:"wire_fields,omitempty"`
	Event       capture.Event       `json:"event"`
	BlobPreview []byte              `json:"blob_preview,omitempty"`
	Truncated   bool                `json:"blob_preview_truncated"`
}

func Open(root string, options Options) (*Viewer, error) {
	verification, err := capture.Verify(root)
	if err != nil {
		return nil, fmt.Errorf("verify capture: %w", err)
	}
	if len(verification.Issues) != 0 {
		return nil, fmt.Errorf("capture verification found %d issue(s): %s", len(verification.Issues), strings.Join(verification.Issues, " | "))
	}
	if verification.Manifest.Status == "open" || verification.Manifest.EndedAt == "" {
		return nil, errors.New("capture is still open")
	}
	viewer, err := newViewer(root, verification.Manifest, options)
	if err != nil {
		return nil, err
	}
	viewer.verification = verification
	viewer.verificationDone = true
	if _, err := viewer.indexAppendedEvents(false); err != nil {
		return nil, err
	}
	return viewer, nil
}

// OpenLive opens a capture that may still be written by a recorder. Only
// newline-terminated events are indexed. Once the manifest closes, the normal
// capture verifier becomes the authority for the final status.
func OpenLive(root string, options Options) (*Viewer, error) {
	manifest, err := capture.ReadManifest(root)
	if err != nil {
		return nil, err
	}
	if manifest.Schema != capture.SchemaVersion {
		return nil, fmt.Errorf("unsupported capture schema %q", manifest.Schema)
	}
	viewer, err := newViewer(root, manifest, options)
	if err != nil {
		return nil, err
	}
	viewer.tailing = true
	if err := viewer.Refresh(); err != nil {
		return nil, err
	}
	return viewer, nil
}

func newViewer(root string, manifest capture.Manifest, options Options) (*Viewer, error) {
	if filepath.ToSlash(filepath.Clean(filepath.FromSlash(manifest.EventsPath))) != eventsFileName {
		return nil, fmt.Errorf("unsupported event stream path %q", manifest.EventsPath)
	}
	root, err := filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("resolve capture directory: %w", err)
	}
	resolvedRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return nil, fmt.Errorf("resolve capture directory links: %w", err)
	}
	eventsPath, err := resolveCaptureFile(root, resolvedRoot, eventsFileName)
	if err != nil {
		return nil, fmt.Errorf("resolve event stream: %w", err)
	}
	previewBytes := options.BlobPreviewBytes
	if previewBytes <= 0 {
		previewBytes = defaultBlobPreviewBytes
	}
	return &Viewer{
		root:                 root,
		resolvedRoot:         resolvedRoot,
		eventsPath:           eventsPath,
		verification:         capture.Verification{Manifest: manifest},
		externalVerification: options.ExternalVerification,
		bySequence:           make(map[uint64]int),
		directions:           make(map[string]struct{}),
		kinds:                make(map[string]struct{}),
		packets:              make(map[string]struct{}),
		channels:             make(map[string]struct{}),
		seenBlobs:            make(map[string]struct{}),
		blobPreviewBytes:     previewBytes,
	}, nil
}

// BeginVerification marks a closed live capture as externally verified. The
// owner can then report progress without an HTTP request blocking on a second
// verification pass.
func (v *Viewer) BeginVerification() {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.externalVerification = true
	v.verificationDone = false
	v.verificationError = ""
	v.verificationProgress = &capture.VerificationProgress{Phase: "starting"}
}

// UpdateVerificationProgress publishes the latest verification counters to
// live viewer clients.
func (v *Viewer) UpdateVerificationProgress(progress capture.VerificationProgress) {
	v.mu.Lock()
	defer v.mu.Unlock()
	progressCopy := progress
	v.verificationProgress = &progressCopy
}

// CompleteVerification publishes the final verification result and lets the
// live viewer serve the completed capture without verifying it again.
func (v *Viewer) CompleteVerification(result capture.Verification, verifyErr error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if result.Manifest.CaptureID != "" {
		v.verification = result
	}
	if _, err := v.indexAppendedEvents(false); err != nil {
		verifyErr = errors.Join(verifyErr, fmt.Errorf("index completed capture: %w", err))
	}
	v.verificationProgress = nil
	v.verificationDone = true
	v.tailing = false
	v.verificationError = ""
	if verifyErr != nil {
		v.verificationError = verifyErr.Error()
		v.verification.Issues = append(v.verification.Issues, verifyErr.Error())
	}
}

func NewAccessToken() (string, error) {
	buffer := make([]byte, 16)
	if _, err := rand.Read(buffer); err != nil {
		return "", fmt.Errorf("create viewer access token: %w", err)
	}
	return hex.EncodeToString(buffer), nil
}

func (v *Viewer) Handler(token string) http.Handler {
	prefix := "/" + token
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		setSecurityHeaders(writer)
		if request.URL.Path == prefix {
			http.Redirect(writer, request, prefix+"/", http.StatusTemporaryRedirect)
			return
		}
		if token == "" || !strings.HasPrefix(request.URL.Path, prefix+"/") {
			http.NotFound(writer, request)
			return
		}
		cloned := request.Clone(request.Context())
		cloned.URL.Path = strings.TrimPrefix(request.URL.Path, prefix)
		v.serveHTTP(writer, cloned)
	})
}

func (v *Viewer) serveHTTP(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet && request.Method != http.MethodHead {
		writer.Header().Set("Allow", "GET, HEAD")
		http.Error(writer, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	switch {
	case request.URL.Path == "/":
		v.serveAsset(writer, request, "assets/index.html", "text/html; charset=utf-8")
	case request.URL.Path == "/assets/app.css":
		v.serveAsset(writer, request, "assets/app.css", "text/css; charset=utf-8")
	case request.URL.Path == "/assets/app.js":
		v.serveAsset(writer, request, "assets/app.js", "text/javascript; charset=utf-8")
	case request.URL.Path == "/assets/FRONTEND_LICENSES.txt":
		v.serveAsset(writer, request, "assets/FRONTEND_LICENSES.txt", "text/plain; charset=utf-8")
	case request.URL.Path == "/assets/favicon-16x16.png":
		v.serveAsset(writer, request, "assets/favicon-16x16.png", "image/png")
	case request.URL.Path == "/assets/favicon-32x32.png":
		v.serveAsset(writer, request, "assets/favicon-32x32.png", "image/png")
	case request.URL.Path == "/assets/favicon.ico":
		v.serveAsset(writer, request, "assets/favicon.ico", "image/x-icon")
	case request.URL.Path == "/assets/original-logo.png":
		v.serveAsset(writer, request, "assets/original-logo.png", "image/png")
	case request.URL.Path == "/assets/apple-touch-icon.png":
		v.serveAsset(writer, request, "assets/apple-touch-icon.png", "image/png")
	case request.URL.Path == "/assets/android-chrome-192x192.png":
		v.serveAsset(writer, request, "assets/android-chrome-192x192.png", "image/png")
	case request.URL.Path == "/assets/android-chrome-512x512.png":
		v.serveAsset(writer, request, "assets/android-chrome-512x512.png", "image/png")
	case request.URL.Path == "/assets/android-chrome-512x512-maskable.png":
		v.serveAsset(writer, request, "assets/android-chrome-512x512-maskable.png", "image/png")
	case request.URL.Path == "/assets/site.webmanifest":
		v.serveAsset(writer, request, "assets/site.webmanifest", "application/manifest+json")
	case request.URL.Path == "/assets/fonts/inter-latin-wght-normal.woff2":
		v.serveAsset(writer, request, "assets/fonts/inter-latin-wght-normal.woff2", "font/woff2")
	case request.URL.Path == "/assets/fonts/inter-vietnamese-wght-normal.woff2":
		v.serveAsset(writer, request, "assets/fonts/inter-vietnamese-wght-normal.woff2", "font/woff2")
	case request.URL.Path == "/assets/fonts/jetbrains-mono-latin-wght-normal.woff2":
		v.serveAsset(writer, request, "assets/fonts/jetbrains-mono-latin-wght-normal.woff2", "font/woff2")
	case request.URL.Path == "/assets/fonts/jetbrains-mono-vietnamese-wght-normal.woff2":
		v.serveAsset(writer, request, "assets/fonts/jetbrains-mono-vietnamese-wght-normal.woff2", "font/woff2")
	case request.URL.Path == "/assets/fonts/OFL-1.1.txt":
		v.serveAsset(writer, request, "assets/fonts/OFL-1.1.txt", "text/plain; charset=utf-8")
	case request.URL.Path == "/api/session":
		v.serveSession(writer)
	case request.URL.Path == "/api/events":
		v.serveEvents(writer, request)
	case request.URL.Path == "/api/traffic":
		v.serveTraffic(writer, request)
	case request.URL.Path == "/api/validate-filter":
		message := ""
		if _, err := parseEventFilter(request); err != nil {
			message = err.Error()
		}
		writeJSON(writer, http.StatusOK, map[string]string{"error": message})
	case request.URL.Path == "/api/marked" || request.URL.Path == "/api/compare":
		v.serveMarked(writer, request)
	case strings.HasPrefix(request.URL.Path, "/api/events/"):
		v.serveEvent(writer, request)
	default:
		http.NotFound(writer, request)
	}
}

func (v *Viewer) serveAsset(writer http.ResponseWriter, request *http.Request, name, contentType string) {
	data, err := assets.ReadFile(name)
	if err != nil {
		http.Error(writer, "viewer asset unavailable", http.StatusInternalServerError)
		return
	}
	if name == "assets/index.html" {
		// Radix Select and the scroll lock create style elements at runtime.
		// Authorize only those carrying this document's nonce.
		nonce := rand.Text()
		policy := writer.Header().Get("Content-Security-Policy")
		writer.Header().Set("Content-Security-Policy", strings.Replace(policy, "style-src 'self'", "style-src 'self' 'nonce-"+nonce+"'", 1))
		data = []byte(strings.Replace(string(data), `<link rel="stylesheet"`, `<link rel="stylesheet" nonce="`+nonce+`"`, 1))
	}
	writer.Header().Set("Content-Type", contentType)
	writer.Header().Set("Cache-Control", "no-store")
	writer.Header().Set("Content-Length", strconv.Itoa(len(data)))
	if request.Method == http.MethodHead {
		return
	}
	_, _ = writer.Write(data)
}

func (v *Viewer) serveSession(writer http.ResponseWriter) {
	if err := v.Refresh(); err != nil {
		writeAPIError(writer, http.StatusInternalServerError, err)
		return
	}
	v.mu.RLock()
	defer v.mu.RUnlock()
	mode := "closed"
	if v.verification.Manifest.Status == "open" {
		mode = "live"
	}
	verification := "pending"
	if v.verificationProgress != nil {
		verification = "verifying"
	}
	if v.verificationDone {
		verification = "verified"
		if len(v.verification.Issues) != 0 || v.verificationError != "" {
			verification = "failed"
		}
	}
	writeJSON(writer, http.StatusOK, sessionResponse{
		Manifest:             v.verification.Manifest,
		Events:               uint64(len(v.rows)),
		Blobs:                uint64(len(v.seenBlobs)),
		Filters:              v.filters,
		PreviewBytes:         v.blobPreviewBytes,
		Mode:                 mode,
		Verification:         verification,
		VerificationIssues:   v.verification.Issues,
		VerificationProgress: v.verificationProgress,
	})
}

type eventFilter struct {
	display                                 *analysis.DisplayFilter
	sequences, excludedIDs                  *analysis.NumberSet
	excludedConnection                      string
	query, direction, kind, packet, channel string
	stage, status, connection               string
	packetID, from, to                      *uint64
	minBytes, maxBytes, hop                 *int64
	problems                                bool
}

func parseEventFilter(r *http.Request) (eventFilter, error) {
	q := r.URL.Query()
	f := eventFilter{
		excludedConnection: q.Get("exclude_connection"),
		query:              strings.ToLower(strings.TrimSpace(q.Get("q"))),
		direction:          q.Get("direction"),
		kind:               q.Get("kind"),
		packet:             q.Get("packet"),
		channel:            q.Get("channel"),
		stage:              q.Get("stage"),
		connection:         q.Get("connection"),
		status:             q.Get("decode_status"),
		problems:           q.Get("problems") == "true",
	}
	if values, ok := q["display_filter"]; ok {
		if len(values) != 1 {
			return eventFilter{}, errors.New("provide one display filter")
		}
		display, err := analysis.ParseDisplayFilter(values[0])
		if err != nil {
			return eventFilter{}, fmt.Errorf("invalid display filter: %w", err)
		}
		f.display = display
	}
	for _, field := range []struct {
		name string
		set  **analysis.NumberSet
	}{{"sequences", &f.sequences}, {"exclude_ids", &f.excludedIDs}} {
		if values, ok := q[field.name]; ok {
			if len(values) != 1 {
				return eventFilter{}, fmt.Errorf("provide one %s list", field.name)
			}
			set, err := analysis.ParseNumbers(values[0], field.name == "exclude_ids")
			if err != nil {
				return eventFilter{}, fmt.Errorf("invalid %s: %w", field.name, err)
			}
			*field.set = set
		}
	}
	for _, field := range []struct {
		name    string
		bits    int
		minimum uint64
		dst     **uint64
	}{
		{"packet_id", 32, 0, &f.packetID},
		{"from_sequence", 64, 1, &f.from},
		{"to_sequence", 64, 1, &f.to},
	} {
		value := q.Get(field.name)
		if value == "" {
			continue
		}
		base := 10
		if field.name == "packet_id" && strings.HasPrefix(value, "0x") {
			base, value = 16, value[2:]
		}
		n, err := strconv.ParseUint(value, base, field.bits)
		if err != nil || n < field.minimum {
			return eventFilter{}, fmt.Errorf("invalid %s", field.name)
		}
		*field.dst = &n
	}
	for _, field := range []struct {
		name    string
		minimum int64
		dst     **int64
	}{
		{"min_bytes", 0, &f.minBytes},
		{"max_bytes", 0, &f.maxBytes},
		{"hop", 1, &f.hop},
	} {
		value := q.Get(field.name)
		if value == "" {
			continue
		}
		n, err := strconv.ParseInt(value, 10, 64)
		if err != nil || value[0] < '0' || value[0] > '9' || n < field.minimum {
			return eventFilter{}, fmt.Errorf("invalid %s", field.name)
		}
		*field.dst = &n
	}
	if f.from != nil && f.to != nil && *f.from > *f.to {
		return eventFilter{}, errors.New("from_sequence exceeds to_sequence")
	}
	if f.minBytes != nil && f.maxBytes != nil && *f.minBytes > *f.maxBytes {
		return eventFilter{}, errors.New("min_bytes exceeds max_bytes")
	}
	return f, nil
}

func (f *eventFilter) matches(row *eventIndex) bool {
	if f.display != nil {
		e := capture.Event{
			Sequence: row.Sequence, Packet: row.Packet, Direction: row.Direction,
			Hop: row.Hop, Kind: row.Kind, Severity: row.Severity, Stage: row.Stage,
			ConnectionID: row.connection, Channel: row.Channel,
		}
		if row.Blob != nil {
			e.Blob = &capture.BlobRef{Size: row.Blob.Size}
		}
		if !f.display.Matches(&e) {
			return false
		}
	}
	if f.sequences != nil && !f.sequences.Has(row.Sequence) ||
		f.excludedConnection != "" && row.connection == f.excludedConnection ||
		row.Packet != nil && f.excludedIDs.Has(uint64(row.Packet.ID)) {
		return false
	}
	if f.from != nil && row.Sequence < *f.from || f.to != nil && row.Sequence > *f.to ||
		f.hop != nil && int64(row.Hop) != *f.hop || f.stage != "" && row.Stage != f.stage ||
		f.connection != "" && row.connection != f.connection {
		return false
	}
	if f.packetID != nil || f.status != "" || f.packet != "" {
		p := row.Packet
		if p == nil || f.packetID != nil && uint64(p.ID) != *f.packetID ||
			f.status != "" && p.DecodeStatus != f.status || f.packet != "" && p.Name != f.packet {
			return false
		}
	}
	if f.minBytes != nil || f.maxBytes != nil {
		if row.Blob == nil || f.minBytes != nil && row.Blob.Size < *f.minBytes ||
			f.maxBytes != nil && row.Blob.Size > *f.maxBytes {
			return false
		}
	}
	return (f.direction == "" || string(row.Direction) == f.direction) &&
		(f.kind == "" || row.Kind == f.kind) && (f.channel == "" || row.Channel == f.channel) &&
		(!f.problems || row.Problem) && (f.query == "" || strings.Contains(row.search, f.query))
}

func (v *Viewer) serveEvents(writer http.ResponseWriter, request *http.Request) {
	if err := v.Refresh(); err != nil {
		writeAPIError(writer, http.StatusInternalServerError, err)
		return
	}
	v.mu.RLock()
	rows := v.rows
	v.mu.RUnlock()
	offset, err := queryInteger(request, "offset", 0, 0, len(rows))
	if err != nil {
		writeAPIError(writer, http.StatusBadRequest, err)
		return
	}
	limit, err := queryInteger(request, "limit", 100, 1, maxPageSize)
	if err != nil {
		writeAPIError(writer, http.StatusBadRequest, err)
		return
	}
	filter, err := parseEventFilter(request)
	if err != nil {
		writeAPIError(writer, http.StatusBadRequest, err)
		return
	}
	tail := request.URL.Query().Get("tail") == "true"

	matched := make([]Row, 0, limit)
	total := 0
	if filter == (eventFilter{}) {
		total = len(rows)
		if tail {
			offset = max(0, total-limit)
		}
		for i := offset; i < total && len(matched) < limit; i++ {
			matched = append(matched, rows[i].Row)
		}
	} else {
		// Scan backwards for the tail. Copy at most one page, then restore
		// ascending sequence order once after counting all matches.
		for i := range rows {
			if i%4096 == 0 && request.Context().Err() != nil {
				return
			}
			j := i
			if tail {
				j = len(rows) - 1 - i
			}
			row := &rows[j]
			if !filter.matches(row) {
				continue
			}
			if (tail || total >= offset) && len(matched) < limit {
				matched = append(matched, row.Row)
			}
			total++
		}
		if tail {
			offset = total - len(matched)
			slices.Reverse(matched)
		}
	}
	writeJSON(writer, http.StatusOK, eventsResponse{Offset: offset, Limit: limit, Total: total, Rows: matched})
}

func (v *Viewer) serveEvent(writer http.ResponseWriter, request *http.Request) {
	if err := v.Refresh(); err != nil {
		writeAPIError(writer, http.StatusInternalServerError, err)
		return
	}
	text := strings.TrimPrefix(request.URL.Path, "/api/events/")
	if text == "" || strings.Contains(text, "/") {
		writeAPIError(writer, http.StatusNotFound, errors.New("event not found"))
		return
	}
	sequence, err := strconv.ParseUint(text, 10, 64)
	if err != nil {
		writeAPIError(writer, http.StatusBadRequest, errors.New("invalid event sequence"))
		return
	}
	v.mu.RLock()
	position, ok := v.bySequence[sequence]
	if !ok {
		v.mu.RUnlock()
		writeAPIError(writer, http.StatusNotFound, errors.New("event not found"))
		return
	}
	index := v.rows[position]
	v.mu.RUnlock()
	event, err := v.readEvent(index)
	if err != nil {
		writeAPIError(writer, http.StatusInternalServerError, err)
		return
	}
	response := eventResponse{Event: event}
	if event.Blob != nil {
		response.BlobPreview, response.Truncated, err = v.readBlobPreview(*event.Blob)
		if err != nil {
			writeAPIError(writer, http.StatusInternalServerError, err)
			return
		}
	}
	if event.Kind == "packet.raw" || event.Kind == "transport.datagram" {
		v.mu.RLock()
		manifest := v.verification.Manifest
		v.mu.RUnlock()
		fields := bedrock.TraceFields(manifest, event, response.BlobPreview)
		response.Fields = &fields
	}
	writeJSON(writer, http.StatusOK, response)
}

// Refresh indexes complete events appended since the previous request. It does
// not read from the proxy packet path and never mutates the canonical capture.
func (v *Viewer) Refresh() error {
	v.mu.Lock()
	defer v.mu.Unlock()
	if !v.tailing {
		return nil
	}
	if _, err := v.indexAppendedEvents(true); err != nil {
		return err
	}
	manifest, err := capture.ReadManifest(v.root)
	if err != nil {
		return err
	}
	if manifest.CaptureID != v.verification.Manifest.CaptureID {
		return fmt.Errorf("capture ID changed from %q to %q", v.verification.Manifest.CaptureID, manifest.CaptureID)
	}
	v.verification.Manifest = manifest
	if manifest.Status == "open" || manifest.EndedAt == "" {
		return nil
	}
	if v.externalVerification && !v.verificationDone {
		return nil
	}
	if _, err := v.indexAppendedEvents(false); err != nil {
		return err
	}
	verification, err := capture.Verify(v.root)
	if err != nil {
		return fmt.Errorf("verify completed capture: %w", err)
	}
	v.verification = verification
	v.verificationDone = true
	v.tailing = false
	return nil
}

// indexAppendedEvents requires exclusive ownership of the viewer state.
func (v *Viewer) indexAppendedEvents(allowPartial bool) (bool, error) {
	file, err := os.Open(v.eventsPath)
	if err != nil {
		return false, fmt.Errorf("open event stream: %w", err)
	}
	defer func() { _ = file.Close() }()

	info, err := file.Stat()
	if err != nil {
		return false, fmt.Errorf("inspect event stream: %w", err)
	}
	if info.Size() < v.indexedOffset {
		return false, fmt.Errorf("event stream shrank from %d to %d bytes", v.indexedOffset, info.Size())
	}
	if _, err := file.Seek(v.indexedOffset, io.SeekStart); err != nil {
		return false, fmt.Errorf("seek event stream: %w", err)
	}
	reader := bufio.NewReaderSize(file, 256*1024)
	lineNumber := len(v.rows) + 1
	changed := false
	for {
		line, readErr := reader.ReadBytes('\n')
		if len(line) != 0 {
			if line[len(line)-1] != '\n' {
				if allowPartial && errors.Is(readErr, io.EOF) {
					if changed {
						v.refreshFilters()
					}
					return true, nil
				}
				return false, fmt.Errorf("event line %d is not newline terminated", lineNumber)
			}
			var event capture.Event
			if err := json.Unmarshal(line, &event); err != nil {
				return false, fmt.Errorf("decode event line %d: %w", lineNumber, err)
			}
			if event.Schema != capture.SchemaVersion {
				return false, fmt.Errorf("event %d has unsupported schema %q", event.Sequence, event.Schema)
			}
			if event.CaptureID != v.verification.Manifest.CaptureID {
				return false, fmt.Errorf("event %d has capture ID %q", event.Sequence, event.CaptureID)
			}
			if event.Sequence != uint64(len(v.rows)+1) {
				return false, fmt.Errorf("event sequence jumps from %d to %d", len(v.rows), event.Sequence)
			}
			row := makeRow(event)
			row.offset = v.indexedOffset
			row.length = len(line)
			v.bySequence[event.Sequence] = len(v.rows)
			v.rows = append(v.rows, row)
			addValue(v.directions, string(event.Direction))
			addValue(v.kinds, event.Kind)
			addValue(v.channels, event.Channel)
			if event.Packet != nil {
				addValue(v.packets, event.Packet.Name)
			}
			if event.Blob != nil && event.Blob.SHA256 != "" {
				v.seenBlobs[event.Blob.SHA256] = struct{}{}
			}
			v.indexedOffset += int64(len(line))
			lineNumber++
			changed = true
		}
		if errors.Is(readErr, io.EOF) {
			break
		}
		if readErr != nil {
			return false, fmt.Errorf("read event line %d: %w", lineNumber, readErr)
		}
	}
	if changed {
		v.refreshFilters()
	}
	return false, nil
}

func (v *Viewer) refreshFilters() {
	v.filters = filterValues{
		Directions: sortedValues(v.directions),
		Kinds:      sortedValues(v.kinds),
		Packets:    sortedValues(v.packets),
		Channels:   sortedValues(v.channels),
	}
}

func (v *Viewer) readEvent(index eventIndex) (capture.Event, error) {
	file, err := os.Open(v.eventsPath)
	if err != nil {
		return capture.Event{}, fmt.Errorf("open event stream: %w", err)
	}
	defer func() { _ = file.Close() }()
	if _, err := file.Seek(index.offset, io.SeekStart); err != nil {
		return capture.Event{}, fmt.Errorf("seek to event %d: %w", index.Sequence, err)
	}
	line := make([]byte, index.length)
	if _, err := io.ReadFull(file, line); err != nil {
		return capture.Event{}, fmt.Errorf("read event %d: %w", index.Sequence, err)
	}
	var event capture.Event
	if err := json.Unmarshal(line, &event); err != nil {
		return capture.Event{}, fmt.Errorf("decode event %d: %w", index.Sequence, err)
	}
	return event, nil
}

func (v *Viewer) readBlobPreview(ref capture.BlobRef) ([]byte, bool, error) {
	path, err := resolveCaptureFile(v.root, v.resolvedRoot, ref.Path)
	if err != nil {
		return nil, false, fmt.Errorf("resolve blob for preview: %w", err)
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, false, fmt.Errorf("open blob for preview: %w", err)
	}
	defer func() { _ = file.Close() }()
	data, err := io.ReadAll(io.LimitReader(file, v.blobPreviewBytes))
	if err != nil {
		return nil, false, fmt.Errorf("read blob preview: %w", err)
	}
	return data, ref.Size > int64(len(data)), nil
}

func makeRow(event capture.Event) eventIndex {
	row := Row{
		Sequence:    event.Sequence,
		Time:        event.Time,
		ElapsedNano: event.ElapsedNano,
		Hop:         event.Hop,
		Direction:   event.Direction,
		Kind:        event.Kind,
		Severity:    event.Severity,
		Channel:     event.Channel,
		Stage:       event.Stage,
		Error:       event.Error,
	}
	if event.Packet != nil {
		packet := *event.Packet
		row.Packet = &packet
		status := strings.ToLower(packet.DecodeStatus)
		row.Problem = status != "" && status != "decoded"
	}
	if event.Blob != nil {
		row.Blob = &blobSummary{Size: event.Blob.Size, MediaType: event.Blob.MediaType, Representation: event.Blob.Representation}
	}
	if event.Error != nil || event.Severity == capture.SeverityError {
		row.Problem = true
	}
	row.Summary = eventSummary(event)
	searchParts := []string{strconv.FormatUint(event.Sequence, 10), event.Time, string(event.Direction), event.Kind, string(event.Severity), event.Channel, event.Stage, row.Summary}
	if event.Packet != nil {
		searchParts = append(searchParts, event.Packet.Name, event.Packet.GoType, event.Packet.DecodeStatus, strconv.FormatUint(uint64(event.Packet.ID), 10))
	}
	if event.Error != nil {
		searchParts = append(searchParts, event.Error.Operation, event.Error.Message, event.Error.Type)
	}
	return eventIndex{Row: row, connection: event.ConnectionID, search: strings.ToLower(strings.Join(searchParts, " "))}
}

func eventSummary(event capture.Event) string {
	if event.Packet != nil {
		name := event.Packet.Name
		if name == "" {
			name = fmt.Sprintf("packet %d", event.Packet.ID)
		}
		if event.Packet.DecodeStatus != "" {
			return name + " - " + event.Packet.DecodeStatus
		}
		return name
	}
	if event.Error != nil {
		return event.Error.Message
	}
	if event.Blob != nil && event.Blob.Representation != "" {
		return event.Blob.Representation
	}
	return event.Kind
}

func resolveCaptureFile(root, resolvedRoot, relative string) (string, error) {
	clean := filepath.Clean(filepath.FromSlash(relative))
	if filepath.IsAbs(clean) || clean == "." || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("unsafe relative path %q", relative)
	}
	resolved, err := filepath.EvalSymlinks(filepath.Join(root, clean))
	if err != nil {
		return "", err
	}
	within, err := filepath.Rel(resolvedRoot, resolved)
	if err != nil {
		return "", err
	}
	if within == ".." || strings.HasPrefix(within, ".."+string(filepath.Separator)) {
		return "", errors.New("path resolves outside the capture directory")
	}
	return resolved, nil
}

func queryInteger(request *http.Request, name string, fallback, minimum, maximum int) (int, error) {
	text := request.URL.Query().Get(name)
	if text == "" {
		return fallback, nil
	}
	value, err := strconv.Atoi(text)
	if err != nil || value < minimum || value > maximum {
		return 0, fmt.Errorf("%s must be between %d and %d", name, minimum, maximum)
	}
	return value, nil
}

func addValue(values map[string]struct{}, value string) {
	if value != "" {
		values[value] = struct{}{}
	}
}

func sortedValues(values map[string]struct{}) []string {
	result := make([]string, 0, len(values))
	for value := range values {
		result = append(result, value)
	}
	sort.Strings(result)
	return result
}

func setSecurityHeaders(writer http.ResponseWriter) {
	writer.Header().Set("Cache-Control", "no-store")
	writer.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self'; font-src 'self'; img-src 'self' data:; connect-src 'self'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'")
	writer.Header().Set("Cross-Origin-Resource-Policy", "same-origin")
	writer.Header().Set("Referrer-Policy", "no-referrer")
	writer.Header().Set("X-Content-Type-Options", "nosniff")
	writer.Header().Set("X-Frame-Options", "DENY")
}

func writeAPIError(writer http.ResponseWriter, status int, err error) {
	writeJSON(writer, status, struct {
		Error string `json:"error"`
	}{Error: err.Error()})
}

func writeJSON(writer http.ResponseWriter, status int, value any) {
	writer.Header().Set("Content-Type", "application/json; charset=utf-8")
	writer.WriteHeader(status)
	_ = json.NewEncoder(writer).Encode(value)
}
