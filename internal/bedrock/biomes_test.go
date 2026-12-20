package bedrock

import (
	"bytes"
	"strings"
	"testing"

	"github.com/NhanAZ/BedrockEngineeringSuite/internal/capture"
	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

func biomeTestWorld(t *testing.T) *World {
	t.Helper()
	w, err := NewWorld(capture.Manifest{Generator: capture.Generator{Name: "bedrock-engineering-suite"}, Options: capture.CaptureOptions{Values: map[string]string{"protocol_id": "2259"}}})
	if err != nil {
		t.Fatal(err)
	}
	return w
}

func TestWorldBiomeColumns(t *testing.T) {
	w := biomeTestWorld(t)
	for _, dim := range [][3]int32{{0, -4, 24}, {1, 0, 8}, {2, 0, 16}} {
		in := worldInput{sequence: 1}
		data := append([]byte{9, 1, 0, 1, 2, 1, 10, 1, 18}, bytes.Repeat([]byte{255}, int(dim[2])-2)...)
		p := &packet.LevelChunk{Position: protocol.ChunkPos{-2, 3}, Dimension: dim[0], ClientBiomeUpdate: true, SubChunkCount: 1, RawPayload: append(data, 0, 7)}
		if err := w.column(in, p); err != nil {
			t.Fatal(err)
		}
		key := sectionKey{Dimension: dim[0], Position: [3]int32{-2, dim[1], 3}}
		if b := w.biomes[key]; b.ids == nil || b.ids[4095] != 5 || b.Repeated || !b.Override {
			t.Fatal("first biome")
		}
		key.Position[1] += dim[2] - 1
		if b := w.biomes[key]; b.ids == nil || b.ids[0] != 9 || !b.Repeated {
			t.Fatal("last biome")
		}
		in.sequence = 2
		p.RawPayload = []byte{1, 4, 255}
		p.SubChunkCount = 0
		if err := w.column(in, p); err == nil || w.biomes[key].Sequence != 1 {
			t.Fatal("short column replaced previous state")
		}
	}
	if len(w.biomes) != 48 || len(w.order) != 3 || w.tails[0].Bytes != 2 {
		t.Fatal("inconsistent dimensions")
	}
	for _, p := range []*packet.LevelChunk{{RawPayload: []byte{255}}, {Dimension: 1000, RawPayload: []byte{1, 2}}, {ClientBiomeUpdate: true}} {
		if err := w.column(worldInput{}, p); err == nil {
			t.Fatal("unsupported biome input")
		}
	}
}

func TestWorldCachedBiomesAndBlockEntityTail(t *testing.T) {
	w := biomeTestWorld(t)
	in := worldInput{sequence: 2}
	w.cache[cacheKey{in.flow, 7}] = cachedSection{data: append([]byte{1, 14}, bytes.Repeat([]byte{255}, 7)...), sequence: 4}
	w.cache[cacheKey{in.flow, 8}] = cachedSection{data: []byte{9, 1, 0, 1, 12}, sequence: 5}
	if err := w.column(in, &packet.LevelChunk{CacheEnabled: true, BlobHashes: []uint64{7}, Dimension: 1, RawPayload: []byte{0}}); err != nil {
		t.Fatal(err)
	}
	in.sequence = 3
	entry := protocol.SubChunkEntry{BlobHash: protocol.Option(uint64(8)), RawPayload: protocol.Option([]byte{10, 0, 0}), Result: protocol.SubChunkResultSuccess}
	if err := w.sub(in, &packet.SubChunk{CacheEnabled: true, Dimension: 1}, entry); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := w.Write(&out); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"biome_sections":8`, `"unparsed_tails":[{"sequence":3,"bytes":3}]`, `"cache_sequence":5`, `"runs":[[0,4096,6,3]]`, `"kind":"world.biomes"`, `"section":[0,7,0],"sequence":2,"cache_sequence":4,"client_biome_update":false,"repeated":true,"runs":[[0,4096,7]]`} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("missing %s in %s", want, out.String())
		}
	}
}
func TestWorldColumnBorderMarker(t *testing.T) {
	for _, suffix := range [][]byte{{0}, {1}, {0, 7}} {
		w := biomeTestWorld(t)
		data := append([]byte{1, 14}, bytes.Repeat([]byte{255}, 7)...)
		err := w.column(worldInput{sequence: 2}, &packet.LevelChunk{Dimension: 1, RawPayload: append(data, suffix...)})
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Equal(suffix, []byte{0}) {
			if len(w.tails) != 0 {
				t.Fatalf("empty border reported as an unknown tail: %v", w.tails)
			}
		} else if len(w.tails) != 1 || w.tails[0].Bytes != len(suffix) {
			t.Fatalf("lost unknown suffix %x: %v", suffix, w.tails)
		}
	}
}

func FuzzWorldBiomes(f *testing.F) {
	f.Add([]byte{1, 8, 255, 255, 255, 255, 255, 255, 255})
	f.Add([]byte{255})
	f.Fuzz(func(t *testing.T, raw []byte) {
		w := biomeTestWorld(t)
		err := w.column(worldInput{sequence: 1}, &packet.LevelChunk{RawPayload: raw, Dimension: 1, ClientBiomeUpdate: true})
		if (err != nil && len(w.biomes) != 0) || (err == nil && len(w.biomes) != 8) {
			t.Fatal("partial biome column")
		}
	})
}
