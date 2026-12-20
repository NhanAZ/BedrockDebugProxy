package analysis

import (
	"github.com/NhanAZ/BedrockEngineeringSuite/internal/capture"
	"strings"
	"testing"
)

func TestDisplayPredicates(t *testing.T) {
	e := capture.Event{Sequence: 18446744073709551615, Kind: "packet.decoded", Direction: capture.DirectionServerToClient, Hop: 3, ConnectionID: "two words", Channel: "upstream", Severity: "warn", Stage: "read", Packet: &capture.PacketInfo{ID: 19, Name: "MovePlayer", DecodeStatus: "decoded", UnreadBytes: 2}, Blob: &capture.BlobRef{Size: 300}}
	for expr, want := range map[string]bool{
		"sent or received and failed":                                              false,
		"received or sent and failed":                                              true,
		"(received || sent) && failed":                                             false,
		"received && !failed && !!(hop >= 2 and frame.len < 301)":                  true,
		"frame.number == 18446744073709551615":                                     true,
		"id == 0x13 and unread > 1 and not sent":                                   true,
		"id != 19 || frame.len <= 299":                                             false,
		`name contains "Move" and channel == "upstream" and stage != "write"`:      true,
		`name contains "move"`:                                                     false,
		`connection == "two words" and severity == "warn" and status == "decoded"`: true,
		`kind == "packet.\u0064ecoded"`:                                            true,
	} {
		f, err := ParseDisplayFilter(expr)
		if err != nil || f.Matches(&e) != want {
			t.Errorf("%s want %t err %v", expr, want, err)
		}
	}
	e = capture.Event{Kind: "packet.decode_error"}
	for expr, want := range map[string]bool{"failed": true, "id != 7": false, "not (id == 7)": true, "frame.len == 0": false, `name != "Move"`: false, "unread == 0": false, "sent or received": false} {
		f, err := ParseDisplayFilter(expr)
		if err != nil || f.Matches(&e) != want {
			t.Errorf("%s want %t err %v", expr, want, err)
		}
	}
}

func TestBadDisplayPredicates(t *testing.T) {
	for _, expr := range []string{"", "   ", "(", "()", "sent)", "received and", "!", "sent received", "id > -1", "bad", "unread", "sent == 1", "id contains 4", "frame.len = 4", "frame.number == 18446744073709551616", "name == raw", `name == "bad\q"`, `name > "X"`, "id==1; failed", "id == 0xZZ", strings.Repeat("!", 256) + "sent", strings.Repeat(" ", 4096) + "sent"} {
		if _, err := ParseDisplayFilter(expr); err == nil {
			t.Errorf("accepted %q", expr)
		}
	}
}

func FuzzDisplayPredicates(f *testing.F) {
	f.Add(`name contains "Player" or (failed and not sent)`)
	f.Add("id != 0 && frame.len > 100")
	f.Fuzz(func(t *testing.T, s string) {
		if p, err := ParseDisplayFilter(s); err == nil {
			p.Matches(&capture.Event{})
		}
	})
}
