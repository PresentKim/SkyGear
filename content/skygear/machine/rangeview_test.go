package machine

import (
	"testing"

	"github.com/df-mc/dragonfly/server/block/cube"
	"github.com/go-gl/mathgl/mgl64"
)

func TestRangeSettingIsCappedByTier(t *testing.T) {
	st := New(KindFeller).State
	if got := st.Area(KindFeller); got != (Area{fellerReach, fellerReach, fellerDown, fellerUp}) {
		t.Fatalf("unset range: %+v", got)
	}
	st.RangeX, st.RangeY, st.RangeZ = 2, 4, 99
	if got := st.Area(KindFeller); got != (Area{2, fellerReach, fellerDown, 4}) {
		t.Errorf("set range: %+v", got)
	}
}

func TestPeekShowsRangeForAMoment(t *testing.T) {
	m := New(KindHarvester)
	m.State.curTick = 100
	PeekRange(nil, cube.Pos{}, m)
	if !m.State.rangeShown() || m.State.rangeToggled() {
		t.Fatal("a peek does not show the range on its own")
	}
	m.State.curTick += peekTicks + 1
	if m.State.rangeShown() {
		t.Error("the peek outlasts its ticks")
	}
	crusher := New(KindCrusher)
	PeekRange(nil, cube.Pos{}, crusher)
	if crusher.State.peekUntil != 0 {
		t.Error("a crusher peeks a range")
	}
}

func TestRangeSettingIsSaved(t *testing.T) {
	m := New(KindVacuum)
	m.State.RangeX, m.State.RangeY, m.State.RangeZ = 3, 1, 2
	back := m.DecodeNBT(m.EncodeNBT()).(Machine).State
	if back.RangeX != 3 || back.RangeY != 1 || back.RangeZ != 2 {
		t.Errorf("loaded range %d %d %d", back.RangeX, back.RangeY, back.RangeZ)
	}
}

func TestRangeBoxFollowsKind(t *testing.T) {
	st := New(KindVacuum).State
	st.RangeX, st.RangeY, st.RangeZ = 2, 2, 4
	lo, hi := st.rangeBox(KindVacuum, cube.Pos{0, 10, 0})
	if lo != (mgl64.Vec3{-2, 8, -4}) || hi != (mgl64.Vec3{3, 13, 5}) {
		t.Errorf("box %v %v", lo, hi)
	}
	if _, ok := New(KindCrusher).State.rangeKind(); ok {
		t.Error("the crusher has a range")
	}
}

func TestBoxVariantPacksSize(t *testing.T) {
	v := boxVariant(mgl64.Vec3{-16, 0, -16}, mgl64.Vec3{17, 15, 17}, 3)
	if v%64 != 33 || v/64%32 != 15 || v/2048%64 != 33 || v/131072 != 3+dropBias {
		t.Errorf("variant %d", v)
	}
}

func TestMinerFacingIsSaved(t *testing.T) {
	m := New(KindMiner)
	if m.State.Facing != cube.FaceDown {
		t.Fatalf("new miner faces %v", m.State.Facing)
	}
	m.State.Facing = cube.FaceNorth
	back := m.DecodeNBT(m.EncodeNBT()).(Machine)
	if back.State.Facing != cube.FaceNorth {
		t.Errorf("loaded miner faces %v", back.State.Facing)
	}
	if back := m.DecodeNBT(map[string]any{}).(Machine); back.State.Facing != cube.FaceDown {
		t.Errorf("miner saved without a facing faces %v", back.State.Facing)
	}
}

func TestOffsetIsCappedAndSaved(t *testing.T) {
	m := New(KindVacuum)
	st := m.State
	st.OffsetX, st.OffsetY, st.OffsetZ = 99, -2, -99
	most := st.MaxOffset(KindVacuum)
	if got := st.Offset(KindVacuum); got != (cube.Pos{most[0], -2, -most[2]}) {
		t.Errorf("offset %v, most %v", got, most)
	}
	if got := New(KindHarvester).State.MaxOffset(KindHarvester); got[1] != harvesterLift {
		t.Errorf("harvester moves %d up and down", got[1])
	}
	back := m.DecodeNBT(m.EncodeNBT()).(Machine).State
	if back.OffsetX != 99 || back.OffsetY != -2 || back.OffsetZ != -99 {
		t.Errorf("loaded offset %d %d %d", back.OffsetX, back.OffsetY, back.OffsetZ)
	}
}

func TestRangeBoxFollowsOffset(t *testing.T) {
	st := New(KindVacuum).State
	st.RangeX, st.RangeY, st.RangeZ = 2, 2, 4
	st.OffsetX, st.OffsetY = 3, 5
	lo, hi := st.rangeBox(KindVacuum, cube.Pos{0, 10, 0})
	if lo != (mgl64.Vec3{1, 13, -4}) || hi != (mgl64.Vec3{6, 18, 5}) {
		t.Errorf("box %v %v", lo, hi)
	}
	// The box's bottom is 3 blocks above the machine: a negative drop.
	if v := boxVariant(lo, hi, 10-int(lo[1])); v/131072-dropBias != -3 {
		t.Errorf("drop %d", v/131072-dropBias)
	}
}

// TestBoxVariantFitsAFloat: the client reads the variant as a float, exact
// only up to 2^24, so every box of every machine, tier and offset must pack
// into 24 bits and read back as it was.
func TestBoxVariantFitsAFloat(t *testing.T) {
	for kind := range tierRanges {
		st := New(kind).State
		for tier := 0; tier <= MaxTier; tier++ {
			st.Tier = tier
			most := st.MaxOffset(kind)
			for _, oy := range []int{-most[1], 0, most[1]} {
				st.OffsetX, st.OffsetY, st.OffsetZ = most[0], oy, -most[2]
				pos := cube.Pos{0, 10, 0}
				lo, hi := st.rangeBox(kind, pos)
				down := pos[1] - int(lo[1])
				v := boxVariant(lo, hi, down)
				if float64(float32(v)) != float64(v) || v >= 1<<24 {
					t.Fatalf("%s tier %d: variant %d is not exact as a float", kind, tier, v)
				}
				size := hi.Sub(lo)
				if int(size[0]) != int(v%64) || int(size[1]) != int(v/64%32) || int(size[2]) != int(v/2048%64) || down != int(v/131072)-dropBias {
					t.Fatalf("%s tier %d offset y %d: variant %d reads back wrong (size %v, down %d)", kind, tier, oy, v, size, down)
				}
			}
		}
	}
}

func TestResetArea(t *testing.T) {
	st := New(KindFeller).State
	st.RangeX, st.RangeY, st.RangeZ = 1, 2, 3
	st.OffsetX, st.OffsetY, st.OffsetZ = 3, -2, 1
	st.resetArea(true)
	if !st.dirty || st.OffsetX != 0 || st.OffsetY != 0 || st.OffsetZ != 0 || st.RangeX != 1 || st.RangeY != 2 || st.RangeZ != 3 {
		t.Fatal("centre reset changed range or left offset")
	}
	st.resetArea(false)
	if st.Area(KindFeller) != (Area{fellerReach, fellerReach, fellerDown, fellerUp}) {
		t.Fatal("tier range not restored")
	}
}
