package world

import (
	"testing"

	"github.com/df-mc/dragonfly/server/block/cube"
)

// TestEntitiesWithinOfType checks that the typed query yields only entities
// of the asked type in the box. skygear patch
func TestEntitiesWithinOfType(t *testing.T) {
	w := Config{Synchronous: true}.New()
	defer w.Close()
	addCols(w, 1, false)
	spawnAt(w, transientType{})
	want := spawnAt(w, testEntityType{})
	<-w.exec(func(tx *Tx) {
		box := cube.Box(0, 0, 0, 4, 8, 4)
		n := 0
		for e := range tx.EntitiesWithinOfType(box, testEntityType{}) {
			n++
			if e.H() != want {
				t.Error("yielded an entity of another type")
			}
		}
		if n != 1 {
			t.Errorf("got %d entities, want 1", n)
		}
		all := 0
		for range tx.EntitiesWithin(box) {
			all++
		}
		if all != 2 {
			t.Errorf("EntitiesWithin got %d entities, want 2", all)
		}
	})
}
