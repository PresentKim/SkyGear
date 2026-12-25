package preview

import (
	"sync/atomic"

	"github.com/df-mc/dragonfly/server/block"
	"github.com/df-mc/dragonfly/server/block/cube"
	"github.com/df-mc/dragonfly/server/entity"
	"github.com/df-mc/dragonfly/server/item"
	"github.com/df-mc/dragonfly/server/player"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/presentkim/skygear/common/sghook"
	"github.com/presentkim/skygear/content/skygear/core"
)

// A block ghost is an entity only the player is sent, in no world: its model
// is nothing but a green see-through box a little larger than a block, and it
// holds the block, which the resource pack scales and turns to fill the box
// (entity/block_ghost.entity.json). So the block shows with its own shape and
// a texture for each face, no block changes for the client, and there is
// nothing to aim at or bump into.
// See https://wiki.mcbe.dev/rendering/block-ghosts/ (the held block).

// GhostType is the world.EntityType of the block ghosts. It is registered
// for its identifier, which clients must be told before they accept the
// entity; no world holds one.
var GhostType ghostType

type ghostType struct{}

func (ghostType) Open(tx *world.Tx, handle *world.EntityHandle, data *world.EntityData) world.Entity {
	return entity.Open(tx, handle, data)
}

func (ghostType) EncodeEntity() string { return "skygear:block_ghost" }

func (ghostType) Transient() bool { return true }

func (ghostType) BBox(world.Entity) cube.BBox { return cube.BBox{} }

func (ghostType) DecodeNBT(_ map[string]any, d *world.EntityData) {
	d.Data = entity.StationaryBehaviourConfig{}.New()
}

func (ghostType) EncodeNBT(*world.EntityData) map[string]any { return nil }

// ghostYaw turns the ghosts so that a held block faces the way it does when
// placed: the held block's model is half a turn from the placed one's.
const ghostYaw = 180

// The variants of a ghost: how animations/block_ghost.animation.json places
// what it holds and the box. The client draws a held block a little above
// the cell, and any half slab, top or bottom, a quarter of a block higher
// still; the box of a half slab covers its half only.
const (
	ghostFull int32 = iota
	ghostBottomSlab
	ghostTopSlab
)

// GhostVariant is the variant of a ghost of b.
func GhostVariant(b world.Block) int32 {
	s, ok := b.(block.Slab)
	switch {
	case !ok || s.Double:
		return ghostFull
	case s.Top:
		return ghostTopSlab
	}
	return ghostBottomSlab
}

// lastGhost numbers the ghosts, far above the runtime IDs Dragonfly gives
// real entities and apart from the lobby model (1<<40) and the chest windows
// (1<<62).
var lastGhost atomic.Uint64

func init() { lastGhost.Store(1 << 41) }

// ghosts are the runtime IDs of the ghosts each player is shown, by cell.
var ghosts = core.NewPlayers[map[cube.Pos]uint64]()

// GhostView is a change to a ghost a player is sent: the ghost ID at Pos
// appears holding Block (New), holds Block from now on, or, with a nil
// Block, is removed.
type GhostView struct {
	ID    uint64
	Pos   cube.Pos
	Block world.Block
	New   bool
}

// SendGhost shows p a GhostView (the tests replace it).
var SendGhost = func(p *player.Player, v GhostView) {
	if v.Block == nil {
		sghook.RemoveFakeEntity(p, v.ID)
		return
	}
	var held item.Stack
	if it, ok := v.Block.(world.Item); ok {
		held = item.NewStack(it, 1)
	}
	if !v.New {
		sghook.HoldFakeActor(p, v.ID, GhostVariant(v.Block), held)
		return
	}
	sghook.ViewFakeActor(p, sghook.FakeActor{
		RuntimeID: v.ID,
		Type:      GhostType.EncodeEntity(),
		Pos:       v.Pos.Vec3Middle(),
		Yaw:       ghostYaw,
		Variant:   GhostVariant(v.Block),
		Held:      held,
	})
}

// setGhost makes the ghost p is shown at pos hold b, or removes it if b is
// nil.
func setGhost(s *core.Session, p *player.Player, pos cube.Pos, b world.Block) {
	all := ghosts.Of(s)[p.H()]
	id, shown := all[pos]
	if b == nil {
		if shown {
			delete(all, pos)
			SendGhost(p, GhostView{ID: id, Pos: pos})
		}
		return
	}
	if !shown {
		if all == nil {
			all = map[cube.Pos]uint64{}
			ghosts.Of(s)[p.H()] = all
		}
		id = lastGhost.Add(1)
		all[pos] = id
	}
	SendGhost(p, GhostView{ID: id, Pos: pos, Block: b, New: !shown})
}
