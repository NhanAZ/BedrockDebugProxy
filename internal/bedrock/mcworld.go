package bedrock

import (
	"archive/zip"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/df-mc/goleveldb/leveldb"
	"github.com/df-mc/goleveldb/leveldb/opt"
	"github.com/df-mc/goleveldb/leveldb/util"
	"github.com/sandertv/gophertunnel/minecraft/nbt"
	"github.com/sandertv/gophertunnel/minecraft/protocol"
)

const saveName = "Bedrock Engineering Suite snapshot"

type saveReport struct {
	CorrectedCounts   int            `json:"corrected_stack_counts"`
	UnresolvedCounts  int            `json:"unresolved_stack_counts"`
	Modifiers         int            `json:"persistent_attribute_modifiers"`
	Links             int            `json:"entity_links"`
	OmittedLinks      int            `json:"omitted_entity_links"`
	Owners            int            `json:"owners"`
	OmittedOwners     int            `json:"omitted_owners"`
	Effects           int            `json:"active_effects"`
	OmittedEffects    int            `json:"omitted_effects"`
	OmittedBlockRides int            `json:"omitted_block_passengers"`
	Derived           string         `json:"derived_custom_sha256,omitempty"`
	OmittedItems      int            `json:"omitted_items"`
	DroppedItems      int            `json:"dropped_item_entities"`
	AttributeCount    int            `json:"attributes"`
	OmittedModifiers  int            `json:"omitted_attribute_modifiers"`
	Sources           []sourceReport `json:"sources,omitempty"`
	Entities          int            `json:"entities"`
	SkippedEntities   int            `json:"unplaced_entities"`
	Unmatched         int            `json:"unmatched_entity_updates"`
	CustomBlocks      int            `json:"custom_block_types"`
	Protocol          int            `json:"protocol_id"`
	Palette           string         `json:"palette_sha256"`
	Hashed            bool           `json:"hashed"`
	Spawn             [3]int32       `json:"generated_spawn"`
	Columns           int            `json:"columns"`
	AirCells          int            `json:"unknown_primary_cells_filled_with_air"`
	MissingBiomes     int            `json:"biome_sections_filled_with_zero"`
	Actors            int            `json:"block_entities"`
	SkippedActors     int            `json:"unplaced_block_entities"`
	Issues            []worldIssue   `json:"issues"`
	Tails             []worldTail    `json:"unparsed_tails"`
}

type saveColumn struct{ x, z, dim int32 }
type saveBuilder struct {
	placed     map[int64]*worldEntity
	links      map[int64][]diskLink
	entities   map[saveColumn][]*worldEntity
	w          *World
	flow       worldFlow
	report     saveReport
	airID      uint32
	resolved   map[uint32]*blockState
	columns    []saveColumn
	spawnFound bool
	size       int64
}

func (w *World) prepareSave() (*saveBuilder, error) {
	if w.palette == nil || w.palette.air == nil {
		return nil, errors.New("mcworld requires a block palette with minecraft:air")
	}
	if len(w.order) == 0 {
		return nil, errors.New("no block sections selected")
	}
	flow := w.order[0].Flow
	mode := w.modes[flow]
	if mode.hashes == nil {
		return nil, errors.New("mcworld requires a single selected StartGame with UseBlockNetworkIDHashes")
	}
	if mode.custom && !mode.bound {
		return nil, errors.New("mcworld requires a matching combined custom block registry")
	}
	b := &saveBuilder{w: w, flow: flow, resolved: map[uint32]*blockState{}, report: saveReport{Protocol: protocol.CurrentProtocol, Palette: w.palette.digest, Hashed: *mode.hashes, Issues: w.issues, Tails: w.tails}}
	palette := w.paletteFor(flow)
	b.report.CorrectedCounts, b.report.UnresolvedCounts = w.correctedCounts, w.unresolvedCounts
	b.report.Derived = mode.signature
	if *mode.hashes {
		id, err := palette.air.networkHash()
		if err != nil || w.resolve(flow, id) != palette.air {
			return nil, errors.New("ambiguous air hash")
		}
		b.airID = id
	} else {
		for i, state := range palette.states {
			if state == palette.air {
				b.airID = uint32(i) //nolint:gosec // Palette size is bounded to 65536 states.
				break
			}
		}
	}
	b.resolved[b.airID] = palette.air
	seen := map[saveColumn]bool{}
	for _, s := range w.order {
		if s.Flow != flow {
			return nil, errors.New("multiple world flows, select one channel, connection and hop")
		}
		x, y, z := s.Position[0], s.Position[1], s.Position[2]
		low, count := biomeRange(s.Dimension)
		if count == 0 || y < low || y >= low+count || x < math.MinInt32/16 || x > math.MaxInt32/16 || z < math.MinInt32/16 || z > math.MaxInt32/16 {
			return nil, fmt.Errorf("unsupported world section %v in dimension %d", s.Position, s.Dimension)
		}
		for layer := range s.Layers {
			if layer > 1 {
				return nil, fmt.Errorf("unsupported disk block layer %d", layer)
			}
		}
		if s.Base == 0 && len(s.Layers) == 0 {
			b.report.SkippedActors += len(s.actors)
			continue
		}
		k := saveColumn{x, z, s.Dimension}
		if !seen[k] {
			seen[k] = true
			b.columns = append(b.columns, k)
			if s.Dimension == 0 && b.report.Spawn == [3]int32{} {
				b.report.Spawn = [3]int32{x*16 + 8, 80, z*16 + 8}
			}
		}
	}
	if b.report.Spawn == [3]int32{} {
		return nil, errors.New("mcworld needs an observed Overworld column for spawn")
	}
	b.report.Sources = w.sources
	b.report.CustomBlocks = len(palette.custom)
	b.indexEntities(seen)
	b.report.Columns = len(b.columns)
	return b, nil
}

func (b *saveBuilder) section(s *sectionState, y int32) ([]byte, error) {
	layers := 0
	if s != nil {
		if s.Layers[0] != nil {
			layers = 1
		}
		if s.Layers[1] != nil {
			layers = 2
		}
	}
	data := []byte{9, byte(layers), byte(y & 255)}
	if layers == 0 && (s == nil || s.Air == 0) {
		b.report.AirCells += sectionVolume
	}
	for layer := 0; layer < layers; layer++ {
		l := s.Layers[uint32(layer)]
		var ids [sectionVolume]uint32
		for i := range ids {
			if l == nil || l.sources[i] == 0 {
				ids[i] = b.airID
				if layer == 0 && s.Air == 0 {
					b.report.AirCells++
				}
				continue
			}
			id := l.ids[i]
			if b.resolved[id] == nil {
				state := b.w.resolve(b.flow, id)
				if state == nil || state.Name == "minecraft:unknown" {
					return nil, fmt.Errorf("unresolved or unsupported runtime ID %d at event %d", id, l.sources[i])
				}
				b.resolved[id] = state
			}
			ids[i] = id
		}
		var err error
		data, err = diskLayer(data, &ids, b.resolved)
		if err != nil {
			return nil, err
		}
	}
	return data, nil
}

func (b *saveBuilder) column(db *leveldb.DB, c saveColumn) error {
	batch := new(leveldb.Batch)
	prefix := columnPrefix(c.x, c.z, c.dim)
	batch.Put(append(prefix, ','), []byte{42})
	batch.Put(append(prefix, '6'), []byte{2, 0, 0, 0})
	// The Data3D key starts with a 16 by 16 int16 heightmap.
	var height [512]byte
	biomes := height[:]
	var actors []byte
	low, n := biomeRange(c.dim)
	top := low*16 - 1
	for y := low; y < low+n; y++ {
		key := sectionKey{b.flow, c.dim, [3]int32{c.x, y, c.z}}
		s := b.w.sections[key]
		if b.w.pages != nil {
			b.w.pages.load(s)
			if err := b.w.pages.err; err != nil {
				return err
			}
		}
		data, err := b.section(s, y)
		if err != nil {
			return err
		}
		batch.Put(append(prefix, '/', byte(y&255)), data)
		if biome, ok := b.w.biomes[key]; ok {
			if b.w.pages != nil {
				biome.ids = new([sectionVolume]uint32)
				b.w.pages.read(pageKey(key, 0, true), biome.ids, nil)
				if err := b.w.pages.err; err != nil {
					return err
				}
			}
			biomes, err = diskLayer(biomes, biome.ids, nil)
			if err != nil {
				return err
			}
		} else {
			b.report.MissingBiomes++
			biomes = append(biomes, 0, 0, 0, 0, 0)
		}
		if len(batch.Dump()) > 32<<20 {
			return errors.New("world column exceeds 32 MiB of block data")
		}
		if s == nil {
			continue
		}
		l := s.Layers[0]
		if c.dim == 0 && !b.spawnFound && l != nil {
			for local := int32(0); local < 16; local++ {
				i := 8<<8 | 8<<4 | local
				if l.sources[i] != 0 && l.ids[i] != b.airID {
					top = y*16 + local
				}
			}
		}
		for _, i := range slices.Sorted(maps.Keys(s.actors)) {
			if l == nil || l.sources[i] == 0 || l.ids[i] == b.airID {
				b.report.SkippedActors++
				continue
			}
			actors = append(actors, s.actors[i].Disk...)
			b.report.Actors++
		}
	}
	if c.dim == 0 && !b.spawnFound && top >= low*16 {
		b.report.Spawn = [3]int32{c.x*16 + 8, min(top+1, 319), c.z*16 + 8}
		b.spawnFound = true
	}
	batch.Put(append(prefix, '+'), biomes)
	if len(actors) > 0 {
		batch.Put(append(prefix, '1'), actors)
	}
	if err := b.storeEntities(batch, c, prefix); err != nil {
		return err
	}
	b.size += int64(len(batch.Dump()))
	if b.size > 1<<30 {
		return errors.New("mcworld exceeds 1 GiB of database records, narrow the selection")
	}
	return db.Write(batch, nil)
}

func (b *saveBuilder) database(dir string) (err error) {
	db, err := leveldb.OpenFile(dir, &opt.Options{Compression: opt.FlateCompression, BlockSize: 16 << 10})
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, db.Close()) }()
	for _, c := range b.columns {
		if err := b.column(db, c); err != nil {
			return err
		}
	}
	return db.CompactRange(util.Range{})
}

func levelMetadata(spawn [3]int32) ([]byte, error) {
	// Match the reviewed protocol 2259 level.dat schema. Use a struct for
	// deterministic tag order and slices for TAG_List version fields.
	version := []int32{1, 26, 70, 0, 0}
	data := struct {
		LevelName                                                                string
		StorageVersion, NetworkVersion, WorldVersion                             int32
		GameType, Generator, Difficulty, NetherScale                             int32
		RandomSeed                                                               int64
		SpawnX, SpawnY, SpawnZ                                                   int32
		Commands                                                                 bool `nbt:"commandsEnabled"`
		CommandBlocks                                                            bool `nbt:"commandblocksenabled"`
		Creative                                                                 bool `nbt:"hasBeenLoadedInCreative"`
		LANBroadcast, LANBroadcastIntent, MultiplayerGame, MultiplayerGameIntent bool
		BaseGameVersion                                                          string `nbt:"baseGameVersion"`
		InventoryVersion                                                         string
		LastOpenedWithVersion                                                    []int32 `nbt:"lastOpenedWithVersion"`
		MinimumCompatibleClientVersion                                           []int32
	}{LevelName: saveName, StorageVersion: 9, NetworkVersion: protocol.CurrentProtocol, WorldVersion: 1, GameType: 1, Generator: 1, NetherScale: 8, Creative: true, SpawnX: spawn[0], SpawnY: spawn[1], SpawnZ: spawn[2], BaseGameVersion: "*", InventoryVersion: protocol.CurrentVersion, LastOpenedWithVersion: version, MinimumCompatibleClientVersion: version}
	raw, err := nbt.MarshalEncoding(data, nbt.LittleEndian)
	if err != nil {
		return nil, err
	}
	header := binary.LittleEndian.AppendUint32(nil, 10)
	header = binary.LittleEndian.AppendUint32(header, uint32(len(raw))) //nolint:gosec // Fixed metadata contains no capture-provided strings or collections.
	return append(header, raw...), nil
}

func (b *saveBuilder) archive(out io.Writer, dir string) error {
	metadata, err := levelMetadata(b.report.Spawn)
	if err != nil {
		return err
	}
	report, err := json.Marshal(b.report)
	if err != nil {
		return err
	}
	files, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	z := zip.NewWriter(out)
	put := func(name string, data []byte) error {
		dest, err := z.Create(name)
		if err != nil {
			return err
		}
		_, err = dest.Write(data)
		return err
	}
	if err := put("level.dat", metadata); err != nil {
		return err
	}
	if err := put("levelname.txt", []byte(saveName)); err != nil {
		return err
	}
	if err := put("bedrock-engineering-suite.json", report); err != nil {
		return err
	}
	for _, entry := range files {
		name := entry.Name()
		if name == "LOCK" || strings.HasPrefix(name, "LOG") {
			continue
		}
		if !entry.Type().IsRegular() {
			return errors.New("unexpected temporary database entry")
		}
		dest, err := z.Create("db/" + name)
		if err != nil {
			return err
		}
		f, err := os.Open(filepath.Join(dir, name))
		if err != nil {
			return err
		}
		_, err = io.Copy(dest, f)
		if err = errors.Join(err, f.Close()); err != nil {
			return err
		}
	}
	return z.Close()
}

// WriteMCWorld builds and validates all column records before emitting ZIP bytes.
func (w *World) WriteMCWorld(out, diagnostics io.Writer) (err error) {
	if err = w.reconstruct(); err != nil {
		return err
	}
	b, err := w.prepareSave()
	if err != nil {
		return err
	}
	dir, err := os.MkdirTemp("", "bdp-world-*")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(dir)) }()
	if w.pages != nil {
		w.pages.flush()
		if w.pages.err != nil {
			return w.pages.err
		}
		w.pages.sealed = true
	}
	if err = b.database(dir); err != nil {
		return err
	}
	if err = b.archive(out, dir); err != nil {
		return err
	}
	r := b.report
	if r.OmittedLinks+r.OmittedEffects+r.OmittedOwners+r.OmittedBlockRides > 0 {
		_, _ = fmt.Fprintf(diagnostics, "Omitted %d links, %d owner references, %d block passengers and %d effects. See world JSON for observations.\n", r.OmittedLinks, r.OmittedOwners, r.OmittedBlockRides, r.OmittedEffects)
	}
	if r.OmittedItems+r.OmittedModifiers > 0 {
		_, _ = fmt.Fprintf(diagnostics, "Omitted %d unrepresentable items and %d attribute modifiers. See world JSON for original observations.\n", r.OmittedItems, r.OmittedModifiers)
	}
	if r.CustomBlocks > 0 {
		_, _ = fmt.Fprintln(diagnostics, "Custom blocks require matching packs. No packs are included in this export.")
	}
	_, _ = fmt.Fprintf(diagnostics, "Generated a private snapshot. Columns %d, entities %d, unplaced entities %d, block entities %d, primary cells filled with air %d, missing biome sections filled with ID zero %d, unplaced block entities %d. See bedrock-engineering-suite.json for details.\n", r.Columns, r.Entities, r.SkippedEntities, r.Actors, r.AirCells, r.MissingBiomes, r.SkippedActors)
	return nil
}
