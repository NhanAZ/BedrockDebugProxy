package bedrock

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"math"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/df-mc/goleveldb/leveldb"
	"github.com/sandertv/gophertunnel/minecraft/nbt"
	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

type worldEntity struct {
	Item       *observedItem                `json:"item,omitempty"`
	Equipment  map[string]observedItem      `json:"equipment,omitempty"`
	Inventory  *observedInventory           `json:"inventory,omitempty"`
	Attributes map[string]observedAttribute `json:"attributes,omitempty"`
	source     int
	Flow       worldFlow  `json:"flow"`
	Dimension  int32      `json:"dimension"`
	Unique     int64      `json:"unique_id,string"`
	Runtime    uint64     `json:"runtime_id,string"`
	Type       string     `json:"identifier"`
	Name       string     `json:"name,omitempty"`
	Position   [3]float32 `json:"position"`
	Velocity   [3]float32 `json:"velocity"`
	Pitch      float32    `json:"pitch"`
	Yaw        float32    `json:"yaw"`
	HeadYaw    float32    `json:"head_yaw"`
	First      uint64     `json:"spawn_sequence"`
	Last       uint64     `json:"sequence"`
	ItemID     int32      `json:"item_network_id,omitempty"`
	Count      uint16     `json:"item_count,omitempty"`
}

type entityIndex struct {
	byRuntime map[uint64]*worldEntity
	byUnique  map[int64]*worldEntity
}

func entityPacket(id uint32) bool {
	switch id {
	case packet.IDMobEquipment, packet.IDMobArmourEquipment, packet.IDUpdateAttributes, packet.IDTakeItemActor, packet.IDAddActor, packet.IDAddItemActor, packet.IDMoveActorAbsolute, packet.IDMoveActorDelta, packet.IDRemoveActor, packet.IDSetActorMotion, packet.IDSetActorData:
		return true
	}
	return false
}

func (w *World) entity(in worldInput, p packet.Packet) error {
	idx := w.entities[in.flow]
	if idx == nil {
		if w.entities == nil {
			w.entities = map[worldFlow]*entityIndex{}
		}
		idx = &entityIndex{map[uint64]*worldEntity{}, map[int64]*worldEntity{}}
		w.entities[in.flow] = idx
	}
	var rid uint64
	var spawn *worldEntity
	var meta protocol.EntityMetadata
	switch v := p.(type) {
	case *packet.TakeItemActor:
		item := idx.byRuntime[v.ItemEntityRuntimeID]
		if item == nil || item.Item == nil {
			w.unmatched++
			return nil
		}
		delete(idx.byUnique, item.Unique)
		delete(idx.byRuntime, item.Runtime)
		w.removed++
		return nil
	case *packet.MobEquipment:
		rid = v.EntityRuntimeID
	case *packet.MobArmourEquipment:
		rid = v.EntityRuntimeID
	case *packet.UpdateAttributes:
		rid = v.EntityRuntimeID
	case *packet.RemoveActor:
		if e := idx.byUnique[v.EntityUniqueID]; e != nil {
			if idx.byRuntime[e.Runtime] == e {
				delete(idx.byRuntime, e.Runtime)
			}
			delete(idx.byUnique, e.Unique)
			w.removed++
		} else {
			w.unmatched++
		}
		return nil
	case *packet.AddActor:
		spawn = &worldEntity{Type: v.EntityType, Unique: v.EntityUniqueID, Runtime: v.EntityRuntimeID, Position: v.Position, Velocity: v.Velocity, Pitch: v.Pitch, Yaw: v.Yaw, HeadYaw: v.HeadYaw}
		if err := w.attributes(spawn, in, v.Attributes, nil); err != nil {
			return err
		}
		meta = v.EntityMetadata
	case *packet.AddItemActor:
		spawn = &worldEntity{Type: "minecraft:item", Unique: v.EntityUniqueID, Runtime: v.EntityRuntimeID, Position: v.Position, Velocity: v.Velocity, ItemID: v.Item.Stack.NetworkID, Count: v.Item.Stack.Count}
		item := w.stack(in, &v.Item)
		spawn.Item = &item
		meta = v.EntityMetadata
	case *packet.MoveActorDelta:
		rid = v.EntityRuntimeID
	case *packet.MoveActorAbsolute:
		rid = v.EntityRuntimeID
	case *packet.SetActorMotion:
		rid = v.EntityRuntimeID
	case *packet.SetActorData:
		rid = v.EntityRuntimeID
		meta = v.EntityMetadata
	}
	var e worldEntity
	if spawn != nil {
		dim, ok := w.dimensions[in.flow]
		if !ok {
			return errors.New("entity spawn without selected dimension")
		}
		e = *spawn
		e.source = len(w.sources)
		e.Flow, e.First, e.Dimension = in.flow, in.sequence, dim
		if len(e.Type) > 256 || !strings.Contains(e.Type, ":") || !utf8.ValidString(e.Type) {
			return errors.New("invalid entity identifier")
		}
	} else {
		old := idx.byRuntime[rid]
		if old == nil {
			w.unmatched++
			return nil
		}
		e = *old
		switch v := p.(type) {
		case *packet.UpdateAttributes:
			if err := w.attributes(&e, in, nil, v.Attributes); err != nil {
				return err
			}
		case *packet.MobEquipment:
			name := "mainhand"
			if v.WindowID == protocol.WindowIDOffHand {
				name = "offhand"
			} else if v.WindowID != protocol.WindowIDInventory {
				return errors.New("unknown equipment window")
			}
			if e.Equipment == nil {
				e.Equipment = map[string]observedItem{}
			}
			e.Equipment[name] = w.stack(in, &v.NewItem)
		case *packet.MobArmourEquipment:
			if e.Equipment == nil {
				e.Equipment = map[string]observedItem{}
			}
			for name, i := range map[string]*protocol.ItemInstance{"head": &v.Helmet, "chest": &v.Chestplate, "legs": &v.Leggings, "feet": &v.Boots, "body": &v.Body} {
				e.Equipment[name] = w.stack(in, i)
			}
		case *packet.MoveActorAbsolute:
			e.Position = v.Position
			e.Pitch, e.Yaw, e.HeadYaw = v.Rotation[0], v.Rotation[1], v.Rotation[2]
		case *packet.MoveActorDelta:
			for i, opt := range []protocol.Optional[float32]{v.PositionX, v.PositionY, v.PositionZ, v.RotationX, v.RotationY, v.RotationYHead} {
				if n, ok := opt.Value(); ok {
					dest := []*float32{&e.Position[0], &e.Position[1], &e.Position[2], &e.Pitch, &e.Yaw, &e.HeadYaw}
					*dest[i] = n
				}
			}
		case *packet.SetActorMotion:
			e.Velocity = v.Velocity
		}
	}
	for _, f := range []float32{e.Position[0], e.Position[1], e.Position[2], e.Velocity[0], e.Velocity[1], e.Velocity[2], e.Yaw, e.Pitch, e.HeadYaw} {
		if math.IsNaN(float64(f)) || math.IsInf(float64(f), 0) {
			return errors.New("non-finite entity transform")
		}
	}
	if name, ok := meta[protocol.EntityDataKeyName].(string); ok {
		if len(name) > 4096 || !utf8.ValidString(name) {
			return errors.New("invalid entity name")
		}
		e.Name = strings.Clone(name)
	}
	if spawn != nil {
		if old := idx.byRuntime[e.Runtime]; old != nil {
			delete(idx.byUnique, old.Unique)
			if old.Unique != e.Unique {
				w.issue(in, "reused active entity runtime ID")
			}
		}
		if old := idx.byUnique[e.Unique]; old != nil && idx.byRuntime[old.Runtime] == old {
			delete(idx.byRuntime, old.Runtime)
		}
		e.Type = strings.Clone(e.Type)
		w.spawned++
	}
	e.Last = in.sequence
	idx.byRuntime[e.Runtime] = &e
	idx.byUnique[e.Unique] = &e
	return nil
}

func (w *World) visibleEntities() []*worldEntity {
	var result []*worldEntity
	for _, idx := range w.entities {
		for _, e := range idx.byUnique {
			result = append(result, e)
		}
	}
	slices.SortFunc(result, func(a, b *worldEntity) int {
		if a.source != b.source {
			return a.source - b.source
		}
		if a.First < b.First {
			return -1
		}
		if a.First > b.First {
			return 1
		}
		return 0
	})
	return result
}

func (w *World) writeEntities(enc *json.Encoder) error {
	for _, e := range w.visibleEntities() {
		if err := enc.Encode(struct {
			Kind string `json:"kind"`
			*worldEntity
		}{"world.entity", e}); err != nil {
			return err
		}
	}
	return nil
}

func (b *saveBuilder) indexEntities(seen map[saveColumn]bool) {
	b.entities = map[saveColumn][]*worldEntity{}
	b.report.Unmatched = b.w.unmatched
	for _, e := range b.w.visibleEntities() {
		p := e.Position
		if e.Type == "minecraft:item" && (e.Item == nil || !e.Item.storable() || e.Item.Count == 0 || e.Item.Network == 0) {
			b.report.SkippedEntities++
			b.report.OmittedItems++
			continue
		}
		if e.Flow != b.flow || e.Type == "minecraft:player" || !strings.HasPrefix(e.Type, "minecraft:") || e.Unique == 0 || float64(p[0]) > math.MaxInt32 || p[0] < math.MinInt32 || float64(p[2]) > math.MaxInt32 || p[2] < math.MinInt32 {
			b.report.SkippedEntities++
			continue
		}
		c := saveColumn{int32(math.Floor(float64(p[0]))) >> 4, int32(math.Floor(float64(p[2]))) >> 4, e.Dimension}
		low, n := biomeRange(c.dim)
		if !seen[c] || p[1] < float32(low*16) || p[1] >= float32((low+n)*16) {
			b.report.SkippedEntities++
			continue
		}
		b.entities[c] = append(b.entities[c], e)
	}
}

func (b *saveBuilder) storeEntities(batch *leveldb.Batch, c saveColumn, prefix []byte) error {
	var ids []byte
	for _, e := range b.entities[c] {
		data := struct {
			UniqueID              int64
			Identifier            string `nbt:"identifier"`
			Pos, Motion, Rotation []float32
			CustomName            string `nbt:"CustomName,omitempty"`
		}{e.Unique, e.Type, e.Position[:], e.Velocity[:], []float32{e.Yaw, e.Pitch}, e.Name}
		raw, err := nbt.MarshalEncoding(data, nbt.LittleEndian)
		if err != nil {
			return err
		}
		id := uint64(e.Unique) //nolint:gosec // Bedrock keys retain the signed actor ID bit pattern.
		raw, err = b.appendEntityData(raw, e)
		if err != nil {
			return err
		}
		batch.Put(binary.LittleEndian.AppendUint64([]byte("actorprefix"), id), raw)
		ids = binary.LittleEndian.AppendUint64(ids, id)
		b.report.Entities++
	}
	if len(ids) > 0 {
		batch.Put(append([]byte("digp"), prefix...), ids)
	}
	return nil
}
