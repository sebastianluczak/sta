package game

import (
	"image"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/sabre-internal/personal.sebastian-luczak1-ctr/sta/internal/drive"
)

const (
	// minZoom is the camera scale at top speed; 1 is the pixel-perfect view at rest.
	minZoom = 0.55
	// Per-tick easing: the view pulls back quickly when speeding up and settles in slowly.
	zoomOutRate = 0.04
	zoomInRate  = 0.02
	zoomSnap    = 0.002
)

// worldFilter picks how the pixel-art world is scaled to the screen. Whole-number scales stay perfectly crisp and
// other magnifications keep their hard pixel edges rather than smearing them; only a shrunken view, which has
// more art pixels than screen pixels, is smoothed.
func worldFilter(scale float64) ebiten.Filter {
	switch {
	case scale < 1:
		return ebiten.FilterLinear
	case math.Abs(scale-math.Round(scale)) < 0.005:
		return ebiten.FilterNearest
	default:
		return ebiten.FilterPixelated
	}
}

// zoomForSpeed maps a signed speed to a camera scale between 1 and minZoom.
func zoomForSpeed(speed float64) float64 {
	t := min(1, math.Abs(speed)/drive.MaxSpeed)
	return 1 - (1-minZoom)*t*t*(3-2*t)
}

// easeZoom moves the current scale one tick toward the target, snapping once it is close.
func easeZoom(current, target float64) float64 {
	rate := zoomOutRate
	if target > current {
		rate = zoomInRate
	}
	next := current + (target-current)*rate
	if math.Abs(target-next) < zoomSnap {
		return target
	}
	return next
}

// cameraView is the camera for one frame: the world-to-screen scale, the screen's centre and the world area in view.
type cameraView struct {
	zoom             float64
	centerX, centerY float64
	visible          image.Rectangle // Padded, so props whose shadows or glows reach into view are not skipped.
}

// newCameraView centres the camera on the car, with room around the screen for things that reach into it.
func newCameraView(car drive.Car, zoom float64, screen image.Rectangle) cameraView {
	centerX, centerY := float64(screen.Dx())/2, float64(screen.Dy())/2
	halfW, halfH := centerX/zoom, centerY/zoom
	const pad = 80
	return cameraView{
		zoom:    zoom,
		centerX: centerX,
		centerY: centerY,
		visible: image.Rect(
			int(car.X-halfW)-pad, int(car.Y-halfH)-pad,
			int(car.X+halfW)+pad, int(car.Y+halfH)+pad,
		),
	}
}
