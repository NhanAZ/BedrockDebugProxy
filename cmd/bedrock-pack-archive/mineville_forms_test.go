package main

import (
	"context"
	"fmt"
	"net/netip"
	"testing"
	"time"

	"github.com/sandertv/gophertunnel/minecraft"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

func TestParseMinevilleMenuPreservesOriginalElementIndexes(t *testing.T) {
	request := &packet.ModalFormRequest{FormID: 17, FormData: []byte(`{"type":"form","title":"server-select","elements":[{"type":"label","text":"Choose a mode"},{"type":"button","text":"Earth SMP"},{"type":"button","text":"\ue001","image":{"type":"path","data":"textures/ui/zeqa/icons/gm/pvp.png"}},{"type":"toggle","text":"Remember"}]}`)}
	form, err := parseMinevilleMenuForm(request)
	if err != nil {
		t.Fatal(err)
	}
	if len(form.Options) != 2 {
		t.Fatalf("parsed %d options, want 2", len(form.Options))
	}
	if form.Options[0].Index != 1 || form.Options[0].Label != "Earth SMP" {
		t.Fatalf("first option = %+v", form.Options[0])
	}
	if form.Options[1].Index != 2 || form.Options[1].Label != "pvp" {
		t.Fatalf("image-backed option = %+v", form.Options[1])
	}
}

func TestMinevilleMenuFingerprintIgnoresLiveImageCount(t *testing.T) {
	first := &packet.ModalFormRequest{FormID: 7, FormData: []byte(`{"type":"form","title":"PICK A GAME","elements":[{"type":"button","text":"EARTH SMP","image":{"type":"path","data":"textures/selector/earthsmp_hd~~~~~~~~~~~NEVER RESETS~~~~hero_earth~~§a292"}}]}`)}
	updatedCount := &packet.ModalFormRequest{FormID: 12, FormData: []byte(`{"type":"form","title":"PICK A GAME","elements":[{"type":"button","text":"EARTH SMP","image":{"type":"path","data":"textures/selector/earthsmp_hd~~~~~~~~~~~NEVER RESETS~~~~hero_earth~~§a302"}}]}`)}
	changedRoute := &packet.ModalFormRequest{FormID: 13, FormData: []byte(`{"type":"form","title":"PICK A GAME","elements":[{"type":"button","text":"PRISON","image":{"type":"path","data":"textures/selector/earthsmp_hd~~~~~~~~~~~NEVER RESETS~~~~hero_earth~~§a302"}}]}`)}

	firstForm, err := parseMinevilleMenuForm(first)
	if err != nil {
		t.Fatal(err)
	}
	updatedForm, err := parseMinevilleMenuForm(updatedCount)
	if err != nil {
		t.Fatal(err)
	}
	changedForm, err := parseMinevilleMenuForm(changedRoute)
	if err != nil {
		t.Fatal(err)
	}
	if firstForm.Fingerprint != updatedForm.Fingerprint || firstForm.Options[0].Fingerprint != updatedForm.Options[0].Fingerprint {
		t.Fatal("a changing live count made the observed route form appear different")
	}
	if firstForm.Fingerprint == changedForm.Fingerprint || firstForm.Options[0].Fingerprint == changedForm.Options[0].Fingerprint {
		t.Fatal("a changed route label was not detected")
	}
}

func TestMinevilleFormClientUsesCurrentFormIDAndOriginalIndex(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	listener, err := (minecraft.ListenConfig{AuthenticationDisabled: true}).Listen("raknet", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = listener.Close() }()

	first := &packet.ModalFormRequest{FormID: 91, FormData: []byte(`{"type":"form","title":"current-menu","elements":[{"type":"label","text":"Select"},{"type":"button","text":"Earth SMP"},{"type":"button","text":"PVP"}]}`)}
	second := &packet.ModalFormRequest{FormID: 92, FormData: []byte(`{"type":"form","title":"child-menu","elements":[{"type":"button","text":"Duels"},{"type":"button","text":"Strike"}]}`)}
	serverDone := make(chan error, 1)
	go func() {
		accepted, err := listener.Accept()
		if err != nil {
			serverDone <- err
			return
		}
		conn, ok := accepted.(*minecraft.Conn)
		if !ok {
			_ = accepted.Close()
			serverDone <- fmt.Errorf("unexpected connection %T", accepted)
			return
		}
		defer func() { _ = conn.Close() }()
		if err := conn.StartGameContext(ctx, minecraft.GameData{EntityUniqueID: 1, EntityRuntimeID: 1, WorldName: "Synthetic Mineville menu"}); err != nil {
			serverDone <- err
			return
		}
		if err := conn.WritePacket(first); err != nil {
			serverDone <- err
			return
		}
		if err := conn.Flush(); err != nil {
			serverDone <- err
			return
		}
		for {
			value, err := conn.ReadPacket()
			if err != nil {
				serverDone <- err
				return
			}
			response, ok := value.(*packet.ModalFormResponse)
			if !ok {
				continue
			}
			selected, ok := response.ResponseData.Value()
			if !ok || response.FormID != first.FormID || string(selected) != "2" {
				serverDone <- fmt.Errorf("response id=%d data=%q, want id=%d data=%q", response.FormID, selected, first.FormID, "2")
				return
			}
			if err := conn.WritePacket(second); err != nil {
				serverDone <- err
				return
			}
			if err := conn.Flush(); err != nil {
				serverDone <- err
				return
			}
			for {
				if _, err := conn.ReadPacket(); err != nil {
					serverDone <- nil
					return
				}
			}
		}
	}()

	form, err := parseMinevilleMenuForm(first)
	if err != nil {
		t.Fatal(err)
	}
	choice := minevilleMenuChoice{
		FormFingerprint:   form.Fingerprint,
		FormType:          form.Type,
		FormTitle:         form.Title,
		OptionFingerprint: form.Options[1].Fingerprint,
		Index:             form.Options[1].Index,
		Label:             form.Options[1].Label,
	}
	outcome, err := driveMinevilleFormClient(ctx, listener.Addr().String(), []minevilleMenuChoice{choice}, minecraft.DirResourcePackCache{Dir: t.TempDir()}, defaultFetchConnectTimeout)
	if err != nil {
		t.Fatal(err)
	}
	if outcome.Form == nil || outcome.Form.Title != "child-menu" || len(outcome.Form.Options) != 2 || outcome.ModeVisited == false {
		t.Fatalf("outcome = %+v, want the current child form after submitting a route", outcome)
	}
	select {
	case err := <-serverDone:
		if err != nil {
			t.Fatal(err)
		}
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
}

func TestMinevilleFormClientFollowsTransferBeforeNextMenuChoice(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	listener, err := (minecraft.ListenConfig{AuthenticationDisabled: true}).Listen("raknet", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = listener.Close() }()
	endpoint, err := netip.ParseAddrPort(listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}

	first := &packet.ModalFormRequest{FormID: 101, FormData: []byte(`{"type":"form","title":"hub","elements":[{"type":"button","text":"Earth SMP"},{"type":"button","text":"PVP"}]}`)}
	child := &packet.ModalFormRequest{FormID: 102, FormData: []byte(`{"type":"form","title":"pvp-child","elements":[{"type":"button","text":"Duels"},{"type":"button","text":"Strike"}]}`)}
	resultForm := &packet.ModalFormRequest{FormID: 103, FormData: []byte(`{"type":"form","title":"mode-result","elements":[{"type":"button","text":"FFA"},{"type":"button","text":"Training"}]}`)}
	serverDone := make(chan error, 1)
	go func() {
		acceptAndStart := func(entityID int64) (*minecraft.Conn, error) {
			accepted, err := listener.Accept()
			if err != nil {
				return nil, err
			}
			conn, ok := accepted.(*minecraft.Conn)
			if !ok {
				_ = accepted.Close()
				return nil, fmt.Errorf("unexpected connection %T", accepted)
			}
			if entityID < 0 {
				_ = conn.Close()
				return nil, fmt.Errorf("negative entity ID")
			}
			if err := conn.StartGameContext(ctx, minecraft.GameData{EntityUniqueID: entityID, EntityRuntimeID: uint64(entityID), WorldName: "Synthetic Mineville transfer"}); err != nil {
				_ = conn.Close()
				return nil, err
			}
			return conn, nil
		}
		readResponse := func(conn *minecraft.Conn, formID uint32, expected string) error {
			for {
				value, err := conn.ReadPacket()
				if err != nil {
					return err
				}
				response, ok := value.(*packet.ModalFormResponse)
				if !ok {
					continue
				}
				selected, ok := response.ResponseData.Value()
				if !ok || response.FormID != formID || string(selected) != expected {
					return fmt.Errorf("response id=%d data=%q, want id=%d data=%q", response.FormID, selected, formID, expected)
				}
				return nil
			}
		}

		parent, err := acceptAndStart(1)
		if err != nil {
			serverDone <- err
			return
		}
		if err := parent.WritePacket(first); err != nil {
			_ = parent.Close()
			serverDone <- err
			return
		}
		if err := parent.Flush(); err != nil {
			_ = parent.Close()
			serverDone <- err
			return
		}
		if err := readResponse(parent, first.FormID, "1"); err != nil {
			_ = parent.Close()
			serverDone <- err
			return
		}
		if err := parent.WritePacket(&packet.Transfer{Address: endpoint.Addr().String(), Port: endpoint.Port()}); err != nil {
			_ = parent.Close()
			serverDone <- err
			return
		}
		if err := parent.Flush(); err != nil {
			_ = parent.Close()
			serverDone <- err
			return
		}
		_ = parent.Close()

		childConn, err := acceptAndStart(2)
		if err != nil {
			serverDone <- err
			return
		}
		defer func() { _ = childConn.Close() }()
		if err := childConn.WritePacket(child); err != nil {
			serverDone <- err
			return
		}
		if err := childConn.Flush(); err != nil {
			serverDone <- err
			return
		}
		if err := readResponse(childConn, child.FormID, "1"); err != nil {
			serverDone <- err
			return
		}
		if err := childConn.WritePacket(resultForm); err != nil {
			serverDone <- err
			return
		}
		if err := childConn.Flush(); err != nil {
			serverDone <- err
			return
		}
		for {
			if _, err := childConn.ReadPacket(); err != nil {
				serverDone <- nil
				return
			}
		}
	}()

	choiceFor := func(request *packet.ModalFormRequest, optionIndex int) minevilleMenuChoice {
		form, err := parseMinevilleMenuForm(request)
		if err != nil {
			t.Fatal(err)
		}
		option := form.Options[optionIndex]
		return minevilleMenuChoice{FormFingerprint: form.Fingerprint, FormType: form.Type, FormTitle: form.Title, OptionFingerprint: option.Fingerprint, Index: option.Index, Label: option.Label}
	}
	choices := []minevilleMenuChoice{choiceFor(first, 1), choiceFor(child, 1)}
	outcome, err := driveMinevilleFormClient(ctx, listener.Addr().String(), choices, minecraft.DirResourcePackCache{Dir: t.TempDir()}, defaultFetchConnectTimeout)
	if err != nil {
		t.Fatal(err)
	}
	if !outcome.ChildJoined || !outcome.ModeVisited || outcome.Form == nil || outcome.Form.Title != "mode-result" {
		t.Fatalf("outcome = %+v, want child spawn and the next live form", outcome)
	}
	select {
	case err := <-serverDone:
		if err != nil {
			t.Fatal(err)
		}
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
}

func TestMinevilleSafeRouteOptionRejectsNonNavigationActions(t *testing.T) {
	for _, label := range []string{"Shop", "Confirm Purchase", "Back", "Claim Reward"} {
		if minevilleSafeRouteOption(label) {
			t.Errorf("option %q was classified as a route", label)
		}
	}
	for _, label := range []string{"Earth SMP", "PVP", "tntcart"} {
		if !minevilleSafeRouteOption(label) {
			t.Errorf("route option %q was rejected", label)
		}
	}
}

func TestFindMinevilleMenuOptionUsesObservedIdentity(t *testing.T) {
	options := []minevilleMenuOption{{Index: 2, Label: "PVP", Fingerprint: "pvp"}, {Index: 4, Label: "Strike", Fingerprint: "strike"}}
	index, err := findMinevilleMenuOption(options, minevilleMenuChoice{Index: 4, Label: "Strike", OptionFingerprint: "strike"})
	if err != nil || options[index].Index != 4 {
		t.Fatalf("index=%d err=%v", index, err)
	}
}
