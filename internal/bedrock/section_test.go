package bedrock

import (
	"bytes"
	"encoding/binary"
	"math"
	"testing"
)

func TestSectionNetworkWords(t *testing.T) {
	for _, bits := range []byte{1, 2, 3, 4, 5, 6, 8, 16} {
		width := int(bits)
		per := 32 / width
		words := make([]byte, 4*((4096+per-1)/per))
		for _, i := range []int{per - 1, per, 4095} {
			b := words[4*(i/per):]
			binary.LittleEndian.PutUint32(b, binary.LittleEndian.Uint32(b)|1<<((i%per)*width))
		}
		body := append([]byte{9, 1, 255, 2*bits + 1}, words...)
		body = append(body, 4, 14, 1, 99)
		r := bytes.NewReader(body)
		y, layers, err := readSection(r, nil)
		if err != nil || y != -1 || r.Len() != 1 || len(layers) != 1 {
			t.Fatalf("width %d y %d remaining %d: %v", width, y, r.Len(), err)
		}
		for i, id := range layers[0] {
			want := uint32(7)
			if i == per-1 || i == per || i == 4095 {
				want = math.MaxUint32
			}
			if id != want {
				t.Fatalf("width %d at %d got %d", width, i, id)
			}
		}
		body[len(body)-4] = 2
		if _, _, err := readSection(bytes.NewReader(body), nil); err == nil {
			t.Fatal("index outside palette accepted")
		}
	}
}

func TestSectionRejectInvalid(t *testing.T) {
	for _, data := range [][]byte{nil, {8, 1, 1, 0}, {9, 9, 0}, {9, 1, 0, 0}, {9, 1, 0, 15}, {9, 1, 0, 1, 128}, {9, 1, 0, 5, 1}} {
		if _, _, err := readSection(bytes.NewReader(data), nil); err == nil {
			t.Fatalf("accepted %x", data)
		}
	}
	y := int32(1)
	if _, _, err := readSection(bytes.NewReader([]byte{9, 0, 2}), &y); err == nil {
		t.Fatal("conflicting section Y")
	}
}

func FuzzWorldSection(f *testing.F) {
	f.Add([]byte{9, 2, 0, 1, 14, 1, 1})
	f.Add([]byte{8, 1, 1, 2})
	f.Fuzz(func(t *testing.T, b []byte) {
		y := int32(0)
		if _, layers, err := readSection(bytes.NewReader(b), &y); err == nil && len(layers) > 8 {
			t.Fatal("layer bound")
		}
	})
}
