package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/NhanAZ/BedrockEngineeringSuite/internal/capture"
	"github.com/NhanAZ/BedrockEngineeringSuite/internal/viewer"
)

const proxySample = `{"proxypass":1,"player":"PRIVATE","minecraftVersion":"example","protocolVersion":123,"start":"2026-01-02T00:00:00Z"}
{"direction":"client_bound","time":"2026-01-02T00:00:01.123456789Z","id":9,"name":"TextPacket","bytes":"CWFidA==","blocked":true,"observation":{"stage":"RECEIVED","sender":0,"target":0,"correlation":12},"packet":{"x":9007199254740993}}
{"direction":"client_bound","time":"2026-01-02T00:00:02Z","id":9,"name":"TextPacket","bytes":"CWFidA==","observation":{"stage":"ENCODED","sender":0,"target":0,"correlation":12,"rawForward":true}}
{"direction":"server_bound","time":"2026-01-02T00:00:02Z","id":10,"name":"Other","bytes":"CQ=="}
{"direction":"server_bound","time":"2026-01-02T00:00:02Z","id":10,"name":"Other"}`

func TestImportHelp(t *testing.T) {
	for _, args := range [][]string{{"help"}, {"help", "import"}, {"import", "--help"}, {"import"}, {"import", "other", "src", "dst"}} {
		var out bytes.Buffer
		code := run(args, &out, &out)
		want := 0
		if args[0] == "import" && (len(args) != 2 || args[1] != "--help") {
			want = 2
		}
		if code != want || !strings.Contains(out.String(), "import (proxypass|pcap2) INPUT NEW_DIRECTORY") {
			t.Fatalf("%v %d %s", args, code, &out)
		}
	}
}

func TestImportProxyPass(t *testing.T) {
	dir := t.TempDir()
	input, root := filepath.Join(dir, "file"), filepath.Join(dir, "capture")
	if err := os.WriteFile(input, []byte(proxySample), 0600); err != nil {
		t.Fatal(err)
	}
	var out, diag bytes.Buffer
	if code := run([]string{"import", "proxypass", input, root}, &out, &diag); code != 0 || bytes.Contains(out.Bytes(), []byte("PRIVATE")) || !strings.Contains(out.String(), `"header_errors": 2`) {
		t.Fatalf("%d %s %s", code, &out, &diag)
	}
	if b := inspectOutput(t, root, 0, "--format", "raw", "--sequence", "1"); string(b) != proxySample {
		t.Fatal("source differs")
	}
	if b := inspectOutput(t, root, 0, "--format", "raw", "--sequence", "2", "--field", "/packet/x=9007199254740993", "--field", "/blocked=true"); string(b) != "abt" {
		t.Fatalf("%q", b)
	}
	paired := inspectOutput(t, root, 0, "--field", "/observation/correlation=12")
	if bytes.Count(paired, []byte("\n")) != 2 || !bytes.Contains(paired, []byte("rawForward")) {
		t.Fatal(string(paired))
	}
	var first capture.Event
	if err := json.Unmarshal(inspectOutput(t, root, 0, "--stage", "RECEIVED"), &first); err != nil || first.Direction != capture.DirectionServerToClient || first.ElapsedNano != 1123456789 || first.Channel != "proxypass.received" || first.Blob.Size != 3 {
		t.Fatal(first, err)
	}
	if b := inspectOutput(t, root, 0, "--sequence", "4", "--format", "raw"); !bytes.Equal(b, []byte{9}) {
		t.Fatal(b)
	}
	inspectOutput(t, root, 1, "--sequence", "5", "--format", "raw")
	v, err := viewer.Open(root, viewer.Options{})
	if err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	v.Handler("test").ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/test/api/traffic?stage=RECEIVED&packet_id=9", nil))
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"observations":1`) {
		t.Fatal(w.Body)
	}
	for _, cmd := range []string{"verify", "analyze", "explain"} {
		out.Reset()
		if code := run([]string{cmd, root}, &out, &diag); code != 0 || bytes.Contains(out.Bytes(), []byte("PRIVATE")) {
			t.Fatal(cmd, code, &diag)
		}
	}
	out.Reset()
	diag.Reset()
	if code := run([]string{"export", root, filepath.Join(dir, "saved.bdpcap")}, &out, &diag); code != 0 || !strings.Contains(out.String(), "contains_imported_source") || !strings.Contains(diag.String(), "entire imported file") {
		t.Fatal(code, &diag, &out)
	}
}

func TestProxyPassInvalidInput(t *testing.T) {
	for _, bad := range []string{proxySample + "\n{", strings.Replace(proxySample, `"proxypass":1`, `"proxypass":2`, 1), strings.Replace(proxySample, "CWFidA==", "...", 1), strings.Replace(proxySample, "client_bound", "unknown", 1), strings.Replace(proxySample, "ENCODED", "unknown", 1)} {
		dir := t.TempDir()
		input, root := filepath.Join(dir, "file"), filepath.Join(dir, "capture")
		if err := os.WriteFile(input, []byte(bad), 0600); err != nil {
			t.Fatal(err)
		}
		var out bytes.Buffer
		if code := run([]string{"import", "proxypass", input, root}, &out, &out); code != 1 || strings.Contains(out.String(), "PRIVATE") {
			t.Fatal(code, &out)
		}
		if _, err := os.Stat(root); !os.IsNotExist(err) {
			t.Fatal(err)
		}
	}
}
