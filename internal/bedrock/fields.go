package bedrock

import (
	"bytes"
	"fmt"
	"image/color"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/NhanAZ/BedrockEngineeringSuite/internal/capture"
	"github.com/go-gl/mathgl/mgl32"
	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

const MaxTraceBytes = 4 << 20
const maxSpans = 256

type WireSpan struct {
	Path     string `json:"path"`
	Offset   int    `json:"offset"`
	Length   int    `json:"length"`
	Encoding string `json:"encoding"`
	Value    string `json:"value"`
}
type WireFields struct {
	Sequence uint64     `json:"sequence"`
	SHA256   string     `json:"sha256,omitempty"`
	Size     int64      `json:"size"`
	Packet   string     `json:"packet,omitempty"`
	Spans    []WireSpan `json:"spans"`
	Linked   int        `json:"linked_bytes"`
	Limited  bool       `json:"limited,omitempty"`
	Issue    string     `json:"issue,omitempty"`
}

func NativeProtocol(m capture.Manifest) bool {
	return isNativeGenerator(m.Generator.Name) && m.Options.Values["protocol_id"] == strconv.Itoa(protocol.CurrentProtocol)
}

func isNativeGenerator(name string) bool {
	switch name {
	case "bedrock-engineering-suite", "bedrock-engineering-suite-golem", "bedrock-debug-proxy", "bedrock-debug-proxy-golem":
		return true
	default:
		return false
	}
}

// TraceFields reads a packet body or a UDP observation in isolation.
func TraceFields(m capture.Manifest, e capture.Event, raw []byte) (f WireFields) {
	f.Sequence = e.Sequence
	f.Spans = []WireSpan{}
	if e.Blob == nil {
		f.Issue = "missing blob"
		return
	}
	f.SHA256, f.Size = e.Blob.SHA256, e.Blob.Size
	switch {
	case f.Size > MaxTraceBytes:
		f.Issue = "body exceeds 4 MiB"
	case int64(len(raw)) != f.Size:
		f.Issue = "incomplete preview, use inspect --format fields"
	case e.Kind == "transport.datagram" && e.Blob.Representation == DatagramLayer:
		f.traceUDP(raw)
	case !NativeProtocol(m):
		f.Issue = "unsupported producer or protocol"
	case e.Kind != "packet.raw" || e.Blob.Representation != "bedrock_packet_payload" || e.Packet == nil:
		f.Issue = "missing native packet body"
	default:
		p := tracePacket(e)
		if p == nil {
			f.Issue = "packet or direction outside trace coverage"
			return
		}
		f.Packet = reflect.TypeOf(p).Elem().Name()
		f.traceBody(p, raw)
	}
	return
}

var clientPackets = packet.NewClientPool()
var serverPackets = packet.NewServerPool()

func tracePacket(e capture.Event) packet.Packet {
	var makePacket func() packet.Packet
	switch e.Direction {
	case capture.DirectionServerToClient:
		makePacket = serverPackets[e.Packet.ID]
	case capture.DirectionClientToServer:
		makePacket = clientPackets[e.Packet.ID]
	}
	if makePacket == nil {
		return nil
	}
	p := makePacket()
	switch p.(type) {
	case *packet.NetworkSettings, *packet.RequestNetworkSettings, *packet.PlayStatus, *packet.SetTime,
		*packet.Text, *packet.MoveActorAbsolute, *packet.MovePlayer, *packet.PlayerAction, *packet.UpdateBlock,
		*packet.UpdateBlockSynced, *packet.LevelChunk, *packet.SubChunk, *packet.ChangeDimension,
		*packet.ClientBoundMapItemData, *packet.ChunkRadiusUpdated, *packet.RequestChunkRadius,
		*packet.SetLocalPlayerAsInitialised, *packet.NetworkStackLatency, *packet.SetActorMotion,
		*packet.SetHealth, *packet.SetDifficulty, *packet.SetPlayerGameType, *packet.Respawn, *packet.ModalFormRequest,
		*packet.Login, *packet.ClientCacheStatus, *packet.ServerToClientHandshake, *packet.ClientToServerHandshake,
		*packet.PacketViolationWarning, *packet.PlayerAuthInput,
		*packet.Transfer, *packet.Disconnect, *packet.UpdateSubChunkBlocks,
		*packet.ClientCacheMissResponse, *packet.ClientCacheBlobStatus, *packet.SubChunkRequest:
		return p
	}
	return nil
}

func (f *WireFields) add(path, encoding string, start, length int, value string) {
	if len(f.Spans) >= maxSpans {
		f.Limited = true
		return
	}
	f.Spans = append(f.Spans, WireSpan{Path: path, Offset: start, Length: length, Encoding: encoding, Value: value})
	f.Linked += length
}

type fieldReader struct {
	*protocol.Reader
	stream  *bytes.Reader
	fields  map[any]string
	result  *WireFields
	pending []pendingRead
}

func (f *WireFields) traceBody(p packet.Packet, raw []byte) {
	stream := bytes.NewReader(raw)
	r := &fieldReader{Reader: protocol.NewReader(bodyReader{stream}, 0, true), stream: stream, fields: map[any]string{}, result: f}
	defer func() {
		if recover() != nil && f.Issue == "" {
			f.Issue = fmt.Sprintf("decode failed at byte %d", len(raw)-stream.Len())
		}
	}()
	obj := reflect.ValueOf(p).Elem()
	defer r.resolveNested(obj)
	for i := 0; i < obj.NumField(); i++ {
		field := obj.Field(i)
		if !field.CanInterface() {
			continue
		}
		path := "/" + obj.Type().Field(i).Name
		r.fields[field.Addr().Interface()] = path
		if field.Kind() == reflect.Array && field.Len() <= 16 {
			for j := 0; j < field.Len(); j++ {
				r.fields[field.Index(j).Addr().Interface()] = path + "/" + strconv.Itoa(j)
			}
		}
	}
	p.Marshal(r)
	if stream.Len() != 0 {
		f.Issue = fmt.Sprintf("%d trailing bytes", stream.Len())
	}
}

func traceRead[T any](r *fieldReader, x *T, encoding string, read func(*T)) {
	before := r.stream.Len()
	read(x)
	path, ok := r.fields[x]
	if !ok && len(r.pending) >= maxSpans {
		r.result.Limited = true
		return
	}
	var value string
	switch v := any(*x).(type) {
	case string:
		value = fmt.Sprintf("%d UTF-8 bytes", len(v))
	case color.RGBA:
		value = fmt.Sprintf("RGBA(%d,%d,%d,%d)", v.R, v.G, v.B, v.A)
	case []byte:
		value = fmt.Sprintf("%d bytes", len(v))
	default:
		value = fmt.Sprint(v)
	}
	offset, length := int(r.result.Size)-before, before-r.stream.Len()
	if !ok {
		r.pending = append(r.pending, pendingRead{reflect.ValueOf(x), WireSpan{Offset: offset, Length: length, Encoding: encoding, Value: value}})
		return
	}
	r.result.add(path, encoding, offset, length, value)
}

type pendingRead struct {
	dest reflect.Value
	span WireSpan
}

// Slice storage only exists after the codec reads the count. Keep actual
// pointers alive and compare them by type and identity after allocation.
func (r *fieldReader) resolveNested(obj reflect.Value) {
	if len(r.pending) == 0 {
		return
	}
	candidates := make(map[uintptr][]int, len(r.pending))
	for i, p := range r.pending {
		key := p.dest.Pointer()
		candidates[key] = append(candidates[key], i)
	}
	budget := 4 * maxSpans
	var visit func(reflect.Value, string, int)
	visit = func(v reflect.Value, path string, depth int) {
		if budget == 0 || depth > 8 {
			r.result.Limited = true
			return
		}
		budget--
		if v.CanAddr() {
			addr := v.Addr()
			matched := false
			for _, i := range candidates[addr.Pointer()] {
				read := &r.pending[i]
				if addr.Equal(read.dest) {
					read.span.Path = path
					matched = true
				}
			}
			if matched {
				return
			}
		}
		switch v.Kind() {
		case reflect.Struct:
			t := v.Type()
			optional := t.PkgPath() == reflect.TypeFor[protocol.Optional[bool]]().PkgPath() && strings.HasPrefix(t.Name(), "Optional[")
			for i := 0; i < v.NumField(); i++ {
				field := t.Field(i)
				switch {
				case field.IsExported():
					visit(v.Field(i), path+"/"+field.Name, depth+1)
				case optional && field.Name == "set":
					visit(v.Field(i), path+"/$present", depth+1)
				case optional && field.Name == "val" && v.FieldByName("set").Bool():
					visit(v.Field(i), path, depth+1)
				}
			}
		case reflect.Slice, reflect.Array:
			if v.Kind() == reflect.Slice && v.Type().Elem().Kind() == reflect.Uint8 {
				return
			}
			for i := 0; i < v.Len(); i++ {
				if budget == 0 {
					r.result.Limited = true
					break
				}
				visit(v.Index(i), path+"/"+strconv.Itoa(i), depth+1)
			}
		}
	}
	visit(obj, "", 0)
	for _, p := range r.pending {
		s := p.span
		if s.Path != "" {
			r.result.add(s.Path, s.Encoding, s.Offset, s.Length, s.Value)
		}
	}
	slices.SortFunc(r.result.Spans, func(a, b WireSpan) int { return a.Offset - b.Offset })
}

// Inventory decoding depends on session state that a single body lacks.
func (r *fieldReader) PlayerInventoryAction(*protocol.UseItemTransactionData) {
	r.result.Issue = "trace stopped before inventory data"
	panic(r.result.Issue)
}

func (r *fieldReader) StackRequestAction(*protocol.StackRequestAction) {
	r.result.Issue = "trace stopped before a stack request action"
	panic(r.result.Issue)
}

func (r *fieldReader) BEARGB(x *color.RGBA) { traceRead(r, x, "BEARGB", r.Reader.BEARGB) }
func (r *fieldReader) Uint8(x *uint8)       { traceRead(r, x, "Uint8", r.Reader.Uint8) }
func (r *fieldReader) Int8(x *int8)         { traceRead(r, x, "Int8", r.Reader.Int8) }
func (r *fieldReader) Uint16(x *uint16)     { traceRead(r, x, "Uint16", r.Reader.Uint16) }
func (r *fieldReader) Int16(x *int16)       { traceRead(r, x, "Int16", r.Reader.Int16) }
func (r *fieldReader) Int32(x *int32)       { traceRead(r, x, "Int32", r.Reader.Int32) }
func (r *fieldReader) BEInt32(x *int32)     { traceRead(r, x, "BEInt32", r.Reader.BEInt32) }
func (r *fieldReader) Uint32(x *uint32)     { traceRead(r, x, "Uint32", r.Reader.Uint32) }
func (r *fieldReader) Uint64(x *uint64)     { traceRead(r, x, "Uint64", r.Reader.Uint64) }
func (r *fieldReader) Int64(x *int64)       { traceRead(r, x, "Int64", r.Reader.Int64) }
func (r *fieldReader) Float32(x *float32)   { traceRead(r, x, "Float32", r.Reader.Float32) }
func (r *fieldReader) Float64(x *float64)   { traceRead(r, x, "Float64", r.Reader.Float64) }
func (r *fieldReader) Bool(x *bool)         { traceRead(r, x, "Bool", r.Reader.Bool) }
func (r *fieldReader) Varuint32(x *uint32)  { traceRead(r, x, "Varuint32", r.Reader.Varuint32) }
func (r *fieldReader) Varint32(x *int32)    { traceRead(r, x, "Varint32", r.Reader.Varint32) }
func (r *fieldReader) Varint64(x *int64)    { traceRead(r, x, "Varint64", r.Reader.Varint64) }
func (r *fieldReader) Varuint64(x *uint64)  { traceRead(r, x, "Varuint64", r.Reader.Varuint64) }
func (r *fieldReader) ActorRuntimeID(x *uint64) {
	traceRead(r, x, "ActorRuntimeID", r.Reader.ActorRuntimeID)
}
func (r *fieldReader) ActorUniqueID(x *int64) {
	traceRead(r, x, "ActorUniqueID", r.Reader.ActorUniqueID)
}
func (r *fieldReader) ActorUniqueIDVaruint64(x *uint64) {
	traceRead(r, x, "ActorUniqueIDVaruint64", r.Reader.ActorUniqueIDVaruint64)
}
func (r *fieldReader) ByteFloat(x *float32)          { traceRead(r, x, "ByteFloat", r.Reader.ByteFloat) }
func (r *fieldReader) String(x *string)              { traceRead(r, x, "String", r.Reader.String) }
func (r *fieldReader) ByteSlice(x *[]byte)           { traceRead(r, x, "ByteSlice", r.Reader.ByteSlice) }
func (r *fieldReader) BlockPos(x *protocol.BlockPos) { traceRead(r, x, "BlockPos", r.Reader.BlockPos) }
func (r *fieldReader) ChunkPos(x *protocol.ChunkPos) { traceRead(r, x, "ChunkPos", r.Reader.ChunkPos) }
func (r *fieldReader) SubChunkPos(x *protocol.SubChunkPos) {
	traceRead(r, x, "SubChunkPos", r.Reader.SubChunkPos)
}
func (r *fieldReader) Vec3(x *mgl32.Vec3) { traceRead(r, x, "Vec3", r.Reader.Vec3) }
func (r *fieldReader) Vec2(x *mgl32.Vec2) { traceRead(r, x, "Vec2", r.Reader.Vec2) }
