package bedrock

import (
	"encoding/binary"
	"maps"
	"math"
	"slices"
	"strconv"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/sandertv/gophertunnel/minecraft/nbt"
	"github.com/sandertv/gophertunnel/minecraft/protocol"
)

type diskLink struct {
	Entity int64 `nbt:"entityID"`
	Index  int32 `nbt:"linkID"`
}

type diskEffect struct {
	ID                     byte `nbt:"Id"`
	Amplifier              byte
	Duration               int32
	Ambient, ShowParticles bool
}

type diskModifier struct {
	Name                string
	Amount              float32
	Operation, Operand  int32
	UUIDMost, UUIDLeast int64
}

func (b *saveBuilder) persistentModifiers(a observedAttribute) []diskModifier {
	var out []diskModifier
	seen := make(map[uuid.UUID]int)
	for _, m := range a.Modifiers {
		if id, err := uuid.Parse(m.ID); err == nil {
			seen[id]++
		}
	}
	for _, m := range a.Modifiers {
		id, err := uuid.Parse(m.ID)
		if !m.Serializable || err != nil || id == uuid.Nil || seen[id] != 1 || !utf8.ValidString(m.Name) || len(m.Name) > 32767 || m.Operation < 0 || m.Operation > protocol.AttributeModifierOperationCap || m.Operand < 0 || m.Operand > protocol.AttributeModifierOperandCurrent {
			b.report.OmittedModifiers++
			continue
		}
		most := int64(binary.BigEndian.Uint64(id[:8]))  //nolint:gosec // Preserve the UUID bit pattern in TAG_Long.
		least := int64(binary.BigEndian.Uint64(id[8:])) //nolint:gosec // Preserve the UUID bit pattern in TAG_Long.
		out = append(out, diskModifier{m.Name, m.Amount, m.Operation, m.Operand, most, least})
		b.report.Modifiers++
	}
	return out
}

// Only create references to actors actually present in the output database.
func (b *saveBuilder) indexLinks() {
	b.placed = map[int64]*worldEntity{}
	for _, group := range b.entities {
		for _, e := range group {
			b.placed[e.Unique] = e
		}
	}
	idx := b.w.entities[b.flow]
	if idx == nil {
		return
	}
	b.links = map[int64][]diskLink{}
	links := idx.orderedLinks()
	// Keep observation order within each role. A rider takes the first seat.
	for _, role := range []string{"rider", "passenger"} {
		for _, l := range links {
			if l.Role != role {
				continue
			}
			a, r := b.placed[l.Vehicle], b.placed[l.Rider]
			if a == nil || r == nil || a.Dimension != r.Dimension || a.source != l.source || r.source != l.source || r.BlockRide != nil {
				b.report.OmittedLinks++
				continue
			}
			seats := b.links[l.Vehicle]
			b.links[l.Vehicle] = append(seats, diskLink{l.Rider, int32(len(seats))}) //nolint:gosec // Bounded by actor count.
			b.report.Links++
		}
	}
}

func (b *saveBuilder) actorNBT(dst []byte, e *worldEntity) ([]byte, error) {
	data := struct {
		Links   []diskLink   `nbt:"LinksTag,omitempty"`
		Effects []diskEffect `nbt:"ActiveEffects,omitempty"`
	}{Links: b.links[e.Unique]}
	for _, id := range slices.Sorted(maps.Keys(e.Effects)) {
		f := e.Effects[id]
		if id < 1 || id > math.MaxUint8 || f.Amplifier < math.MinInt8 || f.Amplifier > math.MaxUint8 || f.Remaining == 0 {
			b.report.OmittedEffects++
			continue
		}
		data.Effects = append(data.Effects, diskEffect{byte(id), byte(f.Amplifier), f.Remaining, f.Ambient, f.Particles}) //nolint:gosec // The original byte bits are retained after bounds checks.
		b.report.Effects++
	}
	raw, err := nbt.MarshalEncoding(data, nbt.LittleEndian)
	if err != nil {
		return nil, err
	}
	dst = append(dst, raw[3:len(raw)-1]...)
	if e.BlockRide != nil {
		b.report.OmittedBlockRides++
	}
	if e.Owner != nil && *e.Owner != -1 {
		owner := b.placed[*e.Owner]
		if owner != nil && owner != e && owner.source == e.source && e.Metadata[protocol.EntityDataKeyOwner].Sequence > owner.ownerValidAfter {
			dst = namedTag(dst, 4, "OwnerNew")
			dst = binary.LittleEndian.AppendUint64(dst, uint64(*e.Owner)) //nolint:gosec // Actor IDs retain their signed bits.
			b.report.Owners++
		} else {
			b.report.OmittedOwners++
		}
	}
	for _, field := range []struct {
		key  uint32
		name string
	}{
		{protocol.EntityDataKeyVariant, "Variant"}, {protocol.EntityDataKeyMarkVariant, "MarkVariant"}, {protocol.EntityDataKeySkinID, "SkinID"},
	} {
		if v, ok := e.Metadata[field.key].Value.(int32); ok {
			dst = namedTag(dst, 3, field.name)
			dst = binary.LittleEndian.AppendUint32(dst, uint32(v)) //nolint:gosec // TAG_Int.
		}
	}
	for _, field := range []struct {
		key  uint32
		name string
	}{
		{protocol.EntityDataKeyColorIndex, "Color"}, {protocol.EntityDataKeyColorTwoIndex, "Color2"}, {protocol.EntityDataKeyAlwaysShowNameTag, "CustomNameVisible"},
	} {
		if v, ok := e.Metadata[field.key].Value.(byte); ok {
			dst = append(namedTag(dst, 1, field.name), v)
		}
	}
	if flags, ok := e.Metadata[protocol.EntityDataKeyFlags].Value.(string); ok {
		bits, err := strconv.ParseInt(flags, 10, 64)
		if err != nil {
			return nil, err
		}
		for _, f := range []struct {
			index uint8
			name  string
		}{
			{protocol.EntityDataFlagBaby, "IsBaby"}, {protocol.EntityDataFlagTamed, "IsTamed"}, {protocol.EntityDataFlagSaddled, "Saddled"}, {protocol.EntityDataFlagChested, "Chested"}, {protocol.EntityDataFlagSitting, "Sitting"}, {protocol.EntityDataFlagSheared, "Sheared"}, {protocol.EntityDataFlagAngry, "IsAngry"}, {protocol.EntityDataFlagGliding, "IsGliding"},
		} {
			dst = append(namedTag(dst, 1, f.name), byte((bits>>f.index)&1))
		}
	}
	return dst, nil
}
