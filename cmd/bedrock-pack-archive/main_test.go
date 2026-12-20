package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

func TestMain(m *testing.M) {
	if version := os.Getenv("BPA_TEST_VERSION_HELPER"); version != "" {
		_, _ = fmt.Fprintln(os.Stdout, version)
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func TestArchiveCommandHelp(t *testing.T) {
	for _, cmd := range []string{"archive", "fetch"} {
		if err := run([]string{"help", cmd}); !errors.Is(err, flag.ErrHelp) {
			t.Fatalf("help %s: %v", cmd, err)
		}
		if err := run([]string{cmd}); err == nil {
			t.Fatalf("%s accepted missing arguments", cmd)
		}
	}
}

func TestOrderTargetsNormalizesLegacyEnchantedSelector(t *testing.T) {
	got, err := orderTargets([]string{"experience:Enchanted", "experience:Rob a Mob", "experience:The Hive"})
	if err != nil {
		t.Fatal(err)
	}
	const want = "experience:The Hive,experience:Rob a Mob,experience:Enchanted [Skyblock]"
	if strings.Join(got, ",") != want {
		t.Fatalf("orderTargets() = %q, want %q", strings.Join(got, ","), want)
	}
	if _, err := orderTargets([]string{"experience:Enchanted", "experience:Enchanted [Skyblock]"}); err == nil {
		t.Fatal("orderTargets() accepted both the legacy alias and current Enchanted selector")
	}
}

func TestSpawnedGolemTargetSelection(t *testing.T) {
	for _, test := range []struct {
		name      string
		cubeCraft bool
		oneBlock  bool
	}{
		{name: "experience:CubeCraft", cubeCraft: true},
		{name: " EXPERIENCE:  CUBECRAFT ", cubeCraft: true},
		{name: "experience:OneBlockOnline", oneBlock: true},
		{name: "experience:oneblockonline", oneBlock: true},
		{name: "experience:OneBlockOnline Beta"},
		{name: "experience:The Hive"},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := isCubeCraftTarget(test.name); got != test.cubeCraft {
				t.Fatalf("isCubeCraftTarget() = %t, want %t", got, test.cubeCraft)
			}
			if got := isOneBlockOnlineTarget(test.name); got != test.oneBlock {
				t.Fatalf("isOneBlockOnlineTarget() = %t, want %t", got, test.oneBlock)
			}
		})
	}
}

func TestGolemNetworkArgsFollowTransfersAndQuitAfterSpawn(t *testing.T) {
	got := strings.Join(golemNetworkArgs("experience:OneBlockOnline", `C:\capture`, `C:\quit.jsonl`, 3*time.Minute), "\n")
	want := strings.Join([]string{
		"golem", "network", "--server", "experience:OneBlockOnline",
		"--auth", "device", "--follow-transfers", "--decrypt-resource-packs",
		"--connect-timeout", "3m0s", "--timeout", "90s",
		"--capture", `C:\capture`, "--input", `C:\quit.jsonl`,
	}, "\n")
	if got != want {
		t.Fatalf("golemNetworkArgs() = %q, want %q", got, want)
	}
}

func TestGolemNetworkScenarioAllowsAutomaticOneBlockTransfer(t *testing.T) {
	if got, want := string(golemNetworkScenario("experience:OneBlockOnline")), "{\"op\":\"wait\",\"duration\":\"60s\"}\n{\"op\":\"quit\"}\n"; got != want {
		t.Fatalf("OneBlockOnline scenario = %q, want %q", got, want)
	}
	if got, want := string(golemNetworkScenario("experience:CubeCraft")), "{\"op\":\"quit\"}\n"; got != want {
		t.Fatalf("CubeCraft scenario = %q, want %q", got, want)
	}
}

func TestOneBlockRouteCoverageNoticeKeepsInitialHopAndPriorHistory(t *testing.T) {
	if got, want := oneBlockRouteCoverageNotice(oneBlockAutomaticTransferPath, []result{{Hop: 1}}), "No child-hop pack archive was observed for OneBlockOnline during the 60-second post-spawn window. This fetch contains only offers observed on the initial hop. Keep any prior child-route history."; got != want {
		t.Fatalf("initial-hop-only notice = %q, want %q", got, want)
	}
	if got := oneBlockRouteCoverageNotice(oneBlockAutomaticTransferPath, []result{{Hop: 1}, {Hop: 2}}); got != "" {
		t.Fatalf("child-hop capture notice = %q, want empty", got)
	}
	if got := oneBlockRouteCoverageNotice("", []result{{Hop: 1}}); got != "" {
		t.Fatalf("generic target notice = %q, want empty", got)
	}
}

func TestServerFolderGroupsCurrentEnchantedName(t *testing.T) {
	if got := serverFolder("Enchanted [Skyblock]", "experience:Enchanted [Skyblock]"); got != "Enchanted" {
		t.Fatalf("serverFolder() = %q, want %q", got, "Enchanted")
	}
}

func TestCheckProducerVersion(t *testing.T) {
	binary, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		version string
		accept  bool
	}{
		{version: "0.3.0", accept: true},
		{version: "0.4.0", accept: true},
		{version: "0.4.1-dev", accept: true},
		{version: "0.5.0", accept: true},
		{version: "0.5.1-dev", accept: true},
		{version: "0.6.0", accept: true},
		{version: "0.6.1", accept: true},
		{version: "0.6.1-dev", accept: true},
		{version: "0.7.0", accept: true},
		{version: "0.8.0", accept: true},
		{version: "0.8.1", accept: true},
		{version: "0.9.0", accept: true},
		{version: "0.9.1", accept: true},
		{version: "0.10.0", accept: true},
		{version: "0.08.0"},
		{version: "1.4.0"},
		{version: "dev"},
	} {
		t.Run(test.version, func(t *testing.T) {
			t.Setenv("BPA_TEST_VERSION_HELPER", "bedrock-engineering-suite "+test.version+" (synthetic) - Bedrock 1.26.61 protocol 2225")
			if err := checkVersion(binary); (err == nil) != test.accept {
				t.Fatalf("checkVersion error = %v, accept = %v", err, test.accept)
			}
		})
	}
	for _, legacy := range []string{
		"bedrock-debug-proxy 0.9.1 (synthetic) - Bedrock 1.26.70 protocol 2259",
		"bedrock-debug-proxy dev (0123456789abcdef0123456789abcdef01234567) - Bedrock 1.26.70 protocol 2259",
	} {
		if err := checkVersionOutput(legacy); err != nil {
			t.Fatalf("legacy producer %q was rejected: %v", legacy, err)
		}
	}
	for _, test := range []struct {
		name    string
		version string
		accept  bool
	}{
		{name: "stamped dev", version: "bedrock-engineering-suite dev (0123456789abcdef0123456789abcdef01234567) - Bedrock 1.26.62 protocol 2225", accept: true},
		{name: "current stamped dev metadata", version: "bedrock-engineering-suite dev (0123456789abcdef0123456789abcdef01234567) - Bedrock 1.26.70 protocol 2259", accept: true},
		{name: "unstamped dev", version: "bedrock-engineering-suite dev - Bedrock 1.26.62 protocol 2225"},
		{name: "dirty dev", version: "bedrock-engineering-suite dev (working-tree) - Bedrock 1.26.62 protocol 2225"},
	} {
		t.Run(test.name, func(t *testing.T) {
			if err := checkVersionOutput(test.version); (err == nil) != test.accept {
				t.Fatalf("checkVersionOutput error = %v, accept = %v", err, test.accept)
			}
		})
	}
}

func TestFetchConnectTimeoutBounds(t *testing.T) {
	for _, test := range []struct {
		name    string
		timeout time.Duration
		wantErr bool
	}{
		{name: "default", timeout: defaultFetchConnectTimeout},
		{name: "minimum", timeout: time.Nanosecond},
		{name: "maximum", timeout: maxFetchConnectTimeout},
		{name: "zero", timeout: 0, wantErr: true},
		{name: "negative", timeout: -time.Second, wantErr: true},
		{name: "over maximum", timeout: maxFetchConnectTimeout + time.Nanosecond, wantErr: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			if err := validateFetchConnectTimeout(test.timeout); (err != nil) != test.wantErr {
				t.Fatalf("validateFetchConnectTimeout(%s) error = %v, want error = %t", test.timeout, err, test.wantErr)
			}
		})
	}
}

func TestImportCapturePreservesRootManifestAndPackMetadata(t *testing.T) {
	for _, language := range []struct {
		name string
		data []byte
	}{
		{name: "short-language", data: []byte("pack.name=Root Pack\n")},
		{name: "large-language", data: []byte(strings.Repeat("fixture.entry=Synthetic language text\n", 60000) + "pack.name=Root Pack\t### Synthetic translation comment\n")},
	} {
		t.Run(language.name, func(t *testing.T) {
			for _, hop := range []int{1, 2} {
				t.Run(fmt.Sprintf("hop-%d", hop), func(t *testing.T) {
					for _, version := range []string{"1.26.51", protocol.CurrentVersion} {
						t.Run(version, func(t *testing.T) {
							for _, generator := range []string{"bedrock-engineering-suite", "bedrock-engineering-suite-golem", "bedrock-debug-proxy", "bedrock-debug-proxy-golem"} {
								t.Run(generator, func(t *testing.T) {
									testImportCapturePreservesPackMetadata(t, hop, language.data, version, false, generator)
								})
							}
						})
					}
				})
			}
		})
	}
}

func TestImportCaptureAcceptsNestedOnlyPackManifest(t *testing.T) {
	testImportCapturePreservesPackMetadata(t, 1, []byte("pack.name=Root Pack\n"), protocol.CurrentVersion, true, "bedrock-engineering-suite")
}

// The expanded StartGame block list does not change the archive contract.
// Keep the in-tree consumer's verified synthetic import in the same gate.
func TestStartGameBlockLimitKeepsArchiveCompatibility(t *testing.T) {
	pk := packet.StartGame{OwnerID: "synthetic", PropertyData: map[string]any{}, Blocks: make([]protocol.BlockEntry, 2056)}
	for i := range pk.Blocks {
		pk.Blocks[i] = protocol.BlockEntry{Name: fmt.Sprintf("synthetic:block_%d", i), Properties: map[string]any{"state": int32(i)}}
	}
	var encoded bytes.Buffer
	pk.Marshal(protocol.NewWriter(&encoded, 0))
	reader := bytes.NewReader(encoded.Bytes())
	var decoded packet.StartGame
	decoded.Marshal(protocol.NewReader(reader, 0, true))
	if len(decoded.Blocks) != len(pk.Blocks) || reader.Len() != 0 {
		t.Fatalf("decoded %d blocks with %d bytes remaining", len(decoded.Blocks), reader.Len())
	}
	testImportCapturePreservesPackMetadata(t, 1, []byte("pack.name=Root Pack\n"), protocol.CurrentVersion, false, "bedrock-engineering-suite-golem")
}

func TestHasManifestUsesProducerCaseSensitiveName(t *testing.T) {
	for _, test := range []struct {
		name string
		want bool
	}{
		{name: "manifest.json", want: true},
		{name: "MANIFEST.JSON", want: false},
	} {
		t.Run(test.name, func(t *testing.T) {
			root := t.TempDir()
			path := filepath.Join(root, "p", test.name)
			if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte("synthetic"), 0o600); err != nil {
				t.Fatal(err)
			}
			if got := hasManifest(root); got != test.want {
				t.Fatalf("hasManifest() = %t, want %t", got, test.want)
			}
		})
	}
}

func TestImportCaptureRejectsNonCanonicalManifestLayout(t *testing.T) {
	binary := os.Getenv("BPA_TEST_BEDROCK_ENGINEERING_SUITE")
	for _, field := range []string{"events_path", "blob_root"} {
		t.Run(field, func(t *testing.T) {
			root, output := t.TempDir(), t.TempDir()
			manifest := map[string]any{
				"schema": schema, "capture_id": "synthetic-invalid-layout", "status": "closed",
				"events_path": "events.jsonl", "blob_root": "blobs/sha256",
				"generator": map[string]any{"name": "bedrock-engineering-suite", "version": "0.5.0", "commit": "synthetic"},
			}
			manifest[field] = "alternate.jsonl"
			data, err := json.Marshal(manifest)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(root, "manifest.json"), data, 0o600); err != nil {
				t.Fatal(err)
			}
			for _, name := range []string{"events.jsonl", "alternate.jsonl"} {
				if err := os.WriteFile(filepath.Join(root, name), nil, 0o600); err != nil {
					t.Fatal(err)
				}
			}
			results, err := importCapture(binary, root, output)
			if err == nil || !strings.Contains(err.Error(), "capture verification failed") || len(results) != 0 {
				t.Fatalf("import results = %+v, error = %v, want producer verification rejection", results, err)
			}
			files, err := os.ReadDir(output)
			if err != nil || len(files) != 0 {
				t.Fatalf("output after rejected capture = %v, error = %v", files, err)
			}
		})
	}
}

func testImportCapturePreservesPackMetadata(t *testing.T, hop int, language []byte, gameVersion string, nestedOnly bool, generator string) {
	t.Helper()
	const (
		captureID = "synthetic-root-manifest-test"
		packUUID  = "11111111-1111-1111-1111-111111111111"
		fileKey   = "SYNTHETIC-FILE-KEY-NOT-A-SECRET"
	)
	rootManifest := []byte(`{"format_version":2,"header":{"name":"Root Manifest Pack","description":"Synthetic root fixture","uuid":"` + packUUID + `","version":[1,0,0],"min_engine_version":[1,20,0]},"modules":[{"type":"resources","uuid":"22222222-2222-2222-2222-222222222222","version":[1,0,0]}]}`)
	nestedManifest := []byte(`{"format_version":2,"header":{"name":"Nested Placeholder","description":"Synthetic nested fixture","uuid":"aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa","version":[9,9,9],"min_engine_version":[1,20,0]},"modules":[{"type":"resources","uuid":"bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb","version":[9,9,9]}]}`)
	contents := []byte(`{"content":[{"path":"README.txt","key":"` + fileKey + `"},{"path":"textures/example.txt","key":"` + fileKey + `"},{"path":"manifest.json","key":"` + fileKey + `"},{"path":"pack_icon.png","key":"` + fileKey + `"}]}`)
	archiveRootManifest := rootManifest
	if nestedOnly {
		archiveRootManifest = nil
	}
	archive := syntheticPackArchive(t, nestedManifest, archiveRootManifest, language)
	originalArchive := []byte("synthetic encrypted source archive")
	captureRoot := t.TempDir()
	outputRoot := t.TempDir()

	writeBlob := func(data []byte) blobRef {
		t.Helper()
		digest := sha256.Sum256(data)
		hexDigest := hex.EncodeToString(digest[:])
		rel := "blobs/sha256/" + hexDigest[:2] + "/" + hexDigest + ".bin"
		full := filepath.Join(captureRoot, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, data, 0o600); err != nil {
			t.Fatal(err)
		}
		return blobRef{Path: rel, SHA256: hexDigest, Size: int64(len(data))}
	}
	originalRef := writeBlob(originalArchive)
	archiveRef := writeBlob(archive)
	contentsRef := writeBlob(contents)
	var request bytes.Buffer
	header := packet.Header{PacketID: packet.IDResourcePackClientResponse}
	if err := header.Write(&request); err != nil {
		t.Fatal(err)
	}
	packResponse := uint32(packet.PackResponseSendPacks)
	downloadURL := ""
	if generator == "bedrock-engineering-suite-golem" {
		// The direct Golem path can satisfy a URL offer from its per-session
		// cache and capture the resulting canonical archive without chunk events.
		packResponse = packet.PackResponseAllPacksDownloaded
		downloadURL = "https://packs.example.invalid/synthetic.mcpack"
	}
	(&packet.ResourcePackClientResponse{Response: packResponse}).Marshal(protocol.NewWriter(&request, 0))
	requestRef := writeBlob(request.Bytes())
	packetSequence, archiveSequence := uint64(1), uint64(2)
	if hop == 2 {
		packetSequence += 5
		archiveSequence += 5
	}
	var offer bytes.Buffer
	offerHeader := packet.Header{PacketID: packet.IDResourcePacksInfo}
	if err := offerHeader.Write(&offer); err != nil {
		t.Fatal(err)
	}
	(&packet.ResourcePacksInfo{TexturePacks: []protocol.TexturePackInfo{{
		UUID: uuid.MustParse(packUUID), Version: "1.0.0", Size: uint64(len(originalArchive)), DownloadURL: downloadURL,
	}}}).Marshal(protocol.NewWriter(&offer, 0))
	offerRef := writeBlob(offer.Bytes())
	var completion bytes.Buffer
	(&packet.ResourcePackClientResponse{Response: packet.PackResponseCompleted}).Marshal(protocol.NewWriter(&completion, 0))
	completionRef := writeBlob(completion.Bytes())
	offerSequence := archiveSequence
	archiveSequence++

	producerVersion := "0.6.1"
	if gameVersion == protocol.CurrentVersion {
		producerVersion = "0.9.0"
	}
	manifest := map[string]any{
		"schema":      schema,
		"capture_id":  captureID,
		"started_at":  "2026-09-25T00:00:00Z",
		"status":      "closed",
		"events_path": "events.jsonl",
		"blob_root":   "blobs/sha256",
		"generator":   map[string]any{"name": generator, "version": producerVersion, "commit": "synthetic"},
		"options": map[string]any{"values": map[string]any{
			"upstream_name":          "Synthetic Server",
			"upstream_selector":      "experience:Synthetic Server",
			"operation_mode":         "golem_network",
			"direct_client":          "true",
			"automatic_artifacts":    "bedrockdebugproxy.artifacts.v1",
			"decrypt_resource_packs": "true",
			"game_version":           gameVersion,
			"protocol_id":            fmt.Sprint(protocol.CurrentProtocol),
		}},
		"counts": map[string]any{"events": archiveSequence + 6, "blobs": 6, "blob_bytes": originalRef.Size + archiveRef.Size + contentsRef.Size + requestRef.Size + offerRef.Size + completionRef.Size},
	}
	manifestData, err := json.Marshal(manifest)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(captureRoot, "manifest.json"), manifestData, 0o600); err != nil {
		t.Fatal(err)
	}
	writeEvent := func(event map[string]any) []byte {
		t.Helper()
		event["schema"] = schema
		data, err := json.Marshal(event)
		if err != nil {
			t.Fatal(err)
		}
		return append(data, '\n')
	}
	blobJSON := func(ref blobRef) map[string]any {
		return map[string]any{"path": ref.Path, "sha256": ref.SHA256, "size": ref.Size}
	}
	var eventLines [][]byte
	if hop == 2 {
		eventLines = append(eventLines, writeEvent(map[string]any{
			"capture_id": captureID, "sequence": 1, "hop": 1, "kind": "packet.decoded",
			"packet": map[string]any{"id": packet.IDTransfer, "name": "Transfer"},
			"data":   map[string]any{"fields": map[string]any{"type": 0, "Address": "child.example.invalid", "GatheringJoinInfo": false, "Port": 19132, "ReloadWorld": false}},
		}))
		eventLines = append(eventLines, writeEvent(map[string]any{
			"capture_id": captureID, "sequence": 2, "hop": 1, "kind": "session.close",
			"data": map[string]any{"first_loop_error": "context canceled", "second_loop_error": "server transfer to 127.0.0.1:19133", "transfer_target": "127.0.0.1:19133"},
		}))
		eventLines = append(eventLines, writeEvent(map[string]any{
			"capture_id": captureID, "sequence": 3, "hop": 2, "kind": "transport.ping", "severity": "warn",
			"data":  map[string]any{"best_effort": true, "response_bytes": 0},
			"error": map[string]any{"operation": "ping", "message": "synthetic timeout", "type": "synthetic"},
		}))
		eventLines = append(eventLines, writeEvent(map[string]any{
			"capture_id": captureID, "sequence": 4, "hop": 2, "kind": "transfer.route_probe", "severity": "warn",
			"data": map[string]any{
				"address": "child.example:19132", "transport": "nethernet-https", "fallback_transport": "raknet",
				"timeout": "10s", "best_effort": true, "error": "synthetic HTTPS status failure", "error_type": "synthetic",
			},
		}))
		eventLines = append(eventLines, writeEvent(map[string]any{
			"capture_id": captureID, "sequence": 5, "hop": 2, "kind": "transport.connection_open", "channel": "upstream", "connection_id": "upstream-2",
			"data": map[string]any{"raknet_client_guid": 42},
		}))
	}
	var transportPingEvent bool
	var transferPacketEvent bool
	for _, line := range eventLines {
		var event struct {
			Kind   string `json:"kind"`
			Packet struct {
				Name string `json:"name"`
			} `json:"packet"`
		}
		if err := json.Unmarshal(line, &event); err != nil {
			t.Fatal(err)
		}
		transportPingEvent = transportPingEvent || event.Kind == "transport.ping"
		transferPacketEvent = transferPacketEvent || event.Packet.Name == "Transfer"
	}
	if hop == 1 && transportPingEvent {
		t.Fatal("initial-hop fixture unexpectedly contains a transport ping")
	}
	if hop == 2 && !transportPingEvent {
		t.Fatal("transferred-hop fixture lost its best-effort route ping")
	}
	if (hop == 2) != transferPacketEvent {
		t.Fatalf("transferred-hop fixture Transfer event = %t, hop = %d", transferPacketEvent, hop)
	}
	packEventData := map[string]any{"name": "pack.name", "uuid": packUUID, "version": "1.0.0", "encrypted": true}
	if downloadURL != "" {
		packEventData["delivery"] = "http"
		packEventData["download_url"] = downloadURL
	}
	eventLines = append(eventLines,
		writeEvent(map[string]any{
			"capture_id": captureID, "sequence": packetSequence, "hop": hop, "kind": "packet.raw",
			"packet": map[string]any{"id": packet.IDResourcePackClientResponse, "name": "ResourcePackClientResponse"},
			"blob":   blobJSON(requestRef),
		}),
		writeEvent(map[string]any{
			"capture_id": captureID, "sequence": offerSequence, "hop": hop, "kind": "packet.raw",
			"packet": map[string]any{"id": packet.IDResourcePacksInfo, "name": "ResourcePacksInfo"},
			"blob":   blobJSON(offerRef),
		}),
		writeEvent(map[string]any{
			"capture_id": captureID, "sequence": archiveSequence, "hop": hop, "kind": "resource_pack.archive",
			"data": packEventData,
			"blob": blobJSON(originalRef),
		}),
		writeEvent(map[string]any{
			"capture_id": captureID, "sequence": archiveSequence + 1, "hop": hop, "parent_sequence": archiveSequence, "kind": "resource_pack.decrypted_archive",
			"data": map[string]any{"uuid": packUUID, "version": "1.0.0"}, "blob": blobJSON(archiveRef),
		}),
		writeEvent(map[string]any{
			"capture_id": captureID, "sequence": archiveSequence + 2, "hop": hop, "parent_sequence": archiveSequence, "kind": "resource_pack.contents_manifest",
			"data": map[string]any{"path": "contents.json"}, "blob": blobJSON(contentsRef),
		}),
		writeEvent(map[string]any{
			"capture_id": captureID, "sequence": archiveSequence + 3, "hop": hop, "kind": "packet.raw",
			"channel": "downstream", "direction": "client_to_server",
			"packet": map[string]any{"id": packet.IDResourcePackClientResponse, "name": "ResourcePackClientResponse"},
			"blob":   blobJSON(completionRef),
		}),
		writeEvent(map[string]any{
			"capture_id": captureID, "sequence": archiveSequence + 4, "hop": hop, "kind": "packet.raw",
			"channel": "upstream", "direction": "client_to_server",
			"packet": map[string]any{"id": packet.IDResourcePackClientResponse, "name": "ResourcePackClientResponse"},
			"blob":   blobJSON(completionRef),
		}),
		writeEvent(map[string]any{
			"capture_id": captureID, "sequence": archiveSequence + 5, "hop": hop, "kind": "session.spawned",
		}),
		writeEvent(map[string]any{
			"capture_id": captureID, "sequence": archiveSequence + 6, "kind": "transport.datagram",
			"channel": "upstream", "direction": "server_to_client", "blob": blobJSON(completionRef),
		}),
	)
	events := bytes.Join(eventLines, nil)
	if err := os.WriteFile(filepath.Join(captureRoot, "events.jsonl"), events, 0o600); err != nil {
		t.Fatal(err)
	}

	// Without a configured producer, use the in-tree verifier.
	binary := os.Getenv("BPA_TEST_BEDROCK_ENGINEERING_SUITE")
	if os.Getenv("BPA_TEST_GOLEM_MCP") == "1" && gameVersion == protocol.CurrentVersion {
		if binary == "" {
			t.Fatal("BPA_TEST_GOLEM_MCP requires BPA_TEST_BEDROCK_ENGINEERING_SUITE")
		}
		checkMCPBeforeImport(t, binary, captureRoot, offerSequence, hop)
		for path, want := range map[string][]byte{"manifest.json": manifestData, "events.jsonl": events} {
			got, err := os.ReadFile(filepath.Join(captureRoot, path))
			if err != nil || !bytes.Equal(got, want) {
				t.Fatalf("MCP changed %s before import: %v", path, err)
			}
		}
	}
	results, err := importCaptureWithNavigation(binary, captureRoot, outputRoot, "Synthetic child", false)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 {
		t.Fatalf("import returned %d packs, want 1", len(results))
	}
	result := results[0]
	if result.UUID != packUUID || result.Version != "1.0.0" || !result.Encrypted || result.Sequence != archiveSequence || result.Hop != hop {
		t.Fatalf("imported pack metadata = %+v", result)
	}
	if result.Hash != archiveRef.SHA256 || result.Keys != 4 || !slices.Equal(result.Contents, []string{"contents.json"}) {
		t.Fatalf("imported pack archive metadata = %+v", result)
	}
	if filepath.Base(result.Directory) != "Root Pack" {
		t.Fatalf("output folder = %q, want Root Pack", filepath.Base(result.Directory))
	}
	rootFile, err := os.ReadFile(filepath.Join(result.Directory, "manifest.json"))
	if nestedOnly {
		if !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("root manifest error = %v, want no root manifest", err)
		}
	} else {
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(rootFile, rootManifest) {
			t.Fatal("imported root manifest differs from the producer archive")
		}
	}
	languageFile, err := os.ReadFile(filepath.Join(result.Directory, "texts", "en_US.lang"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(languageFile, language) {
		t.Fatal("importer changed language bytes while resolving the folder name")
	}
	iconFile, err := os.ReadFile(filepath.Join(result.Directory, "pack_icon.png"))
	if err != nil {
		t.Fatal(err)
	}
	if string(iconFile) != "synthetic plaintext pack icon" {
		t.Fatal("importer changed plaintext metadata with a declared file key")
	}
	readmeFile, err := os.ReadFile(filepath.Join(result.Directory, "README.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if string(readmeFile) != "synthetic plaintext README with a declared file key\r\n" {
		t.Fatal("importer changed plaintext README with a declared file key")
	}
	nestedFile, err := os.ReadFile(filepath.Join(result.Directory, "nested", "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(nestedFile, nestedManifest) {
		t.Fatal("importer changed the nested manifest")
	}
	contentsFile, err := os.ReadFile(filepath.Join(result.Directory, "contents.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(contentsFile, contents) {
		t.Fatal("imported contents.json differs from the producer event")
	}
	indexData, err := os.ReadFile(filepath.Join(outputRoot, "Synthetic Server", "archive-index.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	var index struct {
		CaptureID        string   `json:"capture_id"`
		TargetName       string   `json:"target_name"`
		TargetSelector   string   `json:"target_selector"`
		PackName         string   `json:"pack_name"`
		PackUUID         string   `json:"pack_uuid"`
		PackVersion      string   `json:"pack_version"`
		ArchiveSHA256    string   `json:"archive_sha256"`
		OutputDirectory  string   `json:"output_directory"`
		ContentsJSON     []string `json:"contents_json"`
		KeyCount         int      `json:"per_file_key_count"`
		SourceSequence   uint64   `json:"source_sequence"`
		Hop              int      `json:"hop"`
		ExperiencePath   string   `json:"experience_path"`
		NavigationPath   string   `json:"navigation_path"`
		GeneratorVersion string   `json:"generator_version"`
	}
	if err := json.Unmarshal(bytes.TrimSpace(indexData), &index); err != nil {
		t.Fatal(err)
	}
	manifestBytes, err := os.ReadFile(filepath.Join(captureRoot, "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	var producerManifest struct {
		Options struct {
			Values map[string]string `json:"values"`
		} `json:"options"`
	}
	if err := json.Unmarshal(manifestBytes, &producerManifest); err != nil {
		t.Fatal(err)
	}
	if producerManifest.Options.Values["operation_mode"] != "golem_network" || producerManifest.Options.Values["direct_client"] != "true" || producerManifest.Options.Values["automatic_artifacts"] != "bedrockdebugproxy.artifacts.v1" {
		t.Fatalf("Golem producer metadata = %+v", producerManifest.Options.Values)
	}
	wantPath := "Synthetic child"
	if hop == 1 {
		wantPath = "Hub"
	}
	if index.CaptureID != captureID || index.TargetName != "Synthetic Server" || index.TargetSelector != "experience:Synthetic Server" ||
		index.PackName != "pack.name" || index.PackUUID != packUUID || index.PackVersion != "1.0.0" ||
		index.ArchiveSHA256 != archiveRef.SHA256 || index.OutputDirectory != "Root Pack" || index.KeyCount != 4 || index.SourceSequence != archiveSequence || index.Hop != hop || index.ExperiencePath != wantPath ||
		index.GeneratorVersion != producerVersion || index.NavigationPath != "Synthetic child" || !slices.Equal(index.ContentsJSON, []string{"contents.json"}) {
		t.Fatalf("archive index = %+v", index)
	}
	if bytes.Contains(indexData, []byte(fileKey)) {
		t.Fatal("archive index exposes a per-file key value")
	}
	if nestedOnly {
		// The CLI must also verify the encrypted source, even though extraction
		// only needs the derived archive and the contents manifest.
		dest := t.TempDir()
		args := []string{"archive", "--capture", captureRoot, "--output", dest}
		if err := run(args); err != nil {
			t.Fatal(err)
		}
		indexPath := filepath.Join(dest, "Synthetic Server", "archive-index.jsonl")
		before, err := os.ReadFile(indexPath)
		if err != nil {
			t.Fatal(err)
		}
		originalArchive[0] ^= 1
		if err := os.WriteFile(filepath.Join(captureRoot, originalRef.Path), originalArchive, 0o600); err != nil {
			t.Fatal(err)
		}
		if err := run(args); err == nil || !strings.Contains(err.Error(), "capture verification failed") {
			t.Fatalf("corrupt source verification: %v", err)
		}
		if after, err := os.ReadFile(indexPath); err != nil || !bytes.Equal(before, after) {
			t.Fatalf("failed verification changed index: %v", err)
		}
	}
}

func syntheticPackArchive(t *testing.T, nestedManifest, rootManifest, language []byte) []byte {
	t.Helper()
	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	entries := []struct {
		name string
		data []byte
	}{
		{name: "nested/manifest.json", data: nestedManifest},
		{name: "texts/en_US.lang", data: language},
		{name: "pack_icon.png", data: []byte("synthetic plaintext pack icon")},
		{name: "README.txt", data: []byte("synthetic plaintext README with a declared file key\r\n")},
		{name: "textures/example.txt", data: []byte("synthetic texture")},
	}
	if len(rootManifest) != 0 {
		entries = append(entries, struct {
			name string
			data []byte
		}{name: "manifest.json", data: rootManifest})
	}
	for _, entry := range entries {
		file, err := writer.Create(entry.name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := file.Write(entry.data); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}

func TestArchivePackNameFallbackAndLimits(t *testing.T) {
	for _, test := range []struct {
		name       string
		sourceName string
		language   string
		want       string
		wantError  bool
	}{
		{name: "literal-name", sourceName: "Literal Pack", language: "pack.name=Other Pack\n", want: "Literal Pack"},
		{name: "missing-key", sourceName: "pack.name", language: "pack.description=Synthetic description\n"},
		{name: "empty-key", sourceName: "pack.name", language: "pack.name=\npack.name=Later Pack\n"},
		{name: "unresolved-key", sourceName: "pack.name", language: "pack.name=pack.name\n"},
		{name: "oversized-line", sourceName: "pack.name", language: strings.Repeat("x", (1<<20)+1) + "\npack.name=Root Pack\n", wantError: true},
		{name: "oversized-line-after-name", sourceName: "pack.name", language: "pack.name=Root Pack\n" + strings.Repeat("x", (1<<20)+1), wantError: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			archive := syntheticPackArchive(t, []byte("{}"), []byte("{}"), []byte(test.language))
			archiveFile := filepath.Join(t.TempDir(), "pack.zip")
			if err := os.WriteFile(archiveFile, archive, 0o600); err != nil {
				t.Fatal(err)
			}
			name, err := archivePackName(archiveFile, test.sourceName)
			if (err != nil) != test.wantError || name != test.want {
				t.Fatalf("display name = %q, error = %v, want %q, error %t", name, err, test.want, test.wantError)
			}
			if test.wantError && !strings.Contains(err.Error(), "1 MiB line limit") {
				t.Fatalf("error does not report the language line limit: %v", err)
			}
		})
	}
}

func TestArchivePackNameRejectsChecksumError(t *testing.T) {
	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	file, err := writer.CreateHeader(&zip.FileHeader{Name: "texts/en_US.lang", Method: zip.Store})
	if err != nil {
		t.Fatal(err)
	}
	language := []byte("pack.name=Root Pack\nfixture.entry=source\n")
	if _, err := file.Write(language); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	archive := buffer.Bytes()
	reader, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	if err != nil {
		t.Fatal(err)
	}
	offset, err := reader.File[0].DataOffset()
	if err != nil {
		t.Fatal(err)
	}
	// Corrupt bytes after the valid display name to require a complete ZIP read.
	archive[int(offset)+len(language)-2] ^= 1
	archiveFile := filepath.Join(t.TempDir(), "corrupt.zip")
	if err := os.WriteFile(archiveFile, archive, 0o600); err != nil {
		t.Fatal(err)
	}
	name, err := archivePackName(archiveFile, "pack.name")
	if name != "" || !errors.Is(err, zip.ErrChecksum) {
		t.Fatalf("display name = %q, error = %v, want ZIP checksum error", name, err)
	}
}

func TestImportCaptureRejectsExtractionFailureAfterManifest(t *testing.T) {
	binary := os.Getenv("BPA_TEST_BEDROCK_ENGINEERING_SUITE")
	var archive bytes.Buffer
	writer := zip.NewWriter(&archive)
	for _, name := range []string{"manifest.json", "../outside.txt"} {
		entry, err := writer.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := entry.Write([]byte("{}")); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	root, output := t.TempDir(), t.TempDir()
	digest := sha256.Sum256(archive.Bytes())
	hexDigest := hex.EncodeToString(digest[:])
	rel := "blobs/sha256/" + hexDigest[:2] + "/" + hexDigest + ".bin"
	file := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, archive.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	manifest, err := json.Marshal(map[string]any{
		"schema": schema, "capture_id": "synthetic-extraction-failure", "status": "closed",
		"events_path": "events.jsonl", "blob_root": "blobs/sha256", "counts": map[string]int{"events": 1, "blobs": 1, "blob_bytes": archive.Len()},
		"generator": map[string]any{"name": "bedrock-engineering-suite", "version": "0.4.1-dev"},
		"options":   map[string]any{"values": map[string]any{"upstream_name": "Synthetic Server"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "manifest.json"), manifest, 0o600); err != nil {
		t.Fatal(err)
	}
	event, err := json.Marshal(map[string]any{
		"schema": schema, "capture_id": "synthetic-extraction-failure", "sequence": 1, "hop": 1, "kind": "resource_pack.archive",
		"data": map[string]any{"name": "Synthetic Pack", "uuid": "11111111-1111-1111-1111-111111111111", "version": "1.0.0"},
		"blob": map[string]any{"path": rel, "sha256": hexDigest, "size": archive.Len()},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "events.jsonl"), append(event, '\n'), 0o600); err != nil {
		t.Fatal(err)
	}
	results, err := importCapture(binary, root, output)
	if err == nil || !strings.Contains(err.Error(), "non-canonical ZIP path") || len(results) != 0 {
		t.Fatalf("partial archive import = %v, error = %v, want extraction failure", results, err)
	}
	entries, err := os.ReadDir(filepath.Join(output, "Synthetic Server"))
	if err != nil || len(entries) != 0 {
		t.Fatalf("partial output entries = %v, error = %v, want empty server directory", entries, err)
	}
}
