package bedrock

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/sandertv/gophertunnel/minecraft/nbt"
	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

type observedItem struct {
	CountSequence uint64   `json:"count_sequence,omitempty"`
	Sequence      uint64   `json:"sequence"`
	Network       int32    `json:"network_id"`
	Name          string   `json:"name,omitempty"`
	Count         uint16   `json:"count"`
	Damage        uint32   `json:"metadata"`
	Stack         int32    `json:"stack_network_id,omitempty"`
	Block         int32    `json:"block_runtime_id,omitempty"`
	Tag           []byte   `json:"little_endian_nbt_base64,omitempty"`
	Place         []string `json:"can_place_on,omitempty"`
	Break         []string `json:"can_destroy,omitempty"`
	Registry      uint64   `json:"registry_sequence,omitempty"`
}

type storageType struct {
	Sequence uint64 `json:"sequence"`
	Network  int32  `json:"network_id"`
	Name     string `json:"name,omitempty"`
	Registry uint64 `json:"registry_sequence,omitempty"`
}

type observedInventory struct {
	order     uint64
	Container *byte                   `json:"container_id,omitempty"`
	Dynamic   *uint32                 `json:"dynamic_container_id,omitempty"`
	Storage   *storageType            `json:"storage_item,omitempty"`
	Window    uint32                  `json:"window_id"`
	Owner     int64                   `json:"entity_unique_id,string,omitempty"`
	Opened    uint64                  `json:"opened,omitempty"`
	Closed    uint64                  `json:"closed,omitempty"`
	Full      uint64                  `json:"content_sequence,omitempty"`
	Slots     map[uint32]observedItem `json:"slots"`
}

type observedAttribute struct {
	Sequence   uint64                       `json:"sequence"`
	Current    float32                      `json:"current"`
	Min        float32                      `json:"min"`
	Max        float32                      `json:"max"`
	Default    *float32                     `json:"default,omitempty"`
	DefaultMin *float32                     `json:"default_min,omitempty"`
	DefaultMax *float32                     `json:"default_max,omitempty"`
	Modifiers  []protocol.AttributeModifier `json:"modifiers,omitempty"`
}

type itemContext struct {
	pending  map[int32]uint64
	names    map[int32]string
	registry uint64
	shield   int32
	windows  map[uint32]*observedInventory
	dynamic  map[protocol.FullContainerName]map[uint32]*observedInventory
}

func (w *World) itemContext(flow worldFlow) *itemContext {
	if w.items == nil {
		w.items = map[worldFlow]*itemContext{}
	}
	if w.items[flow] == nil {
		w.items[flow] = &itemContext{windows: map[uint32]*observedInventory{}}
	}
	return w.items[flow]
}

func itemPacket(id uint32) bool {
	switch id {
	case packet.IDContainerRegistryCleanup, packet.IDItemRegistry, packet.IDContainerOpen, packet.IDContainerClose, packet.IDInventoryContent, packet.IDInventorySlot:
		return true
	}
	return false
}

// Measure the item boundary with the normal codec. Locate the embedded disk
// compound only when present, so typed empty lists and tag order survive.
type itemReader struct {
	*protocol.Reader
	raw    []byte
	stream *bytes.Reader
	tags   map[*protocol.ItemInstance][]byte
}

func (r *itemReader) ItemInstance(item *protocol.ItemInstance) {
	start := len(r.raw) - r.stream.Len()
	r.Reader.ItemInstance(item)
	if item.Stack.NBTData == nil {
		return
	}
	b := bytes.NewReader(r.raw[start : len(r.raw)-r.stream.Len()])
	reader := protocol.NewReader(bodyReader{b}, 0, true)
	var short uint16
	var number uint32
	var net bool
	reader.Uint16(&short)
	reader.Uint16(&short)
	reader.Varuint32(&number)
	reader.Bool(&net)
	if net {
		reader.Varuint32(&number)
	}
	reader.Varuint32(&number)
	var data []byte
	reader.ByteSlice(&data)
	if b.Len() != 0 || len(data) < 3 {
		panic("invalid item data")
	}
	offset := 2
	if data[0] == 255 && data[1] == 255 {
		offset++
	}
	tag := data[offset:]
	buf := bytes.NewBuffer(tag)
	var m map[string]any
	if err := nbt.NewDecoderWithEncoding(buf, nbt.LittleEndian).Decode(&m); err != nil {
		panic(err)
	}
	tag = tag[:len(tag)-buf.Len()]
	if len(tag) < 4 || len(tag) > 1<<20 || tag[0] != 10 || tag[1] != 0 || tag[2] != 0 {
		panic("invalid item tag")
	}
	r.tags[item] = bytes.Clone(tag)
}

func (w *World) stack(in worldInput, i *protocol.ItemInstance) observedItem {
	s := i.Stack
	ctx := w.itemContext(in.flow)
	w.itemCount++
	if s.NetworkID != 0 && s.Count != 0 && ctx.names[s.NetworkID] == "" {
		w.unresolvedItems++
	}
	return observedItem{Sequence: in.sequence, Network: s.NetworkID, Name: ctx.names[s.NetworkID], Count: s.Count, Damage: s.MetadataValue, Stack: i.StackNetworkID, Block: s.BlockRuntimeID, Tag: in.tags[i], Place: s.CanBePlacedOn, Break: s.CanBreak, Registry: ctx.registry}
}

func (w *World) inventory(in worldInput, p packet.Packet) error {
	c := w.itemContext(in.flow)
	var window uint32
	var full *packet.InventoryContent
	var slot *packet.InventorySlot
	var name protocol.FullContainerName
	var storage protocol.ItemInstance
	switch v := p.(type) {
	case *packet.ItemRegistry:
		c.names = nil
		c.registry = 0
		c.shield = 0
		names := map[int32]string{}
		var shield int32
		for _, entry := range v.Items {
			id := int32(entry.RuntimeID)
			if names[id] != "" || len(entry.Name) > 512 || !utf8.ValidString(entry.Name) || !strings.Contains(entry.Name, ":") {
				return errors.New("ambiguous or invalid item registry")
			}
			names[id] = entry.Name
			if entry.Name == "minecraft:shield" {
				shield = id
			}
		}
		c.names, c.registry, c.shield = names, in.sequence, shield
		return nil
	case *packet.ContainerRegistryCleanup:
		for _, removed := range v.RemovedContainers {
			for _, inv := range c.dynamic[removed] {
				if inv.Closed == 0 {
					inv.Closed = in.sequence
				}
			}
		}
		return nil
	case *packet.ContainerOpen:
		window = uint32(v.WindowID)
		inv := &observedInventory{order: in.sequence, Window: window, Opened: in.sequence, Slots: map[uint32]observedItem{}}
		c.windows[window] = inv
		switch v.ContainerType {
		case protocol.ContainerTypeCartChest, protocol.ContainerTypeCartHopper, protocol.ContainerTypeHorse, protocol.ContainerTypeChestBoat:
			if window == protocol.WindowIDInventory || window == protocol.WindowIDOffHand || window == protocol.WindowIDArmour || window == protocol.WindowIDUI {
				return errors.New("entity container uses reserved window")
			}
			inv.Owner = v.ContainerEntityUniqueID
		}
		return nil
	case *packet.ContainerClose:
		if inv := c.windows[uint32(v.WindowID)]; inv != nil {
			inv.Closed = in.sequence
		}
		return nil
	case *packet.InventorySlot:
		window, slot = v.WindowID, v
		name, _ = v.Container.Value()
		storage, _ = v.StorageItem.Value()
		if slot.Slot >= 4096 {
			return errors.New("inventory slot exceeds 4095")
		}
	case *packet.InventoryContent:
		window, full = v.WindowID, v
		name, storage = v.Container, v.StorageItem
		if len(full.Content) > 4096 {
			return errors.New("inventory exceeds 4096 slots")
		}
	}
	if window > 255 {
		return errors.New("inventory window exceeds byte range")
	}
	// A dynamic container may share a window with an actor or player.
	// Preserve an explicitly present zero dynamic ID.
	windows := c.windows
	dynamicID, dynamic := name.DynamicContainerID.Value()
	if dynamic {
		if c.dynamic == nil {
			c.dynamic = make(map[protocol.FullContainerName]map[uint32]*observedInventory)
		}
		if c.dynamic[name] == nil {
			if len(c.dynamic) >= 4096 {
				return errors.New("too many dynamic container names in one flow")
			}
			c.dynamic[name] = map[uint32]*observedInventory{}
		}
		windows = c.dynamic[name]
	} else if storage.Stack.NetworkID != 0 {
		return errors.New("storage item without a dynamic container ID")
	}
	inv := windows[window]
	if inv == nil || inv.Closed != 0 {
		inv = &observedInventory{order: in.sequence, Window: window, Slots: map[uint32]observedItem{}}
		windows[window] = inv
		if dynamic {
			inv.Container, inv.Dynamic = &name.ContainerID, &dynamicID
		}
	}
	if !dynamic {
		if full != nil {
			inv.Container = &name.ContainerID
		} else if _, ok := slot.Container.Value(); ok && inv.Container == nil {
			inv.Container = &name.ContainerID
		}
	}
	if dynamic && storage.Stack.NetworkID != 0 {
		// The storage item identifies a type. Its stack data is not content.
		inv.Storage = &storageType{Sequence: in.sequence, Network: storage.Stack.NetworkID, Registry: c.registry, Name: c.names[storage.Stack.NetworkID]}
	} else if full != nil {
		inv.Storage = nil
	}
	if full != nil {
		inv.Full = in.sequence
		clear(inv.Slots)
		for j := range full.Content {
			inv.Slots[uint32(j)] = w.stack(in, &full.Content[j])
		}
	} else {
		inv.Slots[slot.Slot] = w.stack(in, &slot.NewItem)
	}
	if inv.Owner != 0 {
		idx := w.entities[in.flow]
		if idx == nil || idx.byUnique[inv.Owner] == nil {
			return fmt.Errorf("unmatched inventory owner %d", inv.Owner)
		}
		e := idx.byUnique[inv.Owner]
		if idx.byRuntime[e.Runtime] != e {
			return errors.New("inventory owner outside current source")
		}
		if e.First > inv.Opened {
			return errors.New("inventory window predates the observed owner")
		}
		e.Inventory = inv
		e.Last = in.sequence
	}
	return nil
}

func (w *World) writeInventories(enc *json.Encoder) error {
	type row struct {
		Kind string    `json:"kind"`
		Flow worldFlow `json:"flow"`
		*observedInventory
	}
	var rows []row
	for flow, c := range w.items {
		for _, group := range c.dynamic {
			for _, inv := range group {
				rows = append(rows, row{"world.inventory", flow, inv})
			}
		}
		for _, inv := range c.windows {
			rows = append(rows, row{"world.inventory", flow, inv})
		}
	}
	slices.SortFunc(rows, func(a, b row) int {
		if a.order < b.order {
			return -1
		}
		if a.order > b.order {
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

func (w *World) attributes(e *worldEntity, in worldInput, base []protocol.AttributeValue, updates []protocol.Attribute) error {
	if len(base)+len(updates) > 256 {
		return errors.New("too many actor attributes")
	}
	next := make(map[string]observedAttribute, len(e.Attributes))
	for key, value := range e.Attributes {
		next[key] = value
	}
	for i := 0; i < len(base)+len(updates); i++ {
		var v protocol.AttributeValue
		a := observedAttribute{Sequence: in.sequence}
		if i < len(base) {
			v = base[i]
		} else {
			update := &updates[i-len(base)]
			v = update.AttributeValue
			a.Default, a.DefaultMin, a.DefaultMax = &update.Default, &update.DefaultMin, &update.DefaultMax
			a.Modifiers = update.Modifiers
		}
		a.Current, a.Min, a.Max = v.Value, v.Min, v.Max
		if len(v.Name) > 256 || v.Name == "" || !utf8.ValidString(v.Name) || len(a.Modifiers) > 256 {
			return errors.New("invalid actor attribute")
		}
		for _, f := range []*float32{&a.Current, &a.Min, &a.Max, a.Default, a.DefaultMin, a.DefaultMax} {
			if f != nil && (math.IsInf(float64(*f), 0) || math.IsNaN(float64(*f))) {
				return errors.New("non-finite attribute")
			}
		}
		for _, m := range a.Modifiers {
			if math.IsInf(float64(m.Amount), 0) || math.IsNaN(float64(m.Amount)) {
				return errors.New("non-finite modifier")
			}
		}
		next[v.Name] = a
		w.itemCount += 1 + len(a.Modifiers)
	}
	if len(next) > 256 {
		return errors.New("too many distinct actor attributes")
	}
	e.Attributes = next
	return nil
}
