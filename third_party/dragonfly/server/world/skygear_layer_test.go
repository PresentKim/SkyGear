package world

import (
	"testing"

	"github.com/df-mc/dragonfly/server/block/cube"
)

// skygear patch: a block on the second layer that is not a liquid stays where
// SetSecondLayer put it.
func TestSecondLayerKeptBySetBlock(t *testing.T) {
	c := &hookCounter{}
	w := hookWorld(NopProvider{}, nil)
	defer w.Close()
	pos := cube.Pos{1, 64, 1}
	air := w.conf.Blocks.Air()
	<-w.exec(func(tx *Tx) {
		tx.SetBlock(pos, hookBlock{c: c, v: 1}, nil)
		tx.SetSecondLayer(pos, hookBlock{})
		if _, ok := tx.SecondLayer(pos).(hookBlock); !ok {
			t.Fatalf("second layer %#v, want the block", tx.SecondLayer(pos))
		}
		tx.SetBlock(pos, hookBlock{c: c, v: 2}, nil)
		if _, ok := tx.SecondLayer(pos).(hookBlock); !ok {
			t.Fatalf("second layer %#v after a SetBlock, want the block", tx.SecondLayer(pos))
		}
		tx.SetBlock(pos, air, nil)
		if got := tx.Block(pos); got != air {
			t.Fatalf("first layer %#v after setting air, want air", got)
		}
		if _, ok := tx.SecondLayer(pos).(hookBlock); !ok {
			t.Fatalf("second layer %#v after setting air, want the block", tx.SecondLayer(pos))
		}
		tx.SetSecondLayer(pos, nil)
		if got := tx.SecondLayer(pos); got != air {
			t.Fatalf("second layer %#v after clearing, want air", got)
		}
	})
}
