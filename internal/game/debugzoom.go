package game

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

const (
	// debugZoomMin and debugZoomMax bound the debug camera zoom, a multiplier on
	// top of the speed zoom. Out past the island at one end, right down to the
	// pavement at the other.
	debugZoomMin = 0.25
	debugZoomMax = 8.0
	// debugZoomStep is how much one press of plus or minus moves the zoom.
	debugZoomStep = 1.2
)

// stepDebugZoom moves the debug zoom by a factor, staying within range.
func stepDebugZoom(current, direction float64) float64 {
	next := current
	if direction > 0 {
		next *= debugZoomStep
	} else if direction < 0 {
		next /= debugZoomStep
	}
	return min(debugZoomMax, max(debugZoomMin, next))
}

// updateDebugZoom applies the zoom keys: plus zooms in, minus zooms out, and
// shift-0 puts the zoom back to normal.
func (g *Game) updateDebugZoom() {
	direction := 0
	if inpututil.IsKeyJustPressed(ebiten.KeyEqual) || inpututil.IsKeyJustPressed(ebiten.KeyNumpadAdd) {
		direction++
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyMinus) || inpututil.IsKeyJustPressed(ebiten.KeyNumpadSubtract) {
		direction--
	}
	if direction != 0 {
		g.debugZoom = stepDebugZoom(g.debugZoom, float64(direction))
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyDigit0) && ebiten.IsKeyPressed(ebiten.KeyShift) {
		g.debugZoom = 1
	}
}
