package tinker_test

import (
	"testing"
	"testing/synctest"
	"time"

	"github.com/df-mc/dragonfly/server/block/cube"
	"github.com/presentkim/skygear/platform/account"

	"github.com/df-mc/dragonfly/server/block"
	"github.com/df-mc/dragonfly/server/item"
	"github.com/df-mc/dragonfly/server/player"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/presentkim/skygear/content/skygear/core/coretest"
	"github.com/presentkim/skygear/content/skygear/sgitem"
	"github.com/presentkim/skygear/content/skygear/tinker"
)

// TestEquipToolFor: starting to break a block with a tool that does not fit
// selects a fitting tool without displacing the hotbar; a fitting
// tool, a hammer on what it crushes and a block no tool fits are left alone.
func TestEquipToolFor(t *testing.T) {
	s := coretest.Session(t)
	h := coretest.SpawnPlayer(s)
	coretest.WithPlayer(t, s, h, func(p *player.Player, tx *world.Tx) {
		inv := p.Inventory()
		dirt := item.NewStack(block.Dirt{}, 5)
		wood, stone := item.NewStack(item.Pickaxe{Tier: item.ToolTierWood}, 1), item.NewStack(item.Pickaxe{Tier: item.ToolTierStone}, 1)
		axe := item.NewStack(item.Axe{Tier: item.ToolTierWood}, 1)
		hammer := item.NewStack(sgitem.Hammer{Stone: true}, 1)
		_ = inv.SetItem(3, hammer)
		_ = inv.SetItem(4, axe)
		_ = inv.SetItem(12, wood)
		_ = inv.SetItem(20, stone)
		p.SetHeldItems(dirt, item.Stack{})

		tinker.EquipToolFor(p, block.Planks{})
		if held, _ := p.HeldItems(); !held.Equal(axe) {
			t.Fatalf("holding %v on planks, want the axe", held)
		}
		if got, _ := inv.Item(0); !got.Equal(dirt) {
			t.Fatalf("slot 0 has %v, want the dirt that was held", got)
		}

		// Iron ore needs a stone pickaxe: the wooden one does not fit, and
		// the hammer must not take priority over the pickaxe.
		tinker.EquipToolFor(p, block.IronOre{})
		if held, _ := p.HeldItems(); !held.Equal(stone) {
			t.Fatalf("holding %v on iron ore, want the stone pickaxe", held)
		}
		if got, _ := inv.Item(4); !got.Equal(axe) {
			t.Fatalf("axe displaced: %v", got)
		}
		if got, _ := inv.Item(1); !got.Equal(stone) {
			t.Fatalf("first empty slot has %v", got)
		}
		if got, _ := inv.Item(20); !got.Empty() {
			t.Fatal("tool duplicated")
		}
		tinker.EquipToolFor(p, block.Stone{})
		if held, _ := p.HeldItems(); !held.Equal(stone) {
			t.Fatalf("a fitting pickaxe was swapped for %v", held)
		}

		p.SetHeldItems(hammer, item.Stack{})
		tinker.EquipToolFor(p, block.Gravel{})
		if held, _ := p.HeldItems(); !sgitem.IsHammer(held) {
			t.Fatalf("the hammer on gravel was swapped for %v", held)
		}
		p.SetHeldItems(dirt, item.Stack{})
		tinker.EquipToolFor(p, block.Air{})
		if held, _ := p.HeldItems(); !held.Equal(dirt) {
			t.Fatalf("swapped to %v for air", held)
		}
	})
}

func TestAutoToolFallback(t *testing.T) {
	s := coretest.Session(t)
	h := coretest.SpawnPlayer(s)
	coretest.WithPlayer(t, s, h, func(p *player.Player, tx *world.Tx) {
		inv := p.Inventory()
		hammer := item.NewStack(sgitem.Hammer{}, 1)
		dirt := item.NewStack(block.Dirt{}, 7)
		for i := range 9 {
			_ = inv.SetItem(i, dirt)
		}
		_ = inv.SetItem(15, hammer)
		tinker.EquipToolFor(p, block.Planks{})
		if held, _ := p.HeldItems(); !held.Equal(dirt) {
			t.Fatal("hammer on planks")
		}
		tinker.EquipToolFor(p, block.Cobblestone{})
		if held, _ := p.HeldItems(); !held.Equal(hammer) {
			t.Fatal("no hammer fallback on cobblestone")
		}
		if got, _ := inv.Item(15); !got.Equal(dirt) {
			t.Fatal("full hotbar lost original stack")
		}
	})
}

func TestAutoToolContinuousMining(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := coretest.Session(t)
		coretest.LoadAround(s)
		h := coretest.SpawnPlayer(s)
		first, second := cube.Pos{0, 65, 1}, cube.Pos{1, 65, 1}
		pick := item.NewStack(item.Pickaxe{Tier: item.ToolTierStone}, 1)
		dirt := item.NewStack(block.Dirt{}, 3)
		coretest.WithPlayer(t, s, h, func(p *player.Player, tx *world.Tx) {
			p.Handle(s.Handler(p))
			if !account.On(p, tinker.AutoToolSetting) {
				_, _ = account.Toggle(p, tinker.AutoToolSetting)
			}
			tx.SetBlock(first, block.Stone{}, nil)
			tx.SetBlock(second, block.Stone{}, nil)
			_ = p.Inventory().SetItem(12, pick)
			p.SetHeldItems(dirt, item.Stack{})
			p.StartBreaking(first, cube.FaceUp)
			p.AbortBreaking()
		})
		check := func(want item.Stack) {
			t.Helper()
			synctest.Wait()
			coretest.WithPlayer(t, s, h, func(p *player.Player, tx *world.Tx) {
				if got, _ := p.HeldItems(); !got.Equal(want) {
					t.Fatalf("held %v, want %v", got, want)
				}
			})
		}
		time.Sleep(350 * time.Millisecond)
		check(dirt)
		start := func(pos cube.Pos) {
			coretest.WithPlayer(t, s, h, func(p *player.Player, tx *world.Tx) { p.StartBreaking(pos, cube.FaceUp) })
		}
		start(first)
		time.Sleep(200 * time.Millisecond)
		start(second)
		time.Sleep(150 * time.Millisecond)
		check(dirt)
		start(second)
		time.Sleep(149 * time.Millisecond)
		check(dirt)
		time.Sleep(time.Millisecond)
		check(pick)
	})
}
