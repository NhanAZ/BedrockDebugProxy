package bedrock

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"strconv"

	"github.com/NhanAZ/BedrockDebugProxy/internal/capture"
	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

const mapSide = 128

// MapTextures accumulates only the selected observations in capture order.
type MapTextures struct {
	CaptureID    string         `json:"capture_id"`
	Protocol     string         `json:"protocol_id"`
	Observations int            `json:"observations"`
	MetadataOnly int            `json:"metadata_only"`
	Rejected     []mapRejection `json:"rejected"`
	Tiles        []*mapTile     `json:"tiles"`
	byKey        map[mapIdentity]*mapTile
}

type mapIdentity struct {
	Session    string `json:"session_id"`
	Connection string `json:"connection_id"`
	Channel    string `json:"channel"`
	Hop        int    `json:"hop"`
	Sender     byte   `json:"sender_subclient"`
	Target     byte   `json:"target_subclient"`
	Dimension  byte   `json:"dimension"`
	MapID      int64  `json:"map_id,string"`
}

type mapTile struct {
	mapIdentity
	Sequences []uint64 `json:"sequences"`
	Observed  int      `json:"observed_pixels"`
	PNG       []byte   `json:"png_base64"`
	Mask      []byte   `json:"coverage_png_base64"`
	pixels    *image.NRGBA
	known     *image.Gray
}

type mapRejection struct {
	Sequence uint64 `json:"sequence"`
	Reason   string `json:"reason"`
}

func NewMapTextures(m capture.Manifest) (*MapTextures, error) {
	version := m.Options.Values["protocol_id"]
	if (m.Generator.Name != "bedrock-debug-proxy" && m.Generator.Name != "bedrock-debug-proxy-golem") || version != strconv.Itoa(protocol.CurrentProtocol) {
		return nil, fmt.Errorf("maps require a native proxy or Golem capture with protocol %d", protocol.CurrentProtocol)
	}
	return &MapTextures{CaptureID: m.CaptureID, Protocol: version, Tiles: []*mapTile{}, Rejected: []mapRejection{}, byKey: make(map[mapIdentity]*mapTile)}, nil
}

func IsMapUpdate(e capture.Event) bool {
	return e.Kind == "packet.raw" && e.Direction == capture.DirectionServerToClient && e.Packet != nil && e.Packet.ID == packet.IDClientBoundMapItemData
}

// Require full fixed-width reads even at the end of a truncated pixel list.
type mapReader struct{ *bytes.Reader }

func (r mapReader) Read(p []byte) (int, error) { return io.ReadFull(r.Reader, p) }

func decodeMapTexture(raw []byte) (p packet.ClientBoundMapItemData, err error) {
	defer func() {
		if recover() != nil {
			err = errors.New("malformed or over-limit map body")
		}
	}()
	r := mapReader{bytes.NewReader(raw)}
	p.Marshal(protocol.NewReader(r, 0, true))
	if r.Len() != 0 {
		return p, fmt.Errorf("%d trailing bytes", r.Len())
	}
	return p, nil
}

func (m *MapTextures) Add(e capture.Event, c *capture.Cursor) error {
	if !IsMapUpdate(e) {
		return errors.New("expected a server map update")
	}
	if m.Observations >= 65536 {
		return errors.New("map selection exceeds 65536 observations, narrow the filters")
	}
	m.Observations++
	reject := func(reason string) error {
		m.Rejected = append(m.Rejected, mapRejection{Sequence: e.Sequence, Reason: reason})
		return nil
	}
	if e.Blob == nil || e.Blob.Representation != "bedrock_packet_payload" {
		return reject("missing packet body or unknown representation")
	}
	const limit = 1 << 20
	if e.Blob.Size > limit {
		return reject("map body exceeds 1 MiB")
	}
	raw, err := c.Blob(*e.Blob, limit)
	if err != nil {
		return fmt.Errorf("read map event %d: %w", e.Sequence, err)
	}
	p, err := decodeMapTexture(raw)
	if err != nil {
		return reject(err.Error())
	}
	pixels, hasPixels := p.Pixels.Value()
	w, hasW := p.Width.Value()
	h, hasH := p.Height.Value()
	x, hasX := p.XOffset.Value()
	y, hasY := p.YOffset.Value()
	if !hasPixels && !hasW && !hasH && !hasX && !hasY {
		m.MetadataOnly++
		return nil
	}
	if !hasPixels || !hasW || !hasH || !hasX || !hasY {
		return reject("incomplete texture update")
	}
	if w <= 0 || w > mapSide || h <= 0 || h > mapSide || x < 0 || x > mapSide-w || y < 0 || y > mapSide-h || len(pixels) != int(w*h) {
		return reject("invalid texture bounds or pixel count")
	}
	key := mapIdentity{Session: e.SessionID, Connection: e.ConnectionID, Channel: e.Channel, Hop: e.Hop, Sender: e.Packet.SenderSubClient, Target: e.Packet.TargetSubClient, Dimension: p.Dimension, MapID: p.MapID}
	t := m.byKey[key]
	if t == nil {
		if len(m.Tiles) >= 128 {
			return errors.New("map selection exceeds 128 tiles, narrow the filters")
		}
		rect := image.Rect(0, 0, mapSide, mapSide)
		t = &mapTile{mapIdentity: key, pixels: image.NewNRGBA(rect), known: image.NewGray(rect)}
		m.byKey[key] = t
		m.Tiles = append(m.Tiles, t)
	}
	t.Sequences = append(t.Sequences, e.Sequence)
	for i, px := range pixels {
		col, row := int(x)+i%int(w), int(y)+i/int(w)
		t.pixels.SetNRGBA(col, row, color.NRGBA(px))
		if t.known.GrayAt(col, row).Y == 0 {
			t.known.SetGray(col, row, color.Gray{Y: 255})
			t.Observed++
		}
	}
	return nil
}

func (m *MapTextures) EncodeImages() error {
	for _, t := range m.Tiles {
		var pixels, mask bytes.Buffer
		if err := png.Encode(&pixels, t.pixels); err != nil {
			return err
		}
		if err := png.Encode(&mask, t.known); err != nil {
			return err
		}
		t.PNG, t.Mask = pixels.Bytes(), mask.Bytes()
	}
	return nil
}
