package conduit

import (
	"strings"
	"testing"

	"github.com/df-mc/dragonfly/server/world"
)

func TestBundleStatesRoundTrip(t *testing.T) {
	hashes := map[uint64]bool{}
	for p := range bundleNames {
		for v := range shapeValues {
			b := bundleOfState(p, v)
			name, props := b.EncodeBlock()
			if name != bundleNames[p] || props[shapeState] != int32(v) {
				t.Fatalf("pair %d value %d encodes as %s %v", p, v, name, props)
			}
			_, h := b.Hash()
			if hashes[h] {
				t.Fatalf("pair %d value %d: hash %d taken", p, v, h)
			}
			hashes[h] = true
		}
	}
}

func TestBundleStateOfEveryLook(t *testing.T) {
	for _, b := range []Bundle{
		{Energy: 3, EConn: 63, Item: 2, IConn: 5, Fluid: 1, FConn: 9, Net: 1, NConn: 33},
		{Fluid: 2, FConn: 1},
		{Net: 1, NConn: 63},
		{Item: 1},
	} {
		name, props := b.EncodeBlock()
		got := bundleOfState(b.pair(), int(props[shapeState].(int32)))
		want := Bundle{Fluid: b.Fluid, FConn: b.FConn, Net: b.Net, NConn: b.NConn}
		if b.pair() == 0 {
			want = Bundle{Energy: b.Energy, EConn: b.EConn, Item: b.Item, IConn: b.IConn}
		}
		if got != want {
			t.Errorf("%s: state of %+v reads back as %+v", name, b, got)
		}
	}
	if got := (Bundle{Energy: 1, Net: 1, NConn: 4}).secondLayer(); got != (Bundle{Net: 1, NConn: 4}) {
		t.Errorf("layer 1 %#v", got)
	}
	if got := (Bundle{Fluid: 1}).secondLayer(); got != nil {
		t.Errorf("layer 1 of a pair 1 bundle %#v", got)
	}
}

func TestBundleNamesUnderClientCap(t *testing.T) {
	if shapeValues > 65536 {
		t.Fatalf("%d states to a name", shapeValues)
	}
	for _, name := range bundleNames {
		if _, ok := world.CustomBlocks()[name]; !ok {
			t.Errorf("%s not registered", name)
		}
	}
	for p := range bundleNames {
		if n := len(bundleOfState(p, 0).Permutations()); n != (Tiers+1)*(Tiers+1)-1 {
			t.Errorf("pair %d: %d permutations", p, n)
		}
		base, perms := bundleOfState(p, 0).ClientExtras()
		if len(base.BoneVisibility) != 14 || len(perms) != (Tiers+1)*(Tiers+1)-1 {
			t.Errorf("pair %d: %d base bones, %d permutation extras", p, len(base.BoneVisibility), len(perms))
		}
		for cond := range perms {
			if strings.Contains(cond, "||") {
				t.Errorf("condition %s", cond)
			}
		}
	}
}
