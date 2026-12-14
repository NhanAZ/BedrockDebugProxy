package bedrock

import (
	"bytes"
	"encoding/json"
	"math"
	"testing"

	"github.com/sandertv/gophertunnel/minecraft/nbt"
	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

func TestWorldDynamicContainerIsolation(t *testing.T) {
	w := testSave(t)
	w.dimensions[worldFlow{}] = 0
	name := protocol.FullContainerName{ContainerID: 3, DynamicContainerID: protocol.Option(uint32(0))}
	other := name
	other.ContainerID++
	apple := protocol.ItemInstance{Stack: protocol.ItemStack{ItemType: protocol.ItemType{NetworkID: -12}, Count: 1}}
	bundle := protocol.ItemInstance{Stack: protocol.ItemStack{ItemType: protocol.ItemType{NetworkID: 23}, Count: 1}}
	packets := []packet.Packet{
		&packet.ItemRegistry{Items: []protocol.ItemEntry{{Name: "demo:fruit", RuntimeID: -12, Data: map[string]any{}}, {Name: "minecraft:bundle", RuntimeID: 23, Data: map[string]any{}}}},
		&packet.AddActor{EntityType: "minecraft:donkey", EntityUniqueID: 4, EntityRuntimeID: 12},
		&packet.ContainerOpen{WindowID: 3, ContainerType: protocol.ContainerTypeHorse, ContainerEntityUniqueID: 4},
		&packet.InventoryContent{WindowID: 3, Content: []protocol.ItemInstance{apple}},
		&packet.InventoryContent{WindowID: 3, Container: name, Content: []protocol.ItemInstance{apple, apple}, StorageItem: bundle},
		&packet.InventorySlot{WindowID: 3, Container: protocol.Option(name), Slot: 0},
		&packet.InventorySlot{WindowID: 3, Container: protocol.Option(other), Slot: 1, NewItem: apple},
		&packet.ContainerRegistryCleanup{RemovedContainers: []protocol.FullContainerName{name}},
	}
	for j, p := range packets {
		if err := w.apply(composedInput(t, uint64(j+1), p)); err != nil {
			t.Fatalf("%T %v", p, err)
		}
	}
	c := w.items[worldFlow{}]
	inv := c.dynamic[name][3]
	e := w.entities[worldFlow{}].byUnique[4]
	if inv.Storage.Name != "minecraft:bundle" || inv.Closed != 8 || inv.Slots[0].Count != 0 || inv.Slots[1].Name != "demo:fruit" || c.dynamic[other][3].Closed != 0 || e.Inventory.Slots[0].Count != 1 || e.Last != 4 {
		t.Fatal("container crossover")
	}
	var out bytes.Buffer
	if err := w.writeInventories(json.NewEncoder(&out)); err != nil || bytes.Count(out.Bytes(), []byte(`"dynamic_container_id":0`)) != 2 {
		t.Fatal(err, out.String())
	}
	if err := w.apply(composedInput(t, 9, packets[5])); err != nil || len(c.dynamic[name][3].Slots) != 1 {
		t.Fatal("retained stale contents", err)
	}
	if err := w.apply(composedInput(t, 10, packets[1])); err != nil {
		t.Fatal(err)
	}
	if err := w.apply(composedInput(t, 11, packets[3])); err == nil || w.entities[worldFlow{}].byUnique[4].Inventory != nil {
		t.Fatal("reused entity inherited stale window")
	}
}

func TestWorldActorInventory(t *testing.T) {
	w := testSave(t)
	w.dimensions[worldFlow{}] = 0
	item := protocol.ItemInstance{Stack: protocol.ItemStack{ItemType: protocol.ItemType{NetworkID: 13, MetadataValue: 8}, Count: 2, NBTData: map[string]any{"display": map[string]any{"Name": "Fruit"}, "values": [3]int32{1, 2, 3}}}}
	packets := []packet.Packet{
		&packet.ItemRegistry{Items: []protocol.ItemEntry{{Name: "minecraft:apple", RuntimeID: 13, Data: map[string]any{}}}},
		&packet.AddActor{EntityType: "minecraft:donkey", EntityRuntimeID: 5, EntityUniqueID: 17, Position: [3]float32{-1, 3, 0}, Attributes: []protocol.AttributeValue{{Name: "minecraft:health", Value: 12, Max: 20}, {Name: "minecraft:movement", Value: 1, Max: 2}}},
		&packet.UpdateAttributes{EntityRuntimeID: 5, Attributes: []protocol.Attribute{{AttributeValue: protocol.AttributeValue{Name: "minecraft:health", Value: 16, Max: 20}, DefaultMax: 20, Default: 18, Modifiers: []protocol.AttributeModifier{{ID: "a", Name: "boost", Amount: 1}}}}},
		&packet.MobEquipment{EntityRuntimeID: 5, NewItem: item},
		&packet.MobEquipment{EntityRuntimeID: 5, WindowID: protocol.WindowIDOffHand, NewItem: item},
		&packet.MobArmourEquipment{EntityRuntimeID: 5, Helmet: item, Boots: item, Body: item},
		&packet.ContainerOpen{WindowID: 3, ContainerType: protocol.ContainerTypeHorse, ContainerEntityUniqueID: 17},
		&packet.InventoryContent{WindowID: 3, Content: []protocol.ItemInstance{item, item}},
		&packet.InventorySlot{WindowID: 3, Slot: 0},
		&packet.InventorySlot{WindowID: 3, Slot: 2, NewItem: item},
		&packet.ContainerClose{WindowID: 3},
		&packet.InventorySlot{WindowID: 3, Slot: 1},
		&packet.InventorySlot{WindowID: protocol.WindowIDInventory, Slot: 0, NewItem: item},
		&packet.AddItemActor{EntityRuntimeID: 7, EntityUniqueID: 19, Position: [3]float32{-1, 3, 0}, Item: item},
	}
	for i, p := range packets {
		if err := w.apply(composedInput(t, uint64(i+1), p)); err != nil {
			t.Fatalf("%T %v", p, err)
		}
	}
	e := w.entities[worldFlow{}].byUnique[17]
	if e.Inventory == nil || e.Inventory.Closed != 11 || e.Inventory.Slots[0].Count != 0 || e.Inventory.Slots[1].Name != "minecraft:apple" || e.Attributes["minecraft:health"].Current != 16 || len(e.Attributes) != 2 || len(e.Equipment) != 7 {
		t.Fatalf("state %#v", e)
	}
	var out bytes.Buffer
	if err := w.writeInventories(json.NewEncoder(&out)); err != nil || !bytes.Contains(out.Bytes(), []byte(`"window_id":0`)) {
		t.Fatal(err, out.String())
	}
	b, err := w.prepareSave()
	if err != nil {
		t.Fatal(err)
	}
	if len(b.entities[saveColumn{-1, 0, 0}]) != 2 {
		t.Fatal("drop absent")
	}
	raw, err := b.appendEntityData([]byte{10, 0, 0, 0}, e)
	if err != nil {
		t.Fatal(err)
	}
	var disk struct {
		Armor, Mainhand, Offhand, Body, ChestItems []struct {
			Name                   string
			Damage                 int16
			Count, Slot            byte
			CanPlaceOn, CanDestroy []string
			Tag                    map[string]any `nbt:"tag"`
		}
		Attributes []struct {
			Name                                      string
			Current, Min, Max, DefaultMin, DefaultMax float32
		}
	}
	if err = nbt.UnmarshalEncoding(raw, &disk, nbt.LittleEndian); err != nil {
		t.Fatal(err)
	}
	if len(disk.Armor) != 4 || disk.Armor[3].Name != "minecraft:apple" || disk.Mainhand[0].Damage != 8 || disk.Offhand[0].Count != 2 || disk.Body[0].Name != "minecraft:apple" || len(disk.ChestItems) != 2 || disk.ChestItems[1].Slot != 2 || disk.ChestItems[0].Tag["values"] != [3]int32{1, 2, 3} || disk.Attributes[0].Current != 16 || b.report.OmittedModifiers != 1 {
		t.Fatalf("disk %+v", disk)
	}
	drop := w.entities[worldFlow{}].byUnique[19]
	raw, err = b.appendEntityData([]byte{10, 0, 0, 0}, drop)
	if err != nil {
		t.Fatal(err)
	}
	var stack struct {
		Item struct {
			Name                   string
			Count                  byte
			Damage                 int16
			CanPlaceOn, CanDestroy []string
			Tag                    map[string]any `nbt:"tag"`
		}
	}
	if err = nbt.UnmarshalEncoding(raw, &stack, nbt.LittleEndian); err != nil || stack.Item.Name != "minecraft:apple" || stack.Item.Count != 2 {
		t.Fatal(err, stack)
	}
	if err = w.apply(composedInput(t, 15, &packet.TakeItemActor{ItemEntityRuntimeID: 7})); err != nil || len(w.visibleEntities()) != 1 {
		t.Fatal(err, "item pickup")
	}
	if err = w.apply(composedInput(t, 16, &packet.UpdateAttributes{EntityRuntimeID: 5, Attributes: []protocol.Attribute{{AttributeValue: protocol.AttributeValue{Name: "minecraft:health", Value: float32(math.NaN())}}}})); err == nil || e.Attributes["minecraft:health"].Current != 16 {
		t.Fatal("accepted bad attribute")
	}
	if err = w.apply(composedInput(t, 17, &packet.InventorySlot{WindowID: 1, Slot: math.MaxUint32})); err == nil {
		t.Fatal("huge slot")
	}
	if err = w.apply(composedInput(t, 18, &packet.ItemRegistry{Items: []protocol.ItemEntry{{RuntimeID: 1, Name: "demo:a", Data: map[string]any{}}, {RuntimeID: 1, Name: "demo:b", Data: map[string]any{}}}})); err == nil {
		t.Fatal("duplicate network ID")
	}
	if err = w.apply(composedInput(t, 19, packets[13])); err != nil {
		t.Fatal(err)
	}
	b, err = w.prepareSave()
	if err != nil || b.report.SkippedEntities != 1 {
		t.Fatal("unresolved item", err)
	}
}
