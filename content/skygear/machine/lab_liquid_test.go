package machine_test

import (
	"github.com/df-mc/dragonfly/server/block"
	"github.com/df-mc/dragonfly/server/item"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/presentkim/skygear/content/skygear/core/coretest"
	"github.com/presentkim/skygear/content/skygear/machine"
	"github.com/presentkim/skygear/content/skygear/machine/machinetest"
	"github.com/presentkim/skygear/content/skygear/machinerecipe"
	"github.com/presentkim/skygear/content/skygear/sgitem"
	"testing"
)

func TestLabLiquidTracksWork(t *testing.T) {
	for i, kind := range sgitem.ResearchEssenceKinds {
		t.Run(kind, func(t *testing.T) {
			s := coretest.Session(t)
			coretest.LoadAround(s)
			st := machinetest.Place(s, machinetest.Pos, machine.KindLab)
			read := func() (m machine.Machine) {
				s.World.Do(func(tx *world.Tx) { m = tx.Block(machinetest.Pos).(machine.Machine) })
				return
			}
			assertLook := func(color, level int, running bool) {
				t.Helper()
				m := read()
				if m.State != st || m.Content != color || m.Fill != level || m.Active != running {
					t.Fatalf("progress %d: got %d/%d/%t want %d/%d/%t", st.Progress, m.Content, m.Fill, m.Active, color, level, running)
				}
			}
			r := machinerecipe.LabByKind(kind)
			st.SetLab(r)
			coretest.Tick(s, 1)
			assertLook(i+1, 1, false)
			fillLab(st, *r, 1)
			prev := 0
			for tick := 1; tick <= r.Ticks; tick++ {
				coretest.Tick(s, 1)
				level := (tick*6 + r.Ticks - 1) / r.Ticks
				if level != prev {
					assertLook(i+1, level, true)
					prev = level
				}
				if tick == r.Ticks/2 {
					st.Unlimited = false
					st.Energy = 0
					coretest.Tick(s, 5)
					if st.Progress != tick {
						t.Fatal("advanced without power", st.Progress)
					}
					assertLook(i+1, 3, false)
					saved := read()
					back := saved.DecodeNBT(saved.EncodeNBT()).(machine.Machine)
					if back.Content != i+1 || back.Fill != 3 || back.State.Progress != tick {
						t.Fatal("load lost flask state")
					}
					st.Unlimited = true
				}
			}
			for _, slot := range st.Def.Output {
				_ = st.Inv().SetItem(slot, item.NewStack(block.Cobblestone{}, 64))
			}
			coretest.Tick(s, 2)
			assertLook(i+1, 6, false)
			_ = st.Inv().SetItem(st.Def.Output[0], item.Stack{})
			coretest.Tick(s, 1)
			assertLook(i+1, 1, false)
			if machine.OutputCount(st, r.Out) != r.OutCount {
				t.Fatal("unexpected yield")
			}
			next := (i + 1) % len(sgitem.ResearchEssenceKinds)
			st.SetLab(machinerecipe.LabByKind(sgitem.ResearchEssenceKinds[next]))
			coretest.Tick(s, 1)
			assertLook(next+1, 1, false)
			st.SetLab(nil)
			coretest.Tick(s, 1)
			assertLook(0, 0, false)
		})
	}
}
