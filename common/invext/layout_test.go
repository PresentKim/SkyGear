package invext_test

import (
	"reflect"
	"testing"

	"github.com/df-mc/dragonfly/server/block/cube"
	"github.com/df-mc/dragonfly/server/item"
	"github.com/df-mc/dragonfly/server/item/inventory"
	"github.com/df-mc/dragonfly/server/session"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/presentkim/skygear/common/invext"
)

type icon struct{ item.Stick }

func (icon) MaxCount() int { return 2 }

func TestReservations(t *testing.T) {
	var layout invext.Layout
	for i := 36; i < 38; i++ {
		layout.Button(i, icon{}, func(*world.Tx, session.Controllable) {})
	}
	first, second, third := inventory.New(54, nil), inventory.New(54, nil), inventory.New(27, nil)
	layout.Crafting(38, 128, func(*world.Tx, cube.Pos) []*inventory.Inventory {
		return []*inventory.Inventory{first, first, second, third}
	})
	f := layout.New()
	base := f(nil, nil)
	if len(base) != 2 {
		t.Fatal("buttons missing")
	}
	a, b := item.WriteNBT(base[0].Icon, false), item.WriteNBT(base[1].Icon, false)
	if base[0].Icon.Count() != 2 || a["minecraft:item_lock"] != nil || reflect.DeepEqual(a, b) || reflect.DeepEqual(a, item.WriteNBT(layout.New()(nil, nil)[0].Icon, false)) {
		t.Fatal("button NBT or count")
	}
	slots := f(nil, &cube.Pos{})
	if len(slots) != 130 || slots[56].Inventory != second || slots[129].Inventory != third || slots[129].Slot != 19 || len(f(nil, nil)) != 2 {
		t.Fatal("duplicate, truncated or leaked slots")
	}
	for _, start := range []int{35, 36, 38, 165, 167, 256} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("accepted range starting at %d", start)
				}
			}()
			var other invext.Layout
			other.Button(36, icon{}, func(*world.Tx, session.Controllable) {})
			other.Crafting(start, 128, func(*world.Tx, cube.Pos) []*inventory.Inventory { return nil })
		}()
	}
}
