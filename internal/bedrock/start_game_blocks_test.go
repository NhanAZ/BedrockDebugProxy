package bedrock

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

func TestStartGameCustomBlockLimit(t *testing.T) {
	for _, count := range []int{1121, 2056, 8192, 8193} {
		t.Run(fmt.Sprint(count), func(t *testing.T) {
			original := packet.StartGame{OwnerID: "synthetic", PropertyData: map[string]any{}, Blocks: make([]protocol.BlockEntry, count)}
			for i := range original.Blocks {
				original.Blocks[i] = protocol.BlockEntry{Name: fmt.Sprintf("synthetic:block_%d", i), Properties: map[string]any{"state": int32(i)}}
			}
			var encoded bytes.Buffer
			original.Marshal(protocol.NewWriter(&encoded, 0))
			input := bytes.NewReader(encoded.Bytes())
			var decoded packet.StartGame
			var failure any
			func() { defer func() { failure = recover() }(); decoded.Marshal(protocol.NewReader(input, 0, true)) }()
			if count > 8192 {
				if failure == nil || !strings.Contains(fmt.Sprint(failure), "8192") {
					t.Fatalf("expected bounded decode error, got %v", failure)
				}
				return
			}
			if failure != nil || len(decoded.Blocks) != count || input.Len() != 0 {
				t.Fatalf("count=%d remaining=%d failure=%v", len(decoded.Blocks), input.Len(), failure)
			}
			if decoded.Blocks[count-1].Name != original.Blocks[count-1].Name {
				t.Fatal("last block changed")
			}
			truncated := bytes.NewReader(encoded.Bytes()[:encoded.Len()-1])
			failure = nil
			func() {
				defer func() { failure = recover() }()
				var partial packet.StartGame
				partial.Marshal(protocol.NewReader(truncated, 0, true))
			}()
			if failure == nil {
				t.Fatal("truncated packet was accepted")
			}
		})
	}
}
