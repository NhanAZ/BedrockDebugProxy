package bedrock

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"math"
	"os"
	"strings"
	"testing"

	"github.com/df-mc/goleveldb/leveldb"
	"github.com/sandertv/gophertunnel/minecraft/nbt"
	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

func composedInput(t *testing.T, sequence uint64, p packet.Packet) worldInput {
	t.Helper()
	var b bytes.Buffer
	p.Marshal(protocol.NewWriter(&b, 0))
	return worldInput{sequence: sequence, id: p.ID(), raw: b.Bytes()}
}

func TestWorldMobileLifecycle(t *testing.T) {
	w := testSave(t)
	w.dimensions[worldFlow{}] = 0
	updates := []packet.Packet{
		&packet.AddActor{EntityUniqueID: -9, EntityRuntimeID: math.MaxUint64, EntityType: "minecraft:pig"},
		&packet.MoveActorAbsolute{EntityRuntimeID: math.MaxUint64, Position: [3]float32{11, 3, 1}, Rotation: [3]float32{45, 90, 0}},
		&packet.MoveActorDelta{EntityRuntimeID: math.MaxUint64, PositionX: protocol.Option(float32(-0.25))},
		&packet.SetActorMotion{EntityRuntimeID: math.MaxUint64, Velocity: [3]float32{1, 2, 3}},
		&packet.SetActorData{EntityRuntimeID: math.MaxUint64, EntityMetadata: protocol.EntityMetadata{protocol.EntityDataKeyName: "Test Pig"}},
	}
	for i, p := range updates {
		if err := w.apply(composedInput(t, uint64(i+1), p)); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.apply(composedInput(t, 6, &packet.MoveActorDelta{EntityRuntimeID: math.MaxUint64, PositionX: protocol.Option(float32(math.NaN()))})); err == nil {
		t.Fatal("accepted NaN")
	}
	var out bytes.Buffer
	if err := w.writeEntities(json.NewEncoder(&out)); err != nil || !strings.Contains(out.String(), `"runtime_id":"18446744073709551615"`) {
		t.Fatal(err, out.String())
	}
	b, err := w.prepareSave()
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	if err = b.database(root); err != nil {
		t.Fatal(err)
	}
	db, err := leveldb.OpenFile(root, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	ids, err := db.Get(append([]byte("digp"), columnPrefix(-1, 0, 0)...), nil)
	if err != nil || len(ids) != 8 || binary.LittleEndian.Uint64(ids) != math.MaxUint64-8 {
		t.Fatal(err, ids)
	}
	raw, err := db.Get(append([]byte("actorprefix"), ids...), nil)
	if err != nil {
		t.Fatal(err)
	}
	var e struct {
		UniqueID              int64
		Identifier            string `nbt:"identifier"`
		Pos, Motion, Rotation []float32
		CustomName            string
	}
	if err = nbt.UnmarshalEncoding(raw, &e, nbt.LittleEndian); err != nil || e.UniqueID != -9 || e.Identifier != "minecraft:pig" || e.CustomName != "Test Pig" || len(e.Pos) != 3 || e.Pos[0] != -0.25 || e.Pos[1] != 3 || e.Motion[2] != 3 || e.Rotation[0] != 90 || e.Rotation[1] != 45 {
		t.Fatal(err, e)
	}
	if err = w.apply(composedInput(t, 7, &packet.RemoveActor{EntityUniqueID: -9})); err != nil || len(w.visibleEntities()) != 0 || w.removed != 1 {
		t.Fatal(err, "stale actor")
	}
	if err = w.apply(composedInput(t, 8, updates[1])); err != nil || w.unmatched != 1 {
		t.Fatal(err, "orphan movement")
	}
}

func TestWorldCustomPalette(t *testing.T) {
	w := biomeTestWorld(t)
	var raw bytes.Buffer
	for _, v := range []int32{0, 1} {
		raw.Write(worldTag(t, map[string]any{"name": "demo:lamp", "states": map[string]any{"demo:power": v}, "version": int32(18168865)}))
	}
	if err := w.ReadBlockPalette(&raw); err != nil {
		t.Fatal(err)
	}
	defs := []byte(`[{"Name":"demo:lamp","Properties":{"properties":[{"name":"demo:power","enum":[0,1]}]}}]`)
	var in worldInput
	if err := w.bindRegistry(&in, defs); err != nil {
		t.Fatal(err)
	}
	hashed := false
	in.mode.hashes = &hashed
	w.modes[in.flow] = in.mode
	state := w.resolve(in.flow, 1)
	if state == nil || state.States["demo:power"] != int32(1) {
		t.Fatal(state)
	}
	hash, err := state.networkHash()
	hashed = true
	if err != nil || w.resolve(in.flow, hash) != state {
		t.Fatal("hash", err)
	}
	for _, raw := range []string{"null", "[]", strings.Replace(string(defs), "0,1", "1,2", 1), strings.Replace(string(defs), "0,1", "0", 1), strings.Replace(string(defs), "0,1", "0,0", 1)} {
		if err := w.bindRegistry(&worldInput{}, []byte(raw)); err == nil {
			t.Fatal("accepted", raw)
		}
	}
}

func TestWorldPagedOverlay(t *testing.T) {
	w := biomeTestWorld(t)
	if err := w.EnablePaging(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = w.Close() }()
	path := w.pages.dir
	mode := false
	dim := int32(0)
	start := worldInput{id: packet.IDStartGame, sequence: 1, dimension: &dim, mode: blockMode{hashes: &mode}, identity: sourceIdentity{named: true}}
	w.manifest.CaptureID = "first"
	w.inputs = []worldInput{start}
	for i := int32(0); i < 1100; i++ {
		w.inputs = append(w.inputs, composedInput(t, uint64(i+2), &packet.UpdateBlock{Position: protocol.BlockPos{i * 16, 0, 0}, NewBlockRuntimeID: 5}))
	}
	if err := w.FinishSource(nil); err != nil {
		t.Fatal(err)
	}
	if len(w.pages.hot) > 128 || w.order[0].Layers[0] != nil || w.layers != 1100 {
		t.Fatal("unbounded layer residency")
	}
	m := w.manifest
	m.CaptureID = "next"
	if err := w.NextSource(m); err != nil {
		t.Fatal(err)
	}
	start.flow.Session = "new"
	update := composedInput(t, 2, &packet.UpdateBlock{Position: protocol.BlockPos{0, 1, 0}, NewBlockRuntimeID: 6})
	update.flow = start.flow
	w.inputs = []worldInput{start, update}
	if err := w.FinishSource(nil); err != nil {
		t.Fatal(err)
	}
	if got := w.order[0].Layers[0]; got.ids[0] != 5 || got.ids[1] != 6 || w.sources[1].Overlaid != 1 {
		t.Fatal("lost previous cell")
	}
	w.inputs = []worldInput{start}
	if err := w.FinishSource(nil); err == nil {
		t.Fatal("duplicate source")
	}
	w.manifest.CaptureID = "another"
	w.inputs[0].identity.signature[0] = 2
	if err := w.FinishSource(nil); err == nil {
		t.Fatal("mismatched identity")
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("scratch database retained")
	}
}

func TestWorldPagedCacheAndUniformStorage(t *testing.T) {
	w := biomeTestWorld(t)
	if err := w.EnablePaging(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = w.Close() }()
	in := worldInput{sequence: 7}
	if err := w.rememberBlob(&in, 1, []byte{5}); err != nil {
		t.Fatal(err)
	}
	r, seq, err := w.cached(in, 1)
	if err != nil || seq != 7 || r.Len() != 1 || w.cache[cacheKey{in.flow, 1}].data != nil {
		t.Fatal("cache spill", err)
	}
	if err = w.rememberBlob(&in, 1, []byte{7}); err != nil || in.problem == "" {
		t.Fatal("conflicting hash accepted")
	}
	if _, _, err = w.cached(in, 1); err == nil {
		t.Fatal("ambiguous hash")
	}
	w.sources = append(w.sources, sourceReport{})
	clear(w.cache)
	if _, _, err = w.cached(in, 1); err == nil {
		t.Fatal("cache reused across sources")
	}
	var ids [sectionVolume]uint32
	var seqs [sectionVolume]uint64
	for i := range ids {
		ids[i] = 37
		seqs[i] = math.MaxUint64
	}
	key := pageKey(sectionKey{}, 1, false)
	w.pages.put(key, &ids, &seqs)
	if w.pages.written != 12 {
		t.Fatal("uniform page size", w.pages.written)
	}
	clear(ids[:])
	clear(seqs[:])
	w.pages.read(key, &ids, &seqs)
	if w.pages.err != nil || ids[4095] != 37 || seqs[4095] != math.MaxUint64 {
		t.Fatal("uniform read", w.pages.err)
	}
	seqs[0] = 0
	w.pages.put(key, &ids, &seqs)
	seqs[0] = 1
	w.pages.read(key, &ids, &seqs)
	if w.pages.err != nil || seqs[0] != 0 || seqs[1] != math.MaxUint64 {
		t.Fatal("sparse sources lost")
	}
	w.pages.read([]byte("missing"), &ids, nil)
	if w.checkLimits() == nil {
		t.Fatal("ignored storage failure")
	}
}
