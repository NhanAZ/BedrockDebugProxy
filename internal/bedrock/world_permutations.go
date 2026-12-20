package bedrock

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"maps"
	"slices"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/NhanAZ/BedrockEngineeringSuite/internal/capture"
	"github.com/sandertv/gophertunnel/minecraft/nbt"
	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

type registryBody struct {
	sequence uint64
	ref      *capture.BlobRef
}

type definitionReader struct {
	*protocol.Reader
	stream *bytes.Reader
}

func (r *definitionReader) NBT(m *map[string]any, encoding nbt.Encoding) {
	if encoding != nbt.NetworkLittleEndian {
		panic("unexpected registry encoding")
	}
	data, _, err := readWorldNBT(r.stream)
	if err != nil {
		panic(err)
	}
	*m = data
}

func typedDefinitions(raw []byte) (pk packet.StartGame, err error) {
	defer func() {
		if recover() != nil {
			err = errors.New("malformed or over-limit raw StartGame")
		}
	}()
	stream := bytes.NewReader(raw)
	pk.Marshal(&definitionReader{protocol.NewReader(bodyReader{stream}, 0, true), stream})
	if stream.Len() != 0 {
		return pk, errors.New("trailing StartGame bytes")
	}
	return pk, nil
}

type stateAxis struct {
	name   string
	values []any
}

func traitValues(name string) []any {
	switch name {
	case "minecraft:cardinal_direction":
		return []any{"north", "east", "south", "west"}
	case "minecraft:facing_direction", "minecraft:block_face":
		return []any{"north", "east", "south", "west", "down", "up"}
	case "minecraft:vertical_half":
		return []any{"top", "bottom"}
	case "minecraft:corner_and_cardinal_direction":
		return []any{"inner_left", "inner_right", "outer_left", "outer_right", "none"}
	}
	return nil
}

func blockAxes(props map[string]any, hashed bool) ([]stateAxis, int, error) {
	seen := map[string]bool{}
	var axes []stateAxis
	total := 1
	add := func(name string, values []any) error {
		if name == "" || len(name) > 512 || len(axes) >= 128 || seen[name] || len(values) == 0 || len(values) > 16384/total {
			return errors.New("invalid or excessive permutation dimensions")
		}
		unique := map[any]bool{}
		for _, v := range values {
			switch x := v.(type) {
			case string:
				if len(x) > 4096 {
					return errors.New("oversized enum string")
				}
			case byte, int32, int16:
			default:
				return errors.New("unsupported enum type")
			}
			if unique[v] {
				return errors.New("duplicate enum value")
			}
			unique[v] = true
		}
		seen[name] = true
		total *= len(values)
		axes = append(axes, stateAxis{name, values})
		return nil
	}
	for _, key := range []string{"properties", "traits"} {
		raw, exists := props[key]
		if !exists {
			continue
		}
		list, ok := raw.([]any)
		if !ok {
			return nil, 0, errors.New("expected a list of block properties or traits")
		}
		for _, v := range list {
			fields, _ := v.(map[string]any)
			name, _ := fields["name"].(string)
			if key == "properties" {
				values, _ := fields["enum"].([]any)
				if err := add(name, values); err != nil {
					return nil, 0, err
				}
				continue
			}
			enabled := fields["enabled_states"]
			if name == "minecraft:connection" {
				if flag, ok := enabled.(int32); !ok || flag != 1 {
					return nil, 0, errors.New("unsupported connection trait")
				}
				for _, side := range []string{"north", "south", "west", "east"} {
					k := "minecraft:connection_" + side
					if !seen[k] {
						if err := add(k, []any{byte(0), byte(1)}); err != nil {
							return nil, 0, err
						}
					}
				}
				continue
			}
			flags, ok := enabled.(map[string]any)
			if !ok || (name != "minecraft:placement_direction" && name != "minecraft:placement_position") {
				return nil, 0, errors.New("unsupported trait or state encoding")
			}
			added := 0
			for _, key := range slices.Sorted(maps.Keys(flags)) {
				flag, ok := flags[key].(byte)
				if !ok || flag > 1 {
					return nil, 0, errors.New("invalid trait switch")
				}
				if flag == 0 {
					continue
				}
				k := "minecraft:" + strings.TrimPrefix(key, "minecraft:")
				if seen[k] {
					continue
				}
				positionState := k == "minecraft:vertical_half" || k == "minecraft:block_face"
				if (name == "minecraft:placement_position") != positionState {
					return nil, 0, errors.New("trait state mismatch")
				}
				if err := add(k, traitValues(k)); err != nil {
					return nil, 0, err
				}
				added++
			}
			if added > 1 && !hashed {
				return nil, 0, errors.New("ambiguous indexed trait order, supply a combined palette")
			}
		}
	}
	return axes, total, nil
}

// packetview hashes byte lists and may show only a prefix. Match the
// full typed bytes against the digest. Never expand an incomplete preview.
func normalizeEnums(data json.RawMessage, raw map[string]any) (map[string]any, error) {
	var decoded map[string]any
	if json.Unmarshal(data, &decoded) != nil || decoded == nil {
		return nil, errors.New("invalid declaration")
	}
	props, _ := decoded["properties"].([]any)
	actual, _ := raw["properties"].([]any)
	for j, prop := range props {
		p, _ := prop.(map[string]any)
		var vals []byte
		switch v := p["enum"].(type) {
		case string:
			var err error
			vals, err = base64.StdEncoding.DecodeString(v)
			if err != nil {
				return nil, err
			}
		case map[string]any:
			summary, _ := v["$binary"].(map[string]any)
			if j < len(actual) {
				def, _ := actual[j].(map[string]any)
				values, _ := def["enum"].([]any)
				for _, elem := range values {
					n, ok := elem.(byte)
					if !ok {
						return nil, errors.New("binary enum type mismatch")
					}
					vals = append(vals, n)
				}
			} else {
				text, _ := summary["preview_hex"].(string)
				var err error
				vals, err = hex.DecodeString(text)
				if err != nil {
					return nil, err
				}
			}
			if summary["size"] != float64(len(vals)) || summary["sha256"] != fmt.Sprintf("%x", sha256.Sum256(vals)) {
				return nil, errors.New("incomplete or mismatched byte enum")
			}
		default:
			continue
		}
		values := make([]any, len(vals))
		for i, n := range vals {
			values[i] = n
		}
		p["enum"] = values
	}
	return decoded, nil
}

func matchesDefinition(data json.RawMessage, raw map[string]any) bool {
	decoded, err := normalizeEnums(data, raw)
	if err != nil {
		return false
	}
	for _, k := range []string{"properties", "traits"} {
		a, err := json.Marshal(decoded[k])
		b, err2 := json.Marshal(raw[k])
		if err != nil || err2 != nil || !bytes.Equal(a, b) {
			return false
		}
	}
	return true
}

func (w *World) deriveBlocks(in *worldInput, raw []byte) error {
	pk, err := typedDefinitions(raw)
	if err != nil {
		return err
	}
	if len(pk.Blocks) != len(in.blocks) || in.mode.hashes == nil || pk.UseBlockNetworkIDHashes != *in.mode.hashes || in.dimension == nil || *in.dimension != pk.Dimension {
		return errors.New("raw and decoded StartGame disagree")
	}
	p := &blockPalette{digest: w.palette.digest, states: slices.Clone(w.palette.states), hashes: maps.Clone(w.palette.hashes), air: w.palette.air, custom: map[string][]*blockState{}}
	digest := sha256.New()
	for j, entry := range pk.Blocks {
		name := entry.Name
		if name != in.blocks[j].Name || !strings.Contains(name, ":") || strings.HasPrefix(name, "minecraft:") || len(name) > 512 || !utf8.ValidString(name) || p.custom[name] != nil {
			return errors.New("duplicate or invalid custom block name")
		}
		if !matchesDefinition(in.blocks[j].Properties, entry.Properties) {
			return errors.New("raw and decoded custom states disagree")
		}
		axes, n, err := blockAxes(entry.Properties, pk.UseBlockNetworkIDHashes)
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		if n > 65536-len(p.states) || n > 16384-w.generatedCount {
			return errors.New("too many derived block states")
		}
		order := fnv.New64()
		_, _ = order.Write([]byte(name))
		for i := 0; i < n; i++ {
			state := &blockState{Name: name, States: map[string]any{}, Version: 18168865, order: order.Sum64()}
			ordinal := i
			for a := len(axes) - 1; a >= 0; a-- {
				axis := axes[a]
				state.States[axis.name] = axis.values[ordinal%len(axis.values)]
				ordinal /= len(axis.values)
			}
			encoded, err := state.canonical()
			if err != nil {
				return err
			}
			disk := namedTag(encoded[:len(encoded)-1], 3, "version")
			state.disk = append(binary.LittleEndian.AppendUint32(disk, 18168865), 0)
			w.generatedCount++
			w.generatedBytes += len(state.disk)
			if len(state.disk) > 16384 || w.generatedBytes > 16<<20 {
				return errors.New("derived palette exceeds state or byte limits")
			}
			_, _ = digest.Write(state.disk)
			id, err := state.networkHash()
			if err != nil {
				return err
			}
			if _, found := p.hashes[id]; found {
				return errors.New("custom block hash collision")
			}
			p.hashes[id] = state
			p.states = append(p.states, state)
			p.custom[name] = append(p.custom[name], state)
		}
	}
	sort.SliceStable(p.states, func(i, j int) bool { return p.states[i].order < p.states[j].order })
	in.mode.derived = p
	in.mode.bound = true
	in.mode.signature = fmt.Sprintf("%x", digest.Sum(nil))
	return nil
}

func (w *World) autoRegistry(in *worldInput, c *capture.Cursor) error {
	source := w.rawStarts[in.flow]
	if source.ref == nil || source.ref.Size > 8<<20 || source.ref.Representation != "bedrock_packet_payload" {
		return errors.New("custom registry requires selected raw StartGame or a combined block palette")
	}
	if w.generatedFlows >= 8 {
		return errors.New("too many automatically derived registries")
	}
	w.generatedFlows++
	data, err := c.Blob(*source.ref, 8<<20)
	if err != nil {
		return err
	}
	in.mode.rawSequence = source.sequence
	return w.deriveBlocks(in, data)
}

func (w *World) paletteFor(flow worldFlow) *blockPalette {
	if p := w.modes[flow].derived; p != nil {
		return p
	}
	return w.palette
}

func (w *World) registryRow(in worldInput, entry customEntry) map[string]any {
	mode := w.modes[in.flow]
	row := map[string]any{"kind": "world.custom_block", "flow": in.flow, "sequence": in.sequence, "name": entry.Name, "properties": json.RawMessage(entry.Properties), "registered": mode.bound}
	if mode.derived != nil {
		row["raw_sequence"] = mode.rawSequence
		row["permutations"] = len(mode.derived.custom[entry.Name])
		row["derived_sha256"] = mode.signature
	}
	return row
}
