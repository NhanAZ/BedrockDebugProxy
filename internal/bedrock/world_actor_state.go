package bedrock

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

// Decoded StartGame wraps integers beyond JSON's safe range. Do not
// substitute an entity ID or position when a capture lacks the field.
func localSpawn(data json.RawMessage) *packet.StartGame {
	var start struct {
		Fields struct {
			EntityUniqueID  json.RawMessage `json:"EntityUniqueID"`
			EntityRuntimeID json.RawMessage `json:"EntityRuntimeID"`
			PlayerPosition  []float32       `json:"PlayerPosition"`
			Pitch           float32         `json:"Pitch"`
			Yaw             float32         `json:"Yaw"`
		} `json:"fields"`
	}
	if json.Unmarshal(data, &start) != nil || len(start.Fields.PlayerPosition) != 3 {
		return nil
	}
	number := func(raw json.RawMessage) string {
		var value struct {
			Integer string `json:"$integer"`
		}
		if len(raw) > 0 && raw[0] == '{' && json.Unmarshal(raw, &value) == nil {
			return value.Integer
		}
		return string(raw)
	}
	f := start.Fields
	unique, err := strconv.ParseInt(number(f.EntityUniqueID), 10, 64)
	runtime, err2 := strconv.ParseUint(number(f.EntityRuntimeID), 10, 64)
	if err != nil || err2 != nil || unique == 0 || runtime == 0 {
		return nil
	}
	return &packet.StartGame{EntityUniqueID: unique, EntityRuntimeID: runtime, PlayerPosition: mgl32.Vec3(f.PlayerPosition), Pitch: f.Pitch, Yaw: f.Yaw}
}

type actorField struct {
	Sequence uint64 `json:"sequence"`
	Type     string `json:"type"`
	Value    any    `json:"value"`
}

type actorEffect struct {
	Sequence  uint64 `json:"sequence"`
	Tick      uint64 `json:"tick,string"`
	Duration  int32  `json:"duration"`
	Remaining int32  `json:"remaining"`
	Amplifier int32  `json:"amplifier"`
	Ambient   bool   `json:"ambient"`
	Particles bool   `json:"particles"`
}

type actorState struct {
	ownerValidAfter uint64
	Metadata        map[uint32]actorField `json:"metadata,omitempty"`
	Integers        map[uint32]actorField `json:"integer_properties,omitempty"`
	Floats          map[uint32]actorField `json:"float_properties,omitempty"`
	Owner           *int64                `json:"owner_unique_id,string,omitempty"`
	Effects         map[int32]actorEffect `json:"effects,omitempty"`
	BlockRide       *actorField           `json:"block_passenger,omitempty"`
}

func (e *worldEntity) blockRide(seq uint64, data protocol.Optional[protocol.PassengerOfBlockData]) error {
	d, ok := data.Value()
	if !ok {
		e.BlockRide = nil
		return nil
	}
	fields := map[string]any{"block": d.BlockPosition, "offset": d.Offset, "rotation": d.Rotation, "rotation_limit": d.RotationLimit, "emote_type": d.EmoteType, "block_type": strconv.FormatUint(d.BlockType, 10), "pack_uuid": d.PackUUID.String()}
	if _, err := json.Marshal(fields); err != nil {
		return fmt.Errorf("invalid block passenger: %w", err)
	}
	e.BlockRide = &actorField{seq, "block", fields}
	return nil
}

func (w *World) mergeMetadata(e *worldEntity, seq uint64, m protocol.EntityMetadata, props protocol.EntityProperties) error {
	n := len(m) + len(props.IntegerProperties) + len(props.FloatProperties)
	if n == 0 {
		return nil
	}
	if n > 1024 {
		return errors.New("too many actor data fields")
	}
	w.actorFields += n
	// Validate the complete update before mutating shared maps.
	fields := make(map[uint32]actorField, len(m))
	for key, v := range m {
		f := actorField{Sequence: seq, Value: v}
		switch x := v.(type) {
		case byte:
			f.Type = "byte"
		case int16:
			f.Type = "int16"
		case int32:
			f.Type = "int32"
		case float32:
			f.Type = "float32"
		case string:
			f.Type = "string"
		case map[string]any:
			f.Type = "nbt"
		case protocol.BlockPos:
			f.Type = "block_pos"
		case int64:
			f.Type = "int64"
			f.Value = strconv.FormatInt(x, 10)
		case mgl32.Vec3:
			f.Type = "vec3"
		default:
			return fmt.Errorf("unsupported entity metadata type %T", v)
		}
		fields[key] = f
	}
	if _, err := json.Marshal(fields); err != nil {
		return fmt.Errorf("invalid actor metadata: %w", err)
	}
	for _, p := range props.FloatProperties {
		if math.IsNaN(float64(p.Value)) || math.IsInf(float64(p.Value), 0) {
			return errors.New("non-finite entity property")
		}
	}
	if owner, ok := m[protocol.EntityDataKeyOwner]; ok {
		id, valid := owner.(int64)
		if !valid {
			return errors.New("invalid owner ID type")
		}
		e.Owner = &id
	}
	if e.Metadata == nil {
		e.Metadata = map[uint32]actorField{}
	}
	for k, v := range fields {
		e.Metadata[k] = v
	}
	if len(props.IntegerProperties) > 0 && e.Integers == nil {
		e.Integers = map[uint32]actorField{}
	}
	if len(props.FloatProperties) > 0 && e.Floats == nil {
		e.Floats = map[uint32]actorField{}
	}
	for _, p := range props.IntegerProperties {
		e.Integers[p.Index] = actorField{seq, "int32", p.Value}
	}
	for _, p := range props.FloatProperties {
		e.Floats[p.Index] = actorField{seq, "float32", p.Value}
	}
	return nil
}

func (e *worldEntity) effect(seq uint64, p *packet.MobEffect) error {
	switch p.Operation {
	case packet.MobEffectRemove:
		delete(e.Effects, p.EffectType)
	case packet.MobEffectAdd, packet.MobEffectModify:
		if e.Effects == nil {
			e.Effects = map[int32]actorEffect{}
		}
		if _, ok := e.Effects[p.EffectType]; !ok && len(e.Effects) >= 256 {
			return errors.New("too many effects on actor")
		}
		e.Effects[p.EffectType] = actorEffect{seq, p.Tick, p.Duration, p.Duration, p.Amplifier, p.Ambient, p.Particles}
	default:
		return errors.New("unknown MobEffect operation")
	}
	return nil
}

// Advance only from nonzero ticks observed in the same source. The clocks
// from two sessions need not agree, even when an actor survived the overlay.
func (w *World) finishEffects() {
	for _, idx := range w.entities {
		for _, e := range idx.byRuntime {
			for id, f := range e.Effects {
				if f.Duration < 0 || f.Tick == 0 || idx.tick <= f.Tick {
					continue
				}
				elapsed := idx.tick - f.Tick
				if elapsed >= uint64(f.Duration) {
					delete(e.Effects, id)
					continue
				}
				f.Remaining = f.Duration - int32(elapsed) //nolint:gosec // elapsed is smaller than a positive int32 duration.
				e.Effects[id] = f
			}
		}
		idx.tick = 0
	}
}

type actorLink struct {
	Sequence  uint64  `json:"sequence"`
	Vehicle   int64   `json:"vehicle_unique_id,string"`
	Rider     int64   `json:"passenger_unique_id,string"`
	Role      string  `json:"role"`
	Immediate bool    `json:"immediate"`
	Initiated bool    `json:"passenger_initiated"`
	Velocity  float32 `json:"angular_velocity"`
	ordinal   int
	source    int
}

func (idx *entityIndex) detach(id int64) {
	if old, ok := idx.links[id]; ok {
		delete(idx.riders[old.Vehicle], id)
		delete(idx.links, id)
	}
}

// A new source may send a fresh link before either endpoint respawns.
func (idx *entityIndex) unlink(id int64, through int) {
	if l, ok := idx.links[id]; ok && l.source <= through {
		idx.detach(id)
	}
	for rider := range idx.riders[id] {
		if idx.links[rider].source <= through {
			idx.detach(rider)
		}
	}
	if len(idx.riders[id]) == 0 {
		delete(idx.riders, id)
	}
}

func (w *World) link(in worldInput, idx *entityIndex, v protocol.EntityLink, ordinal int) error {
	w.actorFields++
	a, b := v.RiddenEntityUniqueID, v.RiderEntityUniqueID
	if v.Type == protocol.EntityLinkRemove {
		if old, ok := idx.links[b]; ok && old.Vehicle == a {
			idx.detach(b)
		} else {
			w.unmatched++
		}
		return nil
	}
	if v.Type != protocol.EntityLinkRider && v.Type != protocol.EntityLinkPassenger || math.IsNaN(float64(v.VehicleAngularVelocity)) || math.IsInf(float64(v.VehicleAngularVelocity), 0) {
		return errors.New("invalid actor link")
	}
	for id, depth := a, 0; ; depth++ {
		if id == b || depth >= 128 {
			return errors.New("cyclic or excessive vehicle chain")
		}
		prev, ok := idx.links[id]
		if !ok {
			break
		}
		id = prev.Vehicle
	}
	role := "rider"
	if v.Type == protocol.EntityLinkPassenger {
		role = "passenger"
	}
	idx.detach(b)
	if idx.riders[a] == nil {
		idx.riders[a] = map[int64]bool{}
	}
	idx.riders[a][b] = true
	idx.links[b] = actorLink{in.sequence, a, b, role, v.Immediate, v.RiderInitiated, v.VehicleAngularVelocity, ordinal, len(w.sources)}
	return nil
}

func (idx *entityIndex) orderedLinks() []actorLink {
	var links []actorLink
	for _, v := range idx.links {
		links = append(links, v)
	}
	slices.SortFunc(links, func(a, b actorLink) int {
		if a.source != b.source {
			return a.source - b.source
		}
		if a.Sequence < b.Sequence {
			return -1
		}
		if a.Sequence > b.Sequence {
			return 1
		}
		return a.ordinal - b.ordinal
	})
	return links
}

func (w *World) writeLinks(enc *json.Encoder) error {
	type row struct {
		Kind     string    `json:"kind"`
		Flow     worldFlow `json:"flow"`
		Resolved bool      `json:"resolved"`
		actorLink
	}
	var rows []row
	for flow, idx := range w.entities {
		for _, link := range idx.orderedLinks() {
			a, b := idx.byUnique[link.Vehicle], idx.byUnique[link.Rider]
			rows = append(rows, row{"world.entity_link", flow, a != nil && b != nil && a.Dimension == b.Dimension, link})
		}
	}
	slices.SortStableFunc(rows, func(a, b row) int {
		if a.Sequence < b.Sequence {
			return -1
		}
		if a.Sequence > b.Sequence {
			return 1
		}
		return 0
	})
	for _, r := range rows {
		if err := enc.Encode(r); err != nil {
			return err
		}
	}
	return nil
}
