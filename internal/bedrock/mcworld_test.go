package bedrock

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/df-mc/goleveldb/leveldb"
	"github.com/df-mc/goleveldb/leveldb/opt"
	"github.com/sandertv/gophertunnel/minecraft/nbt"
	"github.com/sandertv/gophertunnel/minecraft/protocol"
)

func testSave(t *testing.T) *World {
	t.Helper()
	w := biomeTestWorld(t)
	var palette bytes.Buffer
	for _, name := range []string{"minecraft:air", "minecraft:stone", "minecraft:water"} {
		properties := map[string]any{}
		if name == "minecraft:water" {
			properties["liquid_depth"] = int32(0)
		}
		palette.Write(worldTag(t, map[string]any{"name": name, "states": properties, "version": int32(18168865)}))
	}
	if err := w.ReadBlockPalette(&palette); err != nil {
		t.Fatal(err)
	}
	hashed := true
	w.modes[worldFlow{}] = blockMode{hashes: &hashed}
	in := worldInput{sequence: 1}
	for _, dim := range []int32{0, 1, 2} {
		for layer, id := range map[uint32]uint32{0: 2150698529, 1: 1211861802} {
			if err := w.patch(in, dim, protocol.BlockPos{-8, 5, 8}, layer, id); err != nil {
				t.Fatal(err)
			}
		}
	}
	return w
}

func TestMCWorldRoundTrip(t *testing.T) {
	w := testSave(t)
	var data, diag bytes.Buffer
	if err := w.WriteMCWorld(&data, &diag); err != nil {
		t.Fatal(err)
	}
	reader, err := zip.NewReader(bytes.NewReader(data.Bytes()), int64(data.Len()))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	var meta, summary bool
	for _, f := range reader.File {
		r, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		p, err := io.ReadAll(io.LimitReader(r, 1<<20))
		_ = r.Close()
		if err != nil {
			t.Fatal(err)
		}
		switch f.Name {
		case "level.dat":
			if len(p) < 8 || binary.LittleEndian.Uint32(p) != 10 || int(binary.LittleEndian.Uint32(p[4:])) != len(p)-8 {
				t.Fatal("level header")
			}
			var m map[string]any
			if err := nbt.UnmarshalEncoding(p[8:], &m, nbt.LittleEndian); err != nil {
				t.Fatal(err)
			}
			if m["SpawnX"] != int32(-8) || m["SpawnY"] != int32(6) || m["SpawnZ"] != int32(8) || m["commandblocksenabled"] != byte(0) || m["NetworkVersion"] != int32(2259) {
				t.Fatal(m)
			}
			meta = true
		case "bedrock-engineering-suite.json":
			var report saveReport
			if err := json.Unmarshal(p, &report); err != nil || report.Columns != 3 || report.AirCells != 48*4096-3 || report.MissingBiomes != 48 {
				t.Fatal(report, err)
			}
			summary = true
		case "levelname.txt":
			if string(p) != saveName {
				t.Fatal("level name")
			}
		default:
			if !strings.HasPrefix(f.Name, "db/") || !filepath.IsLocal(f.Name) || f.Name == "db/LOCK" || strings.HasPrefix(f.Name, "db/LOG") {
				t.Fatal(f.Name)
			}
			if err := os.WriteFile(filepath.Join(dir, filepath.Base(f.Name)), p, 0600); err != nil {
				t.Fatal(err)
			}
		}
	}
	if !meta || !summary || !strings.Contains(diag.String(), "private snapshot") {
		t.Fatal("missing metadata")
	}
	db, err := leveldb.OpenFile(dir, &opt.Options{ReadOnly: true, ErrorIfMissing: true})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	for _, dim := range []byte{0, 1, 2} {
		key := []byte{255, 255, 255, 255, 0, 0, 0, 0}
		if dim != 0 {
			key = append(key, dim, 0, 0, 0)
		}
		key = append(key, '/', 0)
		value, err := db.Get(key, nil)
		if err != nil || !bytes.HasPrefix(value, []byte{9, 2, 0, 2}) {
			t.Fatal(dim, err)
		}
		buf := bytes.NewBuffer(value[3:])
		for _, name := range []string{"minecraft:stone", "minecraft:water"} {
			if header, err := buf.ReadByte(); err != nil || header != 2 {
				t.Fatal("disk palette header")
			}
			words := buf.Next(512)
			if words[272] != 32 || binary.LittleEndian.Uint32(buf.Next(4)) != 2 {
				t.Fatal("padded indices or count")
			}
			dec := nbt.NewDecoderWithEncoding(buf, nbt.LittleEndian)
			for _, want := range []string{"minecraft:air", name} {
				var entry map[string]any
				if err := dec.Decode(&entry); err != nil || entry["name"] != want {
					t.Fatal(want, entry, err)
				}
			}
		}
		if buf.Len() != 0 {
			t.Fatal("trailing section data")
		}
	}
}

func TestMCWorldRejectsAmbiguityBeforeOutput(t *testing.T) {
	for _, mutate := range []func(*World){
		func(w *World) { w.palette = nil },
		func(w *World) { w.order[0].Flow.Hop++ },
		func(w *World) { w.order[1].Flow.Hop++ },
		func(w *World) { w.order[1].Position[1] = 60 },
		func(w *World) { w.order[0].Layers[0].ids[2181] = 77 },
		func(w *World) { w.order[0].Layers[2] = new(blockLayer) },
		func(w *World) { w.order = w.order[1:] },
	} {
		w := testSave(t)
		mutate(w)
		var out bytes.Buffer
		if err := w.WriteMCWorld(&out, io.Discard); err == nil || out.Len() != 0 {
			t.Fatalf("unexpected save or partial body, %v", err)
		}
	}
}
