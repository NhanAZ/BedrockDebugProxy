package bedrock

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/sandertv/gophertunnel/minecraft/nbt"
	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

func TestWorldBinaryStatePreview(t *testing.T) {
	raw := map[string]any{"properties": []any{map[string]any{"name": "demo:lit", "enum": []any{byte(0), byte(1)}}}}
	data := json.RawMessage(`{"properties":[{"name":"demo:lit","enum":{"$binary":{"preview_hex":"00","sha256":"b413f47d13ee2fe6c845b2ee141af81de858df4ec549a58b7970bb96645bc8d2","size":2}}}]}`)
	if !matchesDefinition(data, raw) {
		t.Fatal("full binary digest did not match")
	}
	if _, err := normalizeEnums(data, nil); err == nil {
		t.Fatal("accepted a partial preview")
	}
	if _, err := normalizeEnums(bytes.Replace(data, []byte(`"00"`), []byte(`"0001"`), 1), nil); err != nil {
		t.Fatal(err)
	}
	if matchesDefinition(bytes.Replace(data, []byte("b413"), []byte("a413"), 1), raw) {
		t.Fatal("accepted incorrect digest")
	}
}

func TestWorldTypedPermutations(t *testing.T) {
	for _, hashed := range []bool{false, true} {
		w := testSave(t)
		pk := &packet.StartGame{UseBlockNetworkIDHashes: hashed, PropertyData: map[string]any{}, Blocks: []protocol.BlockEntry{
			{Name: "demo:lamp", Properties: map[string]any{"properties": []any{map[string]any{"name": "demo:power", "enum": []int32{0, 1}}}}},
			{Name: "demo:slab", Properties: map[string]any{
				"properties": []any{map[string]any{"name": "demo:lit", "enum": []byte{0, 1}}},
				"traits":     []any{map[string]any{"name": "minecraft:placement_position", "enabled_states": map[string]any{"vertical_half": byte(1)}}}}},
			{Name: "demo:fence", Properties: map[string]any{"traits": []any{map[string]any{"name": "minecraft:connection", "enabled_states": int32(1)}}}},
		}}
		raw := composedInput(t, 1, pk).raw
		data, err := json.Marshal(pk.Blocks)
		if err != nil {
			t.Fatal(err)
		}
		in := worldInput{dimension: &pk.Dimension, mode: blockMode{hashes: &hashed, custom: true}}
		if err = json.Unmarshal(data, &in.blocks); err != nil {
			t.Fatal(err)
		}
		if err = w.deriveBlocks(&in, raw); err != nil {
			t.Fatal(err)
		}
		w.modes[in.flow] = in.mode
		p := in.mode.derived
		if len(p.custom["demo:lamp"]) != 2 || len(p.custom["demo:fence"]) != 16 || len(p.custom["demo:slab"]) != 4 || len(w.palette.custom) != 0 {
			t.Fatal("wrong permutation count or shared palette mutation")
		}
		if p.custom["demo:slab"][2].States["demo:lit"] != byte(1) || p.custom["demo:slab"][2].States["minecraft:vertical_half"] != "top" {
			t.Fatal("permutation order")
		}
		for i, s := range p.states {
			id := uint32(i)
			if hashed {
				id, err = s.networkHash()
				if err != nil {
					t.Fatal(err)
				}
			}
			if w.resolve(in.flow, id) != s {
				t.Fatal("resolution mismatch")
			}
			var disk map[string]any
			if err = nbt.UnmarshalEncoding(s.disk, &disk, nbt.LittleEndian); err != nil || disk["name"] != s.Name {
				t.Fatal(err, disk)
			}
		}
		if hash, err := p.custom["demo:lamp"][1].networkHash(); err != nil || hash != 2071509110 {
			t.Fatal("Dragonfly registry mismatch", hash)
		}
		if err = w.deriveBlocks(&in, raw[:len(raw)-1]); err == nil {
			t.Fatal("accepted short StartGame")
		}
		in.blocks[0].Properties = bytes.Replace(in.blocks[0].Properties, []byte("[0,1]"), []byte("[1,0]"), 1)
		if err = w.deriveBlocks(&in, raw); err == nil {
			t.Fatal("accepted conflicting definition")
		}
	}
}

func TestWorldTraitBounds(t *testing.T) {
	props := map[string]any{"traits": []any{map[string]any{"name": "minecraft:placement_direction", "enabled_states": map[string]any{"cardinal_direction": byte(1), "facing_direction": byte(1)}}}}
	if _, _, err := blockAxes(props, false); err == nil {
		t.Fatal("ambiguous order")
	}
	if _, n, err := blockAxes(props, true); err != nil || n != 24 {
		t.Fatal(n, err)
	}
	for _, invalid := range []map[string]any{
		{"traits": []any{map[string]any{"name": "demo:unknown"}}},
		{"properties": []any{map[string]any{"name": "demo:x", "enum": make([]any, 16385)}}},
		{"properties": []any{map[string]any{"name": "demo:x", "enum": []any{byte(1), byte(1)}}}},
	} {
		if _, _, err := blockAxes(invalid, false); err == nil {
			t.Fatal("invalid registry")
		}
	}
}
