package bedrock

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"io"
	"maps"
	"math"
	"slices"
	"sort"
	"strings"
)

type blockState struct {
	Name    string         `json:"name"`
	States  map[string]any `json:"states"`
	Version int32          `json:"version"`
	disk    []byte
	order   uint64
}

type blockPalette struct {
	digest string
	custom map[string][]*blockState
	states []*blockState
	hashes map[uint32]*blockState
	air    *blockState
}

// The network hash excludes the version. Property tag types and sorted names
// matter even when JSON projections of two states look identical.
func (b *blockState) networkHash() (uint32, error) {
	if b.Name == "minecraft:unknown" {
		return 0xfffffffe, nil
	}
	data, err := b.canonical()
	if err != nil {
		return 0, err
	}
	h := fnv.New32a()
	_, _ = h.Write(data)
	return h.Sum32(), nil
}

func (b *blockState) canonical() ([]byte, error) {
	var data []byte
	text := func(s string) {
		// The network NBT reader limits each string to 32767 bytes.
		data = binary.LittleEndian.AppendUint16(data, uint16(len(s))) //nolint:gosec // Bounded by worldNBT.text.
		data = append(data, s...)
	}
	data = append(data, 10, 0, 0, 8)
	text("name")
	text(b.Name)
	data = append(data, 10)
	text("states")
	for _, k := range slices.Sorted(maps.Keys(b.States)) {
		switch v := b.States[k].(type) {
		case uint8:
			data = append(data, 1)
			text(k)
			data = append(data, v)
		case int16:
			data = append(data, 2)
			text(k)
			data = binary.LittleEndian.AppendUint16(data, uint16(int32(v)&math.MaxUint16))
		case int32:
			data = append(data, 3)
			text(k)
			data = binary.LittleEndian.AppendUint32(data, uint32(int64(v)&math.MaxUint32))
		case string:
			data = append(data, 8)
			text(k)
			text(v)
		default:
			return nil, errors.New("unsupported block property type")
		}
	}
	return append(data, 0, 0), nil
}

// ReadBlockPalette accepts a local stream of network NBT states for the
// selected session. A StartGame custom registry cannot be inferred from it.
func (w *World) ReadBlockPalette(input io.Reader) error {
	const limit = 16 << 20
	data, err := io.ReadAll(io.LimitReader(input, limit+1))
	if err != nil {
		return err
	}
	if len(data) == 0 || len(data) > limit {
		return errors.New("block palette must contain 1 byte to 16 MiB")
	}
	r := bytes.NewReader(data)
	p := &blockPalette{custom: map[string][]*blockState{}, digest: fmt.Sprintf("%x", sha256.Sum256(data)), hashes: map[uint32]*blockState{}}
	for r.Len() > 0 {
		if len(p.states) >= 65536 {
			return errors.New("block palette exceeds 65536 entries")
		}
		fields, disk, err := readWorldNBT(r)
		if err != nil {
			return fmt.Errorf("block palette entry %d: %w", len(p.states), err)
		}
		name, _ := fields["name"].(string)
		states, _ := fields["states"].(map[string]any)
		version, _ := fields["version"].(int32)
		if len(fields) != 3 || !strings.Contains(name, ":") || states == nil || version <= 0 || len(states) > 128 || len(disk) > 16384 {
			return fmt.Errorf("invalid name, states or version at palette entry %d", len(p.states))
		}
		h := fnv.New64()
		_, _ = h.Write([]byte(name))
		b := &blockState{Name: name, States: states, Version: version, disk: disk, order: h.Sum64()}
		hash, err := b.networkHash()
		if err != nil {
			return fmt.Errorf("palette entry %d: %w", len(p.states), err)
		}
		if _, ok := p.hashes[hash]; ok {
			p.hashes[hash] = nil
		} else {
			p.hashes[hash] = b
		}
		if name == "minecraft:air" && len(states) == 0 {
			if p.air != nil {
				return errors.New("ambiguous air in block palette")
			}
			p.air = b
		}
		if !strings.HasPrefix(name, "minecraft:") {
			p.custom[name] = append(p.custom[name], b)
		}
		p.states = append(p.states, b)
	}
	sort.SliceStable(p.states, func(i, j int) bool { return p.states[i].order < p.states[j].order })
	w.palette = p
	return nil
}

type blockMode struct {
	derived     *blockPalette
	rawSequence uint64
	signature   string
	hashes      *bool
	custom      bool
	bound       bool
}

func (w *World) resolve(flow worldFlow, id uint32) *blockState {
	mode := w.modes[flow]
	p := w.paletteFor(flow)
	if p == nil || mode.hashes == nil {
		return nil
	}
	if *mode.hashes {
		s := p.hashes[id]
		if s != nil && !mode.bound && !strings.HasPrefix(s.Name, "minecraft:") {
			return nil
		}
		return s
	}
	if (mode.custom && !mode.bound) || uint64(id) >= uint64(len(p.states)) {
		return nil
	}
	return p.states[id]
}

func (w *World) writePalette(enc *json.Encoder) error {
	if w.palette == nil {
		return nil
	}
	seen := map[worldFlow]map[uint32]bool{}
	for _, s := range w.order {
		if seen[s.Flow] == nil {
			seen[s.Flow] = map[uint32]bool{}
		}
		for _, layer := range slices.Sorted(maps.Keys(s.Layers)) {
			l := s.Layers[layer]
			for i, id := range l.ids {
				if l.sources[i] == 0 || seen[s.Flow][id] {
					continue
				}
				seen[s.Flow][id] = true
				b := w.resolve(s.Flow, id)
				if err := enc.Encode(map[string]any{"kind": "world.block_state", "flow": s.Flow, "runtime_id": id, "hashed": w.modes[s.Flow].hashes, "state": b}); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
