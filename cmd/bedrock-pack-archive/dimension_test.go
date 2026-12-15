package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/netip"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/sandertv/gophertunnel/minecraft"
	"github.com/sandertv/gophertunnel/minecraft/protocol/login"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

func syntheticDimensionForm(t *testing.T, title string) []byte {
	t.Helper()
	form := dimensionForm{Type: "form", Title: title}
	for n := 0; n < 346; n++ {
		form.Elements = append(form.Elements, dimensionElement{Type: "button"})
	}
	form.Elements[6].Text = "Join Game"
	b, err := json.Marshal(form)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestDimensionChoiceRejectsUnreviewedAndTutorialForms(t *testing.T) {
	for _, title := range []string{"dc_menus:tutorial_prompt", "dc_menus:tutorial_skip", "dc_menus:shop", "other:__splash"} {
		_, _, err := dimensionChoice(syntheticDimensionForm(t, title))
		if err == nil {
			t.Fatalf("accepted unreviewed form %q", title)
		}
	}
	_, _, err := dimensionChoice(syntheticDimensionForm(t, "dc_menus:tutorial_prompt"))
	if err == nil || !strings.Contains(err.Error(), "Complete it in Minecraft") {
		t.Fatal(err)
	}
	_, _, err = dimensionChoice([]byte(`{"type":"form","title":"dc_menus:mode_picker","elements":[]}`))
	if err == nil {
		t.Fatal("accepted missing mode slot")
	}
}

func TestDimensionUsesLatestFormAndCompletesChild(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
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
	splash := syntheticDimensionForm(t, "dc_menus:synthetic__splash")
	mode := syntheticDimensionForm(t, "dc_menus:mode_picker")
	done := make(chan error, 1)
	go func() {
		serve := func() error {
			var firstClient login.ClientData
			for hop := 1; hop <= 2; hop++ {
				accepted, e := listener.Accept()
				if e != nil {
					return e
				}
				conn, ok := accepted.(*minecraft.Conn)
				if !ok {
					_ = accepted.Close()
					return fmt.Errorf("unexpected connection %T", accepted)
				}
				defer func() { _ = conn.Close() }()
				if hop == 1 {
					firstClient = conn.ClientData()
				} else {
					childClient := conn.ClientData()
					if childClient.ClientRandomID != firstClient.ClientRandomID || childClient.DeviceID != firstClient.DeviceID || childClient.SelfSignedID != firstClient.SelfSignedID || childClient.SkinID != firstClient.SkinID || childClient.PlayFabID != firstClient.PlayFabID {
						return fmt.Errorf("client identity changed across transfer")
					}
				}
				if e = conn.StartGameContext(ctx, minecraft.GameData{WorldName: "Synthetic dimension", EntityUniqueID: 1, EntityRuntimeID: 1}); e != nil {
					return e
				}
				if hop == 2 {
					return nil
				}
				for step, data := range [][]byte{splash, mode} {
					oldID := uint32(17 + step*2)
					currentID := oldID + 1
					if e = conn.WritePacket(&packet.ModalFormRequest{FormID: oldID, FormData: data}); e != nil {
						return e
					}
					if e = conn.Flush(); e != nil {
						return e
					}
					time.Sleep(120 * time.Millisecond)
					if e = conn.WritePacket(&packet.ModalFormRequest{FormID: currentID, FormData: data}); e != nil {
						return e
					}
					if e = conn.Flush(); e != nil {
						return e
					}
					for {
						pk, e := conn.ReadPacket()
						if e != nil {
							return e
						}
						response, ok := pk.(*packet.ModalFormResponse)
						if !ok {
							continue
						}
						expected := 6
						if step == 1 {
							expected = 337
						}
						value, ok := response.ResponseData.Value()
						if response.FormID != currentID || !ok || string(value) != strconv.Itoa(expected) {
							return fmt.Errorf("stale or incorrect form response id=%d value=%q", response.FormID, value)
						}
						break
					}
				}
				if e = conn.WritePacket(&packet.Transfer{Address: endpoint.Addr().String(), Port: endpoint.Port()}); e != nil {
					return e
				}
				if e = conn.Flush(); e != nil {
					return e
				}
			}
			return nil
		}
		done <- serve()
	}()
	outcome, err := driveDimensionClient(ctx, listener.Addr().String(), minecraft.DirResourcePackCache{Dir: t.TempDir()})
	if err != nil || !outcome.ChildJoined {
		t.Fatalf("outcome=%+v error=%v", outcome, err)
	}
	select {
	case e := <-done:
		if e != nil {
			t.Fatal(e)
		}
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
}

func TestUsageDescribesDimensionTutorialBoundary(t *testing.T) {
	file, err := os.CreateTemp(t.TempDir(), "help-")
	if err != nil {
		t.Fatal(err)
	}
	original := os.Stderr
	os.Stderr = file
	defer func() { os.Stderr = original }()
	usage()
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(file.Name())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.Join(strings.Fields(string(data)), " "), "Dimension Clash follows its reviewed 3vs3 forms after account tutorial completion.") {
		t.Fatalf("missing Dimension Clash help boundary: %s", data)
	}
}
