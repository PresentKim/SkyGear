package machine

import (
	"fmt"
	"slices"

	"github.com/df-mc/dragonfly/server/block/customblock"
	"github.com/presentkim/skygear/content/skygear/blockmodel"
	"github.com/presentkim/skygear/content/skygear/sgitem"
)

// Preserve the original tier values 0..7. Append sorted values for the
// flask so the client and server agree on the single state's runtime IDs.
const labLevels = 6
const labFinishes = (MaxTier + 1) * 2

// Keep this ordering stable even when the research tree changes.
var labPigments = [...]string{
	sgitem.EssenceEngineering, sgitem.EssenceAlchemy, sgitem.EssenceFarming,
	sgitem.EssenceHunting, sgitem.EssenceMagic,
}

func labLooks() []Machine {
	looks := make([]Machine, 0, labFinishes*labLevels*len(labPigments))
	for pigment := range labPigments {
		for fill := 1; fill <= labLevels; fill++ {
			for tier := 0; tier <= MaxTier; tier++ {
				for _, active := range []bool{false, true} {
					looks = append(looks, Machine{Kind: KindLab, Content: pigment + 1, Fill: fill, Tier: tier, Active: active})
				}
			}
		}
	}
	return looks
}

func (m Machine) labIndex() int {
	return ((m.Content-1)*labLevels+m.Fill)*labFinishes + tierLookIndex(KindLab, m.Tier, m.Active)
}

func (m Machine) labValue() string { return fmt.Sprintf("f%03d", m.labIndex()) }

func (m Machine) labProperties() customblock.Properties {
	props := lookProperties(KindLab, m.Tier, m.Active)
	name := fmt.Sprintf("skygear_flask_%s_%d", labPigments[m.Content-1], m.Fill)
	if m.Active {
		name += "_on"
	}
	props.Textures["liquid"] = blockmodel.AlphaMaterial(name)
	return props
}

// Selection primes a single colored line. The cycle, including accelerated
// work and output stalls, owns the level. Never advance it from wall time.
func labDisplay(st *State) (pigment, level int) {
	if st.Lab == nil || st.Lab.Ticks <= 0 {
		return 0, 0
	}
	pigment = slices.Index(labPigments[:], st.Lab.Out.Kind) + 1
	if pigment == 0 {
		return 0, 0
	}
	ticks := st.Lab.Ticks
	return pigment, max(1, (min(ticks, max(0, st.Progress))*labLevels+ticks-1)/ticks)
}
