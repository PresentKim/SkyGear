package conduit

import (
	"github.com/df-mc/dragonfly/server/block"
	"github.com/df-mc/dragonfly/server/block/customblock"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/presentkim/skygear/content/skygear/blockmodel"
)

// legacyBundle is a bundle in a save written when every bundle was the one
// state skygear:conduit_node, drawn by an entity. LoadColumn sets it
// again as its Bundle, which picks the state of its look.
type legacyBundle struct{ b Bundle }

var legacyBundleHash = block.NextHash()

func (legacyBundle) EncodeBlock() (string, map[string]any) { return "skygear:conduit_node", nil }

func (legacyBundle) Hash() (uint64, uint64) { return legacyBundleHash, 0 }

func (l legacyBundle) Model() world.BlockModel { return l.b.Model() }

func (legacyBundle) Properties() customblock.Properties {
	return customblock.Properties{
		Geometry:     "geometry.skygear_conduit_node",
		Textures:     map[string]customblock.Material{"*": blockmodel.AlphaMaterial("skygear_conduit_node")},
		SelectionBox: BundleClientBox,
		CollisionBox: BundleClientBox,
	}
}

func (l legacyBundle) EncodeNBT() map[string]any { return l.b.EncodeNBT() }

func (legacyBundle) DecodeNBT(data map[string]any) any {
	return legacyBundle{Bundle{}.DecodeNBT(data).(Bundle)}
}
