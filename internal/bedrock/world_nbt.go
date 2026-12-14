package bedrock

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"strconv"
	"unicode/utf8"
)

type projectedNumber string

// Retain the NBT wire types while translating network varints to disk values.
// A map-only round trip loses typed empty lists and array/list distinctions.
type worldNBT struct {
	r     *bytes.Reader
	start int
	nodes int
	out   []byte
}

func readWorldNBT(r *bytes.Reader) (map[string]any, []byte, error) {
	d := worldNBT{r: r, start: r.Len()}
	kind, err := r.ReadByte()
	if err != nil || kind != 10 {
		return nil, nil, errors.New("expected NBT compound")
	}
	d.out = append(d.out, kind)
	if name, err := d.text(); err != nil || name != "" {
		return nil, nil, errors.New("invalid or named NBT root")
	}
	data, err := d.compound(0)
	if err != nil {
		return nil, nil, err
	}
	if d.start-r.Len() > 1<<20 {
		return nil, nil, errors.New("NBT root exceeds 1 MiB")
	}
	return data, d.out, nil
}

func (d *worldNBT) text() (string, error) {
	n, err := binary.ReadUvarint(d.r)
	if err != nil || n > math.MaxInt16 || int(n) > d.r.Len() {
		return "", errors.New("invalid NBT string length")
	}
	b := make([]byte, n)
	if _, err = io.ReadFull(d.r, b); err != nil {
		return "", err
	}
	if !utf8.Valid(b) {
		return "", errors.New("invalid UTF-8 in NBT")
	}
	d.out = binary.LittleEndian.AppendUint16(d.out, uint16(n))
	d.out = append(d.out, b...)
	return string(b), nil
}

func (d *worldNBT) compound(depth int) (map[string]any, error) {
	m := map[string]any{}
	for {
		kind, err := d.r.ReadByte()
		if err != nil {
			return nil, err
		}
		d.out = append(d.out, kind)
		if kind == 0 {
			return m, nil
		}
		name, err := d.text()
		if err != nil {
			return nil, err
		}
		if _, found := m[name]; found {
			return nil, errors.New("duplicate NBT key")
		}
		value, err := d.value(kind, depth+1)
		if err != nil {
			return nil, err
		}
		m[name] = value
	}
}

func (d *worldNBT) integer() (int32, error) {
	n, err := binary.ReadVarint(d.r)
	if err != nil || n < math.MinInt32 || n > math.MaxInt32 {
		return 0, errors.New("invalid NBT int")
	}
	d.out = binary.LittleEndian.AppendUint32(d.out, uint32(n&math.MaxUint32))
	return int32(n), nil
}

func (d *worldNBT) value(kind byte, depth int) (any, error) {
	d.nodes++
	if depth > 32 || d.nodes > 65536 || d.start-d.r.Len() > 1<<20 {
		return nil, errors.New("NBT exceeds depth 32, 65536 values or 1 MiB")
	}
	switch kind {
	case 1, 2, 5, 6:
		size := map[byte]int{1: 1, 2: 2, 5: 4, 6: 8}[kind]
		var buf [8]byte
		if _, err := io.ReadFull(d.r, buf[:size]); err != nil {
			return nil, err
		}
		d.out = append(d.out, buf[:size]...)
		switch kind {
		case 1:
			return buf[0], nil
		case 2:
			var val int16
			_, e := binary.Decode(buf[:2], binary.LittleEndian, &val)
			return val, e
		case 5:
			return projectedNumber(strconv.FormatFloat(float64(math.Float32frombits(binary.LittleEndian.Uint32(buf[:]))), 'g', -1, 32)), nil
		default:
			return projectedNumber(strconv.FormatFloat(math.Float64frombits(binary.LittleEndian.Uint64(buf[:])), 'g', -1, 64)), nil
		}
	case 3:
		return d.integer()
	case 4:
		n, err := binary.ReadVarint(d.r)
		if err != nil {
			return nil, err
		}
		d.out = binary.LittleEndian.AppendUint64(d.out, uint64(n)) //nolint:gosec // Keep both signs as two's complement.
		return projectedNumber(strconv.FormatInt(n, 10)), nil
	case 8:
		return d.text()
	case 10:
		return d.compound(depth)
	case 7, 9, 11, 12:
		element := map[byte]byte{7: 1, 11: 3, 12: 4}[kind]
		if kind == 9 {
			v, err := d.r.ReadByte()
			if err != nil || v > 12 {
				return nil, errors.New("invalid NBT list type")
			}
			element = v
			d.out = append(d.out, element)
		}
		n, err := d.integer()
		if err != nil || n < 0 || int(n) > d.r.Len() || int(n) > 65536-d.nodes || element == 0 && n != 0 {
			return nil, errors.New("invalid or over-limit NBT collection")
		}
		values := make([]any, n)
		for i := range values {
			values[i], err = d.value(element, depth+1)
			if err != nil {
				return nil, err
			}
		}
		return values, nil
	default:
		return nil, fmt.Errorf("unknown NBT type %d", kind)
	}
}
