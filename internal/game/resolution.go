package game

import (
	"fmt"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/sabre-internal/personal.sebastian-luczak1-ctr/sta/internal/drive"
)

const (
	minResolution     = 1 // Render scale 1 is the native 384x256 pixel-art size.
	maxResolution     = 4
	defaultResolution = maxResolution
	titleRefreshTicks = drive.TicksPerSecond / 2
)

// stepResolution moves the render scale by delta, staying within the supported range.
func stepResolution(current, delta int) int {
	return min(maxResolution, max(minResolution, current+delta))
}

// windowTitle reports the clock, frame rate and render resolution for the title bar.
func windowTitle(fps float64, scale int, hour float64) string {
	return fmt.Sprintf("sta | %s | %.0f FPS | %dx%d", formatClock(hour), fps, drive.Width*scale, drive.Height*scale)
}

// updateResolution applies the resolution keys and keeps the title bar current.
func (g *Game) updateResolution() {
	delta := 0
	if inpututil.IsKeyJustPressed(ebiten.KeyEqual) || inpututil.IsKeyJustPressed(ebiten.KeyNumpadAdd) {
		delta++
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyMinus) || inpututil.IsKeyJustPressed(ebiten.KeyNumpadSubtract) {
		delta--
	}
	next := stepResolution(g.resolution, delta)
	changed := next != g.resolution
	g.resolution = next

	g.ticks++
	if changed || g.ticks%titleRefreshTicks == 0 {
		ebiten.SetWindowTitle(windowTitle(ebiten.ActualFPS(), g.resolution, g.hour))
	}
}
