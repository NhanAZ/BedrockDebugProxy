package bedrock

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"

	"github.com/NhanAZ/BedrockEngineeringSuite/internal/capture"
	"github.com/NhanAZ/BedrockEngineeringSuite/internal/packetview"
	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

func transactionPacket(id uint32) bool {
	switch id {
	case packet.IDInventoryTransaction, packet.IDItemStackRequest, packet.IDItemStackResponse, packet.IDPlayerAuthInput:
		return true
	}
	return false
}

// Use the packet codec to distinguish packed requests from movement-only input.
func hasPackedAction(raw []byte) bool {
	var p packet.PlayerAuthInput
	if decodeWorldBody(raw, &p) != nil {
		return true // Preserve a decode issue.
	}
	_, a := p.ItemInteractionData.Value()
	_, b := p.ItemStackRequest.Value()
	return a || b
}

func (w *World) transactionRow(in worldInput, kind string, id int32, fields map[string]any) error {
	if w.pages != nil {
		return nil
	}
	c := w.itemContext(in.flow)
	fields["kind"] = "world.inventory_transaction"
	fields["flow"] = in.flow
	fields["sequence"] = in.sequence
	fields["packet_id"] = in.id
	fields["operation"] = kind
	fields["request_id"] = id
	fields["direction"] = capture.DirectionServerToClient
	if in.client {
		fields["direction"] = capture.DirectionClientToServer
		if id != 0 {
			if c.pending == nil {
				c.pending = map[int32]uint64{}
			}
			if _, exists := c.pending[id]; exists {
				c.pending[id] = 0
				fields["ambiguous_request_id"] = true
			} else {
				c.pending[id] = in.sequence
			}
		}
	} else if kind == "response" {
		if seq, ok := c.pending[id]; ok && seq != 0 {
			fields["request_sequence"] = seq
		} else {
			fields["unmatched_request"] = true
		}
		delete(c.pending, id)
	}
	data, err := json.Marshal(fields)
	if err != nil {
		return fmt.Errorf("transaction projection: %w", err)
	}
	w.transactionBytes += len(data)
	w.transactions = append(w.transactions, data)
	return w.checkLimits()
}

func (w *World) legacyTransaction(in worldInput, id int32, actions []protocol.InventoryAction, data protocol.InventoryTransactionData) error {
	fields := map[string]any{}
	var rows []map[string]any
	for j := range actions {
		a := &actions[j]
		row := map[string]any{"source": a.SourceType, "slot": a.InventorySlot, "old": w.stack(in, &a.OldItem), "new": w.stack(in, &a.NewItem)}
		if win, ok := a.WindowID.Value(); ok {
			row["window_id"] = win
		}
		if flags, ok := a.SourceFlags.Value(); ok {
			row["source_flags"] = flags
		}
		rows = append(rows, row)
	}
	fields["actions"] = rows
	var kind string
	switch d := data.(type) {
	case *protocol.NormalTransactionData:
		kind = "normal"
	case *protocol.MismatchTransactionData:
		kind = "mismatch"
	case *protocol.UseItemTransactionData:
		kind = "use_item"
		fields["action_type"], fields["block"], fields["face"], fields["block_runtime_id"] = d.ActionType, d.BlockPosition, d.BlockFace, d.BlockRuntimeID
		fields["hand"], fields["hotbar_slot"], fields["held"] = d.Hand, d.HotBarSlot, w.stack(in, &d.HeldItem)
	case *protocol.UseItemOnEntityTransactionData:
		kind = "use_item_on_entity"
		fields["target_runtime_id"], fields["action_type"] = strconv.FormatUint(d.TargetEntityRuntimeID, 10), d.ActionType
		fields["hand"], fields["hotbar_slot"], fields["held"] = d.Hand, d.HotBarSlot, w.stack(in, &d.HeldItem)
	case *protocol.ReleaseItemTransactionData:
		kind = "release_item"
		fields["action_type"] = d.ActionType
		fields["hand"], fields["hotbar_slot"], fields["held"] = d.Hand, d.HotBarSlot, w.stack(in, &d.HeldItem)
	default:
		return errors.New("invalid transaction type")
	}
	return w.transactionRow(in, kind, id, fields)
}

func (w *World) request(in worldInput, r protocol.ItemStackRequest) error {
	data, notes, err := packetview.Encode(r.Actions, packetview.Options{})
	if err != nil {
		return err
	}
	fields := map[string]any{"actions": data}
	if len(notes) > 0 {
		fields["notices"] = notes
	}
	return w.transactionRow(in, "request", r.RequestID, fields)
}

// A response has a stack ID and count but no item type. Only patch an
// unambiguous known stack. Never materialise a stack from a client prediction.
func (w *World) correctCount(in worldInput, name protocol.FullContainerName, s protocol.StackResponseSlotInfo) bool {
	if s.StackNetworkID <= 0 {
		return false
	}
	c := w.itemContext(in.flow)
	windows := c.windows
	if _, ok := name.DynamicContainerID.Value(); ok {
		windows = c.dynamic[name]
	}
	var found *observedInventory
	slot := uint32(s.Slot)
	for _, inv := range windows {
		if inv.Closed != 0 || inv.Container == nil || *inv.Container != name.ContainerID {
			continue
		}
		item := inv.Slots[slot]
		if item.Stack != s.StackNetworkID || item.Network == 0 || item.Count == 0 {
			continue
		}
		if found != nil {
			return false
		}
		found = inv
	}
	if found == nil {
		return false
	}
	item := found.Slots[slot]
	item.Count = uint16(s.Count)
	item.CountSequence = in.sequence
	found.Slots[slot] = item
	if found.Owner != 0 {
		if idx := w.entities[in.flow]; idx != nil {
			if e := idx.byUnique[found.Owner]; e != nil && e.Inventory == found {
				e.Last = in.sequence
			}
		}
	}
	return true
}

func (w *World) transaction(in worldInput, p packet.Packet) error {
	switch v := p.(type) {
	case *packet.InventoryTransaction:
		return w.legacyTransaction(in, v.LegacyRequestID, v.Actions, v.TransactionData)
	case *packet.PlayerAuthInput:
		if a, ok := v.ItemInteractionData.Value(); ok {
			if err := w.legacyTransaction(in, a.LegacyRequestID, a.Actions, &a); err != nil {
				return err
			}
		}
		if r, ok := v.ItemStackRequest.Value(); ok {
			return w.request(in, r)
		}
	case *packet.ItemStackRequest:
		for _, r := range v.Requests {
			if err := w.request(in, r); err != nil {
				return err
			}
		}
	case *packet.ItemStackResponse:
		for _, r := range v.Responses {
			var slots []map[string]any
			accepted := r.Status == protocol.ItemStackResponseStatusOK
			for _, group := range r.ContainerInfo {
				for _, s := range group.SlotInfo {
					w.itemCount++
					if w.itemCount > 262144 {
						return w.checkLimits()
					}
					applied := accepted && w.correctCount(in, group.Container, s)
					if applied {
						w.correctedCounts++
					} else if accepted {
						w.unresolvedCounts++
					}
					if w.pages != nil {
						continue
					}
					slot := map[string]any{"container_id": group.Container.ContainerID, "slot": s.Slot, "hotbar_slot": s.HotbarSlot, "stack_network_id": s.StackNetworkID, "count": s.Count, "count_applied": applied, "durability_correction": s.DurabilityCorrection, "custom_name": s.CustomName}
					if id, ok := group.Container.DynamicContainerID.Value(); ok {
						slot["dynamic_container_id"] = id
					}
					if text, ok := s.FilteredCustomName.Value(); ok {
						slot["filtered_custom_name"] = text
					}
					slots = append(slots, slot)
				}
			}
			if err := w.transactionRow(in, "response", r.RequestID, map[string]any{"accepted": accepted, "status": r.Status, "slots": slots}); err != nil {
				return err
			}
		}
	}
	return nil
}
