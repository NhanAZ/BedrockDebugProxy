package main

import (
	"bytes"
	"context"
	"encoding/json"
	"image/color"
	"image/png"
	"path/filepath"
	"strings"
	"testing"

	"github.com/NhanAZ/BedrockEngineeringSuite/internal/bedrock"
	"github.com/NhanAZ/BedrockEngineeringSuite/internal/capture"
	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

func TestInspectMapTextures(t *testing.T) {
	root := filepath.Join(t.TempDir(), "maps")
	r, err := capture.New(root, capture.Options{CaptureID: "texture-test", GeneratorName: "bedrock-engineering-suite-golem", Values: map[string]string{"protocol_id": "2259"}})
	if err != nil {
		t.Fatal(err)
	}
	event := capture.Event{Kind: "packet.raw", SessionID: "a", ConnectionID: "u", Channel: "upstream", Direction: capture.DirectionServerToClient, Packet: &capture.PacketInfo{ID: packet.IDClientBoundMapItemData}}
	add := func(raw []byte) {
		t.Helper()
		if _, err := r.Record(context.Background(), capture.Record{Event: event, Raw: raw, Representation: "bedrock_packet_payload"}); err != nil {
			t.Fatal(err)
		}
	}
	// Independent 3 by 2 region at (4,5), map -1, dimension 2.
	region := []byte{1, 2, 0, 0, 0, 0, 0, 1, 0, 0, 0, 1, 6, 1, 4, 1, 8, 1, 10, 1, 6,
		0, 0, 1, 255, 0, 0, 2, 255, 0, 0, 3, 255, 0, 0, 4, 255, 0, 0, 5, 255, 9, 8, 7, 0}
	add(region)
	p := packet.ClientBoundMapItemData{MapID: -1, Dimension: 2, Scale: protocol.Option(byte(0)),
		Width: protocol.Option(int32(1)), Height: protocol.Option(int32(1)), XOffset: protocol.Option(int32(4)), YOffset: protocol.Option(int32(5)),
		Pixels: protocol.Option([]color.RGBA{{R: 11, G: 12, B: 13, A: 14}})}
	encode := func() {
		var b bytes.Buffer
		p.Marshal(protocol.NewWriter(&b, 0))
		add(b.Bytes())
	}
	encode()
	p.XOffset = protocol.Option(int32(128))
	encode()
	add(region[:len(region)-1])
	add(append(bytes.Clone(region), 0))
	p.XOffset = protocol.Option(int32(0))
	p.Width = protocol.Option(int32(2))
	encode()
	p = packet.ClientBoundMapItemData{}
	encode()
	event.Hop = 2
	add(region)
	event.Channel = "downstream"
	add(region)
	event.Packet.TargetSubClient = 1
	add(region)
	event.Direction = capture.DirectionClientToServer
	add(region)
	if err := r.Close("closed", nil); err != nil {
		t.Fatal(err)
	}

	var out, diag bytes.Buffer
	if run([]string{"inspect", "--format", "maps", root}, &out, &diag) != 0 || !strings.Contains(diag.String(), "excludes 4") {
		t.Fatalf("diagnostics %s", diag.String())
	}
	var result struct {
		Observations int `json:"observations"`
		Metadata     int `json:"metadata_only"`
		Rejected     []struct {
			Sequence int `json:"sequence"`
		} `json:"rejected"`
		Tiles []struct {
			ID        string `json:"map_id"`
			Sequences []int  `json:"sequences"`
			Count     int    `json:"observed_pixels"`
			Image     []byte `json:"png_base64"`
			Mask      []byte `json:"coverage_png_base64"`
		} `json:"tiles"`
	}
	if err := json.Unmarshal(out.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.Observations != 10 || result.Metadata != 1 || len(result.Rejected) != 4 || len(result.Tiles) != 4 {
		t.Fatalf("observations %d, metadata %d, rejected %v, tiles %d", result.Observations, result.Metadata, result.Rejected, len(result.Tiles))
	}
	for i, v := range result.Rejected {
		if v.Sequence != i+3 {
			t.Fatal(v)
		}
	}
	tile := result.Tiles[0]
	if tile.ID != "-1" || tile.Count != 6 || len(tile.Sequences) != 2 || tile.Sequences[0] != 1 || tile.Sequences[1] != 2 {
		t.Fatal("wrong tile provenance")
	}
	img, err := png.Decode(bytes.NewReader(tile.Image))
	if err != nil {
		t.Fatal(err)
	}
	mask, err := png.Decode(bytes.NewReader(tile.Mask))
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds().Dx() != 128 || img.Bounds().Dy() != 128 || img.At(4, 5) != (color.NRGBA{R: 11, G: 12, B: 13, A: 14}) || img.At(4, 6) != (color.NRGBA{R: 4, A: 255}) || img.At(6, 6) != (color.NRGBA{R: 7, G: 8, B: 9}) || mask.At(6, 6) != (color.Gray{Y: 255}) || mask.At(7, 6) != (color.Gray{}) {
		t.Fatalf("pixels %v %v %v, coverage %v %v", img.At(4, 5), img.At(4, 6), img.At(6, 6), mask.At(6, 6), mask.At(7, 6))
	}
	if !bytes.Equal(out.Bytes(), inspectOutput(t, root, 0, "--format", "maps")) {
		t.Fatal("map report changed")
	}
	got := inspectOutput(t, root, 0, "--format", "maps", "--sequences", "2,11")
	if !bytes.Contains(got, []byte(`"observed_pixels": 1`)) || !bytes.Contains(got, []byte(`"observations": 1`)) {
		t.Fatal(string(got))
	}
}

func TestMapCaptureCompatibility(t *testing.T) {
	for _, tc := range []struct {
		name, version string
		accepted      bool
	}{
		{"bedrock-engineering-suite", "2259", true}, {"bedrock-engineering-suite", "2225", false}, {"bedrock-engineering-suite-import", "2259", false}, {"bedrock-engineering-suite-golem", "", false},
	} {
		_, err := bedrock.NewMapTextures(capture.Manifest{Generator: capture.Generator{Name: tc.name}, Options: capture.CaptureOptions{Values: map[string]string{"protocol_id": tc.version}}})
		if (err == nil) != tc.accepted {
			t.Errorf("generator %v error %v", tc, err)
		}
	}
}
