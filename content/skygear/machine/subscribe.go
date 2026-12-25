package machine

import "github.com/presentkim/skygear/content/skygear/core"

// subscribe registers the steps of machine on the kernel's hooks.
func subscribe() {
	subscribeMonitor()
	subscribeBlocks()
	registerLook()
}

// The monitor reads its machines every second.
func subscribeMonitor() {
	core.Second.On(core.Normal, "machine.monitor", func(e core.Tick) {
		TickMonitor(e.S, e.Tx)
	})
}

// A placed machine is set up. A broken one takes itself down: its BreakInfo
// has the handler (Break), which Dragonfly calls for every break.
func subscribeBlocks() {
	// Dragonfly skips Activate when sneaking with a held item. Only
	// consume the click if the mesh actually comes out.
	core.UseOnBlock.On(core.Normal, "machine.takeMesh", func(e core.UseOnBlockEvent) {
		if e.Held.Empty() || !e.P.Sneaking() {
			return
		}
		m, ok := e.Tx.Block(e.Pos).(Machine)
		if ok && IsSieve(m.Kind) && m.State != nil && takeMesh(e.S, e.P, e.Tx, e.Pos, m.State) {
			e.Cancel()
			e.P.SwingArm()
		}
	})
	core.BlockPlace.On(core.Normal, "machine.place", func(e core.BlockPlaceEvent) {
		if b, ok := e.Block.(Machine); ok {
			Place(e.S, e.P, e.Tx, e.Pos, b)
		}
	})
}
