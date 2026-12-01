package game

import (
	"fmt"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/sebastianluczak/sta/internal/drive"
)

// defaultResolution is the fixed render scale: the screen is drawn at
// drive.Width*defaultResolution by drive.Height*defaultResolution. It no longer
// changes at runtime; the plus and minus keys zoom the camera instead.
const defaultResolution = 4

const titleRefreshTicks = drive.TicksPerSecond / 2

// windowTitle reports the clock and frame rate for the title bar.
func windowTitle(fps float64, hour float64) string {
	return fmt.Sprintf("sta | %s | %.0f FPS", formatClock(hour), fps)
}

// updateTitle keeps the title bar current.
func (g *Game) updateTitle() {
	g.ticks++
	if g.ticks%titleRefreshTicks == 0 {
		ebiten.SetWindowTitle(windowTitle(ebiten.ActualFPS(), g.hour))
	}
}
