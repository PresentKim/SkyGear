package screens

import (
	"testing"

	"github.com/df-mc/dragonfly/server/item"
	"github.com/df-mc/dragonfly/server/player"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/presentkim/skygear/content/skygear/core/coretest"
)

func TestInventoryControls(t *testing.T) {
	s := coretest.Session(t)
	coretest.LoadAround(s)
	h := coretest.SpawnPlayer(s)
	coretest.WithPlayer(t, s, h, func(p *player.Player, tx *world.Tx) {
		ext := inventoryLayout().New()
		inv := p.Inventory()
		held := item.NewStack(item.Stick{}, 7)
		_ = inv.SetItem(0, held)
		sword := item.NewStack(item.Sword{Tier: item.ToolTierIron}, 1)
		for i, it := range []item.Stack{sword, sword.Damage(7), held, held.WithValue("variant", 1), held} {
			_ = inv.SetItem(20+i, it)
		}
		ext(tx, nil)[0].Press(tx, p)
		slots := inv.Slots()
		if !slots[0].Equal(held) || !slots[9].Equal(sword) || !slots[10].Equal(sword.Damage(7)) || slots[11].Count() != 14 || !slots[12].Equal(held.WithValue("variant", 1)) || !slots[20].Empty() {
			t.Fatal("hotbar, durability, metadata or counts changed")
		}
	})
}
