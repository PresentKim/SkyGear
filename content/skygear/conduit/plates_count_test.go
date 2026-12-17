package conduit_test

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/df-mc/dragonfly/server/block"
	"github.com/df-mc/dragonfly/server/block/cube"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/presentkim/skygear/common/itemnet"
	"github.com/presentkim/skygear/content/skygear/conduit"
	"github.com/presentkim/skygear/content/skygear/core/coretest"
	"github.com/presentkim/skygear/content/skygear/machine"
	"github.com/presentkim/skygear/content/skygear/machine/machinetest"
)

// TestPlateCountsOnARow: a row of machines fed by one bundle line with energy,
// item and fluid conduits, a chest at each end, an energy cell under every
// bundle, a fluid tank over every second one, and every second machine's item
// side switched off. Every side with a connector used to get a plate
// entity; now only the sides the pack draws on do (an item side not off), and
// the rest are counted as hidden. The numbers are the first measurement the
// rendering plan asks for (docs/plans/2026-12-17-conduit-ports.spec.md).
func TestPlateCountsOnARow(t *testing.T) {
	s := coretest.Session(t)
	coretest.LoadAround(s)
	const n = 8
	line := func(i int) cube.Pos { return machinetest.Pos.Add(cube.Pos{i, 0, 1}) }
	for i := range n {
		machinetest.Place(s, machinetest.Pos.Add(cube.Pos{i, 0, 0}), machine.KindCrusher)
		machinetest.Place(s, line(i).Side(cube.FaceDown), machine.KindEnergyCell)
		if i%2 == 0 {
			machinetest.Place(s, line(i).Side(cube.FaceUp), machine.KindTank)
		}
	}
	s.World.Do(func(tx *world.Tx) {
		tx.SetBlock(line(-1), block.NewChest(), nil)
		tx.SetBlock(line(n), block.NewChest(), nil)
		for i := range n {
			b := conduit.Bundle{Energy: 1, Item: 1, Fluid: 1}
			if i%2 == 1 {
				b.Modes[cube.FaceNorth] = itemnet.Off
			}
			tx.SetBlock(line(i), b, nil)
		}
		for i := range n {
			tx.Block(line(i)).(conduit.Bundle).Refresh(line(i), tx)
		}
		st := conduit.PlateStatsOf(s.Session, tx)
		t.Logf("before (every side with a connector) %d, now %d (hidden %d); bundles by plates 1..6 %v; way A %d, one plate with a free layer %d",
			st.Live+st.Hidden, st.Live, st.Hidden, st.PerBundle[1:], st.Grouped, st.SingleFree)
		if st.Hidden == 0 || st.Live == 0 {
			t.Fatalf("stats %+v: want both drawn and hidden sides on this row", st)
		}
		// every plate left is an item side that is not off
		for k := range conduit.LocalOf(s.Session).Plates {
			b := tx.Block(k.Pos).(conduit.Bundle)
			if b.Modes[conduit.Faces[k.Side]] == itemnet.Off {
				t.Errorf("a plate on an off side at %v %d", k.Pos, k.Side)
			}
		}
		// a second pass with nothing changed makes no plate
		before := conduit.PlateStatsOf(s.Session, tx)
		for i := range n {
			tx.Block(line(i)).(conduit.Bundle).Refresh(line(i), tx)
		}
		if after := conduit.PlateStatsOf(s.Session, tx); after != before {
			t.Errorf("a refresh with nothing changed moved the counts: %+v → %+v", before, after)
		}
	})
}

// TestPlatePackDrawsOnlyShownSides: every part the plate's render controllers
// can show needs the item bit of the kinds and a mode that is not off, which
// is what plateShown assumes when it leaves the other sides without an entity.
func TestPlatePackDrawsOnlyShownSides(t *testing.T) {
	raw, err := os.ReadFile("../../../assets/resourcepack/skygear/render_controllers/conduit_plate.render_controllers.json")
	if err != nil {
		t.Fatal(err)
	}
	var pack struct {
		RenderControllers map[string]struct {
			PartVisibility []map[string]string `json:"part_visibility"`
		} `json:"render_controllers"`
	}
	if err := json.Unmarshal(raw, &pack); err != nil {
		t.Fatal(err)
	}
	const itemBit = "(math.mod(math.floor(math.mod(math.floor(query.variant / 6), 8) / 2), 2) == 1)"
	mode := "math.mod(math.floor(query.variant / 48), 4)"
	notOff := []string{mode + " != 3", mode + " == 0 || " + mode + " == 1", mode + " == 0 || " + mode + " == 2"}
	parts := 0
	for name, rc := range pack.RenderControllers {
		for _, vis := range rc.PartVisibility {
			for part, expr := range vis {
				if part == "*" {
					if expr != "0" {
						t.Errorf("%s shows every part (%q)", name, expr)
					}
					continue
				}
				parts++
				if !strings.Contains(expr, itemBit) {
					t.Errorf("%s %s does not need the item bit: %s", name, part, expr)
				}
				if !slices.ContainsFunc(notOff, func(s string) bool { return strings.Contains(expr, s) }) {
					t.Errorf("%s %s can show on an off side: %s", name, part, expr)
				}
			}
		}
	}
	if parts == 0 {
		t.Fatal("no parts read from the render controllers")
	}
}
