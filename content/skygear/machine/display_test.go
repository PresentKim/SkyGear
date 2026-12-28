package machine

import (
	"fmt"
	"strings"
	"testing"

	"github.com/df-mc/dragonfly/server/block/cube"
	"github.com/presentkim/skygear/content/skygear/wintext"

	"github.com/df-mc/dragonfly/server/item"
	"github.com/presentkim/skygear/common/slotdeco"
)

// displaySlots are the window slots the display writes.
func displaySlots(st *State) map[int]bool {
	return map[int]bool{st.Def.Indicator: true, EnergyGaugeSlot: true, infoSlot: true}
}

// TestNoDisplayWithoutViewers: ticks nobody watches do not write the display.
func TestNoDisplayWithoutViewers(t *testing.T) {
	st := New(KindFurnace).State
	slots := displaySlots(st)
	writes := 0
	st.storage.OnChange(func(slot int, _, _ item.Stack) {
		if slots[slot] {
			writes++
		}
	})
	for tick := int64(0); tick < 100; tick++ {
		st.Progress, st.Energy = int(tick%10)*st.CycleLen()/10, int(tick)
		st.tickDisplay(tick, false)
	}
	if writes != 0 {
		t.Fatalf("%d display writes without a viewer", writes)
	}
}

// TestDisplayFreshOnOpen: a machine that worked unwatched shows its current
// progress and energy the moment a window opens.
func TestDisplayFreshOnOpen(t *testing.T) {
	st := New(KindFurnace).State
	st.Progress, st.Energy = st.CycleLen()/2, st.EnergyCap()/2
	shown := st.ShownPct
	st.tickDisplay(10, false)
	if st.ShownPct != shown {
		t.Fatalf("shown pct moved while unwatched: %d", st.ShownPct)
	}
	beforeInd, _ := st.Inv().Item(st.Def.Indicator)
	beforeGauge, _ := st.Inv().Item(EnergyGaugeSlot)
	st.prepareDisplay()
	ind, _ := st.Inv().Item(st.Def.Indicator)
	gauge, _ := st.Inv().Item(EnergyGaugeSlot)
	if ind.Comparable(beforeInd) && ind.Item() == beforeInd.Item() {
		t.Fatalf("indicator not refreshed: %v", ind)
	}
	if st.Def.EnergyCap > 0 && st.Def.Marker != "" && gauge.Item() == beforeGauge.Item() {
		t.Fatalf("gauge not refreshed: %v", gauge)
	}
	if want := (ProgressArrow{Step: 5}); ind.Item() != want {
		t.Fatalf("indicator %v, want %v", ind.Item(), want)
	}
}

func TestStatusSlotShowsWhyTheMachineStopped(t *testing.T) {
	st := New(KindCrusher).State
	st.Stuck = StuckOutput
	st.prepareDisplay()
	it, _ := st.Inv().Item(StatusSlot)
	if _, ok := it.Item().(Button); !ok || !strings.HasSuffix(it.CustomName(), StopMark) {
		t.Fatalf("stopped: slot %d holds %v named %q", StatusSlot, it, it.CustomName())
	}
	st.Stuck = stuckNone
	st.prepareDisplay()
	if it, _ := st.Inv().Item(StatusSlot); !it.Comparable(Filler()) {
		t.Fatalf("running: slot %d holds %v", StatusSlot, it)
	}
}

func TestOperatingIcons(t *testing.T) {
	st := New(KindCrusher).State
	for _, tc := range []struct {
		state stuckKind
		icon  any
	}{
		{stuckPower, FuelGauge{}}, {stuckFuel, item.Coal{}}, {StuckOutput, Button{Icon: "stopped"}}, {stuckNone, ProgressArrow{Step: 10}},
	} {
		st.Stuck = tc.state
		st.didWork = tc.state == stuckNone
		st.showStop()
		it, _ := st.Inv().Item(StatusSlot)
		if _, badge := slotdeco.Of(it.CustomName()); (badge == slotdeco.BadgeWarn) != (tc.state != stuckNone) {
			t.Fatalf("state %v badge %d", tc.state, badge)
		}
		if it.Item() != tc.icon || !strings.HasSuffix(it.CustomName(), StopMark) {
			t.Fatalf("state %v: got %v", tc.state, it.Item())
		}
	}
}

func TestStallPageBeyondForty(t *testing.T) {
	f := factory{machines: map[cube.Pos]*State{}}
	for i := range 46 {
		st := &State{pos: cube.Pos{i, 0, 0}}
		st.Mon.Status = StatusOutput
		if i == 0 {
			st.Mon.Status = StatusStarved
		}
		f.machines[st.pos] = st
	}
	list, counts, page, pages := f.stallPage(StatusOutput, 99)
	if pages != 3 || page != 2 || len(list) != 9 || list[0].pos.X() != 37 || list[8].pos.X() != 45 || counts[statusIdle] != 46 || counts[StatusStarved] != 1 {
		t.Fatalf("unexpected last page %v/%v, %v rows, %v", page, pages, len(list), counts)
	}
	list, _, page, pages = f.stallPage(StatusStarved, 2)
	if page != 0 || pages != 1 || len(list) != 1 || list[0].pos.X() != 0 {
		t.Fatal("wrong filtered page")
	}
}

func TestWaterWaitRefreshAndFaultPriority(t *testing.T) {
	st := New(KindWasher).State
	st.waiting = "machine.wait.water"
	for _, n := range []int{100, 200} {
		st.FluidAmt = n
		st.showStop()
		it, _ := st.Inv().Item(StatusSlot)
		_, lines, ok := wintext.Localize("en", it)
		if !ok || len(lines) != 1 || !strings.Contains(lines[0], fmt.Sprint(washerWater-n)) {
			t.Fatalf("wrong water deficit %v", lines)
		}
	}
	st.Stuck = StuckOutput
	st.showStop()
	if st.shownWaiting != "" || st.shownStop != StuckOutput {
		t.Fatal("wait hid fault")
	}
}
