package bedrock

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"math"
	"slices"

	"github.com/NhanAZ/BedrockEngineeringSuite/internal/capture"
	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

type worldFlow struct {
	Session    string `json:"session_id"`
	Connection string `json:"connection_id"`
	Hop        int    `json:"hop"`
	Channel    string `json:"channel"`
	Sender     byte   `json:"sender_subclient"`
	Target     byte   `json:"target_subclient"`
}

type sectionKey struct {
	Flow      worldFlow `json:"flow"`
	Dimension int32     `json:"dimension"`
	Position  [3]int32  `json:"section"`
}

type blockLayer struct {
	ids     [sectionVolume]uint32
	sources [sectionVolume]uint64
}

type sectionState struct {
	sectionKey
	actors     map[int32]blockEntity
	lastSource int
	Layers     map[uint32]*blockLayer `json:"-"`
	Air        uint64                 `json:"base_air_sequence,omitempty"`
	Base       uint64                 `json:"base_sequence,omitempty"`
	Cache      uint64                 `json:"cache_sequence,omitempty"`
}

type cacheKey struct {
	flow worldFlow
	hash uint64
}
type cachedSection struct {
	data     []byte
	sequence uint64
	conflict bool
}

type worldInput struct {
	local         *packet.StartGame
	client        bool
	tags          map[*protocol.ItemInstance][]byte
	sequence      uint64
	ref           *capture.BlobRef
	identity      sourceIdentity
	flow          worldFlow
	id            uint32
	raw           []byte
	mode          blockMode
	blocks        []customEntry
	dimension     *int32
	problem       string
	registryIssue string
}

// World retains a bounded selection so a later cache response can supply an
// earlier base section without overwriting intervening block updates.
type World struct {
	transactions                                        []json.RawMessage
	transactionBytes, correctedCounts, unresolvedCounts int
	actorFields                                         int
	unresolvedItems                                     int
	rawStarts                                           map[worldFlow]registryBody
	generatedFlows, generatedCount, generatedBytes      int
	items                                               map[worldFlow]*itemContext
	itemCount, itemBytes                                int
	pages                                               *terrainPages
	sources                                             []sourceReport
	saveFlow                                            worldFlow
	identity                                            sourceIdentity
	overlaid                                            int
	bodyBytes                                           int64
	manifest                                            capture.Manifest
	entities                                            map[worldFlow]*entityIndex
	spawned, removed, unmatched                         int
	palette                                             *blockPalette
	modes                                               map[worldFlow]blockMode
	actorCount, actorBytes                              int
	inputs                                              []worldInput
	budget                                              int
	registryBytes                                       int
	cache                                               map[cacheKey]cachedSection
	sections                                            map[sectionKey]*sectionState
	order                                               []*sectionState
	dimensions                                          map[worldFlow]int32
	layers, work                                        int
	biomes                                              map[sectionKey]biomeState
	biomeOrder                                          []sectionKey
	issues                                              []worldIssue
	tails                                               []worldTail
}

type worldIssue struct {
	Sequence uint64 `json:"sequence"`
	Reason   string `json:"reason"`
}

type worldTail struct {
	Sequence uint64 `json:"sequence"`
	Bytes    int    `json:"bytes"`
}

func NewWorld(m capture.Manifest) (*World, error) {
	if !NativeProtocol(m) {
		return nil, fmt.Errorf("world requires native protocol %d", protocol.CurrentProtocol)
	}
	return &World{manifest: m, modes: map[worldFlow]blockMode{}, biomes: make(map[sectionKey]biomeState), issues: []worldIssue{}, tails: []worldTail{}, cache: make(map[cacheKey]cachedSection), sections: make(map[sectionKey]*sectionState), dimensions: make(map[worldFlow]int32)}, nil
}

func IsWorldEvent(e capture.Event) bool {
	if e.Packet == nil {
		return false
	}
	if e.Direction == capture.DirectionClientToServer {
		return e.Kind == "packet.raw" && transactionPacket(e.Packet.ID) && e.Packet.ID != packet.IDItemStackResponse
	}
	if e.Direction != capture.DirectionServerToClient {
		return false
	}
	if e.Kind == "packet.decoded" {
		return e.Packet.ID == packet.IDStartGame
	}
	if e.Kind != "packet.raw" {
		return false
	}
	if e.Packet.ID == packet.IDInventoryTransaction || e.Packet.ID == packet.IDItemStackResponse || e.Packet.ID == packet.IDStartGame || entityPacket(e.Packet.ID) || itemPacket(e.Packet.ID) {
		return true
	}
	switch e.Packet.ID {
	case packet.IDBlockActorData, packet.IDLevelChunk, packet.IDSubChunk, packet.IDUpdateBlock, packet.IDUpdateBlockSynced, packet.IDUpdateSubChunkBlocks, packet.IDChangeDimension, packet.IDClientCacheMissResponse:
		return true
	}
	return false
}

func decodeWorldBody(raw []byte, p packet.Packet) (err error) {
	return decodeWorldPacket(raw, p, 0, nil)
}
func decodeWorldPacket(raw []byte, p packet.Packet, shield int32, tags map[*protocol.ItemInstance][]byte) (err error) {
	stream := bytes.NewReader(raw)
	defer func() {
		if recover() != nil {
			err = fmt.Errorf("invalid or over-limit %T at byte %d", p, len(raw)-stream.Len())
		}
	}()
	reader := protocol.NewReader(bodyReader{stream}, shield, true)
	if tags == nil {
		p.Marshal(reader)
	} else {
		p.Marshal(&itemReader{reader, raw, stream, tags})
	}
	if stream.Len() != 0 {
		return fmt.Errorf("%T left %d unread bytes", p, stream.Len())
	}
	return nil
}

func (w *World) Add(e capture.Event, c *capture.Cursor) error {
	if !IsWorldEvent(e) {
		return errors.New("invalid world observation")
	}
	if w.pages != nil && (e.Direction == capture.DirectionClientToServer || e.Packet.ID == packet.IDAddPlayer || e.Packet.ID == packet.IDMovePlayer) {
		return nil
	}
	if w.pages != nil {
		if len(w.inputs) >= 262144 {
			return errors.New("save exceeds 262144 observations per capture")
		}
	} else if len(w.inputs) >= 65536 {
		return errors.New("world selection exceeds 65536 observations")
	}
	in := worldInput{sequence: e.Sequence, id: e.Packet.ID, flow: worldFlow{e.SessionID, e.ConnectionID, e.Hop, e.Channel, e.Packet.SenderSubClient, e.Packet.TargetSubClient}}
	if e.Direction == capture.DirectionClientToServer {
		in.client = true
		in.flow.Sender, in.flow.Target = in.flow.Target, in.flow.Sender
	}
	if w.pages != nil && len(w.inputs) > 0 && w.inputs[0].flow != in.flow {
		return errors.New("multiple world flows, select one channel, connection and hop")
	}
	if len(e.SessionID)+len(e.ConnectionID)+len(e.Channel) > 1024 {
		return errors.New("world flow identity exceeds 1024 bytes")
	}
	switch {
	case in.id == packet.IDStartGame && e.Kind == "packet.raw":
		if w.palette != nil && len(w.palette.custom) == 0 {
			if w.rawStarts == nil {
				w.rawStarts = map[worldFlow]registryBody{}
			}
			if len(w.rawStarts) >= 64 {
				return errors.New("too many raw registry sources")
			}
			if _, ok := w.rawStarts[in.flow]; ok {
				w.rawStarts[in.flow] = registryBody{}
			} else {
				w.rawStarts[in.flow] = registryBody{e.Sequence, e.Blob}
			}
		}
		return nil
	case in.id == packet.IDStartGame:
		var data struct {
			Fields struct {
				Dimension *int32 `json:"Dimension"`
				Hashed    *bool  `json:"UseBlockNetworkIDHashes"`
				worldHints
			} `json:"fields"`
		}
		if json.Unmarshal(e.Data, &data) != nil || data.Fields.Dimension == nil {
			in.problem = "missing StartGame dimension"
		} else {
			in.dimension = data.Fields.Dimension
			if w.pages == nil {
				in.local = localSpawn(e.Data)
			}
			in.mode.hashes = data.Fields.Hashed
			if w.pages != nil && in.mode.hashes != nil {
				identity, err := data.Fields.identity(*in.mode.hashes)
				if err != nil {
					return err
				}
				in.identity = identity
			}
			if err := w.bindRegistry(&in, data.Fields.Blocks); err != nil {
				if w.palette != nil && len(w.palette.custom) == 0 && len(in.blocks) > 0 && len(in.blocks) <= 8192 {
					err = w.autoRegistry(&in, c)
				}
				if err != nil {
					in.registryIssue = err.Error()
				}
			}
		}
	case e.Blob == nil || e.Blob.Representation != "bedrock_packet_payload":
		in.problem = "missing native body"
	case e.Blob.Size > 8<<20:
		in.problem = "world body exceeds 8 MiB"
	default:
		if w.pages != nil {
			w.bodyBytes += e.Blob.Size
			if w.bodyBytes > 2<<30 {
				return errors.New("world save exceeds 2 GiB of packet bodies")
			}
			if in.id != packet.IDClientCacheMissResponse {
				ref := *e.Blob
				in.ref = &ref
				break
			}
		}
		raw, err := c.Blob(*e.Blob, 8<<20)
		if err != nil {
			return fmt.Errorf("read world event %d: %w", e.Sequence, err)
		}
		if in.id == packet.IDPlayerAuthInput && !hasPackedAction(raw) {
			return nil
		}
		w.budget += len(raw)
		if w.pages == nil && w.budget > 64<<20 {
			return errors.New("world selection exceeds 64 MiB of packet bodies, narrow the filters")
		}
		if in.id == packet.IDClientCacheMissResponse {
			var response packet.ClientCacheMissResponse
			if err := decodeWorldBody(raw, &response); err != nil {
				in.problem = err.Error()
				break
			}
			for _, blob := range response.Blobs {
				if err := w.rememberBlob(&in, blob.Hash, blob.Payload); err != nil {
					return err
				}
			}
		} else {
			in.raw = raw
		}
	}
	w.inputs = append(w.inputs, in)
	return nil
}

func (w *World) get(k sectionKey) *sectionState {
	if s := w.sections[k]; s != nil {
		if s.lastSource != len(w.sources) {
			w.overlaid++
			s.lastSource = len(w.sources)
		}
		w.pages.load(s)
		return s
	}
	s := &sectionState{sectionKey: k, Layers: map[uint32]*blockLayer{}}
	s.lastSource = len(w.sources)
	w.pages.load(s)
	w.sections[k] = s
	w.order = append(w.order, s)
	return s
}

func (w *World) layer(s *sectionState, id uint32) *blockLayer {
	if s.Layers[id] == nil {
		w.layers++
		s.Layers[id] = new(blockLayer)
	}
	return s.Layers[id]
}

func (w *World) patch(in worldInput, dim int32, pos protocol.BlockPos, layer, rid uint32) error {

	k := sectionKey{in.flow, dim, [3]int32{pos[0] >> 4, pos[1] >> 4, pos[2] >> 4}}
	if w.pages != nil && layer > 1 {
		w.pages.err = fmt.Errorf("unsupported disk block layer %d", layer)
		return w.pages.err
	}
	s := w.get(k)
	l := w.layer(s, layer)
	i := cellIndex(pos)
	if layer == 0 && l.sources[i] != 0 && l.ids[i] != rid {
		delete(s.actors, i)
	}
	l.ids[i], l.sources[i] = rid, in.sequence
	return w.checkLimits()
}

func (w *World) checkLimits() error {
	if w.transactionBytes > 32<<20 || len(w.transactions) > 65536 {
		return errors.New("inventory transactions exceed 65536 rows or 32 MiB")
	}
	if w.actorFields > 262144 {
		return errors.New("actor data and links exceed 262144 observations")
	}
	if w.itemCount > 262144 || w.itemBytes > 64<<20 {
		return errors.New("item and attribute observations exceed 262144 entries or 64 MiB")
	}
	if w.spawned > 16384 {
		return errors.New("world exceeds 16384 entity spawns")
	}
	if w.actorBytes > 32<<20 || w.actorCount > 65536 {
		return errors.New("block entities exceed 32 MiB or 65536 observations")
	}
	if w.pages != nil {
		if w.pages.err != nil {
			return w.pages.err
		}
		if len(w.order) > 65536 || len(w.biomeOrder) > 65536 || w.work > 524288 || len(w.issues) > 65536 || len(w.tails) > 65536 {
			return errors.New("save exceeds 65536 sections, biome sections, issues or tails, or 524288 reads")
		}
		return nil
	}
	if len(w.biomeOrder) > 4096 {
		return errors.New("world exceeds 4096 biome sections, narrow the filters")
	}
	if w.layers > 1024 || len(w.order) > 4096 || w.work > 65536 || len(w.issues) > 65536 || len(w.tails) > 65536 {
		return errors.New("world exceeds 1024 resident layers, 4096 sections or 65536 section reads, issues or tails, narrow the filters")
	}
	return nil
}

func (w *World) replace(in worldInput, k sectionKey, layers []*[sectionVolume]uint32, cache uint64, air bool) {
	s := w.get(k)
	w.layers -= len(s.Layers)
	clear(s.Layers)
	clear(s.actors)
	s.Air, s.Base, s.Cache = 0, in.sequence, cache
	if air {
		s.Air = in.sequence
	}
	for index, ids := range layers {
		// Section decoding permits at most eight layers.
		l := w.layer(s, uint32(index))
		l.ids = *ids
		for j := range l.sources {
			l.sources[j] = in.sequence
		}
	}
}

func (w *World) issue(in worldInput, reason string) {
	w.issues = append(w.issues, worldIssue{in.sequence, reason})
}

func (w *World) tail(in worldInput, n int) {
	if n > 0 {
		w.tails = append(w.tails, worldTail{in.sequence, n})
	}
}

func (w *World) cached(in worldInput, hash uint64) (*bytes.Reader, uint64, error) {
	c, ok := w.cache[cacheKey{in.flow, hash}]
	if !ok || c.conflict {
		return nil, 0, fmt.Errorf("missing or ambiguous cache hash %d", hash)
	}
	data, err := w.cacheData(hash, c)
	if err != nil {
		return nil, 0, err
	}
	return bytes.NewReader(data), c.sequence, nil
}

func (w *World) column(in worldInput, p *packet.LevelChunk) error {
	if p.CacheEnabled && len(p.BlobHashes) != int(p.SubChunkCount)+1 {
		return errors.New("cache hash count does not match sections plus biome")
	}
	r := bytes.NewReader(p.RawPayload)
	for i := uint32(0); i < p.SubChunkCount; i++ {
		w.work++
		if err := w.checkLimits(); err != nil {
			return err
		}
		data := r
		var source uint64
		if p.CacheEnabled {
			var err error
			data, source, err = w.cached(in, p.BlobHashes[i])
			if err != nil {
				w.issue(in, err.Error())
				continue
			}
		}
		y, layers, err := readSection(data, nil)
		if err != nil {
			if !p.CacheEnabled {
				return fmt.Errorf("inline section %d: %w", i, err)
			}
			w.issue(in, fmt.Sprintf("cached section %d: %v", i, err))
			continue
		}
		if p.CacheEnabled {
			w.tail(in, data.Len())
		}
		w.replace(in, sectionKey{in.flow, p.Dimension, [3]int32{p.Position[0], y, p.Position[1]}}, layers, source, false)
	}
	return w.columnBiomes(in, p, r)
}

func (w *World) sub(in worldInput, p *packet.SubChunk, entry protocol.SubChunkEntry) error {
	k := sectionKey{Flow: in.flow, Dimension: p.Dimension}
	for i, offset := range entry.Offset {
		coord := int64(p.Position[i]) + int64(offset)
		if coord < math.MinInt32 || coord > math.MaxInt32 {
			return errors.New("section coordinate overflow")
		}
		k.Position[i] = int32(coord)
	}
	if entry.Result == protocol.SubChunkResultSuccessAllAir {
		w.replace(in, k, nil, 0, true)
		return nil
	}
	if entry.Result != protocol.SubChunkResultSuccess {
		return fmt.Errorf("section %v result %d", k.Position, entry.Result)
	}
	raw, ok := entry.RawPayload.Value()
	r := bytes.NewReader(raw)
	var source uint64
	if hash, present := entry.BlobHash.Value(); p.CacheEnabled && present {
		// Cached sections may carry block entities separately in RawPayload.
		var err error
		r, source, err = w.cached(in, hash)
		if err != nil {
			return err
		}
	} else if !ok || len(raw) == 0 {
		return errors.New("section has no inline data or cache reference")
	}
	_, layers, err := readSection(r, &k.Position[1])
	if err != nil {
		return err
	}
	w.replace(in, k, layers, source, false)
	if source != 0 {
		w.tail(in, r.Len())
		r = bytes.NewReader(raw)
	}
	w.actorTail(r, in, k.Dimension, &k, nil)
	return nil
}

func (w *World) apply(in worldInput) error {
	if in.id == packet.IDStartGame || in.id == packet.IDChangeDimension {
		delete(w.dimensions, in.flow)
	}
	if in.id == packet.IDStartGame {
		if _, exists := w.modes[in.flow]; exists {
			w.modes[in.flow] = blockMode{}
			w.issue(in, "multiple StartGame records for one flow, block palette disabled")
		} else {
			w.modes[in.flow] = in.mode
			if in.registryIssue != "" && (w.palette != nil || len(in.blocks) > 0) {
				w.issue(in, in.registryIssue)
			}
		}
	}
	if in.problem != "" {
		return errors.New(in.problem)
	}
	if in.dimension != nil {
		w.dimensions[in.flow] = *in.dimension
		if in.local != nil {
			return w.entity(in, in.local)
		}
		return nil
	}
	if in.id == packet.IDClientCacheMissResponse {
		return nil
	}
	if in.id == packet.IDBlockActorData {
		return w.actorPacket(in)
	}
	newPacket := serverPackets[in.id]
	if in.client {
		newPacket = clientPackets[in.id]
	}
	if newPacket == nil {
		return fmt.Errorf("missing server codec for packet %d", in.id)
	}
	p := newPacket()
	var shield int32
	if transactionPacket(in.id) || itemPacket(in.id) || in.id == packet.IDAddItemActor || in.id == packet.IDMobEquipment || in.id == packet.IDMobArmourEquipment || in.id == packet.IDUpdateAttributes || in.id == packet.IDAddPlayer || in.id == packet.IDAddActor || in.id == packet.IDSetActorData || in.id == packet.IDSetPassengerOfBlock {
		w.itemBytes += len(in.raw)
		if err := w.checkLimits(); err != nil {
			return err
		}
		ctx := w.itemContext(in.flow)
		if in.id == packet.IDItemRegistry {
			ctx.names = nil
			ctx.registry = 0
			ctx.shield = 0
		}
		shield = ctx.shield
		in.tags = map[*protocol.ItemInstance][]byte{}
	}
	if err := decodeWorldPacket(in.raw, p, shield, in.tags); err != nil {
		return err
	}
	if transactionPacket(in.id) {
		return w.transaction(in, p)
	}
	if itemPacket(in.id) {
		return w.inventory(in, p)
	}
	if entityPacket(in.id) {
		return w.entity(in, p)
	}
	switch v := p.(type) {
	case *packet.ChangeDimension:
		w.dimensions[in.flow] = v.Dimension
		if idx := w.entities[in.flow]; idx != nil {
			if e := idx.byRuntime[idx.local]; e != nil && e.Local {
				if _, err := json.Marshal(v.Position); err != nil {
					return fmt.Errorf("invalid player destination: %w", err)
				}
				idx.unlink(e.Unique, len(w.sources))
				e.BlockRide = nil
				e.Dimension, e.Position, e.Last = v.Dimension, v.Position, in.sequence
			}
		}
		return nil
	case *packet.LevelChunk:
		return w.column(in, v)
	case *packet.SubChunk:
		for i, entry := range v.SubChunkEntries {
			w.work++
			if err := w.checkLimits(); err != nil {
				return err
			}
			if err := w.sub(in, v, entry); err != nil {
				w.issue(in, fmt.Sprintf("entry %d: %v", i, err))
			}
		}
		return nil
	}
	dim, ok := w.dimensions[in.flow]
	if !ok {
		return errors.New("block update lacks a selected StartGame or ChangeDimension")
	}
	switch v := p.(type) {
	case *packet.UpdateBlock:
		return w.patch(in, dim, v.Position, v.Layer, v.NewBlockRuntimeID)
	case *packet.UpdateBlockSynced:
		return w.patch(in, dim, v.Position, v.Layer, v.NewBlockRuntimeID)
	case *packet.UpdateSubChunkBlocks:
		for _, block := range v.Blocks {
			if err := w.patch(in, dim, block.BlockPos, 0, block.BlockRuntimeID); err != nil {
				return err
			}
		}
		for _, block := range v.Extra {
			if err := w.patch(in, dim, block.BlockPos, 1, block.BlockRuntimeID); err != nil {
				return err
			}
		}
	}
	return nil
}

type layerReport struct {
	Layer uint32      `json:"layer"`
	Runs  [][4]uint64 `json:"runs"`
}

func (l *blockLayer) report(id uint32) layerReport {
	out := layerReport{Layer: id}
	for start := uint64(0); start < sectionVolume; {
		end := start + 1
		for end < sectionVolume && l.ids[end] == l.ids[start] && l.sources[end] == l.sources[start] {
			end++
		}
		if l.sources[start] != 0 {
			out.Runs = append(out.Runs, [4]uint64{start, end - start, uint64(l.ids[start]), l.sources[start]})
		}
		start = end
	}
	return out
}

func (w *World) IssueCount() int { return len(w.issues) }

func (w *World) reconstruct() error {
	for _, in := range w.inputs {
		if err := w.apply(in); err != nil {
			w.issue(in, err.Error())
		}
		if err := w.checkLimits(); err != nil {
			return err
		}
	}
	w.finishEffects()
	return nil
}
func (w *World) Write(out io.Writer) error {
	if err := w.reconstruct(); err != nil {
		return err
	}
	digest := ""
	if w.palette != nil {
		digest = w.palette.digest
	}
	enc := json.NewEncoder(out)
	if err := enc.Encode(map[string]any{"kind": "world.summary", "capture_id": w.manifest.CaptureID, "protocol_id": protocol.CurrentProtocol, "observations": len(w.inputs), "sections": len(w.order), "layers": w.layers, "biome_sections": len(w.biomeOrder), "inventory_transactions": len(w.transactions), "corrected_stack_counts": w.correctedCounts, "unresolved_stack_counts": w.unresolvedCounts, "unresolved_item_observations": w.unresolvedItems, "entity_spawns": w.spawned, "entity_removals": w.removed, "unmatched_entity_updates": w.unmatched, "block_entity_observations": w.actorCount, "palette_sha256": digest, "issues": w.issues, "unparsed_tails": w.tails}); err != nil {
		return err
	}
	for _, s := range w.order {
		row := struct {
			Kind string `json:"kind"`
			*sectionState
			Blocks []layerReport `json:"blocks"`
		}{Kind: "world.section", sectionState: s, Blocks: []layerReport{}}
		for _, id := range slices.Sorted(maps.Keys(s.Layers)) {
			row.Blocks = append(row.Blocks, s.Layers[id].report(id))
		}
		if err := enc.Encode(row); err != nil {
			return err
		}
	}
	if err := w.writeBiomes(enc); err != nil {
		return err
	}
	for _, row := range w.transactions {
		if err := enc.Encode(row); err != nil {
			return err
		}
	}
	if err := w.writeInventories(enc); err != nil {
		return err
	}
	if err := w.writeLinks(enc); err != nil {
		return err
	}
	if err := w.writeEntities(enc); err != nil {
		return err
	}
	if err := w.writeActors(enc); err != nil {
		return err
	}
	if err := w.writeRegistry(enc); err != nil {
		return err
	}
	return w.writePalette(enc)
}
