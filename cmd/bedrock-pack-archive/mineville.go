package main

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/google/uuid"
	"github.com/sandertv/gophertunnel/minecraft"
	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/login"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

type minevilleRoute struct {
	Name, NPCType string
	NPCPosition   mgl32.Vec3
	Waypoints     []mgl32.Vec3
	Region        bool
}

// These corridors describe the reviewed lobby, not a general world navigator.
// See NAVIGATION.md for the current form-based collection path.
var minevilleRoutes = []minevilleRoute{
	{Name: "Hub"},
	{Name: "DUELS", NPCType: "mvmodels:duels_npc", NPCPosition: mgl32.Vec3{-14.5, 100, -23.5}, Waypoints: []mgl32.Vec3{{.5, 0, 2.3}, {-.3, 0, -2.3}, {-1.3, 0, -5.5}, {-3.1, 0, -10.2}, {-4.7, 0, -13.1}, {-7.5, 0, -16.5}, {-9.2, 0, -19}, {-11.3, 0, -21}}},
	{Name: "BEDWARS", NPCType: "mvmodels:lucky_bedwars", NPCPosition: mgl32.Vec3{-7.5, 100, -25.5}, Waypoints: []mgl32.Vec3{{.5, 0, 2.3}, {.5, 0, -4}, {-1, 0, -8}, {-2.5, 0, -14}, {-4.6, 0, -21.5}}},
	{Name: "PVP PIT", NPCType: "mvmodels:the_pit", NPCPosition: mgl32.Vec3{.5, 100, -27.5}, Waypoints: []mgl32.Vec3{{.5, 0, 2.3}, {.5, 0, -5}, {.3, 0, -15}, {.3, 0, -23}}, Region: true},
	{Name: "EARTH", NPCType: "mvmodels:earth_npc", NPCPosition: mgl32.Vec3{7.5, 100, -25.5}, Waypoints: []mgl32.Vec3{{.5, 0, 2.3}, {.5, 0, -4}, {2, 0, -9}, {4.5, 0, -16}, {7, 0, -22}}, Region: true},
	{Name: "PRISON", NPCType: "mvmodels:prison_npc", NPCPosition: mgl32.Vec3{14.5, 100, -23.5}, Waypoints: []mgl32.Vec3{{.5, 0, 2.3}, {.5, 0, -4}, {3, 0, -8}, {7, 0, -14}, {12.3, 0, -21}}, Region: true},
}

func isMinevilleTarget(target string) bool {
	return strings.EqualFold(strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(target), "experience:")), "Mineville Zeqa")
}

func fetchMineville(binary, tempRoot, output string, connectTimeout time.Duration) ([]result, error) {
	return fetchMinevilleForms(binary, tempRoot, output, connectTimeout)
}

func driveMinevilleClient(ctx context.Context, addr string, cache minecraft.ResourcePackCache, route minevilleRoute) (enchantedOutcome, error) {
	dialer := minecraft.Dialer{Protocol: minecraft.DefaultProtocol, IdentityData: login.IdentityData{DisplayName: "PackArchive"}, SkipPing: true, ResourcePackCache: cache, DownloadResourcePack: func(uuid.UUID, string, int, int) bool { return true }}
	conn, err := dialLoopbackClient(ctx, dialer, addr)
	if err != nil {
		return enchantedOutcome{}, fmt.Errorf("connect Mineville archive client: %w", err)
	}
	dialer.ClientData = conn.ClientData()
	if err := conn.DoSpawnContext(ctx); err != nil {
		return enchantedOutcome{}, errors.Join(err, conn.Close())
	}
	if route.NPCType == "" {
		return enchantedOutcome{ModeVisited: true}, conn.Close()
	}
	outcome, err := driveMinevilleWalk(ctx, conn, addr, dialer, route)
	return outcome, errors.Join(err, conn.Close())
}

type walkingState struct{ Position, Velocity mgl32.Vec3 }
type walkingInput struct {
	Yaw     float32
	Pitch   float32
	Forward bool
}

func minevilleFloor(p mgl32.Vec3) float32 {
	if p[2] > -4.5 {
		return 102.62001
	}
	return 100.62001
}
func stepWalking(s walkingState, in walkingInput) walkingState {
	grounded := s.Position[1] <= minevilleFloor(s.Position)+.001
	acceleration, friction := float32(.02), float32(.91)
	if grounded {
		acceleration = .1
		friction = .546
	}
	if in.Forward {
		r := float64(in.Yaw) * math.Pi / 180
		s.Velocity[0] -= float32(math.Sin(r)) * acceleration
		s.Velocity[2] += float32(math.Cos(r)) * acceleration
	}
	s.Position = s.Position.Add(s.Velocity)
	floor := minevilleFloor(s.Position)
	if s.Position[1] < floor {
		s.Position[1] = floor
		s.Velocity[1] = 0
	}
	s.Velocity = mgl32.Vec3{s.Velocity[0] * friction, (s.Velocity[1] - .08) * .98, s.Velocity[2] * friction}
	return s
}

func driveMinevilleWalk(ctx context.Context, conn *minecraft.Conn, addr string, dialer minecraft.Dialer, route minevilleRoute) (enchantedOutcome, error) {
	state := walkingState{Position: conn.GameData().PlayerPosition}
	if state.Position.Sub(mgl32.Vec3{.5, 102.82, 2.5}).Len() > .5 {
		return enchantedOutcome{}, fmt.Errorf("the Mineville spawn differs from the reviewed route")
	}
	waypoints := route.Waypoints
	type received struct {
		pk  packet.Packet
		err error
	}
	packets := make(chan received, 64)
	readerDone := make(chan struct{})
	defer close(readerDone)
	go func() {
		for {
			p, e := conn.ReadPacket()
			select {
			case packets <- received{p, e}:
			case <-readerDone:
				return
			case <-ctx.Done():
				return
			}
			if e != nil {
				return
			}
		}
	}()
	inputs := map[uint64]walkingInput{}
	predictions := map[uint64]walkingState{}
	var tick uint64
	var actor *packet.AddActor
	var held protocol.ItemInstance
	npcType := route.NPCType
	next := 0
	corrections := 0
	clicked := false
	aimed := false
	started := false
	teleport := false
	ticker := time.NewTicker(50 * time.Millisecond)
	defer ticker.Stop()
	end := time.NewTimer(60 * time.Second)
	defer end.Stop()
	ready := time.Now().Add(2 * time.Second)
	var modeDone <-chan time.Time
	for {
		select {
		case <-modeDone:
			return enchantedOutcome{ModeVisited: true}, nil
		case <-ctx.Done():
			return enchantedOutcome{}, ctx.Err()
		case <-end.C:
			return enchantedOutcome{}, fmt.Errorf("navigation timeout")
		case r := <-packets:
			if r.err != nil {
				return enchantedOutcome{}, r.err
			}
			switch p := r.pk.(type) {
			case *packet.InventoryContent:
				if p.WindowID == 0 && len(p.Content) > 0 {
					held = p.Content[0]
				}
			case *packet.InventorySlot:
				if p.WindowID == 0 && p.Slot == 0 {
					held = p.NewItem
				}
			case *packet.AddActor:
				if p.EntityType == npcType {
					if p.Position.Sub(route.NPCPosition).Len() > .5 {
						return enchantedOutcome{}, fmt.Errorf("NPC location changed")
					}
					actor = p
				}
			case *packet.MovePlayer:
				if p.EntityRuntimeID == conn.GameData().EntityRuntimeID && (p.Mode == packet.MoveModeTeleport || p.Mode == packet.MoveModeReset) {
					if clicked && route.Region && p.Position.Sub(state.Position).Len() > .75 {
						ticker.Stop()
						tick++
						if err := acknowledgeServerTeleport(conn, p, tick); err != nil {
							return enchantedOutcome{}, err
						}
						modeDone = time.After(10 * time.Second)
						continue
					}
					if started && p.Position.Sub(state.Position).Len() > .75 {
						return enchantedOutcome{}, fmt.Errorf("unexpected server teleport during route")
					}
					state = walkingState{Position: p.Position}
					teleport = true
				}
			case *packet.CorrectPlayerMovePrediction:
				predicted, ok := predictions[p.Tick]
				if !ok {
					return enchantedOutcome{}, fmt.Errorf("correction tick %d outside local prediction history", p.Tick)
				}
				if predicted.Position.Sub(p.Position).Len() > 1 {
					return enchantedOutcome{}, fmt.Errorf("the Mineville prediction diverged from the reviewed corridor")
				}
				corrections++
				if corrections > 8 {
					return enchantedOutcome{}, fmt.Errorf("prediction diverged repeatedly. Stop to investigate")
				}
				state = walkingState{Position: p.Position, Velocity: p.Delta}
				for n := p.Tick + 1; n <= tick; n++ {
					state = stepWalking(state, inputs[n])
					predictions[n] = state
				}
			case *packet.NetworkStackLatency:
				if p.NeedsResponse {
					_ = conn.WritePacket(&packet.NetworkStackLatency{Timestamp: p.Timestamp * 1000000, NeedsResponse: true})
				}
			case *packet.ModalFormRequest:
				return enchantedOutcome{}, fmt.Errorf("NPC menu needs review")
			case *packet.Transfer:
				if !clicked {
					return enchantedOutcome{}, fmt.Errorf("transfer preceded NPC click")
				}
				if err := validateLoopbackTransfer(p, addr); err != nil {
					return enchantedOutcome{}, err
				}
				_ = conn.Close()
				child, err := dialLoopbackClient(ctx, dialer, addr)
				if err != nil {
					return enchantedOutcome{}, err
				}
				if err := child.DoSpawnContext(ctx); err != nil {
					return enchantedOutcome{}, errors.Join(err, child.Close())
				}
				return enchantedOutcome{ChildJoined: true}, child.Close()
			}
		case <-ticker.C:
			tick++
			in := walkingInput{Yaw: -180}
			if actor != nil && time.Now().After(ready) && !clicked {
				hit, reach, err := npcSurfaceHit(state.Position, actor)
				if err != nil {
					return enchantedOutcome{}, err
				}
				if reach < 2.5 {
					next = len(waypoints)
				}
				for next < len(waypoints) && (mgl32.Vec2{state.Position[0] - waypoints[next][0], state.Position[2] - waypoints[next][2]}).Len() < .4 {
					next++
				}
				if next < len(waypoints) {
					d := waypoints[next].Sub(state.Position)
					in = walkingInput{Yaw: float32(math.Atan2(-float64(d[0]), float64(d[2])) * 180 / math.Pi), Forward: true}
					started = true
				} else if reach > 2.8 {
					d := actor.Position.Sub(state.Position)
					in = walkingInput{Yaw: float32(math.Atan2(-float64(d[0]), float64(d[2])) * 180 / math.Pi), Forward: true}
				} else if state.Velocity.Len() < .1 {
					d := hit.Sub(state.Position)
					in.Yaw = float32(math.Atan2(-float64(d[0]), float64(d[2])) * 180 / math.Pi)
					in.Pitch = -float32(math.Atan2(float64(d[1]), math.Hypot(float64(d[0]), float64(d[2]))) * 180 / math.Pi)
					if !aimed {
						aimed = true
					} else {
						if err := conn.WritePacket(&packet.InventoryTransaction{TransactionData: &protocol.UseItemOnEntityTransactionData{TargetEntityRuntimeID: actor.EntityRuntimeID, ActionType: protocol.UseItemOnEntityActionAttack, Position: state.Position, ClickedPosition: hit, HeldItem: held}}); err != nil {
							return enchantedOutcome{}, err
						}
						clicked = true
					}
				}
			}
			state = stepWalking(state, in)
			inputs[tick] = in
			predictions[tick] = state
			flags := protocol.NewInputFlags(packet.InputFlagCount)
			flags.Set(packet.InputFlagPersistSneak)
			if state.Position[1] <= minevilleFloor(state.Position)+.001 {
				flags.Set(packet.InputFlagVerticalCollision)
			}
			move := mgl32.Vec2{}
			if in.Forward {
				flags.Set(packet.InputFlagUp)
				move = mgl32.Vec2{0, 1}
			}
			if teleport {
				flags.Set(packet.InputFlagHandledTeleport)
				teleport = false
			}
			radians := float64(in.Yaw) * math.Pi / 180
			pitch := float64(in.Pitch) * math.Pi / 180
			p := &packet.PlayerAuthInput{Position: state.Position, Delta: state.Velocity, Yaw: in.Yaw, HeadYaw: in.Yaw, Pitch: in.Pitch, InteractYaw: in.Yaw, InteractPitch: in.Pitch, CameraOrientation: mgl32.Vec3{-float32(math.Sin(radians) * math.Cos(pitch)), -float32(math.Sin(pitch)), float32(math.Cos(radians) * math.Cos(pitch))}, MoveVector: move, RawMoveVector: move, InputData: flags, InputMode: packet.InputModeTouch, PlayMode: packet.PlayModeScreen, InteractionModel: packet.InteractionModelClassic, Tick: tick}
			if err := conn.WritePacket(p); err != nil {
				return enchantedOutcome{}, err
			}
			if err := conn.Flush(); err != nil {
				return enchantedOutcome{}, err
			}
		}
	}
}

func acknowledgeServerTeleport(conn *minecraft.Conn, p *packet.MovePlayer, tick uint64) error {
	flags := protocol.NewInputFlags(packet.InputFlagCount)
	flags.Set(packet.InputFlagHandledTeleport)
	flags.Set(packet.InputFlagPersistSneak)
	if p.OnGround {
		flags.Set(packet.InputFlagVerticalCollision)
	}
	yaw, pitch := float64(p.Yaw)*math.Pi/180, float64(p.Pitch)*math.Pi/180
	if err := conn.WritePacket(&packet.PlayerAuthInput{Position: p.Position, Yaw: p.Yaw, HeadYaw: p.HeadYaw, Pitch: p.Pitch, InteractYaw: p.Yaw, InteractPitch: p.Pitch, CameraOrientation: mgl32.Vec3{-float32(math.Sin(yaw) * math.Cos(pitch)), -float32(math.Sin(pitch)), float32(math.Cos(yaw) * math.Cos(pitch))}, InputData: flags, InputMode: packet.InputModeTouch, PlayMode: packet.PlayModeScreen, InteractionModel: packet.InteractionModelClassic, Tick: tick}); err != nil {
		return err
	}
	return conn.Flush()
}

func npcSurfaceHit(position mgl32.Vec3, actor *packet.AddActor) (mgl32.Vec3, float32, error) {
	width, ok := actor.EntityMetadata[protocol.EntityDataKeyWidth].(float32)
	if !ok || width <= 0 || width > 8 {
		return mgl32.Vec3{}, 0, fmt.Errorf("unsupported NPC width")
	}
	height, ok := actor.EntityMetadata[protocol.EntityDataKeyHeight].(float32)
	if !ok || height <= 0 || height > 8 {
		return mgl32.Vec3{}, 0, fmt.Errorf("unsupported NPC height")
	}
	ray := actor.Position.Add(mgl32.Vec3{0, height / 2, 0}).Sub(position)
	t := float32(0)
	for _, axis := range []int{0, 2} {
		if ray[axis] != 0 {
			near := actor.Position[axis] - float32(math.Copysign(float64(width/2), float64(ray[axis])))
			v := (near - position[axis]) / ray[axis]
			if v > t {
				t = v
			}
		}
	}
	hit := position.Add(ray.Mul(t))
	return hit, hit.Sub(position).Len(), nil
}
