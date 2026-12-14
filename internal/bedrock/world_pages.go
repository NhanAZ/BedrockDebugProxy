package bedrock

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"os"

	"github.com/df-mc/goleveldb/leveldb"
)

// Only the single-flow save reducer uses this store. Keep section metadata
// and sparse actor observations in memory. Page dense arrays independently
// of the destination database so incomplete data never becomes observed air.
type terrainPages struct {
	sealed  bool
	dir     string
	db      *leveldb.DB
	hot     map[*sectionState]bool
	written int64
	err     error
}

func (w *World) EnablePaging() error {
	if w.pages != nil || len(w.inputs) != 0 {
		return errors.New("paging must start before world selection")
	}
	dir, err := os.MkdirTemp("", "bdp-terrain-*")
	if err != nil {
		return err
	}
	db, err := leveldb.OpenFile(dir, nil)
	if err != nil {
		return errors.Join(err, os.RemoveAll(dir))
	}
	w.pages = &terrainPages{dir: dir, db: db, hot: map[*sectionState]bool{}}
	return nil
}

func (w *World) Close() error {
	if w.pages == nil {
		return nil
	}
	p := w.pages
	w.pages = nil
	return errors.Join(p.db.Close(), os.RemoveAll(p.dir))
}

func pageKey(k sectionKey, id uint32, biome bool) []byte {
	var raw []byte
	for _, v := range []int32{k.Dimension, k.Position[0], k.Position[1], k.Position[2]} {
		raw = binary.LittleEndian.AppendUint32(raw, uint32(v)) //nolint:gosec // Signed coordinates keep their bit patterns.
	}
	if biome {
		return raw
	}
	return binary.LittleEndian.AppendUint32(raw, id)
}

// A complete single-state section has one ID and one observation sequence.
// Sparse updates require both dense arrays, including the source gaps.
func uniformPage[T uint32 | uint64](values *[sectionVolume]T) bool {
	for _, v := range values[1:] {
		if v != values[0] {
			return false
		}
	}
	return true
}

func (p *terrainPages) put(key []byte, ids *[sectionVolume]uint32, sources *[sectionVolume]uint64) {
	if p.err != nil {
		return
	}
	var data []byte
	var err error
	if uniformPage(ids) && (sources == nil || uniformPage(sources)) {
		data = binary.LittleEndian.AppendUint32(data, ids[0])
		if sources != nil {
			data = binary.LittleEndian.AppendUint64(data, sources[0])
		}
	} else {
		data, err = binary.Append(nil, binary.LittleEndian, ids[:])
		if err == nil && sources != nil {
			data, err = binary.Append(data, binary.LittleEndian, sources[:])
		}
	}
	p.written += int64(len(data))
	if p.written > 8<<30 {
		p.err = errors.New("world exceeds 8 GiB of scratch writes")
		return
	}
	if err == nil {
		err = p.db.Put(key, data, nil)
	}
	if err != nil {
		p.err = fmt.Errorf("write terrain page: %w", err)
	}
}

func (p *terrainPages) read(key []byte, ids *[sectionVolume]uint32, sources *[sectionVolume]uint64) {
	if p.err != nil {
		return
	}
	data, err := p.db.Get(key, nil)
	if err == nil {
		size := 4
		if sources != nil {
			size += 8
		}
		if len(data) == size {
			id := binary.LittleEndian.Uint32(data)
			for i := range ids {
				ids[i] = id
			}
			if sources != nil {
				seq := binary.LittleEndian.Uint64(data[4:])
				for i := range sources {
					sources[i] = seq
				}
			}
			return
		}
		if len(data) != sectionVolume*size {
			p.err = errors.New("invalid terrain page size")
			return
		}
		var n int
		n, err = binary.Decode(data, binary.LittleEndian, ids[:])
		if err == nil && sources != nil {
			_, err = binary.Decode(data[n:], binary.LittleEndian, sources[:])
		}
	}
	if err != nil {
		p.err = fmt.Errorf("read terrain page: %w", err)
	}
}

func (p *terrainPages) load(s *sectionState) {
	if p == nil || s == nil || p.hot[s] {
		return
	}
	if len(p.hot) >= 128 {
		p.flush()
	}
	p.restore(s)
}
func (p *terrainPages) flush() {
	for old := range p.hot {
		for id, l := range old.Layers {
			if l != nil {
				if !p.sealed {
					p.put(pageKey(old.sectionKey, id, false), &l.ids, &l.sources)
				}
				old.Layers[id] = nil
			}
		}
	}
	clear(p.hot)
}
func (p *terrainPages) restore(s *sectionState) {
	for id, l := range s.Layers {
		if l == nil {
			l = new(blockLayer)
			p.read(pageKey(s.sectionKey, id, false), &l.ids, &l.sources)
			s.Layers[id] = l
		}
	}
	p.hot[s] = true
}

// A nine-byte cache key cannot collide with a 16 or 20 byte terrain key.
// Save selection permits a single flow per source.
func (w *World) cachePage(hash uint64) []byte {
	return binary.LittleEndian.AppendUint64([]byte{byte(len(w.sources))}, hash) //nolint:gosec // At most 32 sources.
}

func (w *World) cacheData(hash uint64, c cachedSection) ([]byte, error) {
	if w.pages == nil {
		return c.data, nil
	}
	data, err := w.pages.db.Get(w.cachePage(hash), nil)
	if err != nil {
		w.pages.err = fmt.Errorf("read cache page: %w", err)
		return nil, w.pages.err
	}
	return data, nil
}

func (w *World) rememberBlob(in *worldInput, hash uint64, data []byte) error {
	key := cacheKey{in.flow, hash}
	if old, ok := w.cache[key]; ok {
		previous, err := w.cacheData(hash, old)
		if err != nil {
			return err
		}
		if !bytes.Equal(previous, data) {
			old.conflict = true
			w.cache[key] = old
			in.problem = "conflicting payloads for a declared cache hash"
		}
		return nil
	}
	if w.pages != nil {
		if len(w.cache) >= 131072 {
			return errors.New("world save exceeds 131072 cached blobs per source")
		}
		if err := w.pages.db.Put(w.cachePage(hash), data, nil); err != nil {
			return fmt.Errorf("write cache page: %w", err)
		}
		data = nil
	} else if len(w.cache) >= 32768 {
		return errors.New("world selection exceeds 32768 cached blobs")
	}
	w.cache[key] = cachedSection{data: data, sequence: in.sequence}
	return nil
}
