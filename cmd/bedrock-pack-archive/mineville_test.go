package main

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/sandertv/gophertunnel/minecraft"
	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

func TestMinevilleWalkUsesCurrentActorAndAcknowledgesRegion(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()
	listener, err := (minecraft.ListenConfig{AuthenticationDisabled: true}).Listen("raknet", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = listener.Close() }()
	route := minevilleRoutes[3]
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
		if err := conn.StartGameContext(ctx, minecraft.GameData{EntityUniqueID: 1, EntityRuntimeID: 1, WorldName: "Synthetic route", PlayerPosition: mgl32.Vec3{.5, 102.82, 2.5}}); err != nil {
			serverDone <- err
			return
		}
		const npcID = 42
		if err := conn.WritePacket(&packet.AddActor{EntityUniqueID: npcID, EntityRuntimeID: npcID, EntityType: route.NPCType, Position: route.NPCPosition, EntityMetadata: map[uint32]any{protocol.EntityDataKeyWidth: float32(3.57), protocol.EntityDataKeyHeight: float32(4.11)}}); err != nil {
			serverDone <- err
			return
		}
		_ = conn.Flush()
		clicked, acknowledged := false, false
		position := mgl32.Vec3{.5, 102.82, 2.5}
		var camera mgl32.Vec3
		region := mgl32.Vec3{500, 93.62, 500}
		var previousTick uint64
		inputs := 0
		for {
			pk, err := conn.ReadPacket()
			if err != nil {
				if clicked && acknowledged && inputs > 80 {
					serverDone <- nil
				} else {
					serverDone <- fmt.Errorf("route ended before click and reset acknowledgement: %w", err)
				}
				return
			}
			switch p := pk.(type) {
			case *packet.PlayerAuthInput:
				camera = p.CameraOrientation
				if p.Tick <= previousTick {
					serverDone <- fmt.Errorf("nonmonotonic input tick")
					return
				}
				previousTick = p.Tick
				inputs++
				if clicked && p.InputData.Load(packet.InputFlagHandledTeleport) {
					if p.Position.Sub(region).Len() > .01 {
						serverDone <- fmt.Errorf("reset acknowledged at an invented position")
						return
					}
					acknowledged = true
					continue
				}
				if !clicked && (mgl32.Vec2{p.Position[0] - position[0], p.Position[2] - position[2]}).Len() > .35 {
					serverDone <- fmt.Errorf("walking exceeded the ordinary corridor speed from %v to %v", position, p.Position)
					return
				}
				position = p.Position
			case *packet.InventoryTransaction:
				transaction, ok := p.TransactionData.(*protocol.UseItemOnEntityTransactionData)
				if !ok || transaction.TargetEntityRuntimeID != npcID || transaction.ActionType != protocol.UseItemOnEntityActionAttack {
					serverDone <- fmt.Errorf("interaction did not use the current NPC")
					return
				}
				if transaction.Position.Sub(position).Len() > .3 || transaction.ClickedPosition.Sub(position).Len() > 3 {
					serverDone <- fmt.Errorf("interaction was outside ordinary reach")
					return
				}
				if transaction.ClickedPosition.Sub(position).Normalize().Dot(camera.Normalize()) < .98 {
					serverDone <- fmt.Errorf("interaction did not follow the client's observed aim")
					return
				}
				clicked = true
				if err := conn.WritePacket(&packet.MovePlayer{EntityRuntimeID: 1, Position: region, Mode: packet.MoveModeReset}); err != nil {
					serverDone <- err
					return
				}
				_ = conn.Flush()
			}
		}
	}()
	outcome, err := driveMinevilleClient(ctx, listener.Addr().String(), minecraft.DirResourcePackCache{Dir: t.TempDir()}, route)
	if err != nil || !outcome.ModeVisited || outcome.ChildJoined {
		select {
		case serverErr := <-serverDone:
			t.Fatalf("outcome=%+v error=%v server=%v", outcome, err, serverErr)
		default:
			t.Fatalf("outcome=%+v error=%v", outcome, err)
		}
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

func TestMinevilleSurfaceRequiresObservedBounds(t *testing.T) {
	actor := &packet.AddActor{Position: mgl32.Vec3{0, 0, 5}, EntityMetadata: map[uint32]any{protocol.EntityDataKeyWidth: float32(2), protocol.EntityDataKeyHeight: float32(2)}}
	hit, reach, err := npcSurfaceHit(mgl32.Vec3{0, 1, 0}, actor)
	if err != nil || hit.Sub(mgl32.Vec3{0, 1, 4}).Len() > .001 || reach != 4 {
		t.Fatalf("hit=%v reach=%v err=%v", hit, reach, err)
	}
	delete(actor.EntityMetadata, protocol.EntityDataKeyWidth)
	if _, _, err := npcSurfaceHit(mgl32.Vec3{}, actor); err == nil {
		t.Fatal("missing live bounds were accepted")
	}
}
