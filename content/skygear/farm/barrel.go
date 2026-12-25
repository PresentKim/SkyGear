package farm

import (
	"fmt"
	"time"

	"github.com/df-mc/dragonfly/server/block"
	"github.com/df-mc/dragonfly/server/block/cube"
	"github.com/df-mc/dragonfly/server/block/customblock"
	"github.com/df-mc/dragonfly/server/item"
	"github.com/df-mc/dragonfly/server/item/category"
	"github.com/df-mc/dragonfly/server/player"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/df-mc/dragonfly/server/world/particle"
	"github.com/df-mc/dragonfly/server/world/sound"
	"github.com/presentkim/skygear/common/clientdef"
	"github.com/presentkim/skygear/common/fluidnet"
	"github.com/presentkim/skygear/common/i18n"
	"github.com/presentkim/skygear/common/itemio"
	"github.com/presentkim/skygear/common/waila"
	"github.com/presentkim/skygear/content/skygear/achievement"
	"github.com/presentkim/skygear/content/skygear/blockmodel"
	"github.com/presentkim/skygear/content/skygear/core"
	"github.com/presentkim/skygear/content/skygear/machine"
	"github.com/presentkim/skygear/content/skygear/naming"
	"github.com/presentkim/skygear/content/skygear/sgitem"
)

// Barrels: an oak barrel takes 32 plant items like the composter and turns
// them into water after barrelWaterDelay, which a bucket takes. Contents are
// saved in State.Barrels.

func init() {
	for _, w := range BarrelWoods {
		world.RegisterBlock(Barrel{Wood: w})
		world.RegisterItem(Barrel{Wood: w})
		// Every stage is a block state of its own.
		for stage := 1; stage <= barrelLastStage; stage++ {
			world.RegisterBlock(Barrel{Wood: w, Stage: stage})
		}
	}
}

var _ fluidnet.Holder = Barrel{}
var _ itemio.Extractor = Barrel{}

const (
	// barrelFillStages are the stages of filling; the next stage is water.
	BarrelFillStages = 6
	// barrelWater is the stage of a barrel full of water (lava), barrelWitch
	// of one full of witch water (witchwater.go).
	BarrelWater = 7
	BarrelWitch = 8
	// BarrelLiquidLevels are the heights water (lava) shows at. The full one
	// is BarrelWater, the lower ones are the stages after BarrelWitch: the
	// stages of older saves keep their meaning. A block state has at most 16
	// values, so there is no room for more.
	BarrelLiquidLevels = 8
	barrelLastStage    = BarrelWitch + BarrelLiquidLevels - 1
	// barrelWaterDelay is how long (instance time) a full barrel needs to
	// make water; the part of it that was water already takes none. Draft.
	barrelWaterDelay = time.Minute
	// barrelClayBuffer is how many clay blocks a barrel of water holds for
	// a hopper or conduit to take.
	BarrelClayBuffer = 16
	// ClayWaterMB is the water one dust soaks up to make a clay block: a
	// barrel of water makes 8.
	ClayWaterMB = 125
)

// barrelStageState is the one block state of a barrel: its stage 0 to
// barrelLastStage.
const barrelStageState = "skygear:barrel_stage"

// BarrelWoods are the materials of the barrel family, in registration order:
// the oak barrel makes water from plants, the stone barrel lava from
// cobblestone (stoneWood).
var BarrelWoods = []string{"oak", StoneWood}

// The stone barrel melts blocks into lava like Ex Deorum's crucible: each
// block adds stoneMeltMB of solids, and every stoneMeltStep the heat source
// under it melts its heatValue in mB of them into lava.
const (
	StoneWood      = "stone"
	StoneMeltMB    = 250
	StoneSolidsMax = 1000
	StoneLavaMax   = 4000
	// stoneMeltStep is Ex Deorum's crucible step: 10 ticks.
	stoneMeltStep = 500 * time.Millisecond
	// legacyStoneCount is the cobblestone that made a bucket of lava in the
	// stone barrel of older saves (stoneRecord).
	LegacyStoneCount = 8
)

// StoneMelts are the blocks a stone barrel melts.
var StoneMelts = []world.Item{block.Cobblestone{}, block.Stone{}, block.Gravel{}, block.Netherrack{}}

// heatValue is the heat of the block under a stone barrel: the mB of solids
// it melts every stoneMeltStep (0: no heat source). The values are Ex
// Deorum's crucible heat sources.
func heatValue(b world.Block) int {
	switch b := b.(type) {
	case block.Torch:
		if b.Type == block.SoulFire() {
			return 2
		}
		return 1
	case block.Lantern:
		if b.Type == block.SoulFire() {
			return 2
		}
		return 1
	case block.Campfire:
		if !b.Extinguished {
			return 2
		}
	case block.Lava:
		return 3
	case block.Fire:
		return 5
	}
	return 0
}

// BarrelCapacity is how many plant items an oak barrel takes.
func BarrelCapacity(string) int { return MatterCapacity }

// barrelAccepts reports whether a barrel of wood takes st: plant matter, or
// a block to melt in a stone barrel.
func barrelAccepts(wood string, st item.Stack) bool {
	if wood == StoneWood {
		if st.Empty() || !core.Plain(st) {
			return false
		}
		for _, m := range StoneMelts {
			if naming.ItemKey(st.Item()) == naming.ItemKey(m) {
				return true
			}
		}
		return false
	}
	return PlantMatter(st)
}

var barrelHashes = func() map[string]uint64 {
	m := map[string]uint64{}
	for _, w := range BarrelWoods {
		m[w] = block.NextHash()
	}
	return m
}()

// Barrel is a wooden barrel block; Stage is what it shows (0 empty, 1 to 6
// filling, 7 full of water, 8 witch water, 9 to 15 less water).
type Barrel struct {
	Wood  string
	Stage int
}

// BarrelRecord is what a barrel holds.
type BarrelRecord struct {
	// Count is the plant items in the barrel.
	Count int `json:"count,omitempty"`
	// Water is set once the contents turned into water.
	Water bool `json:"water,omitempty"`
	// Soaked is the mB of the water that dust soaked up (WaterMB is what is
	// left).
	Soaked int `json:"soaked,omitempty"`
	// Refill is how much of Count was water before plants were put into a
	// barrel that was not full of it (refillBarrel).
	Refill int `json:"refill,omitempty"`
	// Clay is the clay blocks dust made in the water that nobody has taken
	// yet (dust put in by a hopper or conduit).
	Clay int `json:"clay,omitempty"`
	// ReadyAt is the instance time the contents turn into water (a full
	// barrel only).
	ReadyAt time.Duration `json:"ready_at,omitempty"`
	// Solids are the mB of blocks a stone barrel has yet to melt and LavaMB
	// the lava it holds; MeltAt is the instance time the melting was counted
	// to and Made the lava (water) made since the last bucket's worth was counted
	// (barrel_lava, barrel_water).
	Solids int           `json:"solids,omitempty"`
	LavaMB int           `json:"lava_mb,omitempty"`
	MeltAt time.Duration `json:"melt_at,omitempty"`
	Made   int           `json:"made,omitempty"`
	// Lava, Heat and HeatAt are a stone barrel of older saves (a bucket of
	// lava; the heat of its cobblestone); stoneRecord turns them into the
	// fields above.
	Lava   bool          `json:"lava,omitempty"`
	Heat   time.Duration `json:"heat,omitempty"`
	HeatAt time.Duration `json:"heat_at,omitempty"`
	// Witch is set once the water of an oak barrel on mycelium turned into
	// witch water; WitchAt is the instance time it turns (0: not on mycelium).
	Witch   bool          `json:"witch,omitempty"`
	WitchAt time.Duration `json:"witch_at,omitempty"`
}

// WaterMB is the mB of water an oak barrel holds.
func (r *BarrelRecord) WaterMB() int {
	if r == nil || !r.Water {
		return 0
	}
	return machine.BucketMB - r.Soaked
}

// barrelLiquidStage is the stage of a barrel holding mb of the limit of its
// liquid: any liquid shows at the lowest level or above.
func barrelLiquidStage(mb, limit int) int {
	level := (mb*BarrelLiquidLevels + limit - 1) / limit
	if level >= BarrelLiquidLevels {
		return BarrelWater
	}
	return BarrelWitch + level
}

// BarrelStageOf is the stage a record of a barrel of wood shows: a stone
// barrel shows its lava, or its solids as the fill stages.
func BarrelStageOf(wood string, r *BarrelRecord) int {
	switch {
	case r == nil:
		return 0
	case wood == StoneWood && r.LavaMB > 0:
		return barrelLiquidStage(r.LavaMB, StoneLavaMax)
	case wood == StoneWood:
		return (r.Solids*BarrelFillStages + StoneSolidsMax - 1) / StoneSolidsMax
	case r.Witch:
		return BarrelWitch
	case r.Water:
		return barrelLiquidStage(r.WaterMB(), machine.BucketMB)
	}
	return r.Count * BarrelFillStages / BarrelCapacity(wood)
}

// stoneRecord turns the fields of a stone barrel of an older save into the
// solids and lava it holds.
func stoneRecord(r *BarrelRecord) {
	if r == nil {
		return
	}
	if r.Lava {
		// Its cobblestone had turned into the lava.
		r.LavaMB, r.Lava, r.Count = min(r.LavaMB+machine.BucketMB, StoneLavaMax), false, 0
	}
	if r.Count > 0 {
		r.Solids, r.Count = min(r.Solids+r.Count*machine.BucketMB/LegacyStoneCount, StoneSolidsMax), 0
	}
	r.Heat, r.HeatAt = 0, 0
}

func (b Barrel) EncodeItem() (string, int16) { return "skygear:barrel_" + b.Wood, 0 }

func (b Barrel) EncodeBlock() (string, map[string]any) {
	return "skygear:barrel_" + b.Wood, map[string]any{barrelStageState: fmt.Sprint(b.Stage)}
}

func (b Barrel) Hash() (uint64, uint64) { return barrelHashes[b.Wood], uint64(b.Stage) }

func (Barrel) Model() world.BlockModel { return tubModel{} }

func (b Barrel) Name() string { return woodNames[b.Wood] + i18n.T(i18n.Default, "name.Barrel.suffix") }

func (Barrel) Category() category.Category {
	return category.Construction()
}

var woodNames = map[string]string{"oak": i18n.T(i18n.Default, "barrel.oak.name"), StoneWood: i18n.T(i18n.Default, "barrel.stone.name")}

// barrelMaterials are the textures of a barrel: the wood ("*") and what
// fills it ("content": compost, or water at the last stage; cobblestone and
// lava in a stone barrel).
func barrelMaterials(wood string, stage int) map[string]customblock.Material {
	m := map[string]customblock.Material{"*": blockmodel.AlphaMaterial("skygear_barrel_" + wood)}
	liquid, filling := "water", "compost"
	if wood == StoneWood {
		liquid, filling = "lava", "cobble"
	}
	switch {
	case stage == BarrelWitch:
		m["content"] = blockmodel.AlphaMaterial("skygear_barrel_witch_water")
	case stage == BarrelWater || stage > BarrelWitch:
		m["content"] = blockmodel.AlphaMaterial("skygear_barrel_" + liquid)
	case stage > 0:
		m["content"] = blockmodel.AlphaMaterial("skygear_barrel_" + filling)
	}
	return m
}

// ClientExtras implements clientdef.ExtraProperties: the barrel is hollow.
func (Barrel) ClientExtras() (clientdef.Extras, map[string]clientdef.Extras) {
	return clientdef.Extras{CollisionBoxes: tubBoxes}, nil
}

func (b Barrel) Properties() customblock.Properties {
	return customblock.Properties{Geometry: "geometry.skygear_barrel_0", Textures: barrelMaterials(b.Wood, 0)}
}

// States implements block.Permutable.
func (Barrel) States() map[string][]any {
	var values []any
	for i := 0; i <= barrelLastStage; i++ {
		values = append(values, fmt.Sprint(i))
	}
	return map[string][]any{barrelStageState: values}
}

// Permutations implements block.Permutable: one geometry per stage.
func (b Barrel) Permutations() []customblock.Permutation {
	var out []customblock.Permutation
	for stage := 1; stage <= barrelLastStage; stage++ {
		geometry := fmt.Sprintf("geometry.skygear_barrel_%d", min(stage, BarrelWater))
		if stage > BarrelWitch {
			geometry = fmt.Sprintf("geometry.skygear_barrel_liquid_%d", stage-BarrelWitch)
		}
		out = append(out, customblock.Permutation{
			Condition: fmt.Sprintf("q.block_state('%s') == '%d'", barrelStageState, stage),
			Properties: customblock.Properties{
				Geometry: geometry,
				Textures: barrelMaterials(b.Wood, stage),
			},
		})
	}
	return out
}

func (b Barrel) BreakInfo() block.BreakInfo {
	return block.BreakInfo{
		Hardness: 2, BlastResistance: 2,
		Harvestable: func(item.Tool) bool { return true },
		Effective:   blockmodel.WoodEffective(b.Wood != StoneWood),
		Drops: func(item.Tool, []item.Enchantment) []item.Stack {
			return []item.Stack{item.NewStack(Barrel{Wood: b.Wood}, 1)}
		},
	}
}

// Activate puts a plant item (cobblestone in a stone barrel) in or takes the
// water (lava) out with a bucket.
func (b Barrel) Activate(pos cube.Pos, _ cube.Face, tx *world.Tx, u item.User, ctx *item.UseContext) bool {
	p, ok := u.(*player.Player)
	if !ok || p.Sneaking() {
		return false
	}
	s, ok := core.Of(tx)
	if !ok {
		return false
	}
	held, _ := p.HeldItems()
	return UseBarrel(s, p, tx, pos, b, held, ctx)
}

// BarrelAt is the record of the barrel at pos (nil when it holds nothing).
func BarrelAt(s *core.Session, pos cube.Pos) *BarrelRecord {
	return StateOf(s).Barrels[CropKey(pos)]
}

// showBarrel sets the barrel block to the stage of its record.
func showBarrel(s *core.Session, tx *world.Tx, pos cube.Pos, b Barrel) {
	if stage := BarrelStageOf(b.Wood, BarrelAt(s, pos)); stage != b.Stage {
		b.Stage = stage
		tx.SetBlock(pos, b, nil)
	}
}

// UseBarrel handles a player using the barrel at pos. It returns true if
// the click was used.
func UseBarrel(s *core.Session, p *player.Player, tx *world.Tx, pos cube.Pos, b Barrel, held item.Stack, ctx *item.UseContext) bool {
	key := CropKey(pos)
	rec := StateOf(s).Barrels[key]
	capacity := BarrelCapacity(b.Wood)
	stone := b.Wood == StoneWood
	if stone {
		stoneRecord(rec)
	}
	if out, bucket, ok := barrelMix(rec, held); ok {
		if !bucket.Empty() && held.Count() == 1 {
			_, left := p.HeldItems()
			p.SetHeldItems(bucket, left)
		} else {
			ctx.SubtractFromCount(1)
			if !bucket.Empty() {
				s.GiveItem(p, tx, pos.Side(cube.FaceUp).Vec3Middle(), bucket)
			}
		}
		mixBarrel(s, tx, pos, b, out)
		s.MarkDirty()
		return true
	}
	if stone {
		return useStoneBarrel(s, p, tx, pos, b, held, ctx)
	}
	poured, empty, liq, pourOK := pourBucket(b.Wood, held)
	switch {
	case rec != nil && rec.Witch:
		if bk, ok := held.Item().(item.Bucket); ok && bk.Empty() {
			filled := item.NewStack(sgitem.WitchWaterBucket{}, 1)
			if held.Count() == 1 {
				_, left := p.HeldItems()
				p.SetHeldItems(filled, left)
			} else {
				ctx.SubtractFromCount(1)
				s.GiveItem(p, tx, pos.Side(cube.FaceUp).Vec3Middle(), filled)
			}
			drainBarrel(s, pos, rec)
			showBarrel(s, tx, pos, b)
			tx.PlaySound(pos.Vec3Centre(), sound.BucketFill{Liquid: block.Water{}})
			s.MarkDirty()
		}
		return true
	case rec != nil && rec.Water && (rec.Soaked == 0 || !barrelAccepts(b.Wood, held)):
		if _, ok := held.Item().(sgitem.Dust); ok {
			// Dust soaks into the water and makes a clay block.
			ctx.SubtractFromCount(1)
			s.GiveItem(p, tx, pos.Side(cube.FaceUp).Vec3Middle(), item.NewStack(block.Clay{}, 1))
			soakWater(s, tx, pos, b, rec, 1)
			return true
		}
		if rec.Soaked > 0 {
			if pourOK && poured.Water {
				// A bucket of water fills the barrel up again.
				_, left := p.HeldItems()
				p.SetHeldItems(empty, left)
				rec.Soaked = 0
				showBarrel(s, tx, pos, b)
				tx.PlaySound(pos.Vec3Centre(), sound.BucketEmpty{Liquid: liq})
				s.MarkDirty()
				return true
			}
			p.SendTip(fmt.Sprintf(i18n.T(i18n.Of(p), "barrel.low.water"), rec.WaterMB()))
			return true
		}
		if filled, fill, ok := emptyBucketFill(held, false); ok {
			if held.Count() == 1 {
				// A single bucket turns into the full one in the hand.
				_, left := p.HeldItems()
				p.SetHeldItems(filled, left)
			} else {
				ctx.SubtractFromCount(1)
				s.GiveItem(p, tx, pos.Side(cube.FaceUp).Vec3Middle(), filled)
			}
			drainBarrel(s, pos, rec)
			showBarrel(s, tx, pos, b)
			tx.PlaySound(pos.Vec3Centre(), sound.BucketFill{Liquid: fill})
			s.MarkDirty()
			return true
		}
		p.SendTip(i18n.T(i18n.Of(p), "barrel.full.water"))
		return true
	case pourOK && (rec == nil || rec.Count == 0):
		_, left := p.HeldItems()
		p.SetHeldItems(empty, left)
		if StateOf(s).Barrels == nil {
			StateOf(s).Barrels = map[string]*BarrelRecord{}
		}
		if rec != nil {
			poured.Clay = rec.Clay
		}
		StateOf(s).Barrels[key] = &poured
		showBarrel(s, tx, pos, b)
		tx.PlaySound(pos.Vec3Centre(), sound.BucketEmpty{Liquid: liq})
		s.MarkDirty()
		return true
	case rec != nil && !rec.Water && rec.Count >= capacity:
		p.SendTip(i18n.T(i18n.Of(p), "barrel.busy"))
		return true
	case barrelAccepts(b.Wood, held):
		if fillBarrel(s, tx, pos, b, held, 1) == 0 {
			return false
		}
		ctx.SubtractFromCount(1)
		if BarrelAt(s, pos).Count >= capacity {
			p.SendTip(i18n.T(i18n.Of(p), "barrel.full.plants"))
		}
		return true
	}
	return false
}

// useStoneBarrel handles a player using a stone barrel: an empty bucket takes
// a bucket's worth of its lava, a lava bucket pours one in, and a block it
// melts goes in. A click on a barrel that cannot take or give it is used up
// all the same, so the block in the hand is not placed.
func useStoneBarrel(s *core.Session, p *player.Player, tx *world.Tx, pos cube.Pos, b Barrel, held item.Stack, ctx *item.UseContext) bool {
	key := CropKey(pos)
	rec := StateOf(s).Barrels[key]
	if filled, fill, ok := emptyBucketFill(held, true); ok {
		if rec == nil || rec.LavaMB < machine.BucketMB {
			return true
		}
		if held.Count() == 1 {
			_, left := p.HeldItems()
			p.SetHeldItems(filled, left)
		} else {
			ctx.SubtractFromCount(1)
			s.GiveItem(p, tx, pos.Side(cube.FaceUp).Vec3Middle(), filled)
		}
		rec.LavaMB -= machine.BucketMB
		forgetEmptyStone(s, pos, rec)
		showBarrel(s, tx, pos, b)
		tx.PlaySound(pos.Vec3Centre(), sound.BucketFill{Liquid: fill})
		s.MarkDirty()
		return true
	}
	if wb, ok := held.Item().(sgitem.WoodenBucket); ok && !wb.Water {
		if rec != nil && rec.LavaMB > 0 {
			p.SendTip(i18n.T(i18n.Of(p), "barrel.woodenNoLava"))
		}
		return true
	}
	if bk, ok := held.Item().(item.Bucket); ok && machine.FluidOfBucket(bk) == fluidnet.Lava {
		if rec != nil && rec.LavaMB+machine.BucketMB > StoneLavaMax {
			return true
		}
		_, left := p.HeldItems()
		p.SetHeldItems(item.NewStack(item.Bucket{}, 1), left)
		rec = stoneBarrel(s, pos)
		rec.LavaMB += machine.BucketMB
		showBarrel(s, tx, pos, b)
		tx.PlaySound(pos.Vec3Centre(), sound.BucketEmpty{Liquid: block.Lava{}})
		s.MarkDirty()
		return true
	}
	if barrelAccepts(b.Wood, held) {
		if fillBarrel(s, tx, pos, b, held, 1) > 0 {
			ctx.SubtractFromCount(1)
		}
		return true
	}
	return false
}

// stoneBarrel is the record of the stone barrel at pos, made when it has none.
func stoneBarrel(s *core.Session, pos cube.Pos) *BarrelRecord {
	rec := StateOf(s).Barrels[CropKey(pos)]
	if rec == nil {
		rec = &BarrelRecord{}
		if StateOf(s).Barrels == nil {
			StateOf(s).Barrels = map[string]*BarrelRecord{}
		}
		StateOf(s).Barrels[CropKey(pos)] = rec
	}
	stoneRecord(rec)
	return rec
}

// forgetEmptyStone forgets the record of a stone barrel that holds nothing.
func forgetEmptyStone(s *core.Session, pos cube.Pos, rec *BarrelRecord) {
	if rec.LavaMB == 0 && rec.Solids == 0 {
		delete(StateOf(s).Barrels, CropKey(pos))
	}
}

// emptyBucketFill is what an empty bucket in the hand of a player becomes
// when it takes the water (lava) of a barrel, and the liquid sound; ok is
// false for anything else. A wooden bucket holds no lava.
func emptyBucketFill(held item.Stack, lava bool) (filled item.Stack, fill world.Liquid, ok bool) {
	switch b := held.Item().(type) {
	case item.Bucket:
		if !b.Empty() {
			return item.Stack{}, nil, false
		}
		if lava {
			return item.NewStack(item.Bucket{Content: item.LiquidBucketContent(block.Lava{Depth: 8, Still: true})}, 1), block.Lava{}, true
		}
		return item.NewStack(item.Bucket{Content: item.LiquidBucketContent(block.Water{Depth: 8, Still: true})}, 1), block.Water{}, true
	case sgitem.WoodenBucket:
		if b.Water || lava {
			return item.Stack{}, nil, false
		}
		return item.NewStack(sgitem.WoodenBucket{Water: true}, 1), block.Water{}, true
	}
	return item.Stack{}, nil, false
}

// pourBucket is what a full bucket in the hand pours into an empty barrel of
// wood, the bucket left and the liquid sound; ok is false when the bucket
// holds nothing that barrel takes. An oak barrel takes water and witch water;
// a stone barrel takes lava into what it holds (useStoneBarrel).
func pourBucket(wood string, held item.Stack) (rec BarrelRecord, empty item.Stack, liq world.Liquid, ok bool) {
	stone := wood == StoneWood
	switch b := held.Item().(type) {
	case item.Bucket:
		switch machine.FluidOfBucket(b) {
		case fluidnet.Water:
			if !stone {
				return BarrelRecord{Water: true}, item.NewStack(item.Bucket{}, 1), block.Water{}, true
			}
		}
	case sgitem.WoodenBucket:
		if b.Water && !stone {
			return BarrelRecord{Water: true}, item.NewStack(sgitem.WoodenBucket{}, 1), block.Water{}, true
		}
	case sgitem.WitchWaterBucket:
		if !stone {
			return BarrelRecord{Witch: true}, item.NewStack(item.Bucket{}, 1), block.Water{}, true
		}
	}
	return BarrelRecord{}, item.Stack{}, nil, false
}

// fillBarrel puts up to n plant items of st into the barrel at pos (whose
// block is b) and returns how many it took; a barrel that is full or full of
// water takes none, one with less water as many as it lacks. A barrel that
// just filled starts making water.
func fillBarrel(s *core.Session, tx *world.Tx, pos cube.Pos, b Barrel, st item.Stack, n int) int {
	rec := StateOf(s).Barrels[CropKey(pos)]
	if b.Wood == StoneWood {
		return fillStoneBarrel(s, tx, pos, b, st, n)
	}
	if _, dust := st.Item().(sgitem.Dust); dust {
		return soakDust(s, tx, pos, b, rec, n)
	}
	capacity := BarrelCapacity(b.Wood)
	if !barrelAccepts(b.Wood, st) {
		return 0
	}
	if rec != nil {
		switch {
		case rec.Witch, rec.Water && rec.Soaked == 0, !rec.Water && rec.Count >= capacity:
			return 0
		case rec.Water:
			refillBarrel(rec, capacity)
		}
	}
	if rec == nil {
		rec = &BarrelRecord{}
		if StateOf(s).Barrels == nil {
			StateOf(s).Barrels = map[string]*BarrelRecord{}
		}
		StateOf(s).Barrels[CropKey(pos)] = rec
	}
	n = min(n, capacity-rec.Count)
	before := BarrelStageOf(b.Wood, rec)
	rec.Count += n
	tx.AddParticle(pos.Vec3Centre().Add([3]float64{0, 0.4, 0}), particle.BoneMeal{})
	switch {
	case rec.Count >= capacity:
		now, _, _ := s.Clock.Now()
		rec.ReadyAt = now + barrelWaterDelay*time.Duration(capacity-rec.Refill)/time.Duration(capacity)
		tx.PlaySound(pos.Vec3Centre(), sound.ComposterReady{})
	case BarrelStageOf(b.Wood, rec) != before:
		tx.PlaySound(pos.Vec3Centre(), sound.ComposterFillLayer{})
	default:
		tx.PlaySound(pos.Vec3Centre(), sound.ComposterFill{})
	}
	showBarrel(s, tx, pos, b)
	s.MarkDirty()
	return n
}

// refillBarrel turns the water left in a barrel back into the plants it is
// worth, so that plants for the rest fill the barrel up again.
func refillBarrel(rec *BarrelRecord, capacity int) {
	rec.Count = rec.WaterMB() * capacity / machine.BucketMB
	rec.Refill = rec.Count
	rec.Water, rec.Soaked, rec.WitchAt = false, 0, 0
}

// fillStoneBarrel puts up to n blocks of st to melt into the stone barrel at
// pos, as many as its solids have room for, and returns how many it took.
func fillStoneBarrel(s *core.Session, tx *world.Tx, pos cube.Pos, b Barrel, st item.Stack, n int) int {
	if !barrelAccepts(b.Wood, st) {
		return 0
	}
	if rec := StateOf(s).Barrels[CropKey(pos)]; rec != nil {
		stoneRecord(rec)
		n = min(n, (StoneSolidsMax-rec.Solids)/StoneMeltMB)
	} else {
		n = min(n, StoneSolidsMax/StoneMeltMB)
	}
	if n <= 0 {
		return 0
	}
	rec := stoneBarrel(s, pos)
	if rec.Solids == 0 {
		// The melting is counted from now: solids that were not there did not melt.
		rec.MeltAt, _, _ = s.Clock.Now()
	}
	rec.Solids += n * StoneMeltMB
	tx.PlaySound(pos.Vec3Centre(), sound.ComposterFill{})
	showBarrel(s, tx, pos, b)
	s.MarkDirty()
	return n
}

// drainBarrel takes all of the liquid out of the oak barrel at pos. The clay
// in it stays.
func drainBarrel(s *core.Session, pos cube.Pos, rec *BarrelRecord) {
	*rec = BarrelRecord{Clay: rec.Clay}
	if rec.Clay == 0 {
		delete(StateOf(s).Barrels, CropKey(pos))
	}
}

// soakWater uses up the water n dust soak up in the barrel at pos, which
// holds at least that much.
func soakWater(s *core.Session, tx *world.Tx, pos cube.Pos, b Barrel, rec *BarrelRecord, n int) {
	rec.Soaked += n * ClayWaterMB
	if rec.WaterMB() <= 0 {
		drainBarrel(s, pos, rec)
	}
	showBarrel(s, tx, pos, b)
	tx.PlaySound(pos.Vec3Centre(), sound.BucketEmpty{Liquid: block.Water{}})
	s.MarkDirty()
}

// soakDust soaks up to n dust in the water of the barrel at pos: each makes a
// clay block, kept in the barrel until something takes it, and uses up
// ClayWaterMB. It returns how many dust it took (none when the barrel holds
// no water or its clay is full).
func soakDust(s *core.Session, tx *world.Tx, pos cube.Pos, b Barrel, rec *BarrelRecord, n int) int {
	n = min(n, rec.WaterMB()/ClayWaterMB)
	if n <= 0 {
		return 0
	}
	n = min(n, BarrelClayBuffer-rec.Clay)
	if n <= 0 {
		return 0
	}
	rec.Clay += n
	soakWater(s, tx, pos, b, rec, n)
	return n
}

// PeekItems implements itemio.Extractor: the clay blocks dust made, through
// any face.
func (b Barrel) PeekItems(tx *world.Tx, pos cube.Pos, _ cube.Face, want func(item.Stack) bool) item.Stack {
	s := core.At(tx)
	if s == nil {
		return item.Stack{}
	}
	rec := BarrelAt(s, pos)
	if rec == nil || rec.Clay == 0 {
		return item.Stack{}
	}
	clay := item.NewStack(block.Clay{}, rec.Clay)
	if want != nil && !want(clay) {
		return item.Stack{}
	}
	return clay
}

// ExtractItems implements itemio.Extractor.
func (b Barrel) ExtractItems(tx *world.Tx, pos cube.Pos, _ cube.Face, st item.Stack, n int) item.Stack {
	s := core.At(tx)
	if s == nil || n < 1 || !st.Comparable(item.NewStack(block.Clay{}, 1)) {
		return item.Stack{}
	}
	rec := BarrelAt(s, pos)
	if rec == nil || rec.Clay == 0 {
		return item.Stack{}
	}
	n = min(n, rec.Clay)
	rec.Clay -= n
	if rec.Clay == 0 && rec.Count == 0 && !rec.Water && !rec.Witch {
		delete(StateOf(s).Barrels, CropKey(pos))
	}
	s.MarkDirty()
	return item.NewStack(block.Clay{}, n)
}

// InsertItems implements itemio.Inserter: any face takes plant items (cobblestone
// in a stone barrel) and, in a barrel of water, dust.
func (b Barrel) InsertItems(tx *world.Tx, pos cube.Pos, _ cube.Face, st item.Stack) int {
	if s := core.At(tx); s != nil {
		return fillBarrel(s, tx, pos, b, st, st.Count())
	}
	return 0
}

// TickBarrels turns the contents of the full barrels whose time is up into
// water, and forgets barrels that are gone.
func TickBarrels(s *core.Session, tx *world.Tx) {
	if len(StateOf(s).Barrels) == 0 {
		return
	}
	now, _, _ := s.Clock.Now()
	changed := false
	for key, rec := range StateOf(s).Barrels {
		pos, ok := keyPos(key)
		if !ok {
			delete(StateOf(s).Barrels, key)
			changed = true
			continue
		}
		b, ok := tx.Block(pos).(Barrel)
		if !ok {
			delete(StateOf(s).Barrels, key)
			changed = true
			continue
		}
		if stage := BarrelStageOf(b.Wood, rec); stage != b.Stage {
			// A barrel of an older save shows any liquid as full.
			showBarrel(s, tx, pos, b)
			b.Stage = stage
		}
		if b.Wood == StoneWood {
			if meltBarrel(s, tx, pos, b, rec, now) {
				changed = true
			}
			continue
		}
		if !rec.Water && !rec.Witch && rec.Count >= MatterCapacity && now >= rec.ReadyAt {
			// A bucket's worth made counts as a water made, in as many parts
			// as it took.
			rec.Made += (MatterCapacity - rec.Refill) * machine.BucketMB / MatterCapacity
			for ; rec.Made >= machine.BucketMB; rec.Made -= machine.BucketMB {
				achievement.CountAll(tx, "barrel_water", 1)
			}
			rec.Water, rec.Refill = true, 0
			showBarrel(s, tx, pos, b)
			tx.PlaySound(pos.Vec3Centre(), sound.BucketFill{Liquid: block.Water{}})
			changed = true
		}
		if tickWitchWater(s, tx, pos, b, rec, now) {
			changed = true
		}
	}
	if changed {
		s.MarkDirty()
	}
}

// meltBarrel melts the solids of a stone barrel for the melting steps since
// they were last counted: each step the heat value of the block under it in
// mB, as long as there are solids and the lava has room. Every bucket's worth
// made counts as a lava made (barrel_lava). It reports whether the barrel
// changed.
func meltBarrel(s *core.Session, tx *world.Tx, pos cube.Pos, b Barrel, rec *BarrelRecord, now time.Duration) bool {
	changed := rec.Lava || rec.Count > 0
	stoneRecord(rec)
	if rec.Solids == 0 || now < rec.MeltAt {
		rec.MeltAt = now
		if changed {
			showBarrel(s, tx, pos, b)
		}
		return changed
	}
	steps := int((now - rec.MeltAt) / stoneMeltStep)
	if steps == 0 {
		return changed
	}
	rec.MeltAt += time.Duration(steps) * stoneMeltStep
	n := min(steps*heatValue(tx.Block(pos.Side(cube.FaceDown))), rec.Solids, StoneLavaMax-rec.LavaMB)
	if n <= 0 {
		return changed
	}
	first := rec.LavaMB == 0
	rec.Solids -= n
	rec.LavaMB += n
	rec.Made += n
	for ; rec.Made >= machine.BucketMB; rec.Made -= machine.BucketMB {
		achievement.CountAll(tx, "barrel_lava", 1)
	}
	showBarrel(s, tx, pos, b)
	if first {
		tx.PlaySound(pos.Vec3Centre(), sound.BucketFill{Liquid: block.Lava{}})
	}
	return true
}

// BreakBarrel forgets what a broken barrel held; the clay it had made drops.
func BreakBarrel(s *core.Session, pos cube.Pos, drops *[]item.Stack) {
	if rec := BarrelAt(s, pos); rec != nil && rec.Clay > 0 {
		*drops = append(*drops, item.NewStack(block.Clay{}, rec.Clay))
	}
	delete(StateOf(s).Barrels, CropKey(pos))
}

// BarrelLiquid is the panel line of the liquid a barrel holds (water, witch
// water, lava), nil when it holds none.
func BarrelLiquid(s *core.Session, lang string, pos cube.Pos) *waila.ItemLine {
	rec := BarrelAt(s, pos)
	bucket := fmt.Sprintf(i18n.T(lang, "barrel.lines.mb"), machine.BucketMB)
	switch {
	case rec == nil:
		return nil
	case rec.Witch:
		return sgitem.LiquidLine(lang, sgitem.LiquidWitchWater, bucket)
	case rec.Water:
		return sgitem.LiquidLine(lang, sgitem.LiquidWater, fmt.Sprintf(i18n.T(lang, "barrel.lines.mb"), rec.WaterMB()))
	case rec.LavaMB > 0:
		return sgitem.LiquidLine(lang, sgitem.LiquidLava, fmt.Sprintf(i18n.T(lang, "barrel.lines.tank"), rec.LavaMB, StoneLavaMax))
	}
	return nil
}

// BarrelLines are the lines of a barrel's WAILA panel; its liquid shows on
// the icon line (barrelLiquid).
func BarrelLines(s *core.Session, lang string, tx *world.Tx, pos cube.Pos) []string {
	if b, ok := tx.Block(pos).(Barrel); ok && b.Wood == StoneWood {
		return StoneBarrelLines(s, lang, tx, pos)
	}
	rec := BarrelAt(s, pos)
	var clay []string
	if rec != nil && rec.Clay > 0 {
		clay = []string{fmt.Sprintf(i18n.T(lang, "barrel.lines.clay"), rec.Clay)}
	}
	switch {
	case rec != nil && rec.Witch:
		return clay
	case rec != nil && rec.Water && rec.WitchAt > 0:
		now, _, _ := s.Clock.Now()
		left := max(rec.WitchAt-now, 0).Round(time.Second)
		return append([]string{fmt.Sprintf(i18n.T(lang, "barrel.lines.toWitch"), int(left.Minutes()), int(left.Seconds())%60)}, clay...)
	case rec != nil && (rec.Water || (rec.Count == 0 && rec.Clay > 0)):
		return clay
	case rec == nil || rec.Count == 0:
		return []string{i18n.T(lang, "barrel.lines.empty")}
	case rec.Count >= MatterCapacity:
		now, _, _ := s.Clock.Now()
		left := max(rec.ReadyAt-now, 0).Round(time.Second)
		return append([]string{fmt.Sprintf(i18n.T(lang, "barrel.lines.water"), int(left.Minutes()), int(left.Seconds())%60)}, clay...)
	}
	return append([]string{fmt.Sprintf(i18n.T(lang, "barrel.lines.plants"), rec.Count, MatterCapacity)}, clay...)
}

// StoneBarrelLines are the lines of a stone barrel's WAILA panel (its lava
// shows on the icon line): the solids and how they melt.
func StoneBarrelLines(s *core.Session, lang string, tx *world.Tx, pos cube.Pos) []string {
	rec := BarrelAt(s, pos)
	switch {
	case rec == nil || (rec.Solids == 0 && rec.LavaMB == 0):
		return []string{i18n.T(lang, "barrel.stone.lines.empty")}
	case rec.Solids == 0:
		return nil
	}
	lines := []string{fmt.Sprintf(i18n.T(lang, "barrel.stone.lines.solids"), rec.Solids, StoneSolidsMax)}
	heat := heatValue(tx.Block(pos.Side(cube.FaceDown)))
	switch {
	case heat == 0:
		return append(lines, i18n.T(lang, "barrel.stone.lines.noHeat"))
	case rec.LavaMB >= StoneLavaMax:
		return append(lines, i18n.T(lang, "barrel.stone.lines.lavaFull"))
	}
	steps := (min(rec.Solids, StoneLavaMax-rec.LavaMB) + heat - 1) / heat
	left := (time.Duration(steps) * stoneMeltStep).Round(time.Second)
	return append(lines, fmt.Sprintf(i18n.T(lang, "barrel.stone.lines.melting"), int(left.Minutes()), int(left.Seconds())%60, heat))
}

// FluidRoles implements fluidnet.Holder: a barrel of water gives all of
// its water to a fluid conduit, a stone barrel any part of its lava; it takes
// none.
func (Barrel) FluidRoles() (source, sink bool) { return true, false }

// FillFluid implements fluidnet.Holder.
func (Barrel) FillFluid(fluidnet.World, cube.Pos, fluidnet.Kind, int, bool) int { return 0 }

// DrainFluid implements fluidnet.Holder: the water of a barrel all at
// once, and only when max allows it; the lava of a stone barrel up
// to max.
func (b Barrel) DrainFluid(w fluidnet.World, pos cube.Pos, max int, simulate bool) (fluidnet.Kind, int) {
	tx, ok := w.(*world.Tx)
	if !ok || max <= 0 {
		return fluidnet.None, 0
	}
	s, ok := core.Of(tx)
	if !ok {
		return fluidnet.None, 0
	}
	rec := StateOf(s).Barrels[CropKey(pos)]
	if b.Wood == StoneWood {
		stoneRecord(rec)
		if rec == nil || rec.LavaMB == 0 {
			return fluidnet.None, 0
		}
		n := min(max, rec.LavaMB)
		if !simulate {
			rec.LavaMB -= n
			forgetEmptyStone(s, pos, rec)
			showBarrel(s, tx, pos, b)
			s.MarkDirty()
		}
		return fluidnet.Lava, n
	}
	n := rec.WaterMB()
	if n == 0 || max < n {
		return fluidnet.None, 0
	}
	if !simulate {
		drainBarrel(s, pos, rec)
		showBarrel(s, tx, pos, b)
		s.MarkDirty()
	}
	return fluidnet.Water, n
}
