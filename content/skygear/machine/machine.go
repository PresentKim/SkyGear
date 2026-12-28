package machine

import (
	"fmt"
	"reflect"
	"strings"
	"sync"
	"time"

	"github.com/df-mc/dragonfly/server/block"
	"github.com/df-mc/dragonfly/server/block/cube"
	"github.com/df-mc/dragonfly/server/block/model"
	"github.com/df-mc/dragonfly/server/item"
	"github.com/df-mc/dragonfly/server/item/category"
	"github.com/df-mc/dragonfly/server/item/inventory"
	"github.com/df-mc/dragonfly/server/player"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/df-mc/dragonfly/server/world/particle"
	"github.com/df-mc/dragonfly/server/world/sound"
	"github.com/go-gl/mathgl/mgl64"
	"github.com/presentkim/skygear/common/chestui"
	"github.com/presentkim/skygear/common/fluidnet"
	"github.com/presentkim/skygear/common/i18n"
	"github.com/presentkim/skygear/common/slotdeco"
	"github.com/presentkim/skygear/content/skygear/achievement"
	"github.com/presentkim/skygear/content/skygear/advancement"
	"github.com/presentkim/skygear/content/skygear/blockmodel"
	"github.com/presentkim/skygear/content/skygear/climate"
	"github.com/presentkim/skygear/content/skygear/core"
	"github.com/presentkim/skygear/content/skygear/island"
	"github.com/presentkim/skygear/content/skygear/machinerecipe"
	"github.com/presentkim/skygear/content/skygear/naming"
	"github.com/presentkim/skygear/content/skygear/network"
	"github.com/presentkim/skygear/content/skygear/progress"
	"github.com/presentkim/skygear/content/skygear/sgitem"
	"github.com/presentkim/skygear/content/skygear/sievetable"
	"github.com/presentkim/skygear/content/skygear/wintext"
	"github.com/presentkim/skygear/platform/account"
)

func init() {
	for i := range ProgressSteps {
		world.RegisterItem(ProgressArrow{Step: i})
		world.RegisterItem(CycleGauge{Step: i})
		world.RegisterItem(EnergyGauge{Step: i})
		world.RegisterItem(FuelGauge{Step: i})
	}
	for i := CollectOff; i < CollectSteps; i++ {
		world.RegisterItem(CollectGauge{Step: i})
	}
	world.RegisterItem(Info{})
	for _, k := range Order {
		Kinds[k].Hash = block.NextHash()
		world.RegisterBlock(Machine{Kind: k})
		world.RegisterItem(Machine{Kind: k})
	}
	for _, k := range Order {
		for t := 0; t <= MaxTier; t++ {
			for _, on := range []bool{false, true} {
				if (t == 0 && !on) || (t > 0 && !TierLook(k)) || (on && !AnimatedKinds[k]) {
					continue
				}
				world.RegisterBlock(Machine{Kind: k, Active: on, Tier: t})
			}
		}
	}
	for _, look := range labLooks() {
		world.RegisterBlock(look)
	}
	for _, k := range []string{KindSieve, KindAutoSieve, KindMagicSieve} {
		for _, l := range SieveLooks() {
			world.RegisterBlock(Machine{Kind: k, MeshLook: l[0], Content: l[1], Fill: l[2]})
		}
	}
	for k, shapes := range NetShapes() {
		for _, s := range shapes[1:] {
			world.RegisterBlock(Machine{Kind: k, Shape: s})
		}
	}
}

// HourglassTicks is how long one fairy hourglass boosts a machine, and
// hourglassMaxTicks how much boost a machine holds.
const (
	HourglassTicks    = 10 * 60 * 20
	HourglassMaxTicks = 60 * 60 * 20
)

// hourglassable reports whether the hourglass speeds the machine: one that
// works on energy, like the snow (no generator or energy cell).
func (st *State) hourglassable() bool {
	return st.Def.Use > 0 && st.Def.Generates == 0 && !st.Def.Cell
}

// windHourglass adds an hourglass's time to the machine and reports whether
// it took it (not past hourglassMaxTicks).
func (st *State) WindHourglass() bool {
	if !st.hourglassable() || st.Boost+HourglassTicks > HourglassMaxTicks {
		return false
	}
	st.Boost += HourglassTicks
	return true
}

// hourglassReps is how many runs a machine that runs reps times a tick makes
// on top of them while an hourglass runs: as many again.
func (st *State) HourglassReps(reps int) int {
	if st.Boost <= 0 {
		return 0
	}
	return reps
}

// harvestRadius is how far the harvester reaches in x and z.
const harvestRadius = 4

// BlockedLines say why a machine that finished does not go on: its output has
// no room for the product.
func BlockedLines(lang string, st *State) []string {
	if len(st.Def.Output) > 0 && st.Progress >= st.CycleLen() {
		return []string{i18n.T(lang, "look.blocked")}
	}
	return nil
}

// CrafterMissing lists the ingredients an auto crafter lacks for its recipe
// ("화약 ×2, 막대기 ×1").
func CrafterMissing(lang string, st *State) string {
	var missing []string
	for _, req := range st.Recipe.Reqs {
		have := 0
		for _, slot := range st.Def.Input {
			if it, _ := st.Inv().Item(slot); machinerecipe.MatchReq(it, req) {
				have += it.Count()
			}
		}
		if have < req.Count {
			missing = append(missing, fmt.Sprintf("%s ×%d", machinerecipe.ReqName(lang, req), req.Count-have))
		}
	}
	return strings.Join(missing, ", ")
}

// Machine kinds.
const (
	KindCrusher = "crusher"
	KindSieve   = "sieve"
	// KindAutoSieve sifts on its own; KindSieve only by hand (sieve.go).
	KindAutoSieve = "auto_sieve"
	// KindMagicSieve is the auto sieve with an essence slot (magicsieve.go).
	KindMagicSieve = "magic_sieve"
	KindMiner      = "auto_miner"
	// KindHarvester harvests grown crops around it (harvester.go).
	KindHarvester = "harvester"
	// KindGenerator burns fuel into RE (generator.go).
	KindGenerator = "generator"
	// KindAlloy makes alloys of two ingredients (alloy.go); KindEnergyCell stores
	// energy (generator.go).
	KindAlloy = "alloy_smelter"
	// The fluid machines (fluidmachine.go).
	KindTank   = "fluid_tank"
	KindWasher = "ore_washer"
	// KindDrawerController, KindDrawerTrim and KindDrawerInterface make the
	// drawers one storage (storage.go).
	KindDrawerController = "drawer_controller"
	KindDrawerTrim       = "drawer_trim"
	KindDrawerInterface  = "drawer_interface"
	// KindTinker is the tinker table, the tinker feature's (tinker/kinds.go).
	KindTinker        = "tinker_table"
	KindCrucible      = "crucible"
	KindLavaGenerator = "lava_generator"
	// KindSolarGenerator and KindHydroGenerator make energy from the
	// sunlight and from flowing water (naturegen.go).
	KindSolarGenerator = "solar_generator"
	KindHydroGenerator = "hydro_generator"
	// KindSimulator turns an essence into the drops of a mob (essence.go).
	KindSimulator  = "mob_simulator"
	KindEnergyCell = "energy_cell"
	// The automation equipment (autoequip.go, autocraft.go).
	KindFurnace = "electric_furnace"
	KindVacuum  = "item_vacuum"
	KindFeller  = "tree_feller"
	KindCrafter = "auto_crafter"
	KindLab     = "laboratory"
	// KindCollector receives the essences of a monster the island hunted
	// (dimension/collector.go).
	KindCollector = "essence_collector"
	// KindRelicTable makes and raises the relics (dimension/relic.go).
	KindRelicTable = "relic_table"
	// The storage network (docs/design/18-storage-network.md; netstore).
	KindNetController  = "net_controller"
	KindNetCable       = "net_cable"
	KindDiskDrive      = "disk_drive"
	KindNetTerminal    = "net_terminal"
	KindNetImporter    = "net_importer"
	KindNetExporter    = "net_exporter"
	KindNetExternal    = "net_external"
	KindPatternEncoder = "pattern_encoder"
	KindNetAutocrafter = "net_autocrafter"
)

type ID int

const (
	idCrusher ID = iota + 1
	idSieve
	idAutoSieve
	idMagicSieve
	idMiner
	idHarvester
	idGenerator
	idAlloy
	idTank
	idWasher
	idDrawerController
	idDrawerTrim
	idTinker
	idCrucible
	idLavaGenerator
	idSimulator
	idEnergyCell
	idFurnace
	idVacuum
	idFeller
	idCrafter
	idLab
	idCollector
	idRelicTable
	idNetController
	idNetCable
	idDiskDrive
	idNetTerminal
	idNetImporter
	idNetExporter
	idNetExternal
	idPatternEncoder
	idNetAutocrafter
	idDrawerInterface
	idSolarGenerator
	idHydroGenerator
)

// Def describes a kind of machine. The first 27 window slots include
// all physical storage. A lab also has a display-only row for its recipe.
type Def struct {
	ID                     ID
	Animated, CycleOnReset bool
	// nameKey is the catalog key of the name (title).
	nameKey string
	// marker in the window title selects the machine's layout in the
	// resource pack (ui/sg_machine.json via inventoryui's chest_screen.json).
	Marker string
	// interval is the ticks one operation takes. Balancing drafts.
	Interval  int
	Input     []int
	Output    []int
	Indicator int
	// helpKeys are the catalog keys of the lines that explain it.
	helpKeys []string
	Hash     uint64
	// generates is the RE per tick a generator makes while it burns; energyCap
	// the RE its buffer holds.
	Generates, EnergyCap int
	// fluidCap is the mB a tank of the machine holds (0: no tank); fluidSource and
	// fluidSink say whether fluid conduits take fluid from it and put it in;
	// fluidOnly restricts it to one fluid (fluidnet.None: any).
	FluidCap               int
	fluidSource, fluidSink bool
	fluidOnly              fluidnet.Kind
	// cell makes the machine an energy store: it takes energy from the network and
	// gives it back, without working (energyCap is its capacity).
	Cell bool
	// use is the RE per tick a machine needs while it works (0: it needs
	// none).
	Use int
	// crafter marks the auto crafter, whose window has a recipe slot.
	Crafter bool
	// charge are the slots that take the essence of a magic sieve or the bone
	// meal of the tree feller (takesCharge); autoSieve
	// marks the sieves that sift on their own (sieve.go).
	Charge    []int
	autoSieve bool
	// NoDisplay marks a kind with no machine window to keep current: its tick
	// ends before the window's progress, energy gauge and info icon are
	// brought up to date. NoWindow marks a kind a click does nothing on (the
	// click goes on to the held item). Cycle marks a kind that works in a
	// cycle that turns whether or not there is work: its window and its panel
	// show the cycle, not an input.
	NoDisplay, NoWindow, Cycle bool

	// Owner is the feature that supplies the kind's behaviour with Register
	// ("" for a kind whose behaviour is this package's); registered is set
	// once it did (kinds.go).
	Owner      string
	registered bool
	// hooks is what the owner registered: the zero value until then and for
	// the machine feature's own kinds. Only Register writes it; Hooks reads
	// it.
	hooks Behaviour
}

var Kinds = map[string]*Def{
	KindCrusher: {
		ID: idCrusher, nameKey: "machine.crusher.name", Marker: "§d§m§1", Interval: 80, Input: []int{11}, Output: []int{15}, Indicator: 13,
		Use: 20, EnergyCap: ConsumerBuffer,
		helpKeys: []string{"machine.crusher.help.1", "machine.crusher.help.2"},
	},
	// The hand sieve has no window: the input lies on the mesh and the
	// products drop on top.
	KindSieve: {
		ID: idSieve, nameKey: "machine.sieve.name", Interval: 60, Input: []int{10}, Indicator: 12,
		helpKeys: []string{"machine.sieve.help.1", "machine.sieve.help.2"},
	},
	KindAutoSieve: {
		// The window shows the input (fed by hand, a hopper or a conduit), the ring
		// and the four slots the products go into (ui/sg_machine.json sieve_slots).
		ID: idAutoSieve, nameKey: "machine.autosieve.name", Marker: "§d§m§2", Interval: 60, Input: []int{10}, Output: []int{13, 14, 15, 16}, Indicator: 12,
		Use: 10, EnergyCap: ConsumerBuffer, autoSieve: true,
		helpKeys: []string{"machine.autosieve.help.1", "machine.autosieve.help.2"},
	},
	KindMagicSieve: {
		// Like the auto sieve, with the essence slot between the input and the ring
		// (ui/sg_machine.json magicsieve_slots).
		ID: idMagicSieve, nameKey: "machine.magicsieve.name", Marker: "§d§m§9", Interval: 90, Input: []int{10}, Charge: []int{11}, Output: []int{13, 14, 15, 16}, Indicator: 12,
		Use: 40, EnergyCap: ConsumerBuffer, autoSieve: true,
		helpKeys: []string{"machine.magicsieve.help.1", "machine.magicsieve.help.2", "machine.magicsieve.help.3"},
	},
	KindMiner: {
		ID: idMiner, nameKey: "machine.miner.name", Marker: "§d§m§5", Interval: 40, Output: []int{13}, Indicator: 10,
		Use: 20, EnergyCap: ConsumerBuffer,
		helpKeys: []string{"machine.miner.help.1"},
	},
	KindHarvester: {
		ID: idHarvester, Owner: "farm", nameKey: "machine.harvester.name", Marker: "§d§m§3", Interval: 40, Output: []int{13, 14, 15, 16}, Indicator: 10,
		Use: 10, EnergyCap: ConsumerBuffer, Cycle: true,
		helpKeys: []string{"machine.harvester.help.1", "machine.harvester.help.2"},
	},
	KindGenerator: {
		ID: idGenerator, nameKey: "generator.name", Marker: "§d§m§5", Interval: 100, Input: []int{13}, Indicator: 10,
		Generates: GeneratorOutput, EnergyCap: generatorBuffer,
		helpKeys: []string{"generator.help.1", "generator.help.2"},
	},
	KindAlloy: {
		ID: idAlloy, nameKey: "machine.alloy.name", Marker: "§d§m§6", Interval: 100, Input: []int{10, 11}, Output: []int{15}, Indicator: 13,
		Use: 20, EnergyCap: ConsumerBuffer,
		helpKeys: []string{"machine.alloy.help.1", "machine.alloy.help.2"},
	},
	KindDrawerController: {
		ID: idDrawerController, Owner: "storage", nameKey: "machine.controller.name", Interval: 1, Indicator: 10, NoDisplay: true,
		helpKeys: []string{"machine.controller.help.1", "machine.controller.help.2"},
	},
	KindDrawerTrim: {
		ID: idDrawerTrim, Owner: "storage", nameKey: "machine.link.name", Interval: 1, Indicator: 10, NoDisplay: true,
		helpKeys: []string{"machine.link.help.1"},
	},
	KindDrawerInterface: {
		ID: idDrawerInterface, Owner: "storage", nameKey: "machine.drawer_interface.name", Interval: 1, Indicator: 10, NoDisplay: true,
		helpKeys: []string{"machine.drawer_interface.help.1", "machine.drawer_interface.help.2"},
	},
	KindTinker: {
		ID: idTinker, Owner: "tinker", nameKey: "machine.tinker.name", Interval: 1, Indicator: 10, NoDisplay: true,
		helpKeys: []string{"machine.tinker.help.1", "machine.tinker.help.2"},
	},
	KindCollector: {
		ID: idCollector, Owner: "dimension", nameKey: "machine.collector.name", Marker: "§d§m§c", Interval: 1, Output: []int{13, 14, 15, 16}, Indicator: 10,
		helpKeys: []string{"machine.collector.help.1", "machine.collector.help.2"},
	},
	KindRelicTable: {
		ID: idRelicTable, Owner: "dimension", nameKey: "machine.relictable.name", Interval: 1, Indicator: 10, NoDisplay: true,
		helpKeys: []string{"machine.relictable.help.1"},
	},
	KindNetController: {
		ID: idNetController, Owner: "netstore", nameKey: "machine.net_controller.name", Interval: 1, Indicator: 10,
		Use: 8, EnergyCap: ConsumerBuffer,
		helpKeys: []string{"machine.net_controller.help.1"},
	},
	KindNetCable: {
		ID: idNetCable, Owner: "netstore", nameKey: "machine.net_cable.name", Interval: 1, Indicator: 10, NoWindow: true,
		helpKeys: []string{"machine.net_cable.help.1"},
	},
	KindDiskDrive: {
		ID: idDiskDrive, Owner: "netstore", nameKey: "machine.disk_drive.name", Interval: 1, Input: []int{0, 1, 2, 3, 4, 5, 6, 7}, Indicator: 10,
		helpKeys: []string{"machine.disk_drive.help.1"},
	},
	KindNetTerminal: {
		ID: idNetTerminal, Owner: "netstore", nameKey: "machine.net_terminal.name", Interval: 1, Indicator: 10, Input: []int{0, 1, 2, 3, 4, 5, 6, 7, 8},
		helpKeys: []string{"machine.net_terminal.help.1"},
	},
	KindNetImporter: {
		// four upgrade slots (netstore.Upgrade)
		ID: idNetImporter, Owner: "netstore", nameKey: "machine.net_importer.name", Interval: 1, Input: []int{0, 1, 2, 3}, Indicator: 10,
		helpKeys: []string{"machine.net_importer.help.1"},
	},
	KindNetExporter: {
		ID: idNetExporter, Owner: "netstore", nameKey: "machine.net_exporter.name", Interval: 1, Input: []int{0, 1, 2, 3}, Indicator: 10,
		helpKeys: []string{"machine.net_exporter.help.1"},
	},
	KindNetExternal: {
		ID: idNetExternal, Owner: "netstore", nameKey: "machine.net_external.name", Interval: 1, Indicator: 10,
		helpKeys: []string{"machine.net_external.help.1"},
	},
	KindPatternEncoder: {
		// nine input samples, three output samples and the blank pattern (12);
		// the engraved pattern comes out at 14 (netstore/encoder.go)
		ID: idPatternEncoder, Owner: "netstore", nameKey: "machine.pattern_encoder.name", Interval: 1, Input: []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12}, Output: []int{14}, Indicator: 13,
		helpKeys: []string{"machine.pattern_encoder.help.1"},
	},
	KindNetAutocrafter: {
		ID: idNetAutocrafter, Owner: "netstore", nameKey: "machine.net_autocrafter.name", Interval: 1, Input: []int{0, 1, 2, 3, 4, 5, 6, 7, 8}, Indicator: 13,
		helpKeys: []string{"machine.net_autocrafter.help.1"},
	},
	KindWasher: {
		ID: idWasher, nameKey: "machine.washer.name", Marker: "§d§m§2", Interval: 60, Input: []int{10}, Output: []int{13, 14, 15, 16}, Indicator: 12,
		Use: 40, EnergyCap: ConsumerBuffer,
		FluidCap: 4000, fluidSink: true, fluidOnly: fluidnet.Water,
		helpKeys: []string{"machine.washer.help.1", "machine.washer.help.2"},
	},
	KindTank: {
		ID: idTank, nameKey: "machine.tank.name", Interval: 1, Indicator: 10, NoDisplay: true,
		FluidCap: tankCapacity, fluidSource: true, fluidSink: true,
		helpKeys: []string{"machine.tank.help.1", "machine.tank.help.2"},
	},
	KindCrucible: {
		ID: idCrucible, nameKey: "machine.crucible.name", Interval: 20, Input: []int{10}, Indicator: 12, NoDisplay: true,
		Use: 30, EnergyCap: ConsumerBuffer,
		FluidCap: 8000, fluidSource: true, fluidOnly: fluidnet.Lava,
		helpKeys: []string{"machine.crucible.help.1", "machine.crucible.help.2"},
	},
	KindLavaGenerator: {
		ID: idLavaGenerator, nameKey: "machine.lavagen.name", Interval: 1, Indicator: 10, NoDisplay: true,
		Generates: LavaGenOutput, EnergyCap: generatorBuffer,
		FluidCap: 4000, fluidSink: true, fluidOnly: fluidnet.Lava,
		helpKeys: []string{"machine.lavagen.help.1", "machine.lavagen.help.2"},
	},
	KindSolarGenerator: {
		ID: idSolarGenerator, nameKey: "machine.solargen.name", Interval: 1, Indicator: 10, NoDisplay: true,
		Generates: SolarOutput, EnergyCap: generatorBuffer,
		helpKeys: []string{"machine.solargen.help.1", "machine.solargen.help.2"},
	},
	KindHydroGenerator: {
		ID: idHydroGenerator, nameKey: "machine.hydrogen.name", Interval: 1, Indicator: 10, NoDisplay: true,
		Generates: HydroOutput, EnergyCap: generatorBuffer,
		helpKeys: []string{"machine.hydrogen.help.1", "machine.hydrogen.help.2"},
	},
	KindSimulator: {
		ID: idSimulator, nameKey: "machine.simulator.name", Marker: "§d§m§2", Interval: 200, Input: []int{10}, Output: []int{13, 14, 15, 16}, Indicator: 12,
		Use: 40, EnergyCap: ConsumerBuffer,
		helpKeys: []string{"machine.simulator.help.1", "machine.simulator.help.2"},
	},
	KindEnergyCell: {
		ID: idEnergyCell, nameKey: "machine.cell.name", Interval: 1, Indicator: 10, NoDisplay: true,
		Cell: true, EnergyCap: CellCapacity,
		helpKeys: []string{"machine.cell.help.1", "machine.cell.help.2"},
	},
	KindFurnace: {
		ID: idFurnace, nameKey: "machine.furnace.name", Marker: "§d§m§1", Interval: 100, Input: []int{11}, Output: []int{15}, Indicator: 13,
		Use: 30, EnergyCap: ConsumerBuffer,
		helpKeys: []string{"machine.furnace.help.1", "machine.furnace.help.2"},
	},
	KindVacuum: {
		ID: idVacuum, nameKey: "machine.vacuum.name", Marker: "§d§m§3", Interval: 10, Output: []int{13, 14, 15, 16}, Indicator: 10,
		Use: 5, EnergyCap: ConsumerBuffer,
		helpKeys: []string{"machine.vacuum.help.1", "machine.vacuum.help.2", "machine.vacuum.help.3"},
	},
	KindFeller: {
		ID: idFeller, nameKey: "machine.feller.name", Marker: "§d§m§9", Interval: 60, Input: []int{10}, Charge: []int{11}, Output: []int{13, 14, 15, 16}, Indicator: 12,
		Use: 15, EnergyCap: ConsumerBuffer,
		helpKeys: []string{"machine.feller.help.1", "machine.feller.help.2", "machine.feller.help.3", "machine.feller.help.4"},
	},
	KindCrafter: {
		// The store is the 3×3 on the left, the recipe slot above the ring.
		ID: idCrafter, nameKey: "machine.crafter.name", Marker: "§d§m§7", Interval: 40, Input: []int{0, 1, 2, 9, 10, 11, 18, 19, 20}, Output: []int{6, 7, 15, 16}, Indicator: 13,
		Use: 25, EnergyCap: ConsumerBuffer, Crafter: true,
		helpKeys: []string{"machine.crafter.help.1", "machine.crafter.help.2", "machine.crafter.help.3"},
	},
	KindLab: {
		// The materials are the 3×3 on the left, the essences go to the four
		// slots on the right.
		ID: idLab, nameKey: "machine.lab.name", Marker: "§d§m§8", Interval: 320, Input: []int{0, 1, 2, 9, 10, 11, 18, 19, 20}, Output: []int{6, 7, 15, 16}, Indicator: 13,
		Use: 40, EnergyCap: ConsumerBuffer,
		helpKeys: []string{"machine.lab.help.1", "machine.lab.help.2", "machine.lab.help.3"},
	},
}

// Order is the registration and display order.
var Order = []string{KindCrusher, KindSieve, KindAutoSieve, KindMiner, KindHarvester, KindGenerator, KindAlloy, KindEnergyCell, KindSimulator, KindTank, KindCrucible, KindLavaGenerator, KindSolarGenerator, KindHydroGenerator, KindWasher, KindDrawerController, KindDrawerTrim, KindDrawerInterface, KindTinker, KindFurnace, KindVacuum, KindFeller, KindCrafter, KindLab, KindMagicSieve, KindCollector, KindRelicTable, KindNetController, KindNetCable, KindDiskDrive, KindNetTerminal, KindNetImporter, KindNetExporter, KindNetExternal, KindPatternEncoder, KindNetAutocrafter}

// CrusherOutput is what the crusher always makes of an item: the blocks of
// the hammer chain one step down, an ore block sgitem.CrusherRaw raw ores
// (and crusherBonusOf more by chance).
func CrusherOutput(in item.Stack) (item.Stack, bool) {
	if metal, ok := sgitem.OreBlockMetal(in.Item()); ok {
		return item.NewStack(sgitem.RawOf(metal), sgitem.CrusherRaw), true
	}
	if out, ok := sgitem.CrushRecipes[naming.ItemKey(in.Item())]; ok {
		return item.NewStack(out, 1), true
	}
	return item.Stack{}, false
}

// CrusherBonusOf is the raw ore the crusher may make more of an ore block:
// sgitem.CrusherBonus of them at sgitem.CrusherBonusChance percent each.
func CrusherBonusOf(in item.Stack) (item.Stack, bool) {
	metal, ok := sgitem.OreBlockMetal(in.Item())
	if !ok {
		return item.Stack{}, false
	}
	return item.NewStack(sgitem.RawOf(metal), 1), true
}

// minerTool is what the auto miner mines with.
var minerTool = item.Pickaxe{Tier: item.ToolTierStone}

// Machine is a machine block. st is nil for machine items and is created
// when the machine is placed or loaded.
type Machine struct {
	Kind  string
	State *State
	// Content and Fill select the sieve load or laboratory pigment and level.
	Content, Fill, MeshLook int
	// active is the working look of an animated machine (animate.go).
	Active bool
	// tier is the tier look of the block (tierlook.go).
	Tier int
	// Shape is the look of a thin network block (netshape.go).
	Shape int
	// clicked and placedOn are whether a machine item was used on a block to
	// place this one, and that block's face. The item sets them on the block
	// it hands to the placement (UseOnBlock) and Place reads them; a machine
	// in the world does not carry them.
	clicked  bool
	placedOn cube.Face
}

// State is the inventory and progress of a placed machine. It is
// owned by the machine's world.
type State struct {
	Def      *Def
	storage  *chestui.Storage
	Progress int
	ShownPct int
	// shownEnergy is the buffer the energy gauge shows now (-1: nothing yet).
	shownEnergy int
	// RangeX, RangeY and RangeZ are the reach set on the screen of a machine
	// with a range; 0 is all its tier gives (Area).
	RangeX, RangeY, RangeZ int
	// OffsetX, OffsetY and OffsetZ move the centre of that range away from
	// the machine (Offset).
	OffsetX, OffsetY, OffsetZ int
	// rangeUntil is the tick the box over its range shows until (its button),
	// peekUntil the same while a player sneaks and looks at it, rangeEntity
	// that box, rangeSize its size and rangeAt where it stands (rangeview.go).
	rangeUntil  int64
	peekUntil   int64
	rangeEntity *world.EntityHandle
	rangeSize   int32
	rangeAt     mgl64.Vec3
	// Facing is the side a network attachment acts on (south when it was
	// placed without a clicked face).
	Facing cube.Face
	// broken is the BreakHandler of the machine's BreakInfo: what Dragonfly
	// calls when the block was broken and is gone. It is made once with the
	// state (New), so BreakInfo allocates nothing for it.
	broken func(pos cube.Pos, tx *world.Tx, u item.User)
	// pos is where the machine stands, set when it ticks or its window is
	// opened.
	pos cube.Pos
	// cracking is set while the auto miner shows its target cracking.
	cracking bool
	// lastUse is when a sieve was last sifted by hand.
	LastUse time.Time
	// mesh is the tier of the mesh fitted in a sieve ("" none, mesh.go).
	Mesh string
	// unlimited makes the machine run without energy (the operator's load
	// test factories); stalled is set while a machine that works has no
	// energy for a tick.
	Unlimited, Stalled bool
	// free marks a run the snow adds (snowReps): it needs the energy of a
	// run but spends none.
	free bool
	// boost is the ticks of fairy hourglass left: the machine runs twice
	// as fast, the extra runs free (fairytime.go).
	Boost int
	// energy is the RE in the buffer; burn the ticks the fuel in a generator
	// burns still, burnMax the ticks it burned for in all (generator.go).
	Energy, Burn, burnMax int
	// legacy are saved items of slots outside the kind's layout (saves of a
	// four-output auto miner); they move into the output as it frees up, and
	// are saved until then.
	Legacy []item.Stack
	// fluid and fluidAmt are what the tank holds (fluidmachine.go).
	Fluid    fluidnet.Kind
	FluidAmt int
	// mob and charges are what the mob simulator is charged with (essence.go).
	Mob     string
	Charges int
	// recipe is the recipe an auto crafter makes (recipeID is how it is saved);
	// shownRecipe is the one the recipe slot shows; sample is an item put on
	// the recipe slot to choose by, dropRecipe a request to clear it.
	Recipe      *machinerecipe.Crafter
	craftCheck  *craftCheck
	RecipeID    string
	shownRecipe string
	Sample      item.Stack
	dropRecipe  bool
	// pending are the products of an auto sieve that did not fit its output slots
	// yet: it waits until they do.
	pending []item.Stack
	// done counts the work cycles finished and made the RE generated since
	// they were last counted for the players' achievements (counter.go).
	Done, made int
	// tally are the counts to pass to the players' counters at the next
	// tick (counter.go); lab is the recipe the laboratory works on, period
	// the length of the cycle it is on (0: the kind's interval).
	tallyCounts map[string]int64
	Lab         *machinerecipe.Lab
	labShown    uint64
	period      int
	// sess is the session the machine ticks in; stuck why the last tick
	// could not work, didWork whether a tick worked since the last second,
	// mon what the stall alerts know of it (monitor.go).
	Sess  *core.Session
	Stuck stuckKind
	// shownStop is the state the status slot shows (-1: nothing yet).
	shownStop stuckKind
	// LastEmptyScan records a completed area search, never an extra UI scan.
	LastEmptyScan         bool
	waiting, shownWaiting string
	shownWaitVer          uint64
	shownWaitAmount       int
	didWork               bool
	Mon                   monitor
	// tier is the machine's tier (tier.go); worked counts the ticks of work
	// done, to tell whether a run did anything.
	Tier, worked int
	// stallTicks counts the ticks in a row the machine had no energy.
	stallTicks int
	// seenWorked and lastWorkTick tell when the machine last worked (animate.go).
	seenWorked   int
	lastWorkTick int64
	// dirty is set when a saved slot changed; saved is the saved scalars as
	// the chunk was last marked. Dragonfly writes only the chunks marked
	// modified, and a machine changes its State by pointer, so Tick marks
	// the chunk itself (persistState).
	dirty bool
	saved stateSig
	// invVer counts the changes of the input and output slots. A machine
	// that found its output full (process) skips the work while invVer is
	// still stuckVer, rechecking after stuckRecheck ticks anyway. curTick is
	// the tick being run.
	invVer, stuckVer uint64
	stuckOn          bool
	stuckTick        int64
	curTick          int64
	// nature is what a solar or hydro generator last saw (naturegen.go).
	nature natureLook
}

// stuckRecheck is how many ticks a stuck machine trusts that nothing changed.
const stuckRecheck = 100

// stateSig is the saved scalars of a State, to tell whether a save would
// differ from the last one.
type stateSig struct {
	progress, energy, burn, burnMax, boost, tier, fluidAmt, charges, legacy int
	reach                                                                   [6]int
	unlimited                                                               bool
	fluid                                                                   fluidnet.Kind
	mob, mesh, recipe                                                       string
}

func (st *State) sig() stateSig {
	return stateSig{st.Progress, st.Energy, st.Burn, st.burnMax, st.Boost, st.Tier, st.FluidAmt, st.Charges, len(st.Legacy), [6]int{st.RangeX, st.RangeY, st.RangeZ, st.OffsetX, st.OffsetY, st.OffsetZ}, st.Unlimited, st.Fluid, st.Mob, st.Mesh, st.RecipeID}
}

// persistInterval is how many ticks apart a changed machine marks its chunk.
const persistInterval = 100

// persistState marks the chunk of a machine whose saved state changed, at
// most once per persistInterval ticks (staggered by position), without a
// block update or a packet.
func (st *State) persistState(currentTick int64, pos cube.Pos, tx *world.Tx) {
	if (currentTick+int64(posHash(pos)))%persistInterval != 0 {
		return
	}
	sig := st.sig()
	if !st.dirty && sig == st.saved {
		return
	}
	// Read the block again: the tick may have changed its look.
	if m, ok := tx.Block(pos).(Machine); ok && m.State == st {
		tx.SetBlockEntity(pos, m)
	}
	st.dirty, st.saved = false, sig
}

// posHash spreads machines over the ticks of persistInterval.
func posHash(pos cube.Pos) int {
	return (pos[0]*31 + pos[1]*17 + pos[2]*7) & 0x7fffffff
}

// cycleLen is the ticks of the cycle the machine is on.
func (st *State) CycleLen() int {
	if st.period > 0 {
		return st.period
	}
	return st.Def.Interval
}

// legacySlot is the first saved slot number of legacy items (not a window
// slot).
const legacySlot = 100

// drainLegacy moves a legacy item into the output when it fits.
func (st *State) DrainLegacy() {
	if len(st.Legacy) == 0 || len(st.Def.Output) == 0 {
		return
	}
	if it := st.Legacy[0]; Fits(st.Inv(), st.Def.Output, []item.Stack{it}) {
		put(st.Inv(), st.Def.Output, it)
		st.Legacy = st.Legacy[1:]
	}
}

func New(kind string) Machine {
	k := Kinds[kind]
	size := 27
	if kind == KindLab {
		size = labSize
	}
	st := &State{Def: k, storage: chestui.NewStorage(size, k.windowTitle(i18n.Default)), ShownPct: -1, shownEnergy: -1, Facing: cube.FaceSouth}
	if kind == KindMiner {
		st.Facing = cube.FaceDown
	}
	inv := st.storage.Inventory()
	for slot := range size {
		if st.Role(slot) == RoleNone && slot != buttonSlot {
			_ = inv.SetItem(slot, Filler())
		}
	}
	_ = inv.SetItem(infoSlot, st.InfoItem())
	inv.Handle(machineHandler{State: st})
	st.storage.OnChange(func(slot int, _, _ item.Stack) {
		if st.Role(slot) != RoleNone {
			st.dirty = true
			st.invVer++
		}
	})
	st.shownRecipe = "\x00"
	if k.Crafter {
		st.showRecipe()
	}
	st.ShowProgress()
	st.ShowEnergy()
	st.broken = func(pos cube.Pos, tx *world.Tx, _ item.User) {
		if s, ok := core.Of(tx); ok {
			Break(s, tx, pos, Machine{Kind: kind, State: st})
		}
	}
	return Machine{Kind: kind, State: st}
}

func Filler() item.Stack {
	return item.NewStack(block.StainedGlassPane{Colour: item.ColourGrey()}, 1).WithCustomName("§r ")
}

type slotRole int

const (
	RoleNone slotRole = iota
	roleInput
	roleOutput
	// roleRecipe is the recipe slot of the auto crafter: it takes nothing.
	roleRecipe
	// roleCharge is the essence slot of a magic sieve and the bone meal slot
	// of the tree feller.
	roleCharge
)

// infoSlot is the window slot of the info icon: its tooltip explains the
// machine. The theme draws it left of the close button.
const infoSlot = 26

func (k *Def) Title(lang string) string { return i18n.T(lang, k.nameKey) }

// windowTitle is the title of the kind's window in lang. The marker's last
// code is a colour (§1 dark blue ...): §r gives the name the window's own
// title colour back.
func (k *Def) windowTitle(lang string) string { return k.Marker + "§r" + k.Title(lang) }

func (st *State) OpenWindow(p *player.Player) {
	st.storage.SetTitle(st.Def.windowTitle(i18n.Of(p)))
	st.prepareDisplay()
	st.storage.Open(p, nil)
}

// infoItem is the info icon of a machine window: the machine's name, what
// it does.
func (st *State) InfoItem() item.Stack {
	var lore []wintext.Text
	for _, k := range st.Def.helpKeys {
		lore = append(lore, wintext.Text{wintext.Key(k)})
	}
	if st.Def.hooks.Info != nil {
		lore = append(lore, st.Def.hooks.Info(st)...)
	}
	if st.Tier > 0 {
		spec := st.spec()
		lore = append(lore, wintext.Text{wintext.Key("tier.info", wintext.Key(tierNameKey(st.Tier)), spec.speed, float64(spec.use10)/10)})
	}
	name := wintext.Text{wintext.Raw(slotdeco.Common.Mark() + "§r§f"), wintext.Key(st.Def.nameKey)}
	if st.Tier > 0 {
		name = append(name, wintext.Raw(" ["), wintext.Key(tierNameKey(st.Tier)), wintext.Raw("]"))
	}

	return wintext.With(item.NewStack(Info{}, 1), name, lore...)
}

// SetMob sets what the machine works with (the monster an essence
// collector receives) and redraws the info icon of its window.
func (st *State) SetMob(mob string) {
	st.Mob = mob
	_ = st.Inv().SetItem(infoSlot, st.InfoItem())
	st.showButton()
}

// Info is the info icon item of machine windows. It only ever sits
// in machine windows.
type Info struct{}

func (Info) EncodeItem() (string, int16) { return "skygear:machine_info", 0 }

func (Info) Name() string { return i18n.T(i18n.Default, "name.MachineInfo") }

func (Info) Category() category.Category { return category.Items() }

func (st *State) Role(slot int) slotRole {
	if st.Def.Crafter && slot == CrafterRecipeSlot {
		return roleRecipe
	}
	for _, s := range st.Def.Input {
		if s == slot {
			return roleInput
		}
	}
	for _, s := range st.Def.Output {
		if s == slot {
			return roleOutput
		}
	}
	for _, s := range st.Def.Charge {
		if s == slot {
			return roleCharge
		}
	}
	return RoleNone
}

func (st *State) Inv() *inventory.Inventory { return st.storage.Inventory() }

// accepts reports whether it may go into the input of the machine.
// Time-limited items are never processed or sold.
func (st *State) Accepts(it item.Stack) bool {
	if st.Def.hooks.Accepts != nil {
		return !it.Empty() && st.Def.hooks.Accepts(-1, it)
	}
	if it.Empty() || !core.Plain(it) {
		return false
	}
	switch st.Def.ID {
	case idCrusher:
		_, ok := CrusherOutput(it)
		return ok
	case idGenerator:
		return FuelDuration(it) > 0
	case idAlloy:
		return machinerecipe.AlloyAccepts(it)
	case idSimulator:
		return sgitem.AcceptsEssence(it)
	case idCrucible:
		return naming.ItemKey(it.Item()) == naming.ItemKey(block.Cobblestone{})
	case idWasher:
		_, ok := sgitem.WasherOutput(it)
		return ok
	case idFurnace:
		_, ok := SmeltOf(it)
		return ok
	case idFeller:
		_, ok := it.Item().(block.Sapling)
		return ok || st.takesCharge(it)
	case idCrafter:
		return st.Recipe != nil && st.Recipe.Wants(it)
	case idLab:
		return st.labAccepts(it)
	case idSieve, idAutoSieve, idMagicSieve:
		// A sieve sifts only with a mesh fitted; the magic sieve also takes essences
		// (into its essence slot).
		_, ok := sievetable.Tables[st.Mesh][naming.ItemKey(it.Item())]
		return ok || st.takesCharge(it)
	}
	// Anything else takes nothing.
	return false
}

// takesCharge reports whether it goes into the charge slots of the machine:
// the essence of a magic sieve, the bone meal of the tree feller.
func (st *State) takesCharge(it item.Stack) bool {
	switch {
	case len(st.Def.Charge) == 0:
		return false
	case st.Def.ID == idFeller:
		_, ok := it.Item().(item.BoneMeal)
		return ok
	}
	return sgitem.AcceptsEssence(it)
}

// slotAccepts reports whether the item may be put on a slot of the machine:
// an input slot takes what the machine works on, except what goes into its
// charge slots.
func (st *State) SlotAccepts(slot int, it item.Stack) bool {
	switch st.Role(slot) {
	case roleInput:
		if st.Def.hooks.Accepts != nil {
			return !it.Empty() && st.Def.hooks.Accepts(slot, it)
		}
		return st.Accepts(it) && !st.takesCharge(it)
	case roleCharge:
		return st.takesCharge(it)
	}
	return false
}

// machineHandler limits moves in the machine window to its input and
// output slots.
type machineHandler struct{ State *State }

func (h machineHandler) HandleTake(ctx *inventory.Context, slot int, _ item.Stack) {
	if h.State.Role(slot) == roleRecipe {
		// Taking the recipe off the slot clears it; taking the empty slot
		// lists the recipes to pick from.
		ctx.Cancel()
		if h.State.Recipe != nil {
			h.State.dropRecipe = true
			return
		}
		h.later(ctx, func(s *core.Session, p *player.Player) { showCrafter(s, p, h.State.pos, h.State, 0) })
		return
	}
	if h.State.Role(slot) == RoleNone {
		ctx.Cancel()
		if h.State.Def.ID == idLab {
			if p, ok := ctx.Val().(*player.Player); ok {
				h.State.labClick(p, slot)
			}
			return
		}
		if slot == buttonSlot {
			h.later(ctx, h.State.pressButton)
		}
	}
}

// later runs f for the player who made the move of ctx, in its world, after
// the move is answered.
func (h machineHandler) later(ctx *inventory.Context, f func(s *core.Session, p *player.Player)) {
	p, ok := ctx.Val().(*player.Player)
	if !ok {
		return
	}
	p.H().Do(func(tx *world.Tx, e world.Entity) {
		if s, ok := core.Of(tx); ok {
			f(s, e.(*player.Player))
		}
	})
}

func (h machineHandler) HandlePlace(ctx *inventory.Context, slot int, it item.Stack) {
	if h.State.Role(slot) == roleRecipe {
		// An item put on the recipe slot chooses the recipe that makes it
		// and goes back to the player.
		ctx.Cancel()
		h.State.Sample = it
		return
	}
	if h.State.SlotAccepts(slot, it) {
		return
	}
	ctx.Cancel()
	// The client's quick move (shift click, the take all and put all bar of
	// the inventoryui pack) puts an item into the first free slot, which may
	// be an output: what the machine takes goes into its input slots instead,
	// after this move is answered, so the client's view is fixed first.
	p, ok := ctx.Val().(*player.Player)
	if !ok || !h.State.Accepts(it) {
		return
	}
	p.H().Do(func(_ *world.Tx, e world.Entity) { h.State.putFrom(e.(*player.Player), it) })
}

func (h machineHandler) HandleDrop(ctx *inventory.Context, slot int, _ item.Stack) {
	if h.State.Role(slot) == RoleNone || h.State.Role(slot) == roleRecipe {
		ctx.Cancel()
	}
}

// putFrom moves up to it.Count() of it from p's inventory into the input
// slots: onto a stack of the same kind first; a kind that no input slot holds
// yet goes into one empty slot. What does not fit stays with p.
func (st *State) putFrom(p *player.Player, it item.Stack) {
	have := 0
	for _, cur := range p.Inventory().Slots() {
		if !cur.Empty() && cur.Comparable(it) {
			have += cur.Count()
		}
	}
	want := min(it.Count(), have)
	if want == 0 {
		return
	}
	if n := st.Fill(it.Grow(want - it.Count())); n > 0 {
		_ = p.Inventory().RemoveItem(it.Grow(n - it.Count()))
	}
}

// fill puts as much of it as fits into the input slots that take it and
// returns how many it put: onto stacks of the same kind first, and only
// when none holds the kind into one empty slot.
func (st *State) Fill(it item.Stack) int {
	inv := st.Inv()
	slots := append(append([]int{}, st.Def.Input...), st.Def.Charge...)
	left, held := it.Count(), false
	for _, s := range slots {
		cur, _ := inv.Item(s)
		if cur.Empty() || !cur.Comparable(it) || !st.SlotAccepts(s, it) {
			continue
		}
		held = true
		if n := min(left, cur.MaxCount()-cur.Count()); n > 0 {
			_ = inv.SetItem(s, cur.Grow(n))
			left -= n
		}
	}
	for _, s := range slots {
		if left == 0 || held {
			break
		}
		if cur, _ := inv.Item(s); cur.Empty() && st.SlotAccepts(s, it) {
			n := min(left, it.MaxCount())
			_ = inv.SetItem(s, it.Grow(n-it.Count()))
			left -= n
			break
		}
	}
	return it.Count() - left
}

// Fits reports whether every stack fits into slots together.
func Fits(inv *inventory.Inventory, slots []int, stacks []item.Stack) bool {
	var buf [8]item.Stack
	room := buf[:0]
	if len(slots) > len(buf) {
		room = make([]item.Stack, 0, len(slots))
	}
	for _, s := range slots {
		it, _ := inv.Item(s)
		room = append(room, it)
	}
	for _, it := range stacks {
		left := it.Count()
		for i := range room {
			switch {
			case room[i].Empty():
				n := min(left, it.MaxCount())
				room[i] = it.Grow(n - it.Count())
				left -= n
			case room[i].Comparable(it):
				n := min(left, room[i].MaxCount()-room[i].Count())
				room[i] = room[i].Grow(n)
				left -= n
			}
			if left == 0 {
				break
			}
		}
		if left > 0 {
			return false
		}
	}
	return true
}

// put adds it to slots. The caller checked that it fits.
func put(inv *inventory.Inventory, slots []int, it item.Stack) {
	left := it.Count()
	for _, s := range slots {
		cur, _ := inv.Item(s)
		switch {
		case cur.Empty():
			n := min(left, it.MaxCount())
			_ = inv.SetItem(s, it.Grow(n-it.Count()))
			left -= n
		case cur.Comparable(it):
			n := min(left, cur.MaxCount()-cur.Count())
			if n > 0 {
				_ = inv.SetItem(s, cur.Grow(n))
				left -= n
			}
		}
		if left == 0 {
			return
		}
	}
}

// firstInput returns the first non-empty input slot.
func (st *State) FirstInput() (int, item.Stack, bool) {
	for _, s := range st.Def.Input {
		if it, _ := st.Inv().Item(s); !it.Empty() {
			return s, it, true
		}
	}
	return 0, item.Stack{}, false
}

// insert puts one of it into the input, reporting success.
func (st *State) Insert(it item.Stack) bool {
	one := it.Grow(1 - it.Count())
	slots := st.Def.Input
	if st.takesCharge(one) {
		slots = st.Def.Charge
	}
	if !st.Accepts(one) || !Fits(st.Inv(), slots, []item.Stack{one}) {
		return false
	}
	if st.Def.ID == idLab && st.LabHave()[naming.ItemKey(one.Item())] >= st.LabFeedCap(one) {
		return false
	}
	put(st.Inv(), slots, one)
	return true
}

// OutputCount counts the items of a kind in the output slots.
func OutputCount(st *State, it world.Item) int {
	n := 0
	for _, slot := range st.Def.Output {
		if got, _ := st.Inv().Item(slot); !got.Empty() && naming.ItemKey(got.Item()) == naming.ItemKey(it) {
			n += got.Count()
		}
	}
	return n
}

// showProgress updates the indicator item when the shown percent changes.
// The indicator is a progress arrow item (ProgressArrow), so the window
// shows a filling arrow between input and output, or the kind's own
// (Behaviour.Indicator).
func (st *State) ShowProgress() {
	if f := st.Def.hooks.Indicator; f != nil {
		if it, shown := f(st); shown != st.ShownPct {
			st.ShownPct = shown
			_ = st.Inv().SetItem(st.Def.Indicator, it)
		}
		return
	}
	look, key, withPct := st.progressLook()
	pct := min(100, st.Progress*100/st.CycleLen())
	if look == lookFuel {
		// any fuel left shows: the bolt empties only with the fuel
		pct = (pct + 9) / 10 * 10
	}
	pct -= pct % 10
	secs := 0
	if look != lookFuel {
		secs = st.secondsLeft()
	}
	// the seconds left are part of what is shown
	shown := pct*10000 + secs
	if shown == st.ShownPct {
		return
	}
	st.ShownPct = shown
	name := wintext.Key(key)
	if withPct {
		name = wintext.Key(key, pct)
	}
	text := wintext.Text{wintext.Raw("§r"), name}
	if secs > 0 {
		text = append(text, wintext.Key("machine.progress.left", secs))
	}
	var it item.Stack
	switch look {
	case lookRing:
		it = item.NewStack(CycleGauge{Step: pct / 10}, 1)
	case lookFuel:
		it = item.NewStack(FuelGauge{Step: pct / 10}, 1)
	default:
		it = item.NewStack(ProgressArrow{Step: pct / 10}, 1)
	}
	_ = st.Inv().SetItem(st.Def.Indicator, wintext.With(it, text))
}

// progressPct is the machine's progress in percent.
func (st *State) progressPct() int { return min(100, st.Progress*100/max(1, st.CycleLen())) }

// gaugeLook is the shape of a machine window's progress gauge.
type gaugeLook int

const (
	// lookArrow is the arrow of a machine that turns an input into an
	// output; lookRing the ring of one that works in a cycle without an
	// input; lookFuel the generator's bolt, which empties with the fuel left
	// in the one burning.
	lookArrow gaugeLook = iota
	lookRing
	lookFuel
)

// progressLook is how a machine shows its progress and the text key of its
// tooltip, which takes the percent when withPct is set.
func (st *State) progressLook() (look gaugeLook, key string, withPct bool) {
	if st.Def.Cycle {
		return lookRing, "machine.progress.harvestCycle", false
	}
	switch st.Def.ID {
	case idMiner, idVacuum:
		look = lookRing
	case idGenerator:
		return lookFuel, "machine.progress.fuel", true
	}
	if key, ok := progressKeys[st.Def.ID]; ok {
		return look, key, true
	}
	return look, "machine.progress.percent", true
}

// progressKeys are the tooltip keys of the machines that name their work.
var progressKeys = map[ID]string{
	idCrusher:    "machine.progress.crush",
	idFurnace:    "machine.progress.smelt",
	idAlloy:      "machine.progress.alloy",
	idAutoSieve:  "machine.progress.sift",
	idMagicSieve: "machine.progress.sift",
	idWasher:     "machine.progress.wash",
	idSimulator:  "machine.progress.simulate",
	idFeller:     "machine.progress.fell",
	idCrafter:    "machine.progress.craft",
	idLab:        "machine.progress.extract",
	idMiner:      "machine.progress.mining",
	idVacuum:     "machine.progress.vacuum",
}

// longCycle is the ticks from which a cycle's tooltip also gives the seconds
// left (10 seconds).
const longCycle = 200

// secondsLeft is the seconds left of a long cycle that has started (0: a short
// cycle or one not started).
func (st *State) secondsLeft() int {
	reps := max(1, st.Reps())
	n := st.CycleLen()
	if st.Progress <= 0 || n/reps < longCycle {
		return 0
	}
	return (max(0, n-st.Progress) + reps*20 - 1) / (reps * 20)
}

// EnergyGaugeSlot is the window slot of the energy gauge, in the column right
// of the machine's slots (ui/sg_machine.json).
const EnergyGaugeSlot = 17

// showEnergy updates the energy gauge of a machine with a window that holds
// energy: a battery filled in tenths, whose name is the energy it holds and the
// most it can (shown when the player hovers it). A machine that runs without
// energy (the operator's test factory) shows a full one.
func (st *State) ShowEnergy() {
	if st.Def.Marker == "" || st.Def.EnergyCap == 0 {
		return
	}
	capacity := st.EnergyCap()
	have := st.Energy
	if st.Unlimited {
		have = capacity
	}
	if have == st.shownEnergy {
		return
	}
	st.shownEnergy = have
	step := min(10, have*10/capacity)
	it := item.NewStack(EnergyGauge{Step: step}, 1)
	_ = st.Inv().SetItem(EnergyGaugeSlot, wintext.With(it, wintext.Text{wintext.Key("machine.energy.gauge", have, capacity), wintext.Raw(GaugeMark(step))}))
}

// GaugeMark ends the name of an energy gauge filled step tenths: format codes
// the tooltip hides, by which ui/sg_machine.json draws the battery.
func GaugeMark(step int) string { return "§g§" + string("0123456789a"[step]) }

// StatusSlot is the window slot under the energy gauge: an icon named after
// the operating state, or a filler while idle.
const StatusSlot = 8

// StopMark ends the name of the status icon, by which
// ui/sg_machine.json shows the slot.
const StopMark = "§g§b"

// stopReasons are the text keys of why a machine stopped.
var stopReasons = map[stuckKind]string{stuckPower: "monitor.reason.power", StuckOutput: "monitor.reason.output", stuckFuel: "monitor.reason.fuel"}

// showStop redraws the status slot when the reason it shows is out of date.
// Only the machines drawn by sg_machine.json have it; slot 8 is an input of
// the storage network's machines.
func (st *State) showStop() {
	if st.Def.Marker == "" || st.Role(StatusSlot) != RoleNone {
		return
	}
	const working stuckKind = -2
	state := st.Stuck
	if state == stuckNone && (st.didWork || st.Mon.Status == StatusWorking) {
		state = working
	}
	hint := st.waitHint()
	if state > stuckNone {
		hint = ""
	}
	if hint != "" {
		state = stuckNone
	}
	if st.shownStop == state && st.shownWaiting == hint && (hint == "" || st.shownWaitVer == st.invVer && st.shownWaitAmount == st.FluidAmt) {
		return
	}
	st.shownStop = state
	st.shownWaiting, st.shownWaitVer, st.shownWaitAmount = hint, st.invVer, st.FluidAmt
	it := Filler()
	key := stopReasons[state]
	colour := "§r§c"
	var icon world.Item = Button{Icon: "stopped"}
	switch state {
	case working:
		key, colour, icon = "monitor.reason.working", "§r§a", ProgressArrow{Step: 10}
	case stuckFuel:
		icon = item.Coal{}
	case stuckPower:
		icon = FuelGauge{Step: 0}
	}
	if hint != "" {
		it = wintext.With(item.NewStack(item.Paper{}, 1), wintext.Text{wintext.Raw("§r§e"), wintext.Key(hint), wintext.Raw(StopMark)}, st.waitLore(hint)...)
	} else if key != "" {
		mark := StopMark
		if state == stuckFuel && st.Def.ID == idLavaGenerator {
			key = "machine.wait.lava"
		}
		if state != working {
			mark = slotdeco.TierMark(slotdeco.BadgeWarn) + mark
		}
		it = wintext.With(item.NewStack(icon, 1), wintext.Text{wintext.Raw(colour), wintext.Key(key), wintext.Raw(mark)})
	}
	_ = st.Inv().SetItem(StatusSlot, it)
}

// EnergyGauge is the energy indicator of machine windows: a battery filled in
// Step tenths. It only ever sits in machine windows.
type EnergyGauge struct{ Step int }

func (g EnergyGauge) EncodeItem() (string, int16) {
	return fmt.Sprintf("skygear:energy_gauge_%d", g.Step), 0
}

func (g EnergyGauge) Name() string { return i18n.T(i18n.Default, "name.EnergyGauge") }

func (EnergyGauge) Category() category.Category { return category.Items() }

// ProgressArrow is the indicator item of machine windows: an arrow filled
// in Step tenths. It only ever sits in machine windows.
type ProgressArrow struct{ Step int }

// ProgressSteps is the number of ProgressArrow steps (0 to 10).
const ProgressSteps = 11

func (a ProgressArrow) EncodeItem() (string, int16) {
	return fmt.Sprintf("skygear:progress_%d", a.Step), 0
}

func (a ProgressArrow) Name() string { return i18n.T(i18n.Default, "name.ProgressArrow") }

func (ProgressArrow) Category() category.Category { return category.Items() }

// CycleGauge is the indicator of machines that work in a repeating cycle
// (auto harvester): a hollow ring filled in Step tenths, which
// turns over and over like a loading circle.
type CycleGauge struct{ Step int }

func (g CycleGauge) EncodeItem() (string, int16) {
	return fmt.Sprintf("skygear:cycle_%d", g.Step), 0
}

func (g CycleGauge) Name() string { return i18n.T(i18n.Default, "name.CycleGauge") }

func (CycleGauge) Category() category.Category { return category.Items() }

// FuelGauge is the indicator of the generator's window: a lightning bolt
// that empties from the top with the fuel left in the one burning, Step
// tenths full.
type FuelGauge struct{ Step int }

func (g FuelGauge) EncodeItem() (string, int16) {
	return fmt.Sprintf("skygear:fuel_%d", g.Step), 0
}

func (g FuelGauge) Name() string { return i18n.T(i18n.Default, "name.FuelGauge") }

func (FuelGauge) Category() category.Category { return category.Items() }

// CollectGauge is the indicator of the essence collector's window: a glass
// arrow that fills with essence over the collector's hand-out cycle, Step 0
// the step after a hand-out, or the empty arrow of a collector without a
// monster (CollectOff).
type CollectGauge struct{ Step int }

// CollectSteps is the number of CollectGauge steps of the cycle; CollectOff
// is the step of the idle arrow.
const (
	CollectSteps = 15
	CollectOff   = -1
)

func (g CollectGauge) EncodeItem() (string, int16) {
	if g.Step == CollectOff {
		return "skygear:collect_off", 0
	}
	return fmt.Sprintf("skygear:collect_%d", g.Step), 0
}

func (g CollectGauge) Name() string { return i18n.T(i18n.Default, "name.CollectGauge") }

func (CollectGauge) Category() category.Category { return category.Items() }

func (m Machine) Def() *Def { return Kinds[m.Kind] }

func (m Machine) EncodeItem() (string, int16) { return encodedName(m.Kind), 0 }

// encodedNames are the item names of the kinds, built once.
var encodedNames = func() map[string]string {
	names := make(map[string]string, len(Kinds))
	for k := range Kinds {
		names[k] = "skygear:" + k
	}
	return names
}()

func encodedName(kind string) string {
	if n, ok := encodedNames[kind]; ok {
		return n
	}
	return "skygear:" + kind
}

func (m Machine) EncodeBlock() (string, map[string]any) {
	if IsSieve(m.Kind) {
		return encodedName(m.Kind), map[string]any{SieveLookState: LookValue(m.MeshLook, m.Content, m.Fill)}
	}
	if m.Kind == KindLab && m.Content != 0 {
		return encodedName(m.Kind), map[string]any{TierState: m.labValue()}
	}
	if TierLook(m.Kind) {
		return encodedName(m.Kind), map[string]any{TierState: TierValue(m.Kind, m.Tier, m.Active)}
	}
	if AnimatedKinds[m.Kind] {
		return encodedName(m.Kind), map[string]any{activeState: activeValue(m.Active)}
	}
	if NetShaped(m.Kind) {
		return encodedName(m.Kind), map[string]any{NetShapeState: netShapeName(m.Shape)}
	}
	return encodedName(m.Kind), nil
}

func (m Machine) Hash() (uint64, uint64) {
	if NetShaped(m.Kind) {
		return m.Def().Hash, uint64(m.Shape)
	}
	if m.Kind == KindLab && m.Content != 0 {
		return m.Def().Hash, uint64(m.labIndex())
	}
	if m.Active || m.Tier > 0 {
		return m.Def().Hash, uint64(tierLookIndex(m.Kind, m.Tier, m.Active))
	}
	return m.Def().Hash, uint64(lookIndex(m.MeshLook, m.Content, m.Fill))
}

func (m Machine) Model() world.BlockModel {
	if NetShaped(m.Kind) {
		return netModel{netBoxes(m.Kind, m.Shape)}
	}
	return model.Solid{}
}

func (m Machine) Name() string {
	if m.State != nil {
		return tierTitle(i18n.Default, m.Def().Title(i18n.Default), m.State.Tier)
	}
	return m.Def().Title(i18n.Default)
}

func (Machine) Category() category.Category { return category.Items() }

// BreakInfo drops the machine and its contents.
func (m Machine) BreakInfo() block.BreakInfo {
	// A placed machine takes itself down when it was broken (Break): by a
	// player, or by an explosion. An item has no state and nothing to take
	// down.
	var broken func(cube.Pos, *world.Tx, item.User)
	if m.State != nil {
		broken = m.State.broken
	}
	return block.BreakInfo{
		Hardness: 1.5, BlastResistance: 6,
		BreakHandler: broken,
		Harvestable:  func(item.Tool) bool { return true },
		Effective:    blockmodel.WoodEffective(m.Kind == KindSieve),
		Drops: func(item.Tool, []item.Enchantment) []item.Stack {
			drops := []item.Stack{item.NewStack(Machine{Kind: m.Kind}, 1)}
			if m.State != nil {
				drops = append(drops, m.State.pending...)
			}
			if m.State != nil && m.State.Mesh != "" {
				drops = append(drops, item.NewStack(sgitem.Mesh{Tier: m.State.Mesh}, 1))
			}
			if m.State != nil {
				// the kits it was raised with come back
				for l := 1; l <= m.State.Tier; l++ {
					drops = append(drops, item.NewStack(sgitem.TierKit{Level: l}, 1))
				}
			}
			if m.State != nil {
				for _, slots := range [][]int{m.State.Def.Input, m.State.Def.Output, m.State.Def.Charge} {
					for _, s := range slots {
						if it, _ := m.State.Inv().Item(s); !it.Empty() {
							drops = append(drops, it)
						}
					}
				}
			}
			return drops
		},
	}
}

// EncodeNBT is the machine's saved state. A machine whose state is the
// blank state of its kind (as New makes it) saves only its id, as a machine
// with no state does: a machine item that went through a save or the client
// (DecodeNBT gives it a blank state) and one just dropped by breaking a
// machine then compare equal and stack (item.Stack.Comparable compares the
// NBT). DecodeNBT makes a blank state from the id alone.
func (m Machine) EncodeNBT() map[string]any {
	data := m.encodeState()
	if m.State != nil && reflect.DeepEqual(data, blankNBT(m.Kind)) {
		return map[string]any{"id": machineNBTID}
	}
	return data
}

// machineNBTID is the block entity id of the machines.
const machineNBTID = "SkyGearMachine"

// blankNBTs are the encoded blank states by kind (blankNBT).
var blankNBTs sync.Map

// blankNBT is the encoding of the state New makes for a machine of kind.
func blankNBT(kind string) map[string]any {
	if v, ok := blankNBTs.Load(kind); ok {
		return v.(map[string]any)
	}
	data := New(kind).encodeState()
	blankNBTs.Store(kind, data)
	return data
}

// encodeState is the machine's state as EncodeNBT saves it in full.
func (m Machine) encodeState() map[string]any {
	data := map[string]any{"id": machineNBTID}
	if m.State == nil {
		return data
	}
	var items []any
	for _, slots := range [][]int{m.State.Def.Input, m.State.Def.Output, m.State.Def.Charge} {
		for _, s := range slots {
			if it, _ := m.State.Inv().Item(s); !it.Empty() {
				nbt := item.WriteNBT(it, true)
				nbt["Slot"] = byte(s)
				items = append(items, nbt)
			}
		}
	}
	for i, it := range m.State.Legacy {
		nbt := item.WriteNBT(it, true)
		nbt["Slot"] = byte(legacySlot + i)
		items = append(items, nbt)
	}
	data["Items"] = items
	data["Progress"] = int32(m.State.Progress)
	data["Energy"] = int32(m.State.Energy)
	data["Unlimited"] = m.State.Unlimited
	data["Burn"] = int32(m.State.Burn)
	data["BurnMax"] = int32(m.State.burnMax)
	data["Mesh"] = m.State.Mesh
	data["Tier"] = int32(m.State.Tier)
	data["Mob"] = m.State.Mob
	data["Fluid"] = int32(m.State.Fluid)
	data["FluidAmt"] = int32(m.State.FluidAmt)
	data["Charges"] = int32(m.State.Charges)
	data["Boost"] = int32(m.State.Boost)
	for key, r := range map[string]int{"RangeX": m.State.RangeX, "RangeY": m.State.RangeY, "RangeZ": m.State.RangeZ} {
		if r > 0 {
			data[key] = int32(r)
		}
	}
	for key, o := range map[string]int{"OffsetX": m.State.OffsetX, "OffsetY": m.State.OffsetY, "OffsetZ": m.State.OffsetZ} {
		if o != 0 {
			data[key] = int32(o)
		}
	}
	data["Recipe"] = m.State.RecipeID
	if _, head := netHeads[m.Kind]; head || m.Kind == KindMiner {
		data["Facing"] = int32(m.State.Facing)
	}
	return data
}

func (m Machine) DecodeNBT(data map[string]any) any {
	n := New(m.Kind)
	n.Shape = m.Shape
	if f, ok := data["Facing"].(int32); ok && f >= 0 && f < 6 {
		n.State.Facing = cube.Face(f)
	}
	for key, r := range map[string]*int{"RangeX": &n.State.RangeX, "RangeY": &n.State.RangeY, "RangeZ": &n.State.RangeZ} {
		if v, ok := data[key].(int32); ok && v > 0 {
			*r = int(v)
		}
	}
	for key, o := range map[string]*int{"OffsetX": &n.State.OffsetX, "OffsetY": &n.State.OffsetY, "OffsetZ": &n.State.OffsetZ} {
		if v, ok := data[key].(int32); ok {
			*o = int(v)
		}
	}
	if f, ok := data["Fluid"].(int32); ok {
		n.State.Fluid = fluidnet.Kind(f)
	}
	if a, ok := data["FluidAmt"].(int32); ok {
		n.State.FluidAmt = int(a)
	}
	if mob, ok := data["Mob"].(string); ok {
		n.State.Mob = mob
	}
	if c, ok := data["Charges"].(int32); ok {
		n.State.Charges = int(c)
	}
	if id, ok := data["Recipe"].(string); ok {
		n.State.RecipeID = id
		if m.Kind == KindLab {
			n.State.Lab = machinerecipe.LabByKind(id)
		}
	}
	if mesh, ok := data["Mesh"].(string); ok {
		n.State.Mesh = mesh
	}
	if t, ok := data["Tier"].(int32); ok && tierable(m.Kind) {
		n.State.Tier = max(0, min(int(t), MaxTier))
		n.Tier = n.State.Tier
	}
	if p, ok := data["Progress"].(int32); ok {
		n.State.Progress = min(int(p), n.State.Def.Interval)
	}
	switch v := data["Unlimited"].(type) {
	case bool:
		n.State.Unlimited = v
	case uint8:
		n.State.Unlimited = v != 0
	}
	for key, dst := range map[string]*int{"Energy": &n.State.Energy, "Burn": &n.State.Burn, "BurnMax": &n.State.burnMax, "Boost": &n.State.Boost} {
		if v, ok := data[key].(int32); ok {
			*dst = int(v)
		}
	}
	items, _ := data["Items"].([]any)
	for _, v := range items {
		if nbt, ok := v.(map[string]any); ok {
			slot, _ := nbt["Slot"].(byte)
			it := item.ReadNBT(nbt, nil)
			switch {
			case n.State.Role(int(slot)) != RoleNone:
				_ = n.State.Inv().SetItem(int(slot), it)
			case !it.Empty():
				n.State.Legacy = append(n.State.Legacy, it)
			}
		}
	}
	if m.Kind == KindLab && n.State.Lab == nil {
		// saved before the essence was chosen on the screen: it brews what
		// its ingredients are for
		if r, _ := n.State.labClosest(); r != nil {
			n.State.SetLab(r)
		}
	}
	if m.Kind == KindLab {
		n.Content, n.Fill = labDisplay(n.State)
		n.Active = m.Active && n.Content != 0
	}
	// What was just loaded is what the chunk holds.
	n.State.dirty, n.State.saved = false, n.State.sig()
	return n
}

// Activate opens the machine window, or uses a sieve. A held tier kit or
// fairy hourglass is used on the machine instead.
func (m Machine) Activate(pos cube.Pos, _ cube.Face, tx *world.Tx, u item.User, ctx *item.UseContext) bool {
	p, ok := u.(*player.Player)
	s, ok2 := core.Of(tx)
	if !ok || !ok2 || !island.CanBuild(s, pos) || m.State == nil {
		return false
	}
	m.State.pos = pos
	if held, off := p.HeldItems(); !held.Empty() {
		if kit, ok := held.Item().(sgitem.TierKit); ok {
			UseKit(s, p, tx, pos, m, kit, held, off)
			return true
		}
		// A fairy hourglass winds the machine; one the machine does not take
		// leaves the click to the machine.
		if _, ok := held.Item().(sgitem.FairyHourglass); ok && m.State.WindHourglass() {
			ctx.SubtractFromCount(1)
			tx.PlaySound(pos.Vec3Centre(), sound.ItemAdd{})
			return true
		}
	}
	if IsSieve(m.Kind) {
		useSieve(s, p, tx, pos, m.State)
		return true
	}
	if c := m.State.Def.hooks.Click; c != nil && c(s, p, tx, pos) {
		return true
	}
	if m.Kind == KindLab {
		if !s.Debounced(p) {
			showLab(s, p, tx, pos, m.State)
		}
		return true
	}
	if m.State.Def.FluidCap > 0 {
		held, _ := p.HeldItems()
		if UseFluid(s, p, tx, pos, m, held, ctx) || m.State.Def.Marker == "" {
			return true
		}
	}
	if m.State.Def.Cell || m.State.Def.NoWindow {
		return false
	}
	if !s.Debounced(p) {
		ShowMachine(s, p, tx, pos, m.State)
	}
	return true
}

// InsertItems implements itemio.Inserter: a machine takes inputs through any
// face but the bottom, which is its output. The hand sieve holds one block
// (it needs its mesh), so it takes one only while it is empty, and its look
// follows.
func (m Machine) InsertItems(tx *world.Tx, pos cube.Pos, face cube.Face, st item.Stack) int {
	if m.State != nil && m.State.Def.hooks.Insert != nil {
		return m.State.Def.hooks.Insert(tx, pos, st)
	}
	if m.State == nil || len(m.State.Def.Input) == 0 || face == cube.FaceDown {
		return 0
	}
	if m.Kind == KindSieve {
		if _, _, filled := m.State.FirstInput(); filled || !m.State.Accepts(st) || !m.State.Insert(st) {
			return 0
		}
		showSieve(tx, pos, m.State)
		return 1
	}
	n := 0
	for n < st.Count() && m.State.Insert(st) {
		n++
	}
	return n
}

// PeekItems implements itemio.Extractor: the output leaves through any face
// (a hopper under the machine, a conduit anywhere); machines do not push it
// into their neighbours.
func (m Machine) PeekItems(tx *world.Tx, pos cube.Pos, _ cube.Face, want func(item.Stack) bool) item.Stack {
	if m.State != nil && m.State.Def.hooks.Peek != nil {
		return m.State.Def.hooks.Peek(tx, pos, want)
	}
	if m.State == nil {
		return item.Stack{}
	}
	for _, s := range m.State.Def.Output {
		if it, _ := m.State.Inv().Item(s); !it.Empty() && (want == nil || want(it)) {
			return it
		}
	}
	return item.Stack{}
}

// ExtractItems implements itemio.Extractor.
func (m Machine) ExtractItems(tx *world.Tx, pos cube.Pos, _ cube.Face, st item.Stack, n int) item.Stack {
	if m.State != nil && m.State.Def.hooks.Extract != nil {
		return m.State.Def.hooks.Extract(tx, pos, st, n)
	}
	if m.State == nil {
		return item.Stack{}
	}
	got := 0
	var out item.Stack
	for _, s := range m.State.Def.Output {
		it, _ := m.State.Inv().Item(s)
		if got >= n || it.Empty() || !it.Comparable(st) {
			continue
		}
		take := min(n-got, it.Count())
		_ = m.State.Inv().SetItem(s, it.Grow(-take))
		got += take
		out = it.Grow(got - it.Count())
	}
	return out
}

// Tick runs the machine.
func (m Machine) Tick(currentTick int64, pos cube.Pos, tx *world.Tx) {
	s, ok := core.Of(tx)
	if !ok {
		return
	}
	if m.State == nil {
		// Placed without going through the place handler.
		tx.SetBlock(pos, New(m.Kind), nil)
		return
	}
	if NetShaped(m.Kind) && (currentTick+int64(posHash(pos)))%40 == 0 {
		showNetShape(tx, pos, m)
	}
	st := m.State
	st.Sess, st.pos, st.Stuck, st.curTick = s, pos, stuckNone, currentTick
	factory := FactoryOf(s)
	st.Mon.seen, factory.lastTick = currentTick, currentTick
	factory.machines[pos] = st
	st.DrainLegacy()
	base := st.Reps()
	reps := base
	if st.hourglassable() {
		reps += climate.SnowReps(s, reps, currentTick) + st.HourglassReps(reps)
	}
	if st.Boost > 0 {
		st.Boost--
	}
	for i := range reps {
		st.free = i >= base
		full := st.Def.Interval > 1 && st.Progress >= st.Def.Interval
		before, at := st.worked, st.Progress
		runMachine(s, st, pos, tx)
		if full && st.Progress == 0 && st.Def.CycleOnReset {
			st.Done++
		}
		// a machine that is stuck or did nothing has nothing to repeat
		if st.Stuck != stuckNone || (st.worked == before && st.Progress == at) {
			break
		}
	}
	st.free = false
	st.countWork(tx, m.Kind, currentTick)
	st.pos = pos
	if st.Def.Animated {
		showActiveOf(tx, pos, m, st, currentTick)
	}
	st.persistState(currentTick, pos, tx)
	st.showRange(tx, pos)
	if st.Def.NoDisplay {
		if st.Def.Cell && st.Energy > 0 {
			network.Energy(s).AddSource(pos)
		}
		return
	}
	if IsSieve(m.Kind) {
		// The sieve shows its content and progress on the model.
		st.tickDisplay(currentTick+int64(posHash(pos)), true)
		showSieveOf(tx, pos, m, st)
		return
	}
	st.tickDisplay(currentTick+int64(posHash(pos)), false)
}

// tickDisplay keeps the window's progress arrow, energy gauge and info icon
// current, but only while someone has the window open: OpenWindow
// (prepareDisplay) brings them up to date when one opens. A sieve shows its
// progress on the model, so only the auto sieve has an arrow.
func (st *State) tickDisplay(currentTick int64, sieve bool) {
	if !st.storage.HasViewers() {
		return
	}
	if st.Def.ID == idLab && st.labShown != st.invVer {
		st.drawLabNeeds()
	}
	if currentTick%10 == 0 {
		st.ShowEnergy()
		st.showStop()
	}
	if !sieve || st.Def.autoSieve {
		st.ShowProgress()
	}
}

// prepareDisplay brings the display items up to date; a machine that worked
// unwatched did not keep them.
func (st *State) prepareDisplay() {
	st.ShownPct, st.shownEnergy, st.shownStop = -1, -1, -1
	st.ShowProgress()
	st.ShowEnergy()
	st.showStop()
	st.showButton()
}

// runMachine runs the work of a machine once.
func runMachine(s *core.Session, st *State, pos cube.Pos, tx *world.Tx) {
	st.waiting = ""
	switch st.Def.ID {
	case idCrusher:
		st.process(func(in item.Stack) []item.Stack {
			out, _ := CrusherOutput(in)
			if bonus, ok := CrusherBonusOf(in); ok {
				out = out.Grow(bonus.Count() * sgitem.CrusherBonus)
			}
			return []item.Stack{out}
		}, func(in item.Stack) []item.Stack {
			out, _ := CrusherOutput(in)
			if bonus, ok := CrusherBonusOf(in); ok {
				for range sgitem.CrusherBonus {
					if s.Rand.IntN(100) < sgitem.CrusherBonusChance {
						out = out.Grow(bonus.Count())
					}
				}
			}
			return []item.Stack{out}
		})
	case idGenerator:
		runGenerator(s, st, pos, tx)
	case idAlloy:
		st.runAlloy()
	case idSimulator:
		runSimulator(s, st)
	case idCrucible:
		st.runCrucible()
	case idWasher:
		st.runWasher()
	case idLavaGenerator:
		runLavaGenerator(s, st, pos)
	case idSolarGenerator:
		runSolar(s, st, pos, tx)
	case idHydroGenerator:
		runHydro(s, st, pos, tx)
	case idAutoSieve, idMagicSieve:
		runAutoSieve(s, st, pos, tx)
	case idMiner:
		runMiner(s, st, pos, tx)
	case idFurnace:
		st.runFurnace()
	case idVacuum:
		runVacuum(s, st, pos, tx)
	case idFeller:
		runFeller(s, st, pos, tx)
	case idCrafter:
		runCrafter(s, st)
	case idLab:
		st.runLab()
	default:
		if st.Def.hooks.Run != nil {
			st.Def.hooks.Run(s, st, pos, tx)
		}
	}
}

// process advances an input → output operation on accepted inputs.
// possible returns every product one input item may give; a completed
// operation waits until they all fit. roll, if not nil, picks the actual
// products (otherwise all possible ones are given).
func (st *State) process(possible, roll func(in item.Stack) []item.Stack) {
	if st.stuckOn {
		if st.stuckVer == st.invVer && st.Progress >= st.Def.Interval && st.curTick-st.stuckTick < stuckRecheck {
			st.Stuck = StuckOutput
			return
		}
		st.stuckOn = false
	}
	slot, in, ok := st.FirstInput()
	if !ok || !st.Accepts(in) {
		st.waiting = "monitor.reason.starved"
		if ok {
			st.waiting = "machine.wait.invalid"
		}
		st.Progress = 0
		return
	}
	if st.Progress < st.Def.Interval {
		st.TickWork()
		return
	}
	out := possible(in)
	if !st.RoomFor(out) {
		st.stuckOn, st.stuckVer, st.stuckTick = true, st.invVer, st.curTick
		return
	}
	if roll != nil {
		out = roll(in)
	}
	_ = st.Inv().SetItem(slot, in.Grow(-1))
	for _, it := range out {
		st.Emit(it)
	}
	st.Progress = 0
}

// Mineable reports whether the auto miner may mine b: natural blocks only,
// never machines, cores, drawers or other block entities.
func Mineable(b world.Block) (block.BreakInfo, bool) {
	if _, ok := b.(block.Air); ok || b == nil {
		return block.BreakInfo{}, false
	}
	if _, ok := b.(world.NBTer); ok {
		return block.BreakInfo{}, false
	}
	if _, ok := b.(world.Liquid); ok {
		return block.BreakInfo{}, false
	}
	br, ok := b.(block.Breakable)
	if !ok {
		return block.BreakInfo{}, false
	}
	info := br.BreakInfo()
	if info.Hardness < 0 || info.Harvestable == nil || !info.Harvestable(minerTool) {
		return block.BreakInfo{}, false
	}
	return info, true
}

// runMiner mines the block it faces (the one clicked to place it, the block
// below otherwise) every interval while the drops fit.
func runMiner(s *core.Session, st *State, pos cube.Pos, tx *world.Tx) {
	below := pos.Side(st.Facing)
	info, ok := Mineable(tx.Block(below))
	if !ok {
		st.waiting = "machine.wait.mine"
		if st.cracking {
			viewCrack(tx, below, block.StopCrackAction{})
			st.cracking = false
		}
		st.Progress = 0
		return
	}
	if !st.cracking {
		// Players nearby see the block crack as if a player mined it.
		viewCrack(tx, below, block.StartCrackAction{BreakTime: time.Duration(st.Def.Interval-st.Progress) * time.Second / 20})
		st.cracking = true
	}
	if st.Progress < st.Def.Interval {
		st.TickWork()
		return
	}
	var drops []item.Stack
	if info.Drops != nil {
		drops = info.Drops(minerTool, nil)
	}
	if !st.RoomFor(drops) {
		return
	}
	viewCrack(tx, below, block.StopCrackAction{})
	st.cracking = false
	mined := tx.Block(below)
	tx.SetBlock(below, nil, nil)
	tx.AddParticle(below.Vec3Centre(), particle.BlockBreak{Block: mined})
	for _, it := range drops {
		st.Emit(it)
	}
	st.Progress = 0
	st.Done++
}

// viewCrack shows a block crack action to the players viewing pos.
func viewCrack(tx *world.Tx, pos cube.Pos, a world.BlockAction) {
	for _, v := range tx.Viewers(pos.Vec3Centre()) {
		v.ViewBlockAction(pos, a)
	}
}

// Place sets up a placed machine with a fresh state. b is the block that was
// placed. One a machine item placed says which face the item was used on
// (UseOnBlock): a network attachment or a miner faces that block. A machine
// placed any other way faces its default.
func Place(s *core.Session, p *player.Player, tx *world.Tx, pos cube.Pos, b Machine) {
	kind := b.Kind
	m := New(kind)
	account.Grant(p, achievement.FirstMachine)
	achievement.Count(p, "machine_place", 1)
	achievement.Count(p, "place_"+kind, 1)
	if m.Kind != KindSieve {
		progress.Advance(s, tx, advancement.Machine)
	}
	if _, head := netHeads[kind]; (head || kind == KindMiner) && b.clicked {
		m.State.Facing = b.placedOn.Opposite()
	}
	tx.Defer(func(tx *world.Tx) {
		if NetShaped(kind) {
			m.Shape = netShapeAt(tx, pos, m)
		}
		tx.SetBlock(pos, m, nil)
	})
}

// Break takes down a machine that was broken: the monitor forgets it, its
// windows close and the feature that owns its kind is told (Behaviour.Broken).
// The machine's BreakInfo calls it when the block is gone.
func Break(s *core.Session, tx *world.Tx, pos cube.Pos, m Machine) {
	delete(FactoryOf(s).machines, pos)
	if m.State != nil {
		m.State.storage.CloseAll()
	}
	if broken := m.Def().hooks.Broken; broken != nil {
		broken(s, tx, pos)
	}
}

func Item(kind string) item.Stack { return item.NewStack(Machine{Kind: kind}, 1) }

// UseOnBlock implements item.UsableOnBlock: a machine item places its block
// where Dragonfly places a block item (in the clicked block if that gives
// way, else beside the clicked face) and hands the placement the face it was
// used on (Place).
func (m Machine) UseOnBlock(pos cube.Pos, face cube.Face, _ mgl64.Vec3, tx *world.Tx, user item.User, ctx *item.UseContext) bool {
	at := pos
	if r, ok := tx.Block(at).(block.Replaceable); !ok || !r.ReplaceableBy(m) {
		at = pos.Side(face)
	}
	if r, ok := tx.Block(at).(block.Replaceable); !ok || !r.ReplaceableBy(m) || at.OutOfBounds(tx.Range()) {
		return false
	}
	placer, ok := user.(block.Placer)
	if !ok {
		return false
	}
	m.clicked, m.placedOn = true, face
	placer.PlaceBlock(at, m, ctx)
	return ctx.CountSub > 0
}

// WindHourglass implements sgitem.HourglassWound: the hourglass of a sneaking
// player, whose click Dragonfly does not hand to Activate, winds the machine
// through the item.
func (m Machine) WindHourglass(pos cube.Pos, tx *world.Tx) bool {
	s, ok := core.Of(tx)
	return ok && island.CanBuild(s, pos) && m.State != nil && m.State.WindHourglass()
}
