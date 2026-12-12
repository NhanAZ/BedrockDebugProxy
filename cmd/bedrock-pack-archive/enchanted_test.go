package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"sync/atomic"
	"testing"
	"time"

	"github.com/sandertv/gophertunnel/minecraft"
	"github.com/sandertv/gophertunnel/minecraft/protocol/login"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
	"github.com/sandertv/gophertunnel/minecraft/resource"
)

func TestEnchantedTimeoutBudgetCoversProxyDial(t *testing.T) {
	childDial := defaultFetchConnectTimeout + childConnectGrace
	if childDial <= defaultFetchConnectTimeout {
		t.Fatalf("Enchanted child dial timeout = %s, must exceed the configured proxy upstream dial timeout %s", childDial, defaultFetchConnectTimeout)
	}
	maximumChildDial := maxFetchConnectTimeout + childConnectGrace
	minimumSessionBudget := enchantedInitialDial + time.Duration(enchantedMaxDepth)*enchantedFormWait + maximumChildDial + enchantedCloseWait
	if enchantedSessionWait <= minimumSessionBudget {
		t.Fatalf("Enchanted session timeout = %s, must exceed the full menu, child dial, and proxy shutdown budget %s", enchantedSessionWait, minimumSessionBudget)
	}
}

func TestEnchantedNoFollowUpClassificationRequiresCompletedChoiceAndReadDeadline(t *testing.T) {
	active := context.Background()
	for _, test := range []struct {
		name        string
		ctx         context.Context
		err         error
		choiceIndex int
		choiceCount int
		want        bool
	}{
		{name: "selected entry with read deadline", ctx: active, err: context.DeadlineExceeded, choiceIndex: 1, choiceCount: 1, want: true},
		{name: "no selection", ctx: active, err: context.DeadlineExceeded, choiceCount: 1},
		{name: "incomplete menu path", ctx: active, err: context.DeadlineExceeded, choiceIndex: 1, choiceCount: 2},
		{name: "non-timeout error", ctx: active, err: net.ErrClosed, choiceIndex: 1, choiceCount: 1},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := isEnchantedNoFollowUp(test.ctx, test.err, test.choiceIndex, test.choiceCount); got != test.want {
				t.Fatalf("isEnchantedNoFollowUp() = %t, want %t", got, test.want)
			}
		})
	}

	expired, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancel()
	if isEnchantedNoFollowUp(expired, context.DeadlineExceeded, 1, 1) {
		t.Fatal("expired traversal context was classified as a no-follow-up result")
	}
}

func TestIsEnchantedTargetUsesCurrentExperienceName(t *testing.T) {
	for _, test := range []struct {
		target string
		want   bool
	}{
		{target: "experience:Enchanted [Skyblock]", want: true},
		{target: "Enchanted [Skyblock]", want: true},
		{target: "experience:Enchanted"},
		{target: "experience:Rob a Mob"},
	} {
		t.Run(test.target, func(t *testing.T) {
			if got := isEnchantedTarget(test.target); got != test.want {
				t.Fatalf("isEnchantedTarget(%q) = %t, want %t", test.target, got, test.want)
			}
		})
	}
}

func TestExplorableEnchantedButton(t *testing.T) {
	for _, test := range []struct {
		label string
		want  bool
	}{
		{label: "Mines", want: true},
		{label: "Rob a Mob", want: true},
		{label: "Trending Games", want: true},
		{label: "Other Games", want: true},
		{label: "Steal a Mob", want: true},
		{label: "Steal a Mob shard 1", want: true},
		{label: "CHECK OUT", want: false},
	} {
		t.Run(test.label, func(t *testing.T) {
			if got := explorableEnchantedButton(test.label); got != test.want {
				t.Fatalf("explorableEnchantedButton(%q) = %v, want %v", test.label, got, test.want)
			}
		})
	}
}

func TestEnchantedNavigationFingerprintCollapsesEquivalentMenuRefreshes(t *testing.T) {
	initForm, err := parseEnchantedForm(&packet.ModalFormRequest{FormData: []byte(`{"type":"form","title":"|custom.hub_menu_init|","content":"003","buttons":[{"text":"event_red\tearly_access\t559\tSkyblock Factory\tClick to Play"},{"text":"Other Games\tScroll down to view more games"}]}`)})
	if err != nil {
		t.Fatal(err)
	}
	defForm, err := parseEnchantedForm(&packet.ModalFormRequest{FormData: []byte(`{"type":"form","title":"|custom.hub_menu_def|","content":"003","buttons":[{"text":"event_red\tearly_access\t507\tSkyblock Factory\tClick to Play"},{"text":"Other Games\tScroll down to view more games"}]}`)})
	if err != nil {
		t.Fatal(err)
	}
	if initForm.Fingerprint == defForm.Fingerprint {
		t.Fatal("exact form fingerprints should retain differing server form titles")
	}
	if initForm.NavigationFingerprint != defForm.NavigationFingerprint {
		t.Fatal("dynamic title and player-count changes should not create a new menu navigation state")
	}
	choices := []menuChoice{{FormNavigationFingerprint: initForm.NavigationFingerprint}}
	if !formSeenInPath(choices, defForm.NavigationFingerprint) {
		t.Fatal("structurally repeated menu was not recognized in the current path")
	}

	changedForm, err := parseEnchantedForm(&packet.ModalFormRequest{FormData: []byte(`{"type":"form","title":"|custom.hub_menu_def|","content":"003","buttons":[{"text":"event_red\tearly_access\t507\tSkyblock Factory\tClick to Play"},{"text":"Mines\tClick to Play"}]}`)})
	if err != nil {
		t.Fatal(err)
	}
	if initForm.NavigationFingerprint == changedForm.NavigationFingerprint {
		t.Fatal("a changed selectable menu should create a new navigation state")
	}
}

func TestFindEnchantedButtonFallsBackToCurrentLabel(t *testing.T) {
	buttons := []menuButton{
		{Fingerprint: "hub", Label: "Hub [HUB-1]"},
		{Fingerprint: "fishing-new", Label: "Fishing [FISHING-2]"},
	}
	if got, err := findEnchantedButton(buttons, "fishing-old", "Fishing [FISHING-1]", 1); err != nil || got != 1 {
		t.Fatalf("findEnchantedButton fallback = (%d, %v), want (1, nil)", got, err)
	}
	buttons = append(buttons, menuButton{Fingerprint: "fishing-other", Label: "Fishing [FISHING-3]"})
	if _, err := findEnchantedButton(buttons, "fishing-old", "Fishing [FISHING-1]", 1); err == nil {
		t.Fatal("findEnchantedButton accepted an ambiguous current label")
	}
}

func TestEnchantedChildSpawnAcknowledgementDrainsBeforeClose(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	var initialisations atomic.Int32
	var logins atomic.Int32
	var chunks [2]atomic.Int32
	manifest := []byte(`{"format_version":2,"header":{"name":"Synthetic cache","description":"Synthetic archive client fixture","uuid":"11111111-1111-1111-1111-111111111111","version":[1,0,0],"min_engine_version":[1,20,0]},"modules":[{"type":"resources","uuid":"22222222-2222-2222-2222-222222222222","version":[1,0,0]}]}`)
	pack, err := resource.Read(bytes.NewReader(syntheticPackArchive(t, manifest, manifest, []byte("pack.name=Synthetic cache\n"))))
	if err != nil {
		t.Fatal(err)
	}
	listener, err := (minecraft.ListenConfig{
		AuthenticationDisabled: true,
		ResourcePacks:          []*resource.Pack{pack},
		PacketFunc: func(header packet.Header, _ []byte, _, _ net.Addr) {
			if header.PacketID == packet.IDLogin {
				logins.Add(1)
			}
			if header.PacketID == packet.IDResourcePackChunkRequest {
				n := logins.Load()
				if n > 0 && n <= 2 {
					chunks[n-1].Add(1)
				}
			}
			if header.PacketID == packet.IDSetLocalPlayerAsInitialised && initialisations.Add(1) == 2 {
				// Delay application processing after the reliable datagram arrives.
				// An immediate peer close used to cancel StartGame before this packet.
				time.Sleep(100 * time.Millisecond)
			}
		},
	}).Listen("raknet", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = listener.Close() }()
	endpoint, err := netip.ParseAddrPort(listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	formData, err := json.Marshal(map[string]any{
		"type": "form", "title": "Synthetic game selector", "content": "Choose a mode",
		"buttons": []map[string]string{{"text": "Mines"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	request := &packet.ModalFormRequest{FormID: 17, FormData: formData}
	form, err := parseEnchantedForm(request)
	if err != nil {
		t.Fatal(err)
	}
	serverDone := make(chan error, 1)
	go func() {
		var firstClient login.ClientData
		for hop := 1; hop <= 2; hop++ {
			accepted, err := listener.Accept()
			if err != nil {
				serverDone <- err
				return
			}
			conn, ok := accepted.(*minecraft.Conn)
			if !ok {
				_ = accepted.Close()
				serverDone <- fmt.Errorf("unexpected accepted connection %T", accepted)
				return
			}
			if hop == 1 {
				firstClient = conn.ClientData()
			} else {
				childClient := conn.ClientData()
				if childClient.ClientRandomID != firstClient.ClientRandomID || childClient.DeviceID != firstClient.DeviceID || childClient.SelfSignedID != firstClient.SelfSignedID || childClient.SkinID != firstClient.SkinID || childClient.PlayFabID != firstClient.PlayFabID {
					_ = conn.Close()
					serverDone <- fmt.Errorf("client identity changed across transfer")
					return
				}
			}
			if err := conn.StartGameContext(ctx, minecraft.GameData{WorldName: "Synthetic archive", EntityUniqueID: 1, EntityRuntimeID: 1}); err != nil {
				_ = conn.Close()
				serverDone <- fmt.Errorf("hop %d startup: %w", hop, err)
				return
			}
			if hop == 2 {
				if err := conn.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
					serverDone <- err
					return
				}
				for {
					if _, err := conn.ReadPacket(); err != nil {
						if errors.Is(err, context.DeadlineExceeded) {
							serverDone <- fmt.Errorf("client did not promptly close the spawned child session: %w", err)
							return
						}
						break
					}
				}
				serverDone <- nil
				return
			}
			if err := conn.WritePacket(request); err != nil {
				serverDone <- err
				return
			}
			for {
				pk, err := conn.ReadPacket()
				if err != nil {
					serverDone <- err
					return
				}
				if response, ok := pk.(*packet.ModalFormResponse); ok && response.FormID == request.FormID {
					if err := conn.WritePacket(&packet.Transfer{Address: endpoint.Addr().String(), Port: endpoint.Port()}); err != nil {
						serverDone <- err
						return
					}
					if err := conn.Flush(); err != nil {
						serverDone <- err
						return
					}
					break
				}
			}
		}
	}()
	choice := menuChoice{FormFingerprint: form.Fingerprint, ButtonFingerprint: form.Buttons[0].Fingerprint, Index: 0, Label: "Mines"}
	outcome, err := driveEnchantedMenuClient(ctx, listener.Addr().String(), []menuChoice{choice}, minecraft.DirResourcePackCache{Dir: t.TempDir()}, defaultFetchConnectTimeout)
	if err != nil || !outcome.ChildJoined {
		t.Fatalf("child outcome=%+v, error=%v", outcome, err)
	}
	select {
	case err := <-serverDone:
		if err != nil {
			t.Fatal(err)
		}
		if chunks[0].Load() == 0 || chunks[1].Load() != 0 {
			t.Fatalf("client cache chunk requests initial=%d child=%d", chunks[0].Load(), chunks[1].Load())
		}
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
}
