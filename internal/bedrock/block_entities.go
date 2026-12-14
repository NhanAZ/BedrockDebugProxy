package bedrock

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/sandertv/gophertunnel/minecraft/protocol"
)

type blockEntity struct {
	Sequence uint64          `json:"sequence"`
	Position [3]int32        `json:"position"`
	NBT      json.RawMessage `json:"nbt"`
	Disk     []byte          `json:"little_endian_nbt_base64"`
}

func (w *World) readActor(r *bytes.Reader, in worldInput, dim int32, expected *[3]int32, section *sectionKey, column *protocol.ChunkPos) error {
	data, disk, err := readWorldNBT(r)
	if err != nil {
		return err
	}
	if id, ok := data["id"].(string); !ok || id == "" {
		return errors.New("missing block entity id")
	}
	var pos [3]int32
	for i, name := range []string{"x", "y", "z"} {
		v, ok := data[name].(int32)
		if !ok {
			return errors.New("missing block entity coordinates")
		}
		pos[i] = v
	}
	k := sectionKey{in.flow, dim, [3]int32{pos[0] >> 4, pos[1] >> 4, pos[2] >> 4}}
	if expected != nil && pos != *expected || section != nil && k != *section || column != nil && (k.Position[0] != column[0] || k.Position[2] != column[1]) {
		return errors.New("block entity position conflicts with source")
	}
	if expected != nil && r.Len() != 0 {
		return errors.New("trailing BlockActorData bytes")
	}
	view, err := json.Marshal(data)
	if err != nil {
		return err
	}
	w.actorBytes += len(view) + len(disk)
	w.actorCount++
	if err := w.checkLimits(); err != nil {
		return err
	}
	s := w.get(k)
	if s.actors == nil {
		s.actors = map[int32]blockEntity{}
	}
	s.actors[cellIndex(pos)] = blockEntity{in.sequence, pos, view, disk}
	return nil
}

func cellIndex(pos [3]int32) int32 { return (pos[0]&15)<<8 | (pos[2]&15)<<4 | (pos[1] & 15) }

// A column has a zero border marker. Sub-chunk entries start directly with
// NBT. Leave other suffixes untouched and account for every unread byte.
func (w *World) actorTail(r *bytes.Reader, in worldInput, dim int32, section *sectionKey, column *protocol.ChunkPos) {
	if r.Len() == 0 {
		return
	}
	original := r.Len()
	if column != nil {
		marker, _ := r.ReadByte()
		if marker == 0 && r.Len() == 0 {
			return
		}
		if marker != 0 {
			w.tail(in, original)
			return
		}
	}
	first, _ := r.ReadByte()
	if first != 10 {
		w.tail(in, original)
		return
	}
	if err := r.UnreadByte(); err != nil {
		w.tail(in, original)
		return
	}
	for r.Len() > 0 {
		n := r.Len()
		if err := w.readActor(r, in, dim, nil, section, column); err != nil {
			w.tail(in, n)
			w.issue(in, fmt.Sprintf("invalid block entity: %v", err))
			return
		}
	}
}

func (w *World) actorPacket(in worldInput) error {
	dim, ok := w.dimensions[in.flow]
	if !ok {
		return errors.New("block entity lacks a selected StartGame or ChangeDimension")
	}
	r := bytes.NewReader(in.raw)
	var pos [3]int32
	for i := range pos {
		if err := protocol.Varint32(r, &pos[i]); err != nil {
			return err
		}
	}
	return w.readActor(r, in, dim, &pos, nil, nil)
}

func (w *World) writeActors(enc *json.Encoder) error {
	for _, s := range w.order {
		for _, i := range slices.Sorted(maps.Keys(s.actors)) {
			row := struct {
				Kind string `json:"kind"`
				sectionKey
				blockEntity
			}{"world.block_entity", s.sectionKey, s.actors[i]}
			if err := enc.Encode(row); err != nil {
				return err
			}
		}
	}
	return nil
}
