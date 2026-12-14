package bedrock

import (
	"bytes"
	"encoding/json"
	"github.com/sandertv/gophertunnel/minecraft/nbt"
	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
	"math"
	"testing"
)

func worldTag(t *testing.T, v any) []byte {
	t.Helper()
	b, err := nbt.MarshalEncoding(v, nbt.NetworkLittleEndian)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestWorldNBTConversion(t *testing.T) {
	tag := struct {
		B        byte
		S        int16
		I        int32
		L        int64
		F        float32
		D        float64
		Text     string
		BA       [3]byte
		IA       [2]int32
		LA       [1]int64
		Children []struct{ A int32 }
	}{
		1, -2, math.MinInt32, math.MaxInt64, 3.5, -2.25, "test", [3]byte{1, 2, 3}, [2]int32{-1, 5}, [1]int64{math.MinInt64}, []struct{ A int32 }{{42}}}
	raw := worldTag(t, tag)
	want, err := nbt.MarshalEncoding(tag, nbt.LittleEndian)
	if err != nil {
		t.Fatal(err)
	}
	r := bytes.NewReader(append(bytes.Clone(raw), 7))
	data, disk, err := readWorldNBT(r)
	if err != nil || r.Len() != 1 || !bytes.Equal(disk, want) || data["I"] != int32(math.MinInt32) {
		t.Fatalf("conversion %v %x %x", err, disk, want)
	}
	for i := range raw {
		if _, _, err := readWorldNBT(bytes.NewReader(raw[:i])); err == nil {
			t.Fatalf("accepted prefix %d", i)
		}
	}
	for _, bad := range [][]byte{{10, 0, 9, 0, 10, 254, 255, 255, 255, 15, 0}, {10, 0, 1, 1, 'x', 0, 1, 1, 'x', 1, 0}, {10, 0, 9, 0, 0, 2, 0}, {10, 0, 13, 0, 0}} {
		if _, _, err := readWorldNBT(bytes.NewReader(bad)); err == nil {
			t.Fatalf("accepted %x", bad)
		}
	}
	_, disk, err = readWorldNBT(bytes.NewReader([]byte{10, 0, 9, 1, 'A', 10, 0, 0}))
	if err != nil || !bytes.Equal(disk, []byte{10, 0, 0, 9, 1, 0, 'A', 10, 0, 0, 0, 0, 0}) {
		t.Fatal("empty list type lost")
	}
}

func TestWorldPaletteModes(t *testing.T) {
	w := biomeTestWorld(t)
	raw := worldTag(t, map[string]any{"name": "minecraft:chest", "states": map[string]any{"minecraft:cardinal_direction": "north"}, "version": int32(18168865)})
	if err := w.ReadBlockPalette(bytes.NewReader(raw)); err != nil {
		t.Fatal(err)
	}
	flow := worldFlow{}
	if w.resolve(flow, 0) != nil {
		t.Fatal("mode guessed")
	}
	hashed := true
	w.modes[flow] = blockMode{hashes: &hashed}
	if b := w.resolve(flow, 3162850062); b == nil || b.Name != "minecraft:chest" {
		t.Fatal("network hash")
	}
	hashed = false
	if w.resolve(flow, 0) == nil || w.resolve(flow, 1) != nil {
		t.Fatal("indexed palette")
	}
	w.modes[flow] = blockMode{hashes: &hashed, custom: true}
	if w.resolve(flow, 0) != nil {
		t.Fatal("unverified custom order")
	}
	if err := w.ReadBlockPalette(bytes.NewReader(raw[:len(raw)-1])); err == nil {
		t.Fatal("accepted short palette")
	}
}

func TestWorldActorLifecycle(t *testing.T) {
	w := biomeTestWorld(t)
	in := worldInput{sequence: 1}
	tag := worldTag(t, map[string]any{"id": "Chest", "x": int32(-1), "y": int32(2), "z": int32(0), "Items": []int32{9, 4}})
	body := append([]byte{9, 1, 0, 1, 2, 1, 2}, bytes.Repeat([]byte{255}, 23)...)
	body = append(body, 0)
	p := &packet.LevelChunk{Position: protocol.ChunkPos{-1, 0}, SubChunkCount: 1, RawPayload: append(body, tag...)}
	if err := w.column(in, p); err != nil {
		t.Fatal(err)
	}
	if len(w.order[0].actors) != 1 || len(w.tails) != 0 {
		t.Fatal("column actor missing")
	}
	in.sequence = 2
	in.raw = append([]byte{1, 4, 0}, tag...)
	w.dimensions[in.flow] = 0
	if err := w.actorPacket(in); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := w.writeActors(json.NewEncoder(&out)); err != nil || !bytes.Contains(out.Bytes(), []byte(`"sequence":2`)) {
		t.Fatal(out.String(), err)
	}
	in.raw[0] = 0
	if err := w.actorPacket(in); err == nil {
		t.Fatal("conflicting position")
	}
	if err := w.patch(in, 0, protocol.BlockPos{-1, 2, 0}, 0, 77); err != nil || len(w.order[0].actors) != 0 {
		t.Fatal("stale actor")
	}
	sub := &packet.SubChunk{Position: protocol.SubChunkPos{-1, 0, 0}}
	entry := protocol.SubChunkEntry{Result: protocol.SubChunkResultSuccess, RawPayload: protocol.Option(append([]byte{9, 1, 0, 1, 2}, tag...))}
	if err := w.sub(in, sub, entry); err != nil || len(w.order[0].actors) != 1 {
		t.Fatal("sub-chunk actor missing", err)
	}
	entry.Result = protocol.SubChunkResultSuccessAllAir
	if err := w.sub(in, sub, entry); err != nil || len(w.order[0].actors) != 0 {
		t.Fatal("stale sub-chunk actor")
	}
}

func FuzzWorldNBT(f *testing.F) {
	f.Add([]byte{10, 0, 9, 1, 'a', 3, 2, 5, 0})
	f.Add([]byte{10, 0, 0})
	f.Fuzz(func(t *testing.T, raw []byte) {
		if len(raw) > 1<<20 {
			return
		}
		data, disk, err := readWorldNBT(bytes.NewReader(raw))
		if err == nil && (len(disk) < 4 || data == nil) {
			t.Fatal("invalid decoded root")
		}
	})
}
