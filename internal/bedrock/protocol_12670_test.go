package bedrock

import (
	"bytes"
	"reflect"
	"testing"

	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

func TestProtocol2259PacketIDsAndPools(t *testing.T) {
	ids := []struct {
		name string
		got  uint32
		want uint32
	}{
		{name: "Chat", got: packet.IDChat, want: 361},
		{name: "RequestOnlineMusicPlayback", got: packet.IDServerboundRequestOnlineMusicPlayback, want: 362},
		{name: "OnlineMusicPlaybackResponse", got: packet.IDClientboundOnlineMusicPlaybackResponse, want: 363},
		{name: "PlayerToggleArmorVisibilityRequest", got: packet.IDPlayerToggleArmorVisibilityRequest, want: 364},
		{name: "MusicPlaybackFailure", got: packet.IDClientboundMusicPlaybackFailure, want: 365},
		{name: "VirtualContainerOpen", got: packet.IDVirtualContainerOpen, want: 366},
		{name: "VirtualContainerClose", got: packet.IDVirtualContainerClose, want: 367},
	}
	for _, test := range ids {
		if test.got != test.want {
			t.Errorf("%s packet ID = %d, want %d", test.name, test.got, test.want)
		}
	}

	clientTypes := map[uint32]packet.Packet{
		packet.IDChat: &packet.Chat{},
		packet.IDServerboundRequestOnlineMusicPlayback: &packet.ServerboundRequestOnlineMusicPlayback{},
		packet.IDPlayerToggleArmorVisibilityRequest:    &packet.PlayerToggleArmorVisibilityRequest{},
		packet.IDVirtualContainerClose:                 &packet.VirtualContainerClose{},
	}
	serverTypes := map[uint32]packet.Packet{
		packet.IDChat: &packet.Chat{},
		packet.IDClientboundOnlineMusicPlaybackResponse: &packet.ClientboundOnlineMusicPlaybackResponse{},
		packet.IDClientboundMusicPlaybackFailure:        &packet.ClientboundMusicPlaybackFailure{},
		packet.IDVirtualContainerOpen:                   &packet.VirtualContainerOpen{},
		packet.IDVirtualContainerClose:                  &packet.VirtualContainerClose{},
	}
	for name, tests := range map[string]struct {
		pool  packet.Pool
		wants map[uint32]packet.Packet
	}{
		"client": {pool: packet.NewClientPool(), wants: clientTypes},
		"server": {pool: packet.NewServerPool(), wants: serverTypes},
	} {
		for id, want := range tests.wants {
			factory, ok := tests.pool[id]
			if !ok {
				t.Errorf("%s packet pool is missing ID %d", name, id)
				continue
			}
			if got := factory(); reflect.TypeOf(got) != reflect.TypeOf(want) {
				t.Errorf("%s packet pool ID %d creates %T, want %T", name, id, got, want)
			}
		}
	}

	for _, id := range []uint32{166, 167} {
		if _, ok := packet.NewClientPool()[id]; ok {
			t.Errorf("removed volume packet ID %d remains in the client packet pool", id)
		}
		if _, ok := packet.NewServerPool()[id]; ok {
			t.Errorf("removed volume packet ID %d remains in the server packet pool", id)
		}
	}
}

func TestProtocol2259NetworkSettingsEncoding(t *testing.T) {
	want := &packet.NetworkSettings{
		CompressionThreshold:    0x1234,
		CompressionAlgorithm:    packet.CompressionAlgorithmSnappy,
		ClientThrottle:          true,
		ClientThrottleThreshold: 0x56,
		ClientThrottleScalar:    1.5,
		SCTPRecoveryProfile:     packet.SCTPRecoveryProfileBalanced,
	}
	var encoded bytes.Buffer
	want.Marshal(protocol.NewWriter(&encoded, 0))

	wantBytes := []byte{0x34, 0x12, 0x01, 0x00, 0x01, 0x56, 0x00, 0x00, 0xc0, 0x3f, 0x02}
	if !bytes.Equal(encoded.Bytes(), wantBytes) {
		t.Fatalf("NetworkSettings body = %x, want %x", encoded.Bytes(), wantBytes)
	}

	got := &packet.NetworkSettings{}
	raw := bytes.NewReader(encoded.Bytes())
	got.Marshal(protocol.NewReader(raw, 0, true))
	if raw.Len() != 0 {
		t.Fatalf("NetworkSettings decode left %d bytes", raw.Len())
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("decoded NetworkSettings = %#v, want %#v", got, want)
	}
}

func TestProtocol2259ChangedPacketLayouts(t *testing.T) {
	t.Run("text queue follows parameters", func(t *testing.T) {
		want := &packet.Text{
			TextType:   packet.TextTypeTranslation,
			Message:    "key",
			Parameters: []string{"p"},
			Queue:      true,
		}
		var encoded bytes.Buffer
		want.Marshal(protocol.NewWriter(&encoded, 0))

		wantBytes := []byte{0x00, 0x02, 0x02, 0x03, 'k', 'e', 'y', 0x01, 0x01, 'p', 0x01, 0x00, 0x00, 0x00}
		if !bytes.Equal(encoded.Bytes(), wantBytes) {
			t.Fatalf("Text body = %x, want %x", encoded.Bytes(), wantBytes)
		}

		got := &packet.Text{}
		raw := bytes.NewReader(encoded.Bytes())
		got.Marshal(protocol.NewReader(raw, 0, true))
		if raw.Len() != 0 || !reflect.DeepEqual(got, want) {
			t.Fatalf("decoded Text = %#v with %d trailing bytes, want %#v", got, raw.Len(), want)
		}
	})

	t.Run("resource pack editor type flags", func(t *testing.T) {
		want := &packet.ResourcePackStack{
			TexturePacks:    []protocol.StackResourcePack{},
			BaseGameVersion: protocol.CurrentVersion,
			Experiments:     []protocol.ExperimentData{},
			EditorPackTypes: packet.EditorPackTypeCore | packet.EditorPackTypeAnnotation,
		}
		var encoded bytes.Buffer
		want.Marshal(protocol.NewWriter(&encoded, 0))
		if got := encoded.Bytes()[encoded.Len()-1]; got != 0x03 {
			t.Fatalf("editor pack flags = %02x, want 03", got)
		}
		got := &packet.ResourcePackStack{}
		raw := bytes.NewReader(encoded.Bytes())
		got.Marshal(protocol.NewReader(raw, 0, true))
		if raw.Len() != 0 || got.EditorPackTypes != want.EditorPackTypes {
			t.Fatalf("decoded editor pack flags = %02x with %d trailing bytes, want %02x", got.EditorPackTypes, raw.Len(), want.EditorPackTypes)
		}
	})

	t.Run("transfer UI options", func(t *testing.T) {
		want := &packet.Transfer{
			Address: "example.invalid",
			Port:    19132,
			UIOptions: protocol.Option(protocol.TransferUIOptions{
				TitleText:                protocol.Option("Connecting"),
				TitleVisible:             protocol.Option(true),
				CancelButtonVisible:      protocol.Option(false),
				CancelButtonDelaySeconds: protocol.Option(float32(2.5)),
			}),
		}
		encoded := encodeProtocolUpdatePacket(t, want)
		got := &packet.Transfer{}
		decodeProtocolUpdatePacket(t, encoded, got)
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("decoded Transfer = %#v, want %#v", got, want)
		}
	})

	t.Run("string environment attribute", func(t *testing.T) {
		want := protocol.AttributeData{
			Type:            protocol.AttributeDataTypeString,
			StringValue:     "x",
			StringOperation: protocol.AttributeStringOperationOverride,
		}
		var encoded bytes.Buffer
		want.Marshal(protocol.NewWriter(&encoded, 0))
		wantBytes := []byte{0x03, 0x01, 'x', 0x08, 'o', 'v', 'e', 'r', 'r', 'i', 'd', 'e'}
		if !bytes.Equal(encoded.Bytes(), wantBytes) {
			t.Fatalf("string attribute = %x, want %x", encoded.Bytes(), wantBytes)
		}
		var got protocol.AttributeData
		raw := bytes.NewReader(encoded.Bytes())
		got.Marshal(protocol.NewReader(raw, 0, true))
		if raw.Len() != 0 || !reflect.DeepEqual(got, want) {
			t.Fatalf("decoded string attribute = %#v with %d trailing bytes, want %#v", got, raw.Len(), want)
		}
	})

	t.Run("online music playback state", func(t *testing.T) {
		want := &packet.ClientboundOnlineMusicPlaybackResponse{
			RequestID:       7,
			State:           protocol.MusicPlaybackStateOnline,
			SharedMetadata:  "meta",
			PlaybackContent: "content",
		}
		encoded := encodeProtocolUpdatePacket(t, want)
		got := &packet.ClientboundOnlineMusicPlaybackResponse{}
		decodeProtocolUpdatePacket(t, encoded, got)
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("decoded online music response = %#v, want %#v", got, want)
		}
	})

	t.Run("concurrent music playback type", func(t *testing.T) {
		want := uint8(protocol.AudioContentPlaybackTypeConcurrentMusic)
		var encoded bytes.Buffer
		protocol.AudioContentPlaybackType(protocol.NewWriter(&encoded, 0), &want)
		wantBytes := []byte{0x0f, 'c', 'o', 'n', 'c', 'u', 'r', 'r', 'e', 'n', 't', 'm', 'u', 's', 'i', 'c'}
		if !bytes.Equal(encoded.Bytes(), wantBytes) {
			t.Fatalf("audio playback type = %x, want %x", encoded.Bytes(), wantBytes)
		}
		got := uint8(0)
		raw := bytes.NewReader(encoded.Bytes())
		protocol.AudioContentPlaybackType(protocol.NewReader(raw, 0, true), &got)
		if raw.Len() != 0 || got != want {
			t.Fatalf("decoded audio playback type = %d with %d trailing bytes, want %d", got, raw.Len(), want)
		}
	})

	t.Run("managed chat", func(t *testing.T) {
		want := &packet.Chat{
			SignedChat: protocol.SignedChat{
				KeyID:        "key",
				SenderID:     "sender",
				MessageID:    "message",
				ScanText:     "hello",
				RedactedText: "hello",
				AuthorName:   "player",
				Signature:    "signature",
			},
			RoomID: protocol.Option("room"),
			Formatting: protocol.Option(protocol.ChatFormatting{
				NamePrefix:     protocol.Option("[VIP] "),
				MessagePostfix: protocol.Option("!"),
			}),
		}
		encoded := encodeProtocolUpdatePacket(t, want)
		got := &packet.Chat{}
		decodeProtocolUpdatePacket(t, encoded, got)
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("decoded managed chat = %#v, want %#v", got, want)
		}
	})

	t.Run("managed chat join metadata", func(t *testing.T) {
		want := protocol.ServerJoinInformation{
			ManagedChatJoinInfo: protocol.Option(protocol.ManagedChatJoinInfo{Enabled: true}),
		}
		var encoded bytes.Buffer
		want.Marshal(protocol.NewWriter(&encoded, 0))
		var got protocol.ServerJoinInformation
		raw := bytes.NewReader(encoded.Bytes())
		got.Marshal(protocol.NewReader(raw, 0, true))
		if raw.Len() != 0 || !reflect.DeepEqual(got, want) {
			t.Fatalf("decoded server join information = %#v with %d trailing bytes, want %#v", got, raw.Len(), want)
		}
	})

	t.Run("player input flag and mode", func(t *testing.T) {
		inputFlags := protocol.NewInputFlags(packet.InputFlagCount)
		inputFlags.Set(packet.InputFlagSwapOffhand)
		want := &packet.PlayerAuthInput{
			InputData: inputFlags,
			InputMode: uint32(packet.InputModeGamePadAndMouse),
		}
		encoded := encodeProtocolUpdatePacket(t, want)
		got := &packet.PlayerAuthInput{}
		decodeProtocolUpdatePacket(t, encoded, got)
		if !got.InputData.Load(packet.InputFlagSwapOffhand) || got.InputMode != uint32(packet.InputModeGamePadAndMouse) {
			t.Fatalf("decoded player input flag/mode = %t/%d, want true/%d", got.InputData.Load(packet.InputFlagSwapOffhand), got.InputMode, packet.InputModeGamePadAndMouse)
		}
	})

	t.Run("data store change variants", func(t *testing.T) {
		want := &packet.ClientBoundDataStore{Updates: []protocol.DataStoreChangeEntry{
			{
				ChangeType: protocol.DataStoreChangeTypeUpdate,
				Update: protocol.DataStoreUpdate{
					VariableName: "mode",
					Value:        protocol.DataStoreValue{ControlType: protocol.DataStoreControlString, StringValue: "capture"},
					UpdateCount:  2,
				},
			},
			{
				ChangeType: protocol.DataStoreChangeTypeChange,
				Change: protocol.DataStoreChange{
					VariableName: "count",
					UpdateCount:  3,
					NewValue:     protocol.DataStoreValue{ControlType: protocol.DataStoreControlDouble, DoubleValue: 2.5},
				},
			},
			{ChangeType: protocol.DataStoreChangeTypeRemoval, Removal: protocol.DataStoreRemoval{VariableName: "old"}},
		}}
		encoded := encodeProtocolUpdatePacket(t, want)
		got := &packet.ClientBoundDataStore{}
		decodeProtocolUpdatePacket(t, encoded, got)
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("decoded data store = %#v, want %#v", got, want)
		}
	})

	t.Run("virtual container close", func(t *testing.T) {
		want := &packet.VirtualContainerClose{
			SessionID: 300,
			Kind:      packet.VirtualContainerCloseKindConfirmed,
			Cause:     packet.VirtualContainerCloseCauseServerRequested,
		}
		encoded := encodeProtocolUpdatePacket(t, want)
		got := &packet.VirtualContainerClose{}
		decodeProtocolUpdatePacket(t, encoded, got)
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("decoded virtual container close = %#v, want %#v", got, want)
		}
	})
}

func encodeProtocolUpdatePacket(t *testing.T, pk packet.Packet) []byte {
	t.Helper()
	var encoded bytes.Buffer
	pk.Marshal(protocol.NewWriter(&encoded, 0))
	return encoded.Bytes()
}

func decodeProtocolUpdatePacket(t *testing.T, encoded []byte, pk packet.Packet) {
	t.Helper()
	raw := bytes.NewReader(encoded)
	pk.Marshal(protocol.NewReader(raw, 0, true))
	if raw.Len() != 0 {
		t.Fatalf("decode of %T left %d trailing bytes", pk, raw.Len())
	}
}
