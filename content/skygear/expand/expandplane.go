package expand

import (
	"fmt"
	"slices"

	"github.com/df-mc/dragonfly/server/player"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/presentkim/skygear/common/i18n"
	"github.com/presentkim/skygear/common/invui"
	"github.com/presentkim/skygear/common/ui"
	"github.com/presentkim/skygear/content/skygear/core"
	"github.com/presentkim/skygear/content/skygear/formicon"
	"github.com/presentkim/skygear/content/skygear/island"
	"github.com/presentkim/skygear/content/skygear/progress"
	"github.com/presentkim/skygear/content/skygear/textfmt"
)

// The island expansion screen (ui.PlaneMenu): each chunk near the selected one is a button over the map (pressing selects it
// and the camera follows), with the price and buy/exit in a bottom panel.
// The arrow keys and WASD move the selection a chunk, Enter and the space bar
// buy it.

// expandPlaneReach is how many chunks around the selected one have a
// button: the cells of the screen's square (invui.PlaneSize).
const expandPlaneReach = invui.PlaneSize / 2

// showExpandPlane shows p the expansion screen for e.
func showExpandPlane(s *core.Session, p *player.Player, e *expansion) {
	ui.PlaneMenu(p, expansionPlane(s, p, e))
}

func expansionPlane(s *core.Session, p *player.Player, e *expansion) ui.Plane {
	lang := i18n.Of(p)
	t := e.Target
	cx, cz := float64(t[0])*16+8, float64(t[1])*16+8
	buyable := island.Purchasable(s)
	cost := island.ChunkCost(len(island.StateOf(s).Chunks))
	price, short := costLine(lang, p, cost)
	hover := i18n.T(lang, "expand.plane.hover")
	describe := func(c island.ChunkPos) string {
		if short && slices.Contains(buyable, c) {
			return i18n.T(lang, "expand.plane.eligible")
		}
		return ChunkLabel(s, lang, c, buyable)
	}
	r := int32(island.Radius)
	var spots []ui.PlaneSpot
	for dz := int32(-expandPlaneReach); dz <= expandPlaneReach; dz++ {
		for dx := int32(-expandPlaneReach); dx <= expandPlaneReach; dx++ {
			c := island.ChunkPos{t[0] + dx, t[1] + dz}
			if c[0] < -r || c[0] > r || c[1] < -r || c[1] > r {
				continue
			}
			sp := ui.PlaneSpot{X: float64(c[0])*16 - cx, Z: float64(c[1])*16 - cz, W: 16, H: 16, On: c == t, Tip: fmt.Sprintf("%s  §fX %d  Z %d\n%s", hover, c[0], c[1], describe(c))}
			if c != t {
				sp.Run = func(p *player.Player, tx *world.Tx) {
					if e, ok := Of(s, p); ok && tx.World() == s.World {
						moveCursor(s, p, e, c)
						showExpandPlane(s, p, e)
					}
				}
			}
			spots = append(spots, sp)
		}
	}
	corner := fmt.Sprintf(i18n.T(lang, "expand.plane.owned"), len(island.StateOf(s).Chunks)) + "\n" + price
	var actions []ui.Option
	keys := map[ui.Key]func(p *player.Player, tx *world.Tx){
		ui.KeyUp: Step(s, 0, -1), ui.KeyDown: Step(s, 0, 1), ui.KeyLeft: Step(s, -1, 0), ui.KeyRight: Step(s, 1, 0),
	}
	if slices.Contains(buyable, t) {
		if short {
			actions = append(actions, ui.Option{Label: i18n.T(lang, "expand.plane.disabled"), Icon: formicon.Locked})
		} else {
			buy := func(p *player.Player, tx *world.Tx) {
				if current, ok := Of(s, p); ok && current == e && e.Target == t && tx.World() == s.World {
					island.Buy(s, p, tx, t)
					DrawMap(s, p, e, true)
					showExpandPlane(s, p, e)
				}
			}
			actions = append(actions, s.Opt(i18n.T(lang, "expand.plane.buy"), formicon.Island, buy))
			keys[ui.KeyOK] = buy
		}
	}
	leave := func(p *player.Player, tx *world.Tx) {
		if tx.World() == s.World {
			Stop(s, p, tx)
		}
	}
	actions = append(actions, s.Opt(i18n.T(lang, "expand.plane.leave"), formicon.Back, leave))
	return ui.Plane{
		FOV: expandMapFOV, Distance: expandMapCameraHeight, Spots: spots,
		Info:   fmt.Sprintf("%s  §fX %d  Z %d  §7· %s", i18n.T(lang, "expand.plane.selected"), t[0], t[1], describe(t)),
		Legend: i18n.T(lang, "expand.plane.legend"), Actions: actions, Corner: corner, Close: leave, Keys: keys,
	}
}

// Step moves the selection of the expansion screen by dx, dz chunks
// (north at the top of the screen) and shows the screen again, also at the
// edge of the island, so the screen stays open.
func Step(s *core.Session, dx, dz int32) func(p *player.Player, tx *world.Tx) {
	return func(p *player.Player, tx *world.Tx) {
		if e, ok := Of(s, p); ok && tx.World() == s.World {
			moveCursor(s, p, e, island.ChunkPos{e.Target[0] + dx, e.Target[1] + dz})
			showExpandPlane(s, p, e)
		}
	}
}

// ChunkLabel is whether chunk c is owned, can be bought (buyable) or has no
// owned chunk beside it.
func ChunkLabel(s *core.Session, lang string, c island.ChunkPos, buyable []island.ChunkPos) string {
	switch {
	case island.Owns(s, c):
		return i18n.T(lang, "expand.plane.ownedChunk")
	case slices.Contains(buyable, c):
		return i18n.T(lang, "expand.plane.buyable")
	}
	return i18n.T(lang, "expand.plane.none")
}

// costLine is the price of the next chunk and how much of it the player
// holds, compressed cobblestone counted as the cobblestone it is worth.
func costLine(lang string, p *player.Player, cost progress.Requirement) (string, bool) {
	have, compressed := island.Worth(p.Inventory(), cost.Item)
	line := i18n.T(lang, "expand.plane.cost", island.CostText(lang, cost), textfmt.Int(int64(have)))
	if compressed > 0 {
		line += "\n" + i18n.T(lang, "expand.plane.costCompact", textfmt.Int(int64(compressed)))
	}
	if missing := cost.Count - have; missing > 0 {
		return line + "\n" + i18n.T(lang, "expand.plane.missing", textfmt.Int(int64(missing))), true
	}
	return line, false
}
