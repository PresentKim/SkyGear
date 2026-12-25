package wand

import (
	"github.com/df-mc/dragonfly/server/world"
	"github.com/presentkim/skygear/content/skygear/core"
	"github.com/presentkim/skygear/content/skygear/preview"
)

// Feature is the wand feature, listed in the game's feature list.
var Feature = &core.Feature{Name: "wand", Entities: []world.EntityType{preview.GhostType}, Setup: subscribe}
