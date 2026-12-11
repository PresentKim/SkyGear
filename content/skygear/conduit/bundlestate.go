package conduit

import (
	"fmt"
	"maps"
	"sync"

	"github.com/df-mc/dragonfly/server/block/cube"
	"github.com/df-mc/dragonfly/server/block/customblock"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/presentkim/skygear/common/clientdef"
	"github.com/presentkim/skygear/content/skygear/blockmodel"
)

// A bundle is drawn as blocks (docs/plans/2026-11-09-conduit-blocks.spec.md):
// two block names of two kinds each, pair 0 energy + item and pair 1 fluid +
// network, each with one int state, skygear:shape = a*Codes + b, a and b the
// Code of its first and second kind. A bundle that holds energy or item is a
// pair 0 block on storage layer 0, and its fluid and network conduits, if any,
// are a pair 1 block on layer 1 (drawLayers), which the client draws over the
// visible block on layer 0; any other bundle is a pair 1 block on layer 0.
// Each pair's geometry (tools/conduitgeo) has the bones of both kinds; its 15
// permutations, one for each (tier of a or absent) × (tier of b or absent)
// but both absent, map the kinds' material instances to their tier's texture
// and switch the arms by bone_visibility.

// Codes is the number of codes of one kind: absent and Tiers × 64 sides.
const Codes = 1 + Tiers*64

// shapeValues is the number of states of a bundle block name, under the 65,536
// the client knows of one name.
const shapeValues = Codes * Codes

const shapeState = "skygear:shape"

// Code is the code of a conduit of a tier connecting to sides: 0 for none,
// else 1 + (tier-1)*64 + sides (bit i is Faces[i]).
func Code(tier, sides int) int {
	if tier <= 0 {
		return 0
	}
	return 1 + (min(tier, Tiers)-1)*64 + sides&63
}

// bundleNames are the block names of the two pairs. Their states' network
// hashes meet no other block's (TestBundleNetworkHashes).
var bundleNames = [2]string{"skygear:conduit_energy_item", "skygear:conduit_fluid_network"}

// pairKinds are the kinds of each pair, as material instances and bone
// prefixes (tools/conduitgeo).
var pairKinds = [2][2]string{{"energy", "item"}, {"fluid", "net"}}

// pair is the block name a bundle is on layer 0: 0 if it holds an energy or
// item conduit (or is the placeholder of the state 0 of pair 0, Energy -1),
// else 1.
func (b Bundle) pair() int {
	if b.Energy != 0 || b.Item != 0 {
		return 0
	}
	return 1
}

// shape is the value of the state of the bundle's block.
func (b Bundle) shape() int {
	if b.pair() == 0 {
		return Code(b.Energy, b.EConn)*Codes + Code(b.Item, b.IConn)
	}
	return Code(b.Fluid, b.FConn)*Codes + Code(b.Net, b.NConn)
}

// secondLayer is the block drawn on layer 1 over the bundle: its fluid and
// network conduits when it is a pair 0 block, else nil.
func (b Bundle) secondLayer() world.Block {
	if b.pair() != 0 || (b.Fluid == 0 && b.Net == 0) {
		return nil
	}
	return Bundle{Fluid: b.Fluid, FConn: b.FConn, Net: b.Net, NConn: b.NConn}
}

// bundleOfState is the bundle registered for the value v of pair p.
func bundleOfState(p, v int) Bundle {
	tier := func(c int) (int, int) {
		if c == 0 {
			return 0, 0
		}
		return (c-1)/64 + 1, (c - 1) % 64
	}
	ta, fa := tier(v / Codes)
	tb, fb := tier(v % Codes)
	if p == 1 {
		return Bundle{Fluid: ta, FConn: fa, Net: tb, NConn: fb}
	}
	if v == 0 {
		return Bundle{Energy: -1}
	}
	return Bundle{Energy: ta, EConn: fa, Item: tb, IConn: fb}
}

func registerBundleStates() {
	for p := range bundleNames {
		for v := range shapeValues {
			world.RegisterBlock(bundleOfState(p, v))
		}
	}
}

func (b Bundle) EncodeBlock() (string, map[string]any) {
	return bundleNames[b.pair()], map[string]any{shapeState: int32(b.shape())}
}

func (b Bundle) Hash() (uint64, uint64) {
	return bundleHash, uint64(b.pair()*shapeValues + b.shape())
}

var shapeStateValues = sync.OnceValue(func() []any {
	out := make([]any, shapeValues)
	for i := range out {
		out[i] = int32(i)
	}
	return out
})

// States implements block.Permutable.
func (Bundle) States() map[string][]any {
	return map[string][]any{shapeState: shapeStateValues()}
}

func bundleTexture(kind string, tier int) string {
	if kind == "net" {
		tier = 1
	}
	return fmt.Sprintf("skygear_conduit_%s_%d", kind, tier)
}

// bundleLook is the geometry of pair p with the textures of its kinds at
// tiers ta and tb ("*" takes the first, for faces without one).
func bundleLook(p, ta, tb int) customblock.Properties {
	k := pairKinds[p]
	return customblock.Properties{
		Geometry: "geometry.skygear.conduit_" + k[0] + "_" + k[1],
		Textures: map[string]customblock.Material{
			"*":  blockmodel.AlphaMaterial(bundleTexture(k[0], ta)),
			k[0]: blockmodel.AlphaMaterial(bundleTexture(k[0], ta)),
			k[1]: blockmodel.AlphaMaterial(bundleTexture(k[1], tb)),
		},
	}
}

func (b Bundle) Properties() customblock.Properties {
	p := bundleLook(b.pair(), 1, 1)
	p.SelectionBox, p.CollisionBox = BundleClientBox, BundleClientBox
	return p
}

var shapeExpr = "q.block_state('" + shapeState + "')"

// pairParts are the Molang of a and b of a value.
var pairParts = [2]string{
	fmt.Sprintf("math.floor(%s / %d)", shapeExpr, Codes),
	fmt.Sprintf("math.mod(%s, %d)", shapeExpr, Codes),
}

// tierCond is the condition of the part i (0 a, 1 b) being of tier (0 absent).
func tierCond(i, tier int) string {
	lo, n := 0, 1
	if tier > 0 {
		lo, n = 1+(tier-1)*64, 64
	}
	if i == 0 {
		return fmt.Sprintf("%s >= %d && %s <= %d", shapeExpr, lo*Codes, shapeExpr, (lo+n)*Codes-1)
	}
	if tier == 0 {
		return pairParts[1] + " == 0"
	}
	return fmt.Sprintf("%s >= %d && %s <= %d", pairParts[1], lo, pairParts[1], lo+n-1)
}

func kindBones(kind string) []string {
	out := []string{kind + "_core"}
	for _, arm := range []string{"down", "up", "north", "south", "west", "east"} {
		out = append(out, kind+"_"+arm)
	}
	return out
}

// partVisibility is the bone_visibility of the kind of part i at tier: hidden
// when absent, else the core and the arm of each bit of its sides.
func partVisibility(kind string, i, tier int) map[string]string {
	bones := kindBones(kind)
	out := map[string]string{}
	if tier == 0 {
		for _, b := range bones {
			out[b] = "false"
		}
		return out
	}
	out[bones[0]] = "true"
	lo := 1 + (tier-1)*64
	for bit := range 6 {
		out[bones[1+bit]] = fmt.Sprintf("math.mod(math.floor((%s - %d) / %d), 2) == 1", pairParts[i], lo, 1<<bit)
	}
	return out
}

type bundlePerm struct {
	cond       string
	ta, tb     int
	visibility map[string]string
}

var bundlePerms = sync.OnceValue(func() [2][]bundlePerm {
	var out [2][]bundlePerm
	for p, k := range pairKinds {
		for ta := 0; ta <= Tiers; ta++ {
			for tb := 0; tb <= Tiers; tb++ {
				if ta == 0 && tb == 0 {
					continue
				}
				vis := partVisibility(k[0], 0, ta)
				maps.Copy(vis, partVisibility(k[1], 1, tb))
				out[p] = append(out[p], bundlePerm{cond: tierCond(0, ta) + " && " + tierCond(1, tb), ta: ta, tb: tb, visibility: vis})
			}
		}
	}
	return out
})

// Permutations implements block.Permutable.
func (b Bundle) Permutations() []customblock.Permutation {
	p := b.pair()
	var out []customblock.Permutation
	for _, perm := range bundlePerms()[p] {
		out = append(out, customblock.Permutation{Condition: perm.cond, Properties: bundleLook(p, max(perm.ta, 1), max(perm.tb, 1))})
	}
	return out
}

// ClientExtras implements clientdef.ExtraProperties: every bone hidden in the
// base, the bones of each permutation by its condition.
func (b Bundle) ClientExtras() (clientdef.Extras, map[string]clientdef.Extras) {
	p := b.pair()
	base := clientdef.Extras{BoneVisibility: map[string]string{}}
	for _, k := range pairKinds[p] {
		for _, bone := range kindBones(k) {
			base.BoneVisibility[bone] = "false"
		}
	}
	perms := map[string]clientdef.Extras{}
	for _, perm := range bundlePerms()[p] {
		perms[perm.cond] = clientdef.Extras{BoneVisibility: perm.visibility}
	}
	return base, perms
}

// drawLayers puts the look of the bundle at pos on layer 1, as secondLayer,
// unless it is there.
func drawLayers(tx *world.Tx, pos cube.Pos, b Bundle) {
	want := b.secondLayer()
	cur := tx.SecondLayer(pos)
	if want == nil {
		if _, isBundle := cur.(Bundle); isBundle {
			tx.SetSecondLayer(pos, nil)
		}
		return
	}
	if cur != want {
		tx.SetSecondLayer(pos, want)
	}
}
