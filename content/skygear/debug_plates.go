package skygear

import (
	"github.com/df-mc/dragonfly/server/cmd"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/presentkim/skygear/content/skygear/conduit"
)

// debugPlates prints how many connector plate entities the save keeps and how
// many sides draw nothing and so have none, for measuring the conduit
// rendering plan (docs/plans/2026-12-17-conduit-ports.spec.md).
type debugPlates struct {
	adminBase
	Sub cmd.SubCommand `cmd:"plates"`
}

func (c debugPlates) Run(src cmd.Source, o *cmd.Output, tx *world.Tx) {
	if _, s, ok := c.session(src, o, tx); ok {
		st := conduit.PlateStatsOf(s.Session, tx)
		o.Printf("plates live=%d hidden=%d spawned=%d replaced=%d removed=%d", st.Live, st.Hidden, st.Spawned, st.Replaced, st.Removed)
		o.Printf("bundles by plates 1..6: %v grouped(A)=%d single+free layer(B)=%d", st.PerBundle[1:], st.Grouped, st.SingleFree)
	}
}
