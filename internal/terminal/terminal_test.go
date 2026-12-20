package terminal

import (
	"bytes"
	"errors"
	"flag"
	"strings"
	"testing"
)

func TestPlainAndNarrowHelp(t *testing.T) {
	for _, width := range []int{36, 48, 60, 80, 104} {
		var out bytes.Buffer
		c := New(&out)
		c.width = width
		c.Usage("bedrock-engineering-suite inspect [filters] CAPTURE_DIRECTORY")
		c.Row("golem network", "Connect a Bedrock client and run JSON Lines scenarios")
		fs := flag.NewFlagSet("test", flag.ContinueOnError)
		fs.String("capture-root", "captures", "parent for generated sessions")
		fs.Bool("sync-each-event", false, "sync new blobs and events")
		c.Options(fs, Group{Title: "Recording", Flags: "capture-root"})
		s := out.String()
		if strings.ContainsAny(s, "\x1b\t") || strings.Count(s, "--capture-root") != 1 || !strings.Contains(s, "--sync-each-event") || !strings.Contains(strings.Join(strings.Fields(s), " "), "default captures") {
			t.Errorf("incorrect option rendering %q", s)
		}
		for _, line := range strings.Split(s, "\n") {
			if len(line) > width || strings.HasSuffix(line, " ") {
				t.Errorf("layout at %d columns: %q", width, line)
			}
		}
	}
}

func TestConsoleSanitizesDynamicText(t *testing.T) {
	var out bytes.Buffer
	value := "Đá 水\x1b[2J\r\nFORGED\u202e\u009b"
	Log(&out, "WARN", "%s", value)
	if s := out.String(); strings.Count(s, "\n") != 1 || strings.ContainsAny(s, "\x1b\r\u202e\u009b") || !strings.Contains(s, `Đá 水\x1b[2J\r\nFORGED`) {
		t.Fatalf("unsafe output %q", s)
	}
}

func TestTerminalAndRedirectedExplanation(t *testing.T) {
	var out bytes.Buffer
	c := New(&out)
	md := "# Report\n\n## Errors\n- example\x1b[2J\n"
	if c.Interactive() || c.Color() || c.Explanation(md) != md {
		t.Fatal("redirected report changed")
	}
	c.interactive = true
	c.color = true
	got := c.Explanation(md)
	if strings.Contains(got, "\x1b[2J") || !strings.Contains(got, "Report"+Reset) || !strings.Contains(got, "Errors"+Reset) {
		t.Fatalf("terminal report %q", got)
	}
	c.color = false
	c.width = 40
	c.Timed("[10:00:00.000] INFO", "Waiting for the client to connect", 20)
	if !strings.Contains(out.String(), "\n  Waiting") {
		t.Fatalf("compact layout %q", out.String())
	}
}

func TestCompactRecords(t *testing.T) {
	for _, color := range []bool{false, true} {
		var out bytes.Buffer
		c := Console{out: &out, width: 40, interactive: true, color: color}
		c.log("SESSION", "Status closed  |  Capture incomplete  |  Limitations 5")
		c.Timed("[10:00:00.000] INFO", "50 packets | MovePlayer x47 | Text x3", 20)
		if err := c.Event("#123", []string{"2s", "", "packet.raw", "MovePlayer"}, []string{"hop=1", "connection=Local client", "bytes=8"}); err != nil {
			t.Fatal(err)
		}
		plain := strings.NewReplacer(Cyan, "", Reset, "").Replace(out.String())
		for _, want := range []string{"SESSION   Status closed", "\n          Capture incomplete", "MovePlayer x47", "#123  |  2s  |  packet.raw", "connection=Local client", "bytes=8"} {
			if !strings.Contains(plain, want) {
				t.Errorf("missing %q in %q", want, plain)
			}
		}
		for line := range strings.Lines(plain) {
			s := strings.TrimSuffix(line, "\n")
			if len(s) > c.width || strings.HasSuffix(s, "|") || strings.HasPrefix(strings.TrimSpace(s), "|") {
				t.Errorf("broken record %q", s)
			}
		}
		out.Reset()
		const path = "folder with  spaces/long capture with  spaces"
		c.log("CAPTURE", "%s", path)
		if !strings.Contains(out.String(), path+"\n") {
			t.Fatal("path was reformatted")
		}
	}
}

func TestFlagErrors(t *testing.T) {
	fs := flag.NewFlagSet("test", flag.ContinueOnError)
	fs.String("name", "", "name")
	fs.Duration("timeout", 0, "deadline")
	fs.Bool("enabled", false, "toggle")
	fs.Int("limit", 0, "count")
	for _, tc := range []struct{ arg, expected string }{
		{`--timeout=a" for flag -enabled: parse error`, "--timeout requires a duration such as 30s or 5m"},
		{"--timeout=secret", "--timeout requires a duration such as 30s or 5m"},
		{"--enabled=secret", "use --enabled=true or --enabled=false"},
		{"--limit=999999999999999999999999999999", "--limit is out of range"},
		{"--limit=secret", "--limit requires an integer"},
		{"--name", "--name requires a value"}, {"--unknown=private", "unknown option --unknown"}} {
		if err := Parse(fs, []string{tc.arg}); err == nil || err.Error() != tc.expected {
			t.Errorf("%s returned %v", tc.arg, err)
		}
	}
	if !errors.Is(Parse(fs, []string{"-h"}), flag.ErrHelp) {
		t.Fatal("help lost its sentinel")
	}
}
