package tinker

import (
	"time"

	"github.com/df-mc/dragonfly/server/block"
	"github.com/df-mc/dragonfly/server/item"
	"github.com/df-mc/dragonfly/server/player"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/presentkim/skygear/common/sghook"
	"github.com/presentkim/skygear/content/skygear/core"
	"github.com/presentkim/skygear/content/skygear/sgitem"
	"github.com/presentkim/skygear/platform/account"
)

// AutoToolSetting is the player setting (account.Setting) that puts the
// tool that fits a block in the player's hand after mining it for 300 ms
// with one that does not.
const AutoToolSetting = "auto_tool"

// fitsBlock reports whether held is a tool that mines b faster than a hand
// and gets its drops. A hammer fits the blocks it crushes.
func fitsBlock(b world.Block, held item.Stack) bool {
	if _, crushable := sgitem.HammerDrop(b); crushable && sgitem.IsHammer(held) {
		return true
	}
	t, ok := held.Item().(item.Tool)
	if !ok {
		return false
	}
	br, ok := b.(block.Breakable)
	if !ok {
		return false
	}
	info := br.BreakInfo()
	return info.Effective != nil && info.Harvestable != nil && info.Effective(t) && info.Harvestable(t)
}

const autoToolDelay = 300 * time.Millisecond

// The client can repeat StartBreak for one continuous break. Keep at most
// one timer per player and measure the current target, not the first tap.
var waitingForTool = core.NewPlayers[bool]()

func AutoTool(s *core.Session, p *player.Player) {
	pending := waitingForTool.Of(s)
	if pending[p.H()] || p.GameMode().CreativeInventory() || !account.On(p, AutoToolSetting) {
		return
	}
	pending[p.H()] = true
	checkToolAfter(s, p.H(), autoToolDelay)
}

func checkToolAfter(s *core.Session, h *world.EntityHandle, delay time.Duration) {
	h.DoAfter(delay, func(tx *world.Tx, e world.Entity) {
		if current, ok := core.Of(tx); !ok || current != s {
			return
		}
		pending := waitingForTool.Of(s)
		if !pending[h] {
			return
		}
		p := e.(*player.Player)
		pos, start, active := sghook.Breaking(p)
		if active && !p.Dead() && !p.GameMode().CreativeInventory() && account.On(p, AutoToolSetting) {
			if left := autoToolDelay - time.Since(start); left > 0 {
				// Mining restarted or the player switched blocks while waiting.
				checkToolAfter(s, h, left)
				return
			}
			EquipToolFor(p, tx.Block(pos))
		}
		delete(pending, h)
	})
}

// EquipToolFor preserves the hotbar layout. A hammer changes drops, so
// keep one already in hand but only fetch one as a last resort.
func EquipToolFor(p *player.Player, b world.Block) {
	held, off := p.HeldItems()
	if fitsBlock(b, held) {
		return
	}
	inv := p.Inventory()
	slots := inv.Slots()
	tool, hammer := -1, -1
	for i, st := range slots {
		if st.Empty() {
			continue
		}
		if sgitem.IsHammer(st) {
			if hammer < 0 {
				hammer = i
			}
			continue
		}
		if fitsBlock(b, st) {
			tool = i
			break
		}
	}
	if tool < 0 {
		if _, ok := sgitem.HammerDrop(b); !ok || hammer < 0 {
			return
		}
		tool = hammer
	}
	const hotbar = 9
	if tool < hotbar {
		_ = p.SetHeldSlot(tool)
		return
	}
	if empty, ok := inv.FirstEmpty(); ok && empty < hotbar {
		if inv.Swap(tool, empty) == nil {
			_ = p.SetHeldSlot(empty)
		}
		return
	}
	_ = inv.SetItem(tool, held)
	p.SetHeldItems(slots[tool], off)
}
