package bedrock

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

type biomeState struct {
	ids      *[sectionVolume]uint32
	Sequence uint64 `json:"sequence"`
	Cache    uint64 `json:"cache_sequence,omitempty"`
	Override bool   `json:"client_biome_update"`
	Repeated bool   `json:"repeated"`
}

func biomeRange(dim int32) (low, count int32) {
	switch dim {
	case 0:
		return -4, 24
	case 1:
		return 0, 8
	case 2:
		return 0, 16
	}
	return 0, 0
}

func readBiome(r *bytes.Reader, previous *[sectionVolume]uint32) (*[sectionVolume]uint32, error) {
	marker, err := r.ReadByte()
	if err != nil {
		return nil, err
	}
	if marker == 0xff {
		if previous == nil {
			return nil, errors.New("first biome storage repeats a missing predecessor")
		}
		return previous, nil
	}
	if err := r.UnreadByte(); err != nil {
		return nil, err
	}
	return readLayer(r)
}

func (w *World) columnBiomes(in worldInput, p *packet.LevelChunk, r *bytes.Reader) error {
	var cache uint64
	if p.CacheEnabled {
		w.actorTail(r, in, p.Dimension, nil, &p.Position)
		var err error
		r, cache, err = w.cached(in, p.BlobHashes[p.SubChunkCount])
		if err != nil {
			return fmt.Errorf("biomes: %w", err)
		}
	} else if r.Len() == 0 {
		if p.ClientBiomeUpdate {
			return errors.New("biome override without inline data")
		}
		return nil
	}
	low, count := biomeRange(p.Dimension)
	if count == 0 {
		w.tail(in, r.Len())
		return fmt.Errorf("unknown biome height for dimension %d", p.Dimension)
	}
	// Publish only a complete column. A short replacement cannot mix new and
	// previous biomes into a column the server never sent.
	w.work += int(count)
	if err := w.checkLimits(); err != nil {
		return err
	}
	start := r.Len()
	layers := make([]biomeState, 0, count)
	var last *[sectionVolume]uint32
	for y := low; y < low+count; y++ {
		ids, err := readBiome(r, last)
		if err != nil {
			w.tail(in, start)
			return fmt.Errorf("biome section Y %d: %w", y, err)
		}
		layers = append(layers, biomeState{ids, in.sequence, cache, p.ClientBiomeUpdate, ids == last})
		last = ids
	}
	if cache == 0 {
		w.actorTail(r, in, p.Dimension, nil, &p.Position)
	} else {
		w.tail(in, r.Len())
	}
	for y := low; y < low+count; y++ {
		k := sectionKey{in.flow, p.Dimension, [3]int32{p.Position[0], y, p.Position[1]}}
		if _, ok := w.biomes[k]; !ok {
			w.biomeOrder = append(w.biomeOrder, k)
		}
		layer := layers[y-low]
		if w.pages != nil {
			w.pages.put(pageKey(k, 0, true), layer.ids, nil)
			layer.ids = nil
		}
		w.biomes[k] = layer
	}
	return nil
}

func (w *World) writeBiomes(enc *json.Encoder) error {
	for _, k := range w.biomeOrder {
		b := w.biomes[k]
		row := struct {
			Kind string `json:"kind"`
			sectionKey
			biomeState
			Runs [][3]uint32 `json:"runs"`
		}{Kind: "world.biomes", sectionKey: k, biomeState: b}
		for start := uint32(0); start < sectionVolume; {
			end := start + 1
			for end < sectionVolume && b.ids[start] == b.ids[end] {
				end++
			}
			row.Runs = append(row.Runs, [3]uint32{start, end - start, b.ids[start]})
			start = end
		}
		if err := enc.Encode(row); err != nil {
			return err
		}
	}
	return nil
}
