package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"github.com/NhanAZ/BedrockEngineeringSuite/internal/capture"
	"github.com/sandertv/gophertunnel/minecraft/nbt"
	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInspectWorldTransactions(t *testing.T) {
	root := filepath.Join(t.TempDir(), "world")
	r, err := capture.New(root, capture.Options{CaptureID: "transactions", GeneratorName: "bedrock-engineering-suite-golem", Values: map[string]string{"protocol_id": "2259"}})
	if err != nil {
		t.Fatal(err)
	}
	add := func(p packet.Packet, client bool, sub byte) {
		t.Helper()
		var buf bytes.Buffer
		p.Marshal(protocol.NewWriter(&buf, 0))
		e := capture.Event{Kind: "packet.raw", SessionID: "a", ConnectionID: "u", Channel: "upstream", Direction: capture.DirectionServerToClient, Packet: &capture.PacketInfo{ID: p.ID(), TargetSubClient: sub}}
		if client {
			e.Direction = capture.DirectionClientToServer
			e.Packet.SenderSubClient = sub
			e.Packet.TargetSubClient = 0
		}
		if _, err := r.Record(t.Context(), capture.Record{Event: e, Raw: buf.Bytes(), Representation: "bedrock_packet_payload"}); err != nil {
			t.Fatal(err)
		}
	}
	move := &packet.PlayerAuthInput{InputData: protocol.NewInputFlags(packet.InputFlagCount)}
	add(move, true, 2)
	move.ItemInteractionData = protocol.Option(protocol.UseItemTransactionData{LegacyRequestID: -2, Hand: 1, HotBarSlot: 7})
	add(move, true, 2)
	resp := &packet.ItemStackResponse{Responses: []protocol.ItemStackResponse{{RequestID: -2, Status: 1}}}
	add(resp, false, 1)
	add(resp, false, 2)
	if err := r.Close("closed", nil); err != nil {
		t.Fatal(err)
	}
	out := inspectOutput(t, root, 0, "--format", "world")
	rows := bytes.Split(bytes.TrimSpace(out), []byte("\n"))
	if len(rows) != 4 || !bytes.Contains(rows[0], []byte(`"observations":3`)) || !bytes.Contains(rows[1], []byte(`"hand":1`)) || !bytes.Contains(rows[2], []byte(`"unmatched_request":true`)) || !bytes.Contains(rows[3], []byte(`"request_sequence":2`)) {
		t.Fatal(string(out))
	}
}

func TestInspectWorld(t *testing.T) {
	root := filepath.Join(t.TempDir(), "world")
	r, err := capture.New(root, capture.Options{CaptureID: "world-test", GeneratorName: "bedrock-engineering-suite-golem", Values: map[string]string{"protocol_id": "2259"}})
	if err != nil {
		t.Fatal(err)
	}
	e := capture.Event{Kind: "packet.decoded", SessionID: "a", ConnectionID: "u", Channel: "upstream", Direction: capture.DirectionServerToClient, Packet: &capture.PacketInfo{ID: packet.IDStartGame}, Data: json.RawMessage(`{"fields":{"Dimension":0}}`)}
	if _, err := r.Record(t.Context(), capture.Record{Event: e}); err != nil {
		t.Fatal(err)
	}
	e.Kind, e.Data = "packet.raw", nil
	add := func(p packet.Packet) {
		t.Helper()
		var b bytes.Buffer
		p.Marshal(protocol.NewWriter(&b, 0))
		e.Packet = &capture.PacketInfo{ID: p.ID()}
		if _, err := r.Record(t.Context(), capture.Record{Event: e, Raw: b.Bytes(), Representation: "bedrock_packet_payload"}); err != nil {
			t.Fatal(err)
		}
	}
	cached := &packet.LevelChunk{Position: protocol.ChunkPos{-1, 0}, CacheEnabled: true, SubChunkCount: 1, BlobHashes: []uint64{777, 888}}
	add(cached)
	add(&packet.UpdateBlock{Position: protocol.BlockPos{-1, -1, 15}, NewBlockRuntimeID: 99})
	add(&packet.ClientCacheMissResponse{Blobs: []protocol.CacheBlob{{Hash: 777, Payload: []byte{9, 1, 255, 1, 14}}}})
	add(&packet.SubChunk{Position: protocol.SubChunkPos{1, 0, 0}, SubChunkEntries: []protocol.SubChunkEntry{
		{Offset: protocol.SubChunkOffset{-1, 0, 0}, Result: protocol.SubChunkResultSuccessAllAir},
		{Result: protocol.SubChunkResultSuccess, RawPayload: protocol.Option([]byte{8, 1, 1, 8})},
	}})
	add(&packet.UpdateSubChunkBlocks{Blocks: []protocol.BlockChangeEntry{{BlockPos: protocol.BlockPos{1, 3, 2}, BlockRuntimeID: 100}}, Extra: []protocol.BlockChangeEntry{{BlockRuntimeID: 101}}})
	add(&packet.ChangeDimension{Dimension: 2})
	add(&packet.UpdateBlockSynced{NewBlockRuntimeID: 60, Layer: 1})
	add(&packet.LevelChunk{Dimension: 2, Position: protocol.ChunkPos{3, 5}, SubChunkCount: 1, RawPayload: []byte{9, 1, 0, 1, 6, 88, 88}})
	e.Hop = 2
	add(cached)
	add(&packet.UpdateBlock{})
	add(&packet.LevelChunk{SubChunkCount: 1, RawPayload: []byte{9, 1}})
	e.Direction = capture.DirectionClientToServer
	add(cached)
	if err := r.Close("closed", nil); err != nil {
		t.Fatal(err)
	}
	var out, diag bytes.Buffer
	if run([]string{"inspect", "--format", "world", root}, &out, &diag) != 0 || !strings.Contains(diag.String(), "6 issues") {
		t.Fatalf("%s %s", diag.String(), out.String())
	}
	rows := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(rows) != 6 {
		t.Fatal(out.String())
	}
	for i, wants := range [][]string{
		{`"observations":12`, `"sections":5`, `"unparsed_tails":[{"sequence":9,"bytes":2}]`, "biomes: missing or ambiguous cache hash 888", "biome section Y 0", "missing or ambiguous cache", "lacks a selected", "inline section 0"},
		{`"section":[-1,-1,0]`, `"cache_sequence":4`, `"runs":[[0,4095,7,2],[4095,1,99,3]]`},
		{`"base_air_sequence":5`, `"runs":[[291,1,100,6]]`, `"layer":1,"runs":[[0,1,101,6]]`},
		{`"section":[1,0,0]`, `"runs":[[0,4096,4,5]]`},
		{`"dimension":2`, `"layer":1,"runs":[[0,1,60,8]]`},
		{`"section":[3,0,5]`, `"runs":[[0,4096,3,9]]`},
	} {
		for _, want := range wants {
			if !strings.Contains(rows[i], want) {
				t.Fatalf("want %s in %s", want, rows[i])
			}
		}
	}
	if !bytes.Equal(out.Bytes(), inspectOutput(t, root, 0, "--format", "world")) {
		t.Fatal("unstable reconstruction")
	}
	early := string(inspectOutput(t, root, 0, "--format", "world", "--to-sequence", "3"))
	if !strings.Contains(early, "missing or ambiguous cache") || !strings.Contains(early, `"runs":[[4095,1,99,3]]`) {
		t.Fatal(early)
	}
}

func saveFixture(t *testing.T, id, name string, x int32) string {
	t.Helper()
	root := filepath.Join(t.TempDir(), "capture")
	r, err := capture.New(root, capture.Options{CaptureID: id, GeneratorName: "bedrock-engineering-suite", Values: map[string]string{"protocol_id": "2259"}})
	if err != nil {
		t.Fatal(err)
	}
	e := capture.Event{Kind: "packet.decoded", SessionID: id, ConnectionID: "c", Channel: "upstream", Direction: capture.DirectionServerToClient, Packet: &capture.PacketInfo{ID: packet.IDStartGame}, Data: json.RawMessage(`{"fields":{"WorldName":"` + name + `","Dimension":0,"Blocks":[],"UseBlockNetworkIDHashes":true}}`)}
	if _, err := r.Record(t.Context(), capture.Record{Event: e}); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	p := &packet.UpdateBlock{Position: protocol.BlockPos{x, 0, 0}, NewBlockRuntimeID: 2150698529}
	p.Marshal(protocol.NewWriter(&buf, 0))
	e.Kind, e.Data, e.Packet = "packet.raw", nil, &capture.PacketInfo{ID: p.ID()}
	if _, err := r.Record(t.Context(), capture.Record{Event: e, Raw: buf.Bytes(), Representation: "bedrock_packet_payload"}); err != nil {
		t.Fatal(err)
	}
	if err := r.Close("closed", nil); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestInspectMCWorld(t *testing.T) {
	root := saveFixture(t, "first", "garden", 0)
	palette := filepath.Join(t.TempDir(), "states.nbt")
	var data bytes.Buffer
	for _, name := range []string{"minecraft:air", "minecraft:stone"} {
		if err := nbt.NewEncoder(&data).Encode(map[string]any{"name": name, "states": map[string]any{}, "version": int32(18168865)}); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(palette, data.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	inspectOutput(t, root, 2, "--format", "mcworld")
	inspectOutput(t, root, 2, "--format", "jsonl", "--block-palette", palette)
	inspectOutput(t, root, 1, "--format", "mcworld", "--block-palette", palette, "--kind", "packet.raw")
	world := inspectOutput(t, root, 0, "--format", "world", "--block-palette", palette)
	if !bytes.Contains(world, []byte(`"name":"minecraft:stone"`)) {
		t.Fatal(string(world))
	}
	output := inspectOutput(t, root, 0, "--format", "mcworld", "--block-palette", palette)
	if _, err := zip.NewReader(bytes.NewReader(output), int64(len(output))); err != nil {
		t.Fatal(err)
	}
	second := saveFixture(t, "second", "garden", 16)
	other := saveFixture(t, "third", "outside", 0)
	inspectOutput(t, root, 2, "--format", "world", second)
	for _, bad := range []string{root, other} {
		if out := inspectOutput(t, bad, 1, "--format", "mcworld", "--block-palette", palette, root); len(out) > 0 {
			t.Fatal("partial archive")
		}
	}
	data2 := inspectOutput(t, second, 0, "--format", "mcworld", "--block-palette", palette, root)
	z, err := zip.NewReader(bytes.NewReader(data2), int64(len(data2)))
	if err != nil {
		t.Fatal(err)
	}
	f, err := z.Open("bedrock-engineering-suite.json")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	raw, err := io.ReadAll(f)
	if err != nil || !bytes.Contains(raw, []byte(`"columns":2`)) || !bytes.Contains(raw, []byte(`"capture_id":"second"`)) {
		t.Fatal(err, string(raw))
	}
}
