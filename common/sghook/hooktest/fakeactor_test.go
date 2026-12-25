package hooktest

import (
	"testing"

	"github.com/df-mc/dragonfly/server"
	"github.com/df-mc/dragonfly/server/block"
	"github.com/df-mc/dragonfly/server/block/cube"
	"github.com/df-mc/dragonfly/server/item"
	"github.com/df-mc/dragonfly/server/player"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/go-gl/mathgl/mgl64"
	"github.com/presentkim/skygear/common/sghook"
	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

// TestViewFakeActor: the fake actor is added at its place facing its way
// with no hitbox, holds the block in the state it has, holds another when
// told, and is removed under the same runtime ID.
func TestViewFakeActor(t *testing.T) {
	cl := Join(t, server.Config{}, nil)
	const id = 1 << 41
	stairs := block.Stairs{Block: block.Stone{}, Facing: cube.East, UpsideDown: true}
	<-cl.Server().World().Do(func(tx *world.Tx) {
		e, _ := cl.Handle().Entity(tx)
		p := e.(*player.Player)
		sghook.ViewFakeActor(p, sghook.FakeActor{RuntimeID: id, Type: "test:actor", Pos: mgl64.Vec3{0.5, 64, 0.5}, Yaw: 180, Variant: 2, Held: item.NewStack(stairs, 1)})
		sghook.HoldFakeActor(p, id, 1, item.NewStack(block.Stone{}, 1))
		sghook.RemoveFakeEntity(p, id)
	}).Done()
	cl.Wait(func(pk packet.Packet) bool {
		r, ok := pk.(*packet.RemoveActor)
		return ok && r.EntityUniqueID == id
	})
	var added *packet.AddActor
	var held []int32
	var variants []any
	for _, pk := range cl.Packets() {
		switch pk := pk.(type) {
		case *packet.AddActor:
			if pk.EntityRuntimeID == id {
				added = pk
				variants = append(variants, pk.EntityMetadata[protocol.EntityDataKeyVariant])
			}
		case *packet.SetActorData:
			if pk.EntityRuntimeID == id {
				variants = append(variants, pk.EntityMetadata[protocol.EntityDataKeyVariant])
			}
		case *packet.MobEquipment:
			if pk.EntityRuntimeID == id {
				if added == nil {
					t.Error("the actor holds a block before it is added")
				}
				held = append(held, pk.NewItem.Stack.BlockRuntimeID)
			}
		}
	}
	if added == nil {
		t.Fatal("no actor added")
	}
	if added.EntityType != "test:actor" || added.Position != [3]float32{0.5, 64, 0.5} || added.Yaw != 180 || added.BodyYaw != 180 {
		t.Errorf("added %s at %v yaw %v/%v", added.EntityType, added.Position, added.Yaw, added.BodyYaw)
	}
	if len(variants) != 2 || variants[0] != int32(2) || variants[1] != int32(1) {
		t.Errorf("variants %v, want 2, then 1", variants)
	}
	want := []int32{int32(world.BlockRuntimeID(stairs)), int32(world.BlockRuntimeID(block.Stone{}))}
	if len(held) != 2 || held[0] != want[0] || held[1] != want[1] {
		t.Errorf("held blocks %v, want %v", held, want)
	}
}
