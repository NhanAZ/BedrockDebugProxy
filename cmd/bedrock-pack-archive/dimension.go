package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/sandertv/gophertunnel/minecraft"
	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/login"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

func isDimensionTarget(target string) bool {
	return strings.EqualFold(strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(target), "experience:")), "Dimension Clash")
}

func fetchDimension(binary, tempRoot, output string, connectTimeout time.Duration) ([]result, error) {
	capture, outcome, err := runArchiveSession(context.Background(), binary, tempRoot, "experience:Dimension Clash", connectTimeout, driveDimensionClient)
	if err != nil {
		return nil, err
	}
	if !outcome.ChildJoined {
		return nil, errors.New("the Dimension Clash session did not complete its child startup")
	}
	return importCaptureWithNavigation(binary, capture, output, "3vs3", true)
}

type dimensionElement struct {
	Text string `json:"text"`
	Type string `json:"type"`
}
type dimensionForm struct {
	Type     string             `json:"type"`
	Title    string             `json:"title"`
	Elements []dimensionElement `json:"elements"`
}

// The custom UI maps these element slots in the reviewed Menu pack. See
// NAVIGATION.md. Form IDs always come from the current server request.
func dimensionChoice(data []byte) (dimensionForm, int, error) {
	var form dimensionForm
	if err := json.Unmarshal(data, &form); err != nil {
		return form, -1, fmt.Errorf("decode Dimension Clash form: %w", err)
	}
	if strings.HasPrefix(form.Title, "dc_menus:tutorial_") {
		return form, -1, errors.New("the Dimension Clash route requires the account's interactive tutorial. Complete it in Minecraft with this account before fetching again")
	}
	if form.Type != "form" {
		return form, -1, fmt.Errorf("unsupported Dimension Clash form type %q", form.Type)
	}
	index := -1
	if strings.HasPrefix(form.Title, "dc_menus:") && strings.HasSuffix(form.Title, "__splash") {
		index = 6
		if len(form.Elements) <= index || form.Elements[index].Text != "Join Game" {
			return form, -1, errors.New("the Dimension Clash Join Game element changed")
		}
	} else if form.Title == "dc_menus:mode_picker" {
		index = 337
	}
	if index < 0 || len(form.Elements) <= index || form.Elements[index].Type != "button" {
		return form, -1, fmt.Errorf("unreviewed Dimension Clash form %q", form.Title)
	}
	return form, index, nil
}

func driveDimensionClient(ctx context.Context, addr string, cache minecraft.ResourcePackCache) (outcome enchantedOutcome, err error) {
	dialer := minecraft.Dialer{IdentityData: login.IdentityData{DisplayName: "PackArchive"}, SkipPing: true, ResourcePackCache: cache, DownloadResourcePack: func(uuid.UUID, string, int, int) bool { return true }}
	conn, err := dialLoopbackClient(ctx, dialer, addr)
	if err != nil {
		return outcome, err
	}
	dialer.ClientData = conn.ClientData()
	defer func() { err = errors.Join(err, conn.Close()) }()
	if err = conn.DoSpawnContext(ctx); err != nil {
		return outcome, err
	}
	readCtx, cancelRead := context.WithCancel(ctx)
	defer cancelRead()
	type incoming struct {
		packet packet.Packet
		err    error
	}
	messages := make(chan incoming, 32)
	go func() {
		for {
			p, e := conn.ReadPacket()
			select {
			case messages <- incoming{p, e}:
			case <-readCtx.Done():
				return
			}
			if e != nil {
				return
			}
		}
	}()
	deadline := time.NewTimer(2 * time.Minute)
	defer deadline.Stop()
	ticker := time.NewTicker(50 * time.Millisecond)
	defer ticker.Stop()
	var pending *packet.ModalFormRequest
	var firstPending, updated time.Time
	var inputTick uint64
	joins, forms := 0, 0
	modeChosen := false
	lastChoice := -1
	for {
		select {
		case <-ctx.Done():
			return outcome, ctx.Err()
		case <-deadline.C:
			return outcome, errors.New("the Dimension Clash session did not transfer within the bounded menu wait")
		case <-ticker.C:
			if pending == nil || (time.Since(updated) < 400*time.Millisecond && time.Since(firstPending) < 2*time.Second) {
				continue
			}
			current := pending
			pending = nil
			form, choice, e := dimensionChoice(current.FormData)
			if e != nil {
				return outcome, e
			}
			// Ignore queued refreshes of a choice already submitted. A mode selection
			// may legitimately return to the splash once before starting the child.
			if choice == 6 && joins > 0 && !(modeChosen && joins == 1 && lastChoice == 337) {
				continue
			}
			if choice == 337 && modeChosen {
				continue
			}
			if choice == 6 {
				joins++
			} else {
				modeChosen = true
			}
			lastChoice = choice
			b, _ := json.Marshal(choice)
			if err = conn.WritePacket(&packet.ModalFormResponse{FormID: current.FormID, ResponseData: protocol.Option(b)}); err != nil {
				return outcome, err
			}
			if err = conn.Flush(); err != nil {
				return outcome, err
			}
			label := "3vs3"
			if strings.HasSuffix(form.Title, "__splash") {
				label = "Join Game"
			}
			archiveLog("ROUTE", "Dimension Clash selected %s", label)
		case message := <-messages:
			if message.err != nil {
				return outcome, message.err
			}
			switch p := message.packet.(type) {
			case *packet.ModalFormRequest:
				forms++
				if forms > 128 {
					return outcome, errors.New("the Dimension Clash session exceeded the form refresh bound")
				}
				if pending == nil {
					firstPending = time.Now()
				}
				pending = p
				updated = time.Now()
			case *packet.MovePlayer:
				if p.EntityRuntimeID == conn.GameData().EntityRuntimeID && (p.Mode == packet.MoveModeTeleport || p.Mode == packet.MoveModeReset) {
					inputTick++
					if err = acknowledgeServerTeleport(conn, p, inputTick); err != nil {
						return outcome, err
					}
				}
			case *packet.NetworkStackLatency:
				if p.NeedsResponse {
					if err = conn.WritePacket(&packet.NetworkStackLatency{Timestamp: p.Timestamp * 1000000, NeedsResponse: true}); err != nil {
						return outcome, err
					}
				}
			case *packet.Transfer:
				if err = validateLoopbackTransfer(p, addr); err != nil {
					return outcome, err
				}
				if !modeChosen {
					return outcome, errors.New("the Dimension Clash session transferred without the reviewed 3vs3 choice")
				}
				cancelRead()
				if err = conn.Close(); err != nil {
					return outcome, err
				}
				child, e := dialLoopbackClient(ctx, dialer, addr)
				if e != nil {
					return outcome, e
				}
				if e = child.DoSpawnContext(ctx); e != nil {
					return outcome, errors.Join(e, child.Close())
				}
				return enchantedOutcome{ChildJoined: true}, child.Close()
			}
		}
	}
}
