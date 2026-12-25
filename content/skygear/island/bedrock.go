package island

import (
	"github.com/df-mc/dragonfly/server/block"
	"github.com/df-mc/dragonfly/server/block/cube"
	"github.com/df-mc/dragonfly/server/world"
)

// BedrockY is the Y level of the bedrock under the starting island.
const BedrockY = IslandY - 3

// IsBedrock reports whether the starting island has bedrock at (x, z): the
// middle 2×2 blocks of the starting chunk, so the chunk stays symmetric.
func IsBedrock(x, z int) bool {
	return (x == Centre-1 || x == Centre) && (z == Centre-1 || z == Centre)
}

// oldBedrock are the lowest x and z of the 3×3 bedrock of older saves: in the
// middle of the starting chunk, and at the origin for the oldest ones.
var oldBedrock = [...]int{Centre - 1, 0}

// CentreBedrock leaves the bedrock of an older save's island only where
// IsBedrock says. The rest becomes dirt, so nothing built on it is left over a
// hole. A middle block without bedrock (the oldest saves) gets it unless
// something is built there. An island that is already right is not changed.
func CentreBedrock(tx *world.Tx) {
	moved := false
	for _, low := range oldBedrock {
		for x := low; x < low+3; x++ {
			for z := low; z < low+3; z++ {
				pos := cube.Pos{x, BedrockY, z}
				if _, ok := tx.Block(pos).(block.Bedrock); ok && !IsBedrock(x, z) {
					tx.SetBlock(pos, block.Dirt{}, nil)
					moved = true
				}
			}
		}
	}
	if !moved {
		return
	}
	for x := Centre - 1; x <= Centre; x++ {
		for z := Centre - 1; z <= Centre; z++ {
			pos := cube.Pos{x, BedrockY, z}
			switch tx.Block(pos).(type) {
			case block.Air, block.Dirt:
				tx.SetBlock(pos, block.Bedrock{}, nil)
			}
		}
	}
}
