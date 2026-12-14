package bedrock

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// The capture's JSON representation cannot distinguish NBT byte and int.
// Use the declaration to check coverage, and the operator's combined palette
// to supply exact tag types and permutation order within each block name.
type customEntry struct {
	Name       string          `json:"Name"`
	Properties json.RawMessage `json:"Properties"`
}

func (w *World) bindRegistry(in *worldInput, raw json.RawMessage) error {
	if bytes.Equal(bytes.TrimSpace(raw), []byte("[]")) && (w.palette == nil || len(w.palette.custom) == 0) {
		return nil
	}
	in.mode.custom = true
	if len(raw) > 4<<20 || w.registryBytes+len(raw) > 8<<20 {
		return errors.New("custom registry exceeds 4 MiB per flow or 8 MiB total")
	}
	w.registryBytes += len(raw)
	if json.Unmarshal(raw, &in.blocks) != nil || in.blocks == nil || len(in.blocks) > 8192 {
		return errors.New("missing or invalid StartGame block registry")
	}
	if w.palette == nil || len(in.blocks) != len(w.palette.custom) {
		return errors.New("custom registry requires a matching combined block palette")
	}
	seen := map[string]bool{}
	for _, entry := range in.blocks {
		states := w.palette.custom[entry.Name]
		if len(states) == 0 || seen[entry.Name] || strings.HasPrefix(entry.Name, "minecraft:") {
			return errors.New("duplicate or unmatched custom block declaration")
		}
		seen[entry.Name] = true
		if err := checkCustomStates(entry, states); err != nil {
			return fmt.Errorf("custom block %q: %w", entry.Name, err)
		}
	}
	in.mode.bound = true
	return nil
}

func checkCustomStates(entry customEntry, states []*blockState) error {
	var props struct {
		Properties []struct {
			Name string `json:"name"`
			Enum []any  `json:"enum"`
		} `json:"properties"`
		Traits []json.RawMessage `json:"traits"`
	}
	if len(entry.Properties) == 0 || entry.Properties[0] != '{' || json.Unmarshal(entry.Properties, &props) != nil || len(props.Properties) > 128 {
		return errors.New("invalid property definitions")
	}
	expected := 1
	enums := map[string]map[any]bool{}
	for _, p := range props.Properties {
		if p.Name == "" || enums[p.Name] != nil || len(p.Enum) == 0 || len(p.Enum) > 65536/expected {
			return errors.New("invalid enum dimensions")
		}
		expected *= len(p.Enum)
		values := map[any]bool{}
		for _, v := range p.Enum {
			switch v.(type) {
			case string, float64, bool:
			default:
				return errors.New("unsupported enum value")
			}
			if values[v] {
				return errors.New("duplicate enum value")
			}
			values[v] = true
		}
		enums[p.Name] = values
	}
	if len(props.Traits) == 0 && len(states) != expected {
		return errors.New("incomplete permutation count")
	}
	combos := map[string]bool{}
	for _, s := range states {
		if len(props.Traits) == 0 && len(s.States) != len(enums) {
			return errors.New("unexpected properties")
		}
		for name, allowed := range enums {
			value := s.States[name]
			switch v := value.(type) {
			case uint8:
				value = float64(v)
				if v < 2 && allowed[v == 1] {
					value = v == 1
				}
			case int16:
				value = float64(v)
			case int32:
				value = float64(v)
			}
			if !allowed[value] {
				return errors.New("state outside declared enum")
			}
		}
		key, err := json.Marshal(s.States)
		if err != nil || combos[string(key)] {
			return errors.New("duplicate permutation")
		}
		combos[string(key)] = true
	}
	return nil
}

func (w *World) writeRegistry(enc *json.Encoder) error {
	for _, in := range w.inputs {
		for _, entry := range in.blocks {
			if err := enc.Encode(map[string]any{"kind": "world.custom_block", "flow": in.flow, "sequence": in.sequence, "name": entry.Name, "properties": entry.Properties, "registered": w.modes[in.flow].bound}); err != nil {
				return err
			}
		}
	}
	return nil
}
