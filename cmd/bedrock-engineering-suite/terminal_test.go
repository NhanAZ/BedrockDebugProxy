package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/NhanAZ/BedrockEngineeringSuite/internal/capture"
)

func TestTerminalHelp(t *testing.T) {
	for _, command := range []string{"run", "login", "accounts", "use", "rename", "logout", "golem", "golem network", "golem mcp", "view", "verify", "inspect", "analyze", "explain", "export", "import", "version", "help"} {
		t.Run(command, func(t *testing.T) {
			path := strings.Fields(command)
			var guide string
			for _, args := range [][]string{append([]string{"help"}, path...), append(path, "-h"), append(path, "--help")} {
				var out, diag bytes.Buffer
				if code := run(args, &out, &diag); code != 0 || diag.Len() != 0 || out.Len() == 0 {
					t.Fatalf("%v returned %d with %d bytes of diagnostics", args, code, diag.Len())
				}
				if guide != "" && guide != out.String() {
					t.Fatalf("inconsistent help for %v", args)
				}
				guide = out.String()
				checkHelpLayout(t, guide)
			}
		})
	}
	var out bytes.Buffer
	printUsage(&out)
	checkHelpLayout(t, out.String())
}

func checkHelpLayout(t *testing.T, text string) {
	t.Helper()
	for _, line := range strings.Split(text, "\n") {
		if len(line) > 80 || strings.ContainsAny(line, "\t\x1b") || strings.HasSuffix(line, " ") {
			t.Fatalf("unexpected help layout %q", line)
		}
	}
}

func TestTerminalActionableUsage(t *testing.T) {
	for _, tc := range []struct{ args, hint, command string }{
		{"run", "--upstream", "run"},
		{"run --connect-timeout private", "duration", "run"},
		{"inspect --packet-id private", "decimal", "inspect"},
		{"inspect --hop -1 folder", "--hop", "inspect"},
		{"inspect --min-bytes 3 --max-bytes 1 folder", "--min-bytes", "inspect"},
		{"inspect --from-sequence 8 --to-sequence 2 folder", "--from-sequence", "inspect"},
		{"inspect --until 1m --since 1m folder", "--since", "inspect"},
		{"golem network --server test --raknet-datagrams", "--capture", "golem network"},
	} {
		var out, diag bytes.Buffer
		code := run(strings.Fields(tc.args), &out, &diag)
		got := diag.String()
		if code != 2 || out.Len() != 0 || !strings.Contains(got, tc.hint) || !strings.Contains(got, "help "+tc.command) || strings.Contains(got, "private") {
			t.Errorf("%s returned %d with %q", tc.args, code, got)
		}
	}
}

func TestTerminalInvalidOptions(t *testing.T) {
	for _, name := range []string{"run", "inspect", "golem network", "golem mcp"} {
		args := append(strings.Fields(name), "--invalid-option")
		var out, diag bytes.Buffer
		if code := run(args, &out, &diag); code != 2 || out.Len() != 0 ||
			!strings.Contains(diag.String(), "help "+name) || !strings.Contains(diag.String(), "invalid-option") || bytes.Count(diag.Bytes(), []byte("\n")) > 4 {
			t.Errorf("%s returned %d with %d bytes of diagnostics", name, code, diag.Len())
		}
	}
}

func TestTerminalVerificationSeparatesSessionAndIntegrity(t *testing.T) {
	root := t.TempDir()
	rec, err := capture.New(root, capture.Options{Limitations: []string{"private limitation"}})
	if err != nil {
		t.Fatal(err)
	}
	if err := rec.Close("failed", nil); err != nil {
		t.Fatal(err)
	}
	var out, diag bytes.Buffer
	if code := run([]string{"verify", root}, &out, &diag); code != 0 || !json.Valid(out.Bytes()) {
		t.Fatalf("verify returned %d, %q %q", code, out.String(), diag.String())
	}
	for _, s := range []string{"Integrity verified", "failed", "incomplete"} {
		if !strings.Contains(diag.String(), s) {
			t.Errorf("missing %q in %q", s, diag.String())
		}
	}
	if strings.Contains(diag.String(), "private limitation") {
		t.Fatal("printed sensitive text")
	}
}

func TestVerificationFailureCannotAnnounceSuccess(t *testing.T) {
	var out bytes.Buffer
	writeVerificationProgress(&out, capture.VerificationProgress{Phase: "complete", Events: 3})
	writeVerificationResult(&out, capture.Verification{Issues: []string{"synthetic issue"}})
	if strings.Contains(out.String(), "verified") || !strings.Contains(out.String(), "Integrity check failed") {
		t.Fatalf("wrong integrity status %q", out.String())
	}
}

func TestTerminalProgressRetainsCounters(t *testing.T) {
	var out bytes.Buffer
	writeVerificationProgress(&out, capture.VerificationProgress{Phase: "events", Events: 10000, Blobs: 80, BlobBytes: 500, LastSequence: 10003})
	for _, value := range []string{"Events 10000", "Blobs 80", "Bytes 500", "Last sequence 10003"} {
		if !strings.Contains(out.String(), value) {
			t.Errorf("missing %q in %q", value, out.String())
		}
	}
}
