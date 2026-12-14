package bedrock

import (
	"encoding/binary"
	"errors"
	"maps"
	"math"
	"slices"

	"github.com/sandertv/gophertunnel/minecraft/nbt"
)

func (i observedItem) storable() bool {
	if i.Count == 0 || i.Network == 0 {
		return true
	}
	return i.Name != "" && i.Name != "minecraft:air" && i.Count <= math.MaxUint8 && i.Damage <= math.MaxUint16
}

// The field names here are fixed disk keys. Both the item and the actor
// encoders below return an unnamed little-endian compound.
func namedTag(dst []byte, kind byte, name string) []byte {
	dst = append(dst, kind)
	dst = binary.LittleEndian.AppendUint16(dst, uint16(len(name))) //nolint:gosec // Fixed disk keys.
	return append(dst, name...)
}

func (b *saveBuilder) itemNBT(dst []byte, i observedItem, slot *uint32) ([]byte, error) {
	if !i.storable() {
		b.report.OmittedItems++
		i = observedItem{}
	}
	if i.Network == 0 || i.Count == 0 {
		i = observedItem{}
	}
	data := struct {
		Name       string
		Count      byte
		Damage     int16
		CanPlaceOn []string `nbt:"CanPlaceOn,omitempty"`
		CanDestroy []string `nbt:"CanDestroy,omitempty"`
	}{i.Name, byte(i.Count), int16(i.Damage), i.Place, i.Break} //nolint:gosec // storable checks the byte and short bit widths.
	raw, err := nbt.MarshalEncoding(data, nbt.LittleEndian)
	if err != nil {
		return nil, err
	}
	dst = append(dst, raw[3:len(raw)-1]...)
	if slot != nil {
		dst = namedTag(dst, 1, "Slot")
		dst = append(dst, byte(*slot)) //nolint:gosec // Caller filters slots over 255.
	}
	if len(i.Tag) != 0 {
		dst = namedTag(dst, 10, "tag")
		dst = append(dst, i.Tag[3:]...)
	}
	return append(dst, 0), nil
}

func listHeader(dst []byte, name string, count int) []byte {
	dst = namedTag(dst, 9, name)
	dst = append(dst, 10)
	return binary.LittleEndian.AppendUint32(dst, uint32(count)) //nolint:gosec // Lists are bounded to 4096 entries.
}

func (b *saveBuilder) appendEntityData(raw []byte, e *worldEntity) ([]byte, error) {
	dst := raw[:len(raw)-1]
	var err error
	if e.Item != nil {
		dst = namedTag(dst, 10, "Item")
		dst, err = b.itemNBT(dst, *e.Item, nil)
		if err != nil {
			return nil, err
		}
		b.report.DroppedItems++
	}
	for _, group := range []struct {
		name  string
		slots []string
	}{
		{"Armor", []string{"head", "chest", "legs", "feet"}},
		{"Mainhand", []string{"mainhand"}}, {"Offhand", []string{"offhand"}}, {"Body", []string{"body"}},
	} {
		if _, ok := e.Equipment[group.slots[0]]; !ok {
			continue
		}
		dst = listHeader(dst, group.name, len(group.slots))
		for _, key := range group.slots {
			dst, err = b.itemNBT(dst, e.Equipment[key], nil)
			if err != nil {
				return nil, err
			}
		}
	}
	if e.Inventory != nil {
		var occupied []uint32
		for _, slot := range slices.Sorted(maps.Keys(e.Inventory.Slots)) {
			i := e.Inventory.Slots[slot]
			if i.Network == 0 || i.Count == 0 {
				continue
			}
			if slot > 255 || !i.storable() {
				b.report.OmittedItems++
				continue
			}
			occupied = append(occupied, slot)
		}
		dst = listHeader(dst, "ChestItems", len(occupied))
		for _, slot := range occupied {
			dst, err = b.itemNBT(dst, e.Inventory.Slots[slot], &slot)
			if err != nil {
				return nil, err
			}
		}
	}
	if len(e.Attributes) > 0 {
		dst = listHeader(dst, "Attributes", len(e.Attributes))
		for _, name := range slices.Sorted(maps.Keys(e.Attributes)) {
			a := e.Attributes[name]
			attr := struct {
				Name              string
				Current, Min, Max float32
				Modifiers         []diskModifier `nbt:"Modifiers,omitempty"`
			}{name, a.Current, a.Min, a.Max, b.persistentModifiers(a)}
			data, err := nbt.MarshalEncoding(attr, nbt.LittleEndian)
			if err != nil {
				return nil, err
			}
			dst = append(dst, data[3:len(data)-1]...)
			if a.DefaultMin != nil {
				dst = namedTag(dst, 5, "DefaultMin")
				dst = binary.LittleEndian.AppendUint32(dst, math.Float32bits(*a.DefaultMin))
				dst = namedTag(dst, 5, "DefaultMax")
				dst = binary.LittleEndian.AppendUint32(dst, math.Float32bits(*a.DefaultMax))
			}
			dst = append(dst, 0)
			b.report.AttributeCount++

		}
	}
	dst, err = b.actorNBT(dst, e)
	if err != nil {
		return nil, err
	}
	if len(dst) > 8<<20 {
		return nil, errors.New("actor NBT exceeds 8 MiB")
	}
	return append(dst, 0), nil
}
