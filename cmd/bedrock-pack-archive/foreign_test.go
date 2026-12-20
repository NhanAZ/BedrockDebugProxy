package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/NhanAZ/BedrockEngineeringSuite/internal/captureimport"
)

func TestForeignSourceIsNotAnArchiveProducer(t *testing.T) {
	dir := t.TempDir()
	input, root := filepath.Join(dir, "file"), filepath.Join(dir, "import")
	sample := `{"proxypass":1,"start":"2026-01-02T00:00:00Z"}
{"direction":"client_bound","time":"2026-01-02T00:00:01Z","id":9,"name":"Example","bytes":"CQ==","packet":{"kind":"resource_pack.archive"}}`
	if err := os.WriteFile(input, []byte(sample), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := captureimport.Import(t.Context(), "proxypass", input, root); err != nil {
		t.Fatal(err)
	}
	if _, err := importCapture("", root, filepath.Join(dir, "out")); err == nil || !strings.Contains(err.Error(), "supported Bedrock Engineering Suite client") {
		t.Fatal(err)
	}
}
