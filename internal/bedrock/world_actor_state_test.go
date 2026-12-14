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

func TestWorldPlayerObservations(t *testing.T) {
	w := testSave(t)
	f := worldFlow{}
	dim := int32(0)
	start := worldInput{id: packet.IDStartGame, sequence: 1, dimension: &dim, local: localSpawn(json.RawMessage(`{"fields":{"EntityUniqueID":{"$integer":"-9223372036854775808"},"EntityRuntimeID":{"$integer":"18446744073709551615"},"PlayerPosition":[1,2,3]}}`))}
	if start.local == nil || w.apply(start) != nil {
		t.Fatal("missing local actor")
	}
	other := &packet.AddPlayer{EntityRuntimeID: 27, AbilityData: protocol.AbilityData{EntityUniqueID: -123}, Username: "private-user", DeviceID: "private-device", PlatformChatID: "private-id"}
	for j, p := range []packet.Packet{other, &packet.MovePlayer{EntityRuntimeID: 27, Position: [3]float32{3, 4, 5}}, &packet.MobEffect{EntityRuntimeID: math.MaxUint64, EffectType: 1, Operation: packet.MobEffectAdd, Duration: 40}, &packet.ChangeDimension{Dimension: 1, Position: [3]float32{10, 20, 30}}} {
		if err := w.apply(composedInput(t, uint64(j+2), p)); err != nil {
			t.Fatalf("%T: %v", p, err)
		}
	}
	local := w.entities[f].byUnique[math.MinInt64]
	remote := w.entities[f].byUnique[-123]
	if local == nil || remote == nil || !local.Local || local.Position[0] != 10 || local.Dimension != 1 || len(local.Effects) != 1 || remote.Position[0] != 3 || remote.Dimension != 0 {
		t.Fatal("incorrect player state")
	}
	var buf bytes.Buffer
	if err := w.writeEntities(json.NewEncoder(&buf)); err != nil || bytes.Contains(buf.Bytes(), []byte("private-")) {
		t.Fatal("unexpected player account projection", err)
	}
}

func TestWorldActorState(t *testing.T) {
	w := testSave(t)
	flow := worldFlow{}
	w.dimensions[flow] = 0
	mount := &packet.AddActor{EntityUniqueID: -17, EntityRuntimeID: 1, EntityType: "minecraft:boat", Position: [3]float32{-1, 3, 0}, EntityLinks: []protocol.EntityLink{{RiddenEntityUniqueID: -17, RiderEntityUniqueID: 20, Type: protocol.EntityLinkPassenger}}}
	rider := &packet.AddActor{EntityUniqueID: 19, EntityRuntimeID: 2, EntityType: "minecraft:wolf", Position: mount.Position, EntityMetadata: protocol.EntityMetadata{protocol.EntityDataKeyOwner: int64(-17), protocol.EntityDataKeyVariant: int32(4), protocol.EntityDataKeyFlags: int64(1 << protocol.EntityDataFlagTamed), 999: int64(math.MaxInt64)}}
	passenger := &packet.AddActor{EntityUniqueID: 20, EntityRuntimeID: 3, EntityType: "minecraft:cat", Position: mount.Position}
	link := protocol.EntityLink{RiddenEntityUniqueID: -17, RiderEntityUniqueID: 19, Type: protocol.EntityLinkRider}
	modifier := protocol.AttributeModifier{Name: "fixture", ID: "80112233-4455-6677-8899-aabbccddeeff", Amount: 2, Operand: 1, Serializable: true}
	actions := []packet.Packet{mount, rider, passenger, &packet.SetActorLink{EntityLink: link},
		&packet.MobEffect{EntityRuntimeID: 2, Operation: packet.MobEffectAdd, EffectType: 1, Duration: 120, Tick: 100},
		&packet.MobEffect{EntityRuntimeID: 2, Operation: packet.MobEffectModify, EffectType: 1, Duration: 80, Amplifier: 2, Tick: 110, Particles: true},
		&packet.MobEffect{EntityRuntimeID: 2, Operation: packet.MobEffectAdd, EffectType: 2, Duration: 2, Tick: 110},
		&packet.MobEffect{EntityRuntimeID: 2, Operation: packet.MobEffectAdd, EffectType: 3, Duration: -1, Tick: 110},
		&packet.MobEffect{EntityRuntimeID: 2, Operation: packet.MobEffectRemove, EffectType: 3, Tick: 113},
		&packet.SetActorData{EntityRuntimeID: 2, EntityMetadata: protocol.EntityMetadata{protocol.EntityDataKeyColorIndex: byte(3)}, EntityProperties: protocol.EntityProperties{IntegerProperties: []protocol.IntegerEntityProperty{{Index: 15, Value: 6}}, FloatProperties: []protocol.FloatEntityProperty{{Index: 1, Value: 1.5}}}, Tick: 118},
		&packet.UpdateAttributes{EntityRuntimeID: 2, Tick: 120, Attributes: []protocol.Attribute{{AttributeValue: protocol.AttributeValue{Name: "minecraft:health", Value: 10, Max: 22}, Modifiers: []protocol.AttributeModifier{modifier, {ID: "bad", Serializable: true}, {ID: "11111111-1111-1111-1111-111111111111"}}}}},
	}
	for i, p := range actions {
		if err := w.apply(composedInput(t, uint64(i+1), p)); err != nil {
			t.Fatalf("%T: %v", p, err)
		}
	}
	w.finishEffects()
	idx := w.entities[flow]
	actor := idx.byUnique[19]
	if len(actor.Effects) != 1 || actor.Effects[1].Remaining != 70 || actor.Metadata[999].Value != "9223372036854775807" || actor.Integers[15].Value != int32(6) || actor.Floats[1].Value != float32(1.5) {
		t.Fatal("state merge")
	}
	var out bytes.Buffer
	if err := w.writeLinks(json.NewEncoder(&out)); err != nil || bytes.Count(out.Bytes(), []byte(`"resolved":true`)) != 2 {
		t.Fatal(err, out.String())
	}
	b, err := w.prepareSave()
	if err != nil {
		t.Fatal(err)
	}
	read := func(id int64) map[string]any {
		raw, err := b.appendEntityData([]byte{10, 0, 0, 0}, idx.byUnique[id])
		if err != nil {
			t.Fatal(err)
		}
		var m map[string]any
		if err = nbt.UnmarshalEncoding(raw, &m, nbt.LittleEndian); err != nil {
			t.Fatal(err)
		}
		return m
	}
	list := func(m map[string]any, name string, n int) []map[string]any {
		t.Helper()
		values, ok := m[name].([]any)
		if !ok || len(values) != n {
			t.Fatalf("unexpected %s: %v", name, m[name])
		}
		rows := make([]map[string]any, n)
		for j, v := range values {
			rows[j], ok = v.(map[string]any)
			if !ok {
				t.Fatalf("invalid compound %s[%d]", name, j)
			}
		}
		return rows
	}
	seats := list(read(-17), "LinksTag", 2)
	if seats[0]["entityID"] != int64(19) || seats[1]["linkID"] != int32(1) {
		t.Fatal(seats)
	}
	m := read(19)
	if m["OwnerNew"] != int64(-17) || m["Color"] != byte(3) || m["IsTamed"] != byte(1) || m["Variant"] != int32(4) || list(m, "ActiveEffects", 1)[0]["Duration"] != int32(70) {
		t.Fatal(m)
	}
	attr := list(m, "Attributes", 1)[0]
	mod := list(attr, "Modifiers", 1)[0]
	most, ok := mod["UUIDMost"].(int64)
	least, ok2 := mod["UUIDLeast"].(int64)
	if !ok || !ok2 || attr["Base"] != nil || most != -0x7feeddccbbaa9989 || least != -0x7766554433221101 || b.report.Modifiers != 1 || b.report.OmittedModifiers != 2 {
		t.Fatal(mod)
	}
	if err := w.apply(composedInput(t, 12, &packet.SetActorLink{EntityLink: protocol.EntityLink{RiderEntityUniqueID: -17, RiddenEntityUniqueID: 20, Type: 1}})); err == nil {
		t.Fatal("cycle")
	}
	if err := w.apply(composedInput(t, 13, &packet.SetActorData{EntityRuntimeID: 2, EntityMetadata: protocol.EntityMetadata{protocol.EntityDataKeyVariant: int32(25)}, EntityProperties: protocol.EntityProperties{FloatProperties: []protocol.FloatEntityProperty{{Value: float32(math.NaN())}}}})); err == nil || actor.Metadata[protocol.EntityDataKeyVariant].Value != int32(4) {
		t.Fatal("partial invalid replacement")
	}
	link.Type = protocol.EntityLinkRemove
	if err := w.apply(composedInput(t, 14, &packet.SetActorLink{EntityLink: link})); err != nil || len(idx.links) != 1 {
		t.Fatal(err)
	}
	ride := &packet.SetPassengerOfBlock{PassengerUniqueID: 19, Data: protocol.Option(protocol.PassengerOfBlockData{BlockType: math.MaxUint64})}
	if err := w.apply(composedInput(t, 15, ride)); err != nil || actor.BlockRide == nil {
		t.Fatal(err)
	}
	if err := w.apply(composedInput(t, 16, &packet.SetPassengerOfBlock{PassengerUniqueID: 19})); err != nil || actor.BlockRide != nil {
		t.Fatal(err)
	}
	if err := w.apply(composedInput(t, 17, &packet.RemoveActor{EntityUniqueID: -17})); err != nil || len(idx.links) != 0 {
		t.Fatal(err)
	}
	b, err = w.prepareSave()
	if err != nil {
		t.Fatal(err)
	}
	if read(19)["OwnerNew"] != nil || b.report.OmittedOwners != 1 {
		t.Fatal("dangling owner")
	}
	mount.EntityLinks = nil
	if err := w.apply(composedInput(t, 18, mount)); err != nil {
		t.Fatal(err)
	}
	b, err = w.prepareSave()
	if err != nil {
		t.Fatal(err)
	}
	if read(19)["OwnerNew"] != nil {
		t.Fatal("owner ID reuse")
	}
	if err := w.apply(composedInput(t, 19, &packet.SetActorData{EntityRuntimeID: 2, EntityMetadata: protocol.EntityMetadata{protocol.EntityDataKeyOwner: int64(-17)}})); err != nil {
		t.Fatal(err)
	}
	if read(19)["OwnerNew"] != int64(-17) {
		t.Fatal("fresh owner observation")
	}
}

func TestWorldTransactionConfirmation(t *testing.T) {
	w := testSave(t)
	item := protocol.ItemInstance{StackNetworkID: 47, Stack: protocol.ItemStack{ItemType: protocol.ItemType{NetworkID: 2}, Count: 8}}
	req := protocol.ItemStackRequest{RequestID: -21}
	name := protocol.FullContainerName{ContainerID: 12}
	content := &packet.InventoryContent{WindowID: 0, Content: []protocol.ItemInstance{item}, Container: name}
	legacy := &packet.InventoryTransaction{LegacyRequestID: -2, TransactionData: &protocol.NormalTransactionData{}, Actions: []protocol.InventoryAction{{WindowID: protocol.Option(int8(0)), OldItem: item}}}
	response := func(id int32, status byte, stack int32) *packet.ItemStackResponse {
		return &packet.ItemStackResponse{Responses: []protocol.ItemStackResponse{{RequestID: id, Status: status, ContainerInfo: []protocol.StackResponseContainerInfo{{Container: name, SlotInfo: []protocol.StackResponseSlotInfo{{Count: 3, StackNetworkID: stack}}}}}}}
	}
	packed := &packet.PlayerAuthInput{InputData: protocol.NewInputFlags(packet.InputFlagCount)}
	if hasPackedAction(composedInput(t, 1, packed).raw) {
		t.Fatal("included movement")
	}
	packed.ItemStackRequest = protocol.Option(req)
	if !hasPackedAction(composedInput(t, 1, packed).raw) {
		t.Fatal("missed request")
	}
	for j, p := range []packet.Packet{content, legacy, response(-2, 1, 47), packed, response(-21, 0, 48), &packet.ItemStackRequest{Requests: []protocol.ItemStackRequest{req, req}}, response(-21, 0, 47)} {
		in := composedInput(t, uint64(j+1), p)
		in.client = j == 1 || j == 3 || j == 5
		if err := w.apply(in); err != nil {
			t.Fatalf("%T %v", p, err)
		}
		if j < 6 && w.items[worldFlow{}].windows[0].Slots[0].Count != 8 {
			t.Fatal("changed without server stack identity")
		}
	}
	got := w.items[worldFlow{}].windows[0].Slots[0]
	if got.Count != 3 || got.CountSequence != 7 || got.Sequence != 1 || w.correctedCounts != 1 || w.unresolvedCounts != 1 || len(w.transactions) != 7 {
		t.Fatal(got)
	}
	if !bytes.Contains(w.transactions[1], []byte(`"request_sequence":2`)) || !bytes.Contains(w.transactions[3], []byte(`"request_sequence":4`)) || !bytes.Contains(w.transactions[6], []byte(`"unmatched_request":true`)) {
		t.Fatal("correlation failed")
	}
}
