// Package perf measures the server load (world tick timing, process CPU and
// memory) and formats it as sidebar lines for operators.
package perf

import (
	"fmt"
	"runtime"
	"runtime/metrics"
	"sync"
	"time"

	"github.com/df-mc/dragonfly/server/world"
	"github.com/presentkim/skygear/common/i18n"
)

// Process is the load of the server process.
type Process struct {
	// CPU is the CPU time used over the last sample, in percent of one
	// core (200 = two cores busy). CPUOK is false where it is not measured.
	CPU   float64
	CPUOK bool
	// HeapMB is the memory held by live Go objects.
	HeapMB float64
	// Goroutines is the number of goroutines.
	Goroutines int
}

var (
	mu       sync.Mutex
	last     Process
	lastAt   time.Time
	lastCPU  time.Duration
	cpuKnown bool
)

// ProcessStats samples the process at most once a second and returns the
// latest sample.
func ProcessStats() Process {
	mu.Lock()
	defer mu.Unlock()
	now := time.Now()
	if !lastAt.IsZero() && now.Sub(lastAt) < time.Second {
		return last
	}
	// skygear perf P9: runtime/metrics reads the heap without a stop-the-world.
	heap := []metrics.Sample{{Name: "/memory/classes/heap/objects:bytes"}}
	metrics.Read(heap)
	var heapBytes uint64
	if heap[0].Value.Kind() == metrics.KindUint64 {
		heapBytes = heap[0].Value.Uint64()
	}
	p := Process{HeapMB: float64(heapBytes) / (1 << 20), Goroutines: runtime.NumGoroutine()}
	if used, ok := cpuTime(); ok {
		if cpuKnown && !lastAt.IsZero() {
			p.CPU = float64(used-lastCPU) / float64(now.Sub(lastAt)) * 100
			p.CPUOK = true
		}
		lastCPU, cpuKnown = used, true
	}
	last, lastAt = p, now
	return last
}

// loadColour colours a share of the 50ms tick budget.
func loadColour(load float64) string {
	switch {
	case load < 0.5:
		return "§a"
	case load < 1:
		return "§e"
	default:
		return "§c"
	}
}

// Line returns the server load as seen from w in one short line for the
// HUD's top left: the tick rate, the share of the 50ms tick budget used,
// the average and longest tick time of the last 5 seconds and the memory of
// live Go objects.
func Line(w *world.World) string {
	t := w.TickStats()
	load := float64(t.MSPT) / float64(time.Second/20)
	tpsColour := "§a"
	if t.TPS < 19 {
		tpsColour = "§e"
	}
	if t.TPS < 15 {
		tpsColour = "§c"
	}
	return fmt.Sprintf(i18n.T(i18n.Default, "perf.line"),
		tpsColour, t.TPS, loadColour(load), load*100, ms(t.MSPT), ms(t.MaxMSPT), ProcessStats().HeapMB)
}

// shown are the players (by name) who turned the load line on
// (/sgadmin tps).
var (
	shownMu sync.Mutex
	shown   = map[string]bool{}
)

// Toggle turns the load line on or off for the player of the name and
// reports whether it is now on.
func Toggle(name string) bool {
	shownMu.Lock()
	defer shownMu.Unlock()
	shown[name] = !shown[name]
	if !shown[name] {
		delete(shown, name)
	}
	return shown[name]
}

// Shown reports whether the player of the name turned the load line on.
func Shown(name string) bool {
	shownMu.Lock()
	defer shownMu.Unlock()
	return shown[name]
}

func ms(d time.Duration) string {
	return fmt.Sprintf("%.1fms", float64(d)/float64(time.Millisecond))
}

// Client is what a player's client last reported of its own frame rate
// (ServerBoundDiagnostics), about once a second. Dragonfly notes that only
// clients with "Enable Client Diagnostics" on in the Creator settings send
// it; whether others do is not checked. The client fills it in, so it is for operators to read and never a ground for judging a
// player.
type Client struct {
	// FPS is the client's average frames per second.
	FPS float64
	// RenderMS is the client's average render time of a frame.
	RenderMS float64
	// At is when the report came.
	At time.Time
}

// clientStale is how old a report may be before ClientLine stops showing
// it: the client stopped sending (the setting was turned off).
const clientStale = 5 * time.Second

var (
	clientsMu sync.Mutex
	clients   = map[string]Client{}
)

// SetClient keeps the latest report of the player of the name.
func SetClient(name string, fps, renderMS float64) {
	clientsMu.Lock()
	clients[name] = Client{FPS: fps, RenderMS: renderMS, At: time.Now()}
	clientsMu.Unlock()
}

// ClientOf returns the latest report of the player of the name, if any.
func ClientOf(name string) (Client, bool) {
	clientsMu.Lock()
	defer clientsMu.Unlock()
	c, ok := clients[name]
	return c, ok
}

// ForgetClient drops the report of the player of the name (it left).
func ForgetClient(name string) {
	clientsMu.Lock()
	delete(clients, name)
	clientsMu.Unlock()
}

// ClientLine returns the frame rate the player of the name reported, in one
// short line under the load line, or "" without a recent report. The
// numbers are rounded so the line, which goes out only when it changes, is
// not sent again for every small change.
func ClientLine(name string) string {
	c, ok := ClientOf(name)
	if !ok || time.Since(c.At) > clientStale {
		return ""
	}
	colour := "§a"
	if c.FPS < 50 {
		colour = "§e"
	}
	if c.FPS < 30 {
		colour = "§c"
	}
	return fmt.Sprintf(i18n.T(i18n.Default, "perf.client"), colour, c.FPS, c.RenderMS)
}
