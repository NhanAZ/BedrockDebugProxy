package bedrock

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"math/bits"
)

func diskLayer(out []byte, ids *[sectionVolume]uint32, states map[uint32]*blockState) ([]byte, error) {
	var index map[uint32]uint32
	palette := []uint32{ids[0]}
	if !uniformPage(ids) {
		index = map[uint32]uint32{ids[0]: 0}
		for _, id := range ids[1:] {
			if _, ok := index[id]; !ok {
				index[id] = uint32(len(palette)) //nolint:gosec // At most 4096 cells.
				palette = append(palette, id)
			}
		}
	}
	width := bits.Len(uint(len(palette) - 1))
	if width == 7 {
		width = 8
	} else if width > 8 {
		width = 16
	}
	out = append(out, byte(width*2)) //nolint:gosec // Padded storage widths are at most 16.
	if width != 0 {
		per := 32 / width
		for base := 0; base < sectionVolume; base += per {
			var word uint32
			for j := 0; j < per && base+j < sectionVolume; j++ {
				word |= index[ids[base+j]] << (j * width)
			}
			out = binary.LittleEndian.AppendUint32(out, word)
		}
		out = binary.LittleEndian.AppendUint32(out, uint32(len(palette))) //nolint:gosec // At most 4096 entries.
	}
	for _, id := range palette {
		if states == nil {
			out = binary.LittleEndian.AppendUint32(out, id)
			continue
		}
		state := states[id]
		if state == nil {
			return nil, fmt.Errorf("unresolved block ID %d", id)
		}
		if len(out)+len(state.disk) > 8<<20 {
			return nil, errors.New("disk sub-chunk exceeds 8 MiB")
		}
		out = append(out, state.disk...)
	}
	return out, nil
}

func columnPrefix(x, z, dim int32) []byte {
	var b []byte
	for _, v := range []int32{x, z, dim} {
		b = binary.LittleEndian.AppendUint32(b, uint32(int64(v)&math.MaxUint32))
	}
	if dim == 0 {
		return b[:8:8]
	}
	return b
}
