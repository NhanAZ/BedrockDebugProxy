package bedrock

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"math"

	"github.com/sandertv/gophertunnel/minecraft/protocol"
)

const sectionVolume = 16 * 16 * 16

// Network palettes use padded little-endian words. A zero-bit palette
// carries one runtime ID with no length or index array.
func readLayer(r *bytes.Reader) (*[sectionVolume]uint32, error) {
	header, err := r.ReadByte()
	if err != nil {
		return nil, err
	}
	if header&1 == 0 {
		return nil, errors.New("non-network palette")
	}
	bits := int(header >> 1)
	var words []byte
	var per int
	count := int32(1)
	if bits != 0 {
		switch bits {
		case 1, 2, 3, 4, 5, 6, 8, 16:
		default:
			return nil, fmt.Errorf("unsupported palette width %d", bits)
		}
		per = 32 / bits
		words = make([]byte, 4*((sectionVolume+per-1)/per))
		if r.Len() < len(words) {
			return nil, errors.New("short index words")
		}
		if _, err := r.Read(words); err != nil {
			return nil, err
		}
		if err := protocol.Varint32(r, &count); err != nil {
			return nil, err
		}
		if count <= 0 || count > sectionVolume || count > 1<<bits {
			return nil, errors.New("invalid palette count")
		}
	}
	palette := make([]uint32, count)
	for i := range palette {
		var rid int32
		if err := protocol.Varint32(r, &rid); err != nil {
			return nil, err
		}
		// Preserve the original 32 bits, including hashed IDs with the sign bit set.
		palette[i] = uint32(int64(rid) & math.MaxUint32)
	}
	layer := new([sectionVolume]uint32)
	for i := range layer {
		index := 0
		if bits != 0 {
			word := binary.LittleEndian.Uint32(words[4*(i/per):])
			index = int(word>>((i%per)*bits)) & ((1 << bits) - 1)
		}
		if index >= len(palette) {
			return nil, fmt.Errorf("palette index outside table at block %d", i)
		}
		layer[i] = palette[index]
	}
	return layer, nil
}

// An inline LevelChunk needs an explicit signed section Y. A SubChunk entry
// already has an absolute Y from the packet's center and signed offset.
func readSection(r *bytes.Reader, expectedY *int32) (int32, []*[sectionVolume]uint32, error) {
	version, err := r.ReadByte()
	if err != nil {
		return 0, nil, err
	}
	if version != 9 && (version != 8 || expectedY == nil) {
		return 0, nil, fmt.Errorf("unsupported section version %d or missing Y", version)
	}
	count, err := r.ReadByte()
	if err != nil {
		return 0, nil, err
	}
	if count > 8 {
		return 0, nil, errors.New("section exceeds eight layers")
	}
	var y int32
	if version == 9 {
		var signed int8
		if err := binary.Read(r, binary.LittleEndian, &signed); err != nil {
			return 0, nil, err
		}
		y = int32(signed)
		if expectedY != nil && *expectedY != y {
			return 0, nil, errors.New("section Y conflicts with packet offset")
		}
	} else {
		y = *expectedY
	}
	layers := make([]*[sectionVolume]uint32, count)
	for i := range layers {
		if layers[i], err = readLayer(r); err != nil {
			return 0, nil, fmt.Errorf("layer %d: %w", i, err)
		}
	}
	return y, layers, nil
}
