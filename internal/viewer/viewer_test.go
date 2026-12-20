package viewer

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/NhanAZ/BedrockEngineeringSuite/internal/capture"
)

func TestDocumentStyleNonce(t *testing.T) {
	handler := (&Viewer{}).Handler("demo")
	var previous string
	for range 2 {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/demo/", nil))
		policy := w.Header().Get("Content-Security-Policy")
		_, after, ok := strings.Cut(policy, "style-src 'self' 'nonce-")
		nonce, _, end := strings.Cut(after, "';")
		if !ok || !end || len(nonce) < 22 || nonce == previous || !strings.Contains(w.Body.String(), `nonce="`+nonce+`"`) {
			t.Fatal("missing, reused or mismatched style nonce")
		}
		if !strings.Contains(policy, "script-src 'self';") || strings.Contains(policy, "unsafe-inline") || w.Header().Get("Cache-Control") != "no-store" || w.Header().Get("Content-Length") != strconv.Itoa(w.Body.Len()) {
			t.Fatal("document headers changed")
		}
		previous = nonce
	}
}

func TestViewerRendersBlobPreviews(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("Node.js is unavailable. The quality gate requires Node.js.")
	}
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	command := exec.CommandContext(ctx, "node", "--test", "web/src/lib/viewer-logic.test.mjs")
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("viewer logic tests failed: %v (context %v)\n%s", err, ctx.Err(), output)
	}
	checkCmd := exec.CommandContext(ctx, "node", "--check", "assets/app.js")
	if output, err := checkCmd.CombinedOutput(); err != nil {
		t.Fatalf("app.js syntax check failed: %v (context %v)\n%s", err, ctx.Err(), output)
	}
}

func TestViewerServesFilteredEventsAndBlobPreview(t *testing.T) {
	root := filepath.Join(t.TempDir(), "capture")
	recorder, err := capture.New(root, capture.Options{CaptureID: "viewer-test", Values: map[string]string{"account_name": "NhanAZ"}})
	if err != nil {
		t.Fatal(err)
	}
	first, err := recorder.Record(context.Background(), capture.Record{
		Event: capture.Event{
			Kind:      "packet.decoded",
			Direction: capture.DirectionServerToClient,
			Channel:   "bridge",
			Packet:    &capture.PacketInfo{ID: 58, Name: "LevelChunk", DecodeStatus: "decoded"},
			Data:      json.RawMessage(`{"dimension":0}`),
		},
		Raw:            []byte{0, 1, 2, 3, 4, 5},
		MediaType:      "application/octet-stream",
		Representation: "packet_payload",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := recorder.Record(context.Background(), capture.Record{Event: capture.Event{
		Kind: "packet.decode_error", Severity: capture.SeverityError, Direction: capture.DirectionClientToServer,
		Packet: &capture.PacketInfo{ID: 9, Name: "Text", DecodeStatus: "decode_error"},
		Error:  &capture.ErrorInfo{Operation: "decode", Message: "synthetic failure"},
	}}); err != nil {
		t.Fatal(err)
	}
	if err := recorder.Close("closed", nil); err != nil {
		t.Fatal(err)
	}

	view, err := Open(root, Options{BlobPreviewBytes: 4})
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(view.Handler("test-token"))
	defer server.Close()

	response := get(t, server.URL+"/test-token/")
	index, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	_ = response.Body.Close()
	if response.StatusCode != http.StatusOK || !strings.Contains(string(index), "Bedrock Engineering Suite") {
		t.Fatalf("index status = %d, body = %s", response.StatusCode, index)
	}
	for _, marker := range []string{`href="./assets/app.css"`, `src="./assets/app.js"`, `href="assets/favicon-32x32.png"`, `href="assets/favicon.ico"`, `href="assets/apple-touch-icon.png"`, `href="assets/site.webmanifest"`, `<meta name="theme-color" content="#09090b"`, `<div id="root"></div>`, "Bedrock Engineering Suite"} {
		if !strings.Contains(string(index), marker) {
			t.Fatalf("index is missing viewer marker %q", marker)
		}
	}
	if strings.Contains(string(index), "http://") || strings.Contains(string(index), "https://") {
		t.Fatalf("index references an external URL: %s", index)
	}

	var session sessionResponse
	decodeURL(t, server.URL+"/test-token/api/session", &session)
	if session.Manifest.CaptureID != "viewer-test" || session.Events != 2 || session.Blobs != 1 {
		t.Fatalf("session = %+v", session)
	}
	if session.Manifest.Options.Values["account_name"] != "NhanAZ" {
		t.Fatalf("account name = %q", session.Manifest.Options.Values["account_name"])
	}

	var events eventsResponse
	decodeURL(t, server.URL+"/test-token/api/events?packet=Text&problems=true", &events)
	if events.Total != 1 || len(events.Rows) != 1 || events.Rows[0].Packet == nil || events.Rows[0].Packet.Name != "Text" {
		t.Fatalf("events = %+v", events)
	}

	var detail eventResponse
	decodeURL(t, server.URL+"/test-token/api/events/"+sequenceText(first.Sequence), &detail)
	if detail.Event.Sequence != first.Sequence || string(detail.Event.Data) != `{"dimension":0}` {
		t.Fatalf("detail event = %+v", detail.Event)
	}
	if string(detail.BlobPreview) != string([]byte{0, 1, 2, 3}) || !detail.Truncated {
		t.Fatalf("blob preview = %v, truncated = %v", detail.BlobPreview, detail.Truncated)
	}
}

func TestViewerRequiresTokenAndClosedVerifiedCapture(t *testing.T) {
	root := filepath.Join(t.TempDir(), "capture")
	recorder, err := capture.New(root, capture.Options{CaptureID: "viewer-boundary"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Open(root, Options{}); err == nil {
		t.Fatal("Open() succeeded for an open capture")
	}
	if err := recorder.Close("closed", nil); err != nil {
		t.Fatal(err)
	}
	view, err := Open(root, Options{})
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(view.Handler("secret"))
	defer server.Close()
	response := get(t, server.URL+"/api/session")
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", response.StatusCode, http.StatusNotFound)
	}
}

func TestViewerServesEmbeddedFontAssets(t *testing.T) {
	server := httptest.NewServer((&Viewer{}).Handler("font-token"))
	defer server.Close()

	response := get(t, server.URL+"/font-token/assets/app.css")
	css, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	_ = response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("CSS status = %d, want %d", response.StatusCode, http.StatusOK)
	}
	for _, expected := range []string{
		"--background:",
		"--foreground:",
		"--primary:",
		"--destructive:",
		"--radius:",
		"Inter Variable",
		"JetBrains Mono Variable",
		"url(./fonts/inter-latin-wght-normal.woff2)",
		"url(./fonts/jetbrains-mono-latin-wght-normal.woff2)",
		".themed-scroll",
	} {
		if !strings.Contains(string(css), expected) {
			t.Fatalf("CSS is missing expected shadcn/font token %q", expected)
		}
	}

	jsResponse := get(t, server.URL+"/font-token/assets/app.js")
	js, err := io.ReadAll(jsResponse.Body)
	if err != nil {
		t.Fatal(err)
	}
	_ = jsResponse.Body.Close()
	if jsResponse.StatusCode != http.StatusOK {
		t.Fatalf("JavaScript asset status = %d, want %d", jsResponse.StatusCode, http.StatusOK)
	}
	for _, marker := range []string{
		"Bedrock Engineering Suite",
		"not_yet_decoded",
		"Verifying capture -",
		"This event has no content-addressed blob.",
		"Blob is empty.",
		"api/session",
		"api/events",
	} {
		if !strings.Contains(string(js), marker) {
			t.Fatalf("JavaScript bundle is missing expected viewer marker %q", marker)
		}
	}

	tests := []struct {
		path        string
		contentType string
		prefix      string
		sha256      string
	}{
		{path: "favicon-16x16.png", contentType: "image/png", prefix: "\x89PNG\r\n\x1a\n", sha256: "221dc39a54736e4858934b808210f8cdec08b2eeb86f73b919705aab48166fcc"},
		{path: "favicon-32x32.png", contentType: "image/png", prefix: "\x89PNG\r\n\x1a\n", sha256: "a665788fd84c8a293a25719101354b411d951bebf7cc958200f245b279ac55ee"},
		{path: "favicon.ico", contentType: "image/x-icon", prefix: "\x00\x00\x01\x00", sha256: "18fa56a2443be147555797ce573e5922cd371183cf81acfe5f40e760335d0763"},
		{path: "original-logo.png", contentType: "image/png", prefix: "\x89PNG\r\n\x1a\n", sha256: "31546288c624301e9cfbcf25a4ff922a1d358247bc78f964482780b318b4e057"},
		{path: "apple-touch-icon.png", contentType: "image/png", prefix: "\x89PNG\r\n\x1a\n", sha256: "f5012c266c3f17118b9bc2aea0a231b667d800c683f422ce30680e8dcac47d56"},
		{path: "android-chrome-192x192.png", contentType: "image/png", prefix: "\x89PNG\r\n\x1a\n", sha256: "60e1934ee8c6ddf03d55d6cf73304ba7b2d61a39c0f768df4a834b9e6c1757db"},
		{path: "android-chrome-512x512.png", contentType: "image/png", prefix: "\x89PNG\r\n\x1a\n", sha256: "21b1cbd71b4a8f46320e80a3f121010e49acdcf74afdfe1001a75ea7498253a0"},
		{path: "android-chrome-512x512-maskable.png", contentType: "image/png", prefix: "\x89PNG\r\n\x1a\n", sha256: "21b1cbd71b4a8f46320e80a3f121010e49acdcf74afdfe1001a75ea7498253a0"},
		{path: "site.webmanifest", contentType: "application/manifest+json", prefix: "{", sha256: ""},
		{path: "FRONTEND_LICENSES.txt", contentType: "text/plain; charset=utf-8", prefix: "Bedrock Engineering Suite embedded web-viewer", sha256: ""},
		{path: "inter-latin-wght-normal.woff2", contentType: "font/woff2", prefix: "wOF2", sha256: "3100e775e8616cd2611beecfa23a4263d7037586789b43f035236a2e6fbd4c62"},
		{path: "inter-vietnamese-wght-normal.woff2", contentType: "font/woff2", prefix: "wOF2", sha256: "5c66f9e07e90c6d4ac4922cc68d60de26c17b1858e677fb5e603fce3952b3ff2"},
		{path: "jetbrains-mono-latin-wght-normal.woff2", contentType: "font/woff2", prefix: "wOF2", sha256: "18be452724bfdc236c074ca94a249a7f41a86752c7d04ab258ce9ed5651f6a7e"},
		{path: "jetbrains-mono-vietnamese-wght-normal.woff2", contentType: "font/woff2", prefix: "wOF2", sha256: "2288795da89dd97e648954b96e22b4501bd85dfc453264460b252f888b582ca2"},
		{path: "OFL-1.1.txt", contentType: "text/plain; charset=utf-8", prefix: "Inter Variable", sha256: ""},
	}
	for _, test := range tests {
		t.Run(test.path, func(t *testing.T) {
			assetPath := "/font-token/assets/" + test.path
			if strings.HasSuffix(test.path, ".woff2") || test.path == "OFL-1.1.txt" {
				assetPath = "/font-token/assets/fonts/" + test.path
			}
			response := get(t, server.URL+assetPath)
			body, err := io.ReadAll(response.Body)
			if err != nil {
				t.Fatal(err)
			}
			_ = response.Body.Close()
			if response.StatusCode != http.StatusOK {
				t.Fatalf("status = %d, want %d", response.StatusCode, http.StatusOK)
			}
			if got := response.Header.Get("Content-Type"); got != test.contentType {
				t.Fatalf("Content-Type = %q, want %q", got, test.contentType)
			}
			if !strings.HasPrefix(string(body), test.prefix) {
				t.Fatalf("asset %s does not have the expected prefix", test.path)
			}
			if test.sha256 != "" {
				digest := sha256.Sum256(body)
				if got := fmt.Sprintf("%x", digest); got != test.sha256 {
					t.Fatalf("SHA-256 = %s, want %s", got, test.sha256)
				}
			}
			if got := response.Header.Get("Content-Security-Policy"); !strings.Contains(got, "font-src 'self'") {
				t.Fatalf("Content-Security-Policy = %q, want a self-only font source", got)
			}
		})
	}
	manifestResponse := get(t, server.URL+"/font-token/assets/site.webmanifest")
	manifest, err := io.ReadAll(manifestResponse.Body)
	if err != nil {
		t.Fatal(err)
	}
	_ = manifestResponse.Body.Close()
	if !strings.Contains(string(manifest), `"name": "Bedrock Engineering Suite"`) || !strings.Contains(string(manifest), `"start_url": "../"`) || !strings.Contains(string(manifest), `"scope": "../"`) || !strings.Contains(string(manifest), `"theme_color": "#09090b"`) || !strings.Contains(string(manifest), `"background_color": "#09090b"`) {
		t.Fatalf("manifest does not target the token-scoped dark viewer root: %s", manifest)
	}
}

func TestLiveViewerIndexesAppendedEventsAndVerifiesOnClose(t *testing.T) {
	root := filepath.Join(t.TempDir(), "capture")
	recorder, err := capture.New(root, capture.Options{CaptureID: "live-viewer"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = recorder.Close("failed", nil) })
	view, err := OpenLive(root, Options{BlobPreviewBytes: 8})
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(view.Handler("live-token"))
	defer server.Close()

	var initial sessionResponse
	decodeURL(t, server.URL+"/live-token/api/session", &initial)
	if initial.Mode != "live" || initial.Verification != "pending" || initial.Events != 0 {
		t.Fatalf("initial session = %+v", initial)
	}

	for i := 1; i <= 3; i++ {
		_, err := recorder.Record(context.Background(), capture.Record{
			Event: capture.Event{
				Kind:      "packet.decoded",
				Direction: capture.DirectionServerToClient,
				Packet:    &capture.PacketInfo{ID: uint32(i), Name: "Packet" + strconv.Itoa(i), DecodeStatus: "decoded"},
			},
			Raw:            []byte{byte(i), byte(i + 1)},
			MediaType:      "application/octet-stream",
			Representation: "packet_payload",
		})
		if err != nil {
			t.Fatal(err)
		}
	}

	var tail eventsResponse
	deadline := time.Now().Add(5 * time.Second)
	for {
		decodeURL(t, server.URL+"/live-token/api/events?tail=true&limit=2", &tail)
		if tail.Total == 3 || time.Now().After(deadline) {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if tail.Total != 3 || tail.Offset != 1 || len(tail.Rows) != 2 || tail.Rows[0].Sequence != 2 || tail.Rows[1].Sequence != 3 {
		t.Fatalf("tail events = %+v", tail)
	}
	var snapshot trafficSnapshot
	decodeURL(t, server.URL+"/live-token/api/traffic?packet=Packet3", &snapshot)
	if snapshot.Matched != 1 || len(snapshot.Series) != 1 || snapshot.Series[0].Bytes != 2 || snapshot.Series[0].Packets[0].First != 3 {
		t.Fatalf("live snapshot = %+v", snapshot)
	}

	var detail eventResponse
	decodeURL(t, server.URL+"/live-token/api/events/3", &detail)
	if detail.Event.Sequence != 3 || string(detail.BlobPreview) != string([]byte{3, 4}) || detail.Truncated {
		t.Fatalf("detail = %+v", detail)
	}

	if err := recorder.Close("closed", nil); err != nil {
		t.Fatal(err)
	}
	var completed sessionResponse
	decodeURL(t, server.URL+"/live-token/api/session", &completed)
	if completed.Mode != "closed" || completed.Verification != "verified" || completed.Events != 3 || completed.Blobs != 3 {
		t.Fatalf("completed session = %+v", completed)
	}
}

func TestLiveViewerPublishesExternalVerificationProgress(t *testing.T) {
	root := filepath.Join(t.TempDir(), "capture")
	recorder, err := capture.New(root, capture.Options{CaptureID: "external-verification"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := recorder.Record(context.Background(), capture.Record{Event: capture.Event{Kind: "packet.decoded"}}); err != nil {
		t.Fatal(err)
	}
	view, err := OpenLive(root, Options{ExternalVerification: true})
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(view.Handler("external-token"))
	defer server.Close()
	view.BeginVerification()
	if err := recorder.Close("closed", nil); err != nil {
		t.Fatal(err)
	}
	view.UpdateVerificationProgress(capture.VerificationProgress{Phase: "events", Events: 1, LastSequence: 1})

	var pending sessionResponse
	decodeURL(t, server.URL+"/external-token/api/session", &pending)
	if pending.Verification != "verifying" || pending.VerificationProgress == nil || pending.VerificationProgress.Events != 1 {
		t.Fatalf("pending session = %+v", pending)
	}

	verification, err := capture.Verify(root)
	if err != nil {
		t.Fatal(err)
	}
	view.CompleteVerification(verification, nil)
	var completed sessionResponse
	decodeURL(t, server.URL+"/external-token/api/session", &completed)
	if completed.Verification != "verified" || completed.VerificationProgress != nil {
		t.Fatalf("completed session = %+v", completed)
	}
}

func TestLiveViewerIndexesFinalEventsBeforeExternalVerificationCompletes(t *testing.T) {
	root := filepath.Join(t.TempDir(), "capture")
	recorder, err := capture.New(root, capture.Options{CaptureID: "final-events"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = recorder.Close("failed", nil) })
	view, err := OpenLive(root, Options{ExternalVerification: true})
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(view.Handler("final-token"))
	defer server.Close()

	for range 2 {
		if _, err := recorder.Record(context.Background(), capture.Record{
			Event: capture.Event{Kind: "packet.raw", Direction: capture.DirectionServerToClient},
			Raw:   []byte("final payload"),
		}); err != nil {
			t.Fatal(err)
		}
	}
	if err := recorder.Close("closed", nil); err != nil {
		t.Fatal(err)
	}
	view.BeginVerification()
	verification, err := capture.Verify(root)
	if err != nil {
		t.Fatal(err)
	}
	// No browser request refreshes the index between recording and completion.
	view.CompleteVerification(verification, nil)

	var completed sessionResponse
	decodeURL(t, server.URL+"/final-token/api/session", &completed)
	if completed.Verification != "verified" || completed.Events != 2 || completed.Blobs != 1 {
		t.Fatalf("completed session = %+v", completed)
	}
	if len(completed.Filters.Kinds) != 1 || completed.Filters.Kinds[0] != "packet.raw" {
		t.Fatalf("completed filters = %+v", completed.Filters)
	}
	var events eventsResponse
	decodeURL(t, server.URL+"/final-token/api/events", &events)
	if events.Total != 2 || len(events.Rows) != 2 || events.Rows[1].Sequence != 2 {
		t.Fatalf("completed events = %+v", events)
	}
	var detail eventResponse
	decodeURL(t, server.URL+"/final-token/api/events/2", &detail)
	if detail.Event.Sequence != 2 || string(detail.BlobPreview) != "final payload" {
		t.Fatalf("final event = %+v", detail)
	}
}

func TestLiveViewerReportsFinalIndexFailure(t *testing.T) {
	root := filepath.Join(t.TempDir(), "capture")
	recorder, err := capture.New(root, capture.Options{CaptureID: "final-index-failure"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = recorder.Close("failed", nil) })
	view, err := OpenLive(root, Options{ExternalVerification: true})
	if err != nil {
		t.Fatal(err)
	}
	if err := recorder.Close("closed", nil); err != nil {
		t.Fatal(err)
	}
	verification, err := capture.Verify(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(root, eventsFileName)); err != nil {
		t.Fatal(err)
	}
	view.CompleteVerification(verification, nil)
	server := httptest.NewServer(view.Handler("failure-token"))
	defer server.Close()

	var completed sessionResponse
	decodeURL(t, server.URL+"/failure-token/api/session", &completed)
	if completed.Verification != "failed" || !strings.Contains(strings.Join(completed.VerificationIssues, "\n"), "index completed capture") {
		t.Fatalf("completed session = %+v", completed)
	}
}

func TestLocalServerUsesLoopbackAndStops(t *testing.T) {
	root := filepath.Join(t.TempDir(), "capture")
	recorder, err := capture.New(root, capture.Options{CaptureID: "local-server"})
	if err != nil {
		t.Fatal(err)
	}
	if err := recorder.Close("closed", nil); err != nil {
		t.Fatal(err)
	}
	view, err := Open(root, Options{})
	if err != nil {
		t.Fatal(err)
	}
	server, err := StartLocal(view)
	if err != nil {
		t.Fatal(err)
	}
	response := get(t, server.URL+"api/session")
	_ = response.Body.Close()
	if response.StatusCode != http.StatusOK || !strings.HasPrefix(server.URL, "http://127.0.0.1:") {
		t.Fatalf("server URL = %q, status = %d", server.URL, response.StatusCode)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.Close(ctx); err != nil {
		t.Fatal(err)
	}
	select {
	case <-server.Done():
	default:
		t.Fatal("server did not stop")
	}
}

func TestLiveViewerIgnoresIncompleteTrailingEvent(t *testing.T) {
	root := filepath.Join(t.TempDir(), "capture")
	recorder, err := capture.New(root, capture.Options{CaptureID: "partial-live-event"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = recorder.Close("failed", nil) })
	if _, err := recorder.Record(context.Background(), capture.Record{Event: capture.Event{Kind: "complete"}}); err != nil {
		t.Fatal(err)
	}
	view, err := OpenLive(root, Options{})
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(view.Handler("partial-token"))
	defer server.Close()

	eventsPath := filepath.Join(root, eventsFileName)
	var originalSize int64
	deadline := time.Now().Add(5 * time.Second)
	for {
		info, statErr := os.Stat(eventsPath)
		if statErr != nil {
			t.Fatal(statErr)
		}
		originalSize = info.Size()
		var session sessionResponse
		decodeURL(t, server.URL+"/partial-token/api/session", &session)
		if session.Events == 1 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("event was not written before deadline: %+v", session)
		}
		time.Sleep(10 * time.Millisecond)
	}
	file, err := os.OpenFile(eventsPath, os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.WriteString(`{"schema":"incomplete"`); err != nil {
		_ = file.Close()
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}

	var session sessionResponse
	decodeURL(t, server.URL+"/partial-token/api/session", &session)
	if session.Events != 1 || session.Verification != "pending" {
		t.Fatalf("session with partial event = %+v", session)
	}
	if err := os.Truncate(eventsPath, originalSize); err != nil {
		t.Fatal(err)
	}
	if err := recorder.Close("closed", nil); err != nil {
		t.Fatal(err)
	}
}

func TestNewAccessToken(t *testing.T) {
	first, err := NewAccessToken()
	if err != nil {
		t.Fatal(err)
	}
	second, err := NewAccessToken()
	if err != nil {
		t.Fatal(err)
	}
	if len(first) != 32 || first == second {
		t.Fatalf("tokens = %q and %q", first, second)
	}
}

func TestOpenBrowserRejectsNonLoopbackURL(t *testing.T) {
	if err := OpenBrowser("https://example.com/capture"); err == nil {
		t.Fatal("OpenBrowser() accepted a non-loopback URL")
	}
}

func TestViewerPaletteTextContrast(t *testing.T) {
	pairs := []struct {
		name, foreground, background string
	}{
		{"dark foreground on background", "#fafafa", "#09090b"},
		{"dark muted on background", "#a1a1aa", "#09090b"},
		{"dark muted on card", "#a1a1aa", "#111113"},
		{"dark sky on background", "#7dd3fc", "#09090b"},
		{"dark emerald on background", "#6ee7b7", "#09090b"},
		{"dark amber on background", "#fcd34d", "#09090b"},
		{"dark red on background", "#fca5a5", "#09090b"},
		{"dark violet on background", "#c4b5fd", "#09090b"},
		{"light foreground on background", "#09090b", "#ffffff"},
		{"light muted on background", "#585862", "#ffffff"},
		{"light muted on secondary", "#585862", "#f4f4f5"},
	}
	for _, pair := range pairs {
		if ratio := contrastRatio(pair.foreground, pair.background); ratio < 4.5 {
			t.Errorf("%s contrast ratio = %.2f, want at least 4.5", pair.name, ratio)
		}
	}
}

func contrastRatio(foreground, background string) float64 {
	parse := func(color string) [3]float64 {
		value, err := strconv.ParseUint(strings.TrimPrefix(color, "#"), 16, 32)
		if err != nil {
			panic(err)
		}
		return [3]float64{float64(value >> 16 & 0xff), float64(value >> 8 & 0xff), float64(value & 0xff)}
	}
	luminance := func(color string) float64 {
		channels := parse(color)
		linear := func(channel float64) float64 {
			channel /= 255
			if channel <= 0.03928 {
				return channel / 12.92
			}
			return math.Pow((channel+0.055)/1.055, 2.4)
		}
		return 0.2126*linear(channels[0]) + 0.7152*linear(channels[1]) + 0.0722*linear(channels[2])
	}
	fg, bg := luminance(foreground), luminance(background)
	if fg < bg {
		fg, bg = bg, fg
	}
	return (fg + 0.05) / (bg + 0.05)
}

func get(t *testing.T, url string) *http.Response {
	t.Helper()
	request, err := http.NewRequestWithContext(context.Background(), http.MethodGet, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	return response
}

func decodeURL(t *testing.T, url string, target any) {
	t.Helper()
	response := get(t, url)
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(response.Body)
		t.Fatalf("status = %d, body = %s", response.StatusCode, body)
	}
	if err := json.NewDecoder(response.Body).Decode(target); err != nil {
		t.Fatal(err)
	}
}

func sequenceText(sequence uint64) string {
	return strconv.FormatUint(sequence, 10)
}
