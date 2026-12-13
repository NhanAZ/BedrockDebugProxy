package bedrock

import (
	"bytes"
	"image/color"
	"testing"

	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

func FuzzMapTexture(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{1, 2, 0, 0, 0, 0, 0, 1, 0, 0, 0, 1, 2, 1, 2, 1, 8, 1, 10, 1, 1, 9, 8, 7, 0})
	f.Fuzz(func(t *testing.T, raw []byte) {
		if len(raw) > 1<<20 {
			return
		}
		p, err := decodeMapTexture(raw)
		if err == nil {
			if pixels, ok := p.Pixels.Value(); ok && len(pixels) > 16384 {
				t.Fatal("pixel limit exceeded")
			}
		}
	})
}

func TestMapTextureReaderLimit(t *testing.T) {
	for _, count := range []int{1024, 1025, 16384, 16385} {
		pixels := make([]color.RGBA, count)
		pixels[count-1] = color.RGBA{R: 1, G: 2, B: 3, A: 4}
		update := packet.ClientBoundMapItemData{
			Scale: protocol.Option(byte(0)),
			Width: protocol.Option(int32(128)), Height: protocol.Option(int32(128)),
			XOffset: protocol.Option(int32(0)), YOffset: protocol.Option(int32(0)),
			Pixels: protocol.Option(pixels),
		}
		var data bytes.Buffer
		update.Marshal(protocol.NewWriter(&data, 0))
		var got packet.ClientBoundMapItemData
		var failure any
		func() {
			defer func() { failure = recover() }()
			got.Marshal(protocol.NewReader(bytes.NewReader(data.Bytes()), 0, true))
		}()
		if count > 16384 {
			if failure == nil {
				t.Fatal("accepted too many pixels")
			}
			continue
		}
		p, ok := got.Pixels.Value()
		if failure != nil || !ok || len(p) != count || p[count-1] != pixels[count-1] {
			t.Errorf("pixel count %d, decoded %d, failure %v", count, len(p), failure)
		}
		if count == 16384 {
			for cut := 1; cut <= 4; cut++ {
				if _, err := decodeMapTexture(data.Bytes()[:data.Len()-cut]); err == nil {
					t.Fatalf("accepted a final pixel missing %d bytes", cut)
				}
			}
		}
	}
}
