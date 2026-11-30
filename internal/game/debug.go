package game

import (
	"image"
	"math"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
)

const (
	// graphMaxMs is the frame time at the top of the graph: two frames at 60 FPS.
	graphMaxMs = 2000.0 / 60
	// targetMs is the frame time of a steady 60 FPS, drawn as a line across the graph.
	targetMs = 1000.0 / 60
)

// frameCounts is how many things the last frame drew, for the overlay.
type frameCounts struct{ roofs, vehicles, trees, particles int }

// debugSnapshot gathers every figure the overlay shows from the game and the engine.
func (g *Game) debugSnapshot(screen *ebiten.Image) debugSnapshot {
	samples := g.perf.samples()
	interval, busy := averages(samples, 60)
	frame := interval
	if fps := ebiten.ActualFPS(); frame == 0 && fps > 0 {
		frame = 1000 / fps
	}
	b := screen.Bounds()
	return debugSnapshot{
		FPS: ebiten.ActualFPS(), TPS: ebiten.ActualTPS(),
		FrameMs: frame, WorstMs: worst(samples),
		UpdateMs: g.perf.updateMs, SimMs: g.perf.simMs, DrawMs: g.perf.drawMs,
		BusyPercent: busyShare(interval, busy), IdleMs: max(0, interval-busy),
		Library: g.perf.gpu.GraphicsLibrary.String(),
		VRAMMB:  float64(g.perf.gpu.TotalGPUImageMemoryUsageInBytes) / (1 << 20),
		HeapMB:  float64(g.perf.mem.HeapAlloc) / (1 << 20),
		GCCount: g.perf.mem.NumGC, GCPauseMs: lastGCPauseMs(&g.perf.mem),
		VSync:   ebiten.IsVsyncEnabled(),
		RenderW: b.Dx(), RenderH: b.Dy(), Scale: g.resolution,
		Peds: len(g.sim.Pedestrians()), Cars: len(g.sim.Traffic()), Parked: len(g.sim.Parked()),
		Roofs: g.counts.roofs, Vehicles: g.counts.vehicles, Trees: g.counts.trees, Particles: g.counts.particles,
	}
}

// drawDebug draws the performance overlay, if F3 has switched it on.
func (g *Game) drawDebug(screen *ebiten.Image) {
	if !g.perf.enabled {
		return
	}
	g.perf.refreshSlow(time.Now())
	h := g.newHUD(screen, skyAt(g.hour))
	h.debugCard(g.debugSnapshot(screen), g.perf.samples())
}

// frameColour rates a frame time: teal while it holds 60 FPS, amber when it slips and pink when it stutters.
func frameColour(ms float64) (r, gr, b uint8) {
	switch {
	case ms <= targetMs*1.05:
		return menuTeal.R, menuTeal.G, menuTeal.B
	case ms <= 25:
		return menuAmber.R, menuAmber.G, menuAmber.B
	default:
		return menuPink.R, menuPink.G, menuPink.B
	}
}

// clockCardHeight is how tall the clock card is: the time, then the part of the day and clock speed, then how long the
// player has lived. The cards stacked under it start below this, and clockCard draws itself to this height, so they
// cannot fall out of step.
func (h *hud) clockCardHeight() float64 { return 2*h.pad + h.clock + 2*(h.gap*0.5+h.label) }

// debugCard is the performance overlay: the figures, then a graph of recent frame times.
func (h *hud) debugCard(snap debugSnapshot, samples []frameSample) {
	lines := snap.lines()
	columns := 0
	for _, line := range lines {
		columns = max(columns, len(line))
	}
	title := "DEBUG  F3"
	rowH := h.label * 1.35
	graphH := h.label * 5
	width := float64(columns)*h.label + 2*h.pad
	height := 2*h.pad + rowH*float64(len(lines)+1) + h.gap*0.4 + graphH + h.gap*0.4 + h.label
	x, y := h.margin, h.margin+h.clockCardHeight()+h.gap*0.6
	if wanted := h.wantedCardHeight(); wanted > 0 {
		y += wanted + h.gap*0.6
	}
	h.panel(rect(x, y, width, height), menuTeal, 1)

	h.text(title, h.label, x+h.pad, y+h.pad, menuTeal)
	for i, line := range lines {
		h.text(line, h.label, x+h.pad, y+h.pad+rowH*float64(i+1), hudBright)
	}

	gx, gy := x+h.pad, y+h.pad+rowH*float64(len(lines)+1)+h.gap*0.4
	gw := width - 2*h.pad
	fill(h.dst, rect(gx, gy, gw, graphH), fade(hudBright, 0.06))
	barW := gw / perfHistory
	offset := float64(perfHistory-len(samples)) * barW
	for i, s := range samples {
		bx := gx + offset + float64(i)*barW
		wide := math.Max(1, math.Ceil(barW))
		total := min(1, s.interval/graphMaxMs) * graphH
		r, gr, b := frameColour(s.interval)
		fill(h.dst, rect(bx, gy+graphH-total, wide, total), fade(rgba(r, gr, b), 0.55))
		busy := min(1, s.busy/graphMaxMs) * graphH
		fill(h.dst, rect(bx, gy+graphH-busy, wide, busy), fade(hudBright, 0.9))
	}
	line := gy + graphH - targetMs/graphMaxMs*graphH
	fill(h.dst, image.Rect(int(gx), int(line), int(gx+gw), int(line)+h.u), fade(menuAmber, 0.8))
	h.text("BARS FRAME  WHITE CPU  LINE 60", h.label*0.5, gx, gy+graphH+h.gap*0.4, hudDim)
}
