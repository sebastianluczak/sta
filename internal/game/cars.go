package game

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/sebastianluczak/sta/internal/drive"
)

// The body styles, in the order the simulation numbers them.
const (
	modelSedan = iota
	modelHatch
	modelVan
	modelSports
	modelPickup
	modelWagon
	modelCompact
)

// taxiColour is the index in vehicleBodies of the yellow that sedans wear as taxis.
const taxiColour = 5

// rowShade darkens the sides of a body and lights its spine, so a flat colour reads as a rounded roof and bonnet.
var rowShade = [8]float64{0.78, 0.90, 1.04, 1.10, 1.10, 1.04, 0.88, 0.74}

var (
	rubber         = color.NRGBA{R: 11, G: 16, B: 28, A: 255}
	glassColour    = color.NRGBA{R: 40, G: 48, B: 76, A: 255}
	glassSheen     = color.NRGBA{R: 64, G: 78, B: 112, A: 255}
	glassHighlight = color.NRGBA{R: 140, G: 160, B: 200, A: 255}
)

// carCanvas is a car sprite being painted, remembering which pixels are body paint so stripes can follow it.
type carCanvas struct {
	img  *image.NRGBA
	body [carHeight][carWidth]bool
}

func (c *carCanvas) set(x, y int, ink color.NRGBA) {
	if image.Pt(x, y).In(c.img.Bounds()) {
		c.img.SetNRGBA(x, y, ink)
	}
}

func (c *carCanvas) rect(x0, y0, x1, y1 int, ink color.NRGBA) {
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			c.set(x, y, ink)
			if image.Pt(x, y).In(c.img.Bounds()) {
				c.body[y][x] = false
			}
		}
	}
}

// paint fills a rectangle with body paint, shaded row by row and a little lighter if it is part of the roof.
func (c *carCanvas) paint(x0, y0, x1, y1 int, paint color.RGBA, lift float64) {
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			shade := rowShade[y-1] * lift
			if x == 1 || x == carWidth-2 {
				shade *= 0.88
			}
			c.set(x, y, scale(paint, shade))
			c.body[y][x] = true
		}
	}
}

// glass fills a window with dark glass, a lighter top edge and a highlight in two corners.
func (c *carCanvas) glass(x0, y0, x1, y1 int) {
	c.rect(x0, y0, x1, y1, glassColour)
	for x := x0; x < x1; x++ {
		c.set(x, y0, glassSheen)
	}
	c.set(x0, y0+1, glassHighlight)
	c.set(x1-1, y1-2, glassHighlight)
}

func scale(c color.RGBA, factor float64) color.NRGBA {
	channel := func(v uint8) uint8 { return uint8(min(255, max(0, float64(v)*factor))) }
	return color.NRGBA{R: channel(c.R), G: channel(c.G), B: channel(c.B), A: 255}
}

func (c *carCanvas) cut(points ...image.Point) {
	for _, p := range points {
		c.img.SetNRGBA(p.X, p.Y, color.NRGBA{})
		c.body[p.Y][p.X] = false
	}
}

// renderCar paints a car seen from above, facing +x, with the given body style and paint. The wheel arches, bumpers
// and the places the lamp sprites go are the same for every style.
func renderCar(model int, paint color.RGBA, stripe color.RGBA, hasStripe, isTaxi bool) *image.NRGBA {
	c := &carCanvas{img: image.NewNRGBA(image.Rect(0, 0, carWidth, carHeight))}
	for _, x := range [...]int{3, 4, 5, 12, 13, 14} {
		c.set(x, 0, rubber)
		c.set(x, carHeight-1, rubber)
	}
	c.paint(1, 1, 17, 9, paint, 1)

	mirrorX := 10
	switch model {
	case modelSedan:
		c.cut(image.Pt(1, 1), image.Pt(1, 8), image.Pt(16, 1), image.Pt(16, 8))
		c.paint(6, 2, 10, 8, paint, 1.08)
		c.glass(10, 2, 12, 8)
		c.glass(4, 2, 6, 8)
	case modelHatch:
		c.cut(image.Pt(1, 1), image.Pt(1, 8), image.Pt(16, 1), image.Pt(16, 8))
		c.paint(4, 2, 11, 8, paint, 1.08)
		c.glass(11, 2, 13, 8)
		c.glass(2, 3, 4, 7)
		mirrorX = 11
	case modelVan:
		c.cut(image.Pt(16, 1), image.Pt(16, 8))
		c.paint(2, 2, 14, 8, paint, 1.1)
		for _, x := range [...]int{5, 8, 11} {
			for y := 3; y < 7; y++ {
				c.set(x, y, scale(paint, rowShade[y-1]*0.92))
			}
		}
		c.glass(14, 2, 16, 8)
		mirrorX = 14
	case modelSports:
		c.cut(image.Pt(1, 1), image.Pt(1, 8), image.Pt(16, 1), image.Pt(16, 2), image.Pt(15, 1),
			image.Pt(16, 7), image.Pt(16, 8), image.Pt(15, 8))
		c.paint(6, 3, 9, 7, paint, 1.08)
		c.glass(9, 3, 11, 7)
		c.glass(5, 3, 6, 7)
		for y := 2; y < 8; y++ {
			c.set(1, y, scale(paint, 0.55))
			c.set(2, y, scale(paint, 0.7))
		}
		for _, y := range [...]int{3, 6} {
			for x := 12; x < 15; x++ {
				c.set(x, y, scale(paint, 0.5))
			}
		}
		mirrorX = 9
	case modelPickup:
		c.cut(image.Pt(16, 1), image.Pt(16, 8))
		c.rect(2, 2, 7, 8, scale(paint, 0.42))
		for _, x := range [...]int{3, 5} {
			for y := 2; y < 8; y++ {
				c.set(x, y, scale(paint, 0.6))
			}
		}
		c.paint(9, 2, 11, 8, paint, 1.08)
		c.glass(11, 2, 13, 8)
		c.glass(8, 3, 9, 7)
	case modelWagon:
		c.cut(image.Pt(1, 1), image.Pt(1, 8), image.Pt(16, 1), image.Pt(16, 8))
		c.paint(3, 2, 14, 8, paint, 1.1)
		c.glass(14, 2, 16, 8)
		c.glass(2, 2, 4, 8)
		c.glass(6, 2, 8, 8)
		c.glass(10, 2, 12, 8)
		mirrorX = 14
	case modelCompact:
		c.cut(image.Pt(1, 1), image.Pt(1, 8), image.Pt(16, 1), image.Pt(16, 8))
		c.paint(4, 2, 13, 8, paint, 1.1)
		c.glass(12, 2, 14, 8)
		c.glass(3, 3, 5, 7)
		mirrorX = 12
	}

	c.set(mirrorX, 1, scale(paint, 0.6))
	c.set(mirrorX, carHeight-2, scale(paint, 0.6))

	if hasStripe {
		for _, y := range [...]int{4, 5} {
			for x := 1; x < carWidth-1; x++ {
				if c.body[y][x] {
					c.set(x, y, scale(stripe, rowShade[y-1]))
				}
			}
		}
	}
	if isTaxi {
		c.rect(7, 4, 9, 6, color.NRGBA{R: 240, G: 240, B: 228, A: 255})
		c.set(7, 4, color.NRGBA{R: 40, G: 40, B: 44, A: 255})
	}
	return c.img
}

// stripeFor picks a stripe colour that stands out against the paint.
func stripeFor(paint color.RGBA) color.RGBA {
	if 0.299*float64(paint.R)+0.587*float64(paint.G)+0.114*float64(paint.B) > 140 {
		return color.RGBA{R: 30, G: 34, B: 44, A: 255}
	}
	return color.RGBA{R: 236, G: 236, B: 240, A: 255}
}

// hasStripe gives every third combination of model and colour a racing stripe, and taxis none. The player's own
// pink sports car always has one.
func hasStripe(model, colour int) bool {
	if model == drive.PlayerModel && colour == drive.PlayerColour {
		return true
	}
	return !isTaxi(model, colour) && (model+colour)%3 == 0
}

func isTaxi(model, colour int) bool { return model == modelSedan && colour == taxiColour }

func newVehicleSprites() [drive.VehicleModels][drive.VehicleColors]*ebiten.Image {
	var sprites [drive.VehicleModels][drive.VehicleColors]*ebiten.Image
	for model := range sprites {
		for colour, paint := range vehicleBodies {
			sprites[model][colour] = ebiten.NewImageFromImage(
				renderCar(model, paint, stripeFor(paint), hasStripe(model, colour), isTaxi(model, colour)),
			)
		}
	}
	return sprites
}

const (
	doorLength    = 6
	doorThickness = 2
	// doorOpenAngle is how far, in radians, the driver's door swings out when fully open.
	doorOpenAngle = 1.15
	// The door's hinge, in pixels from the car's centre: on the driver's side by the windscreen pillar.
	doorHingeX = 2.5
	doorHingeY = -4
)

// renderDoor paints the driver's door seen from above, hinged at its right-hand end: an outer panel and a window.
func renderDoor(paint color.RGBA) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, doorLength, doorThickness))
	for x := range doorLength {
		img.SetNRGBA(x, 0, scale(paint, 1.1))
		inner := scale(paint, 0.7)
		if x >= 1 && x < doorLength-1 {
			inner = glassColour
		}
		img.SetNRGBA(x, 1, inner)
	}
	return img
}

func newDoorSprites() [drive.VehicleColors]*ebiten.Image {
	var sprites [drive.VehicleColors]*ebiten.Image
	for colour, paint := range vehicleBodies {
		sprites[colour] = ebiten.NewImageFromImage(renderDoor(paint))
	}
	return sprites
}

// doorTransform places a driver's door, swung open by open (0 shut, 1 fully open), on a car at the given pose.
func doorTransform(x, y, angle, open float64, view ebiten.GeoM) ebiten.DrawImageOptions {
	var opts ebiten.DrawImageOptions
	opts.GeoM.Translate(-doorLength, -doorThickness/2.0)
	opts.GeoM.Rotate(open * doorOpenAngle)
	opts.GeoM.Translate(doorHingeX, doorHingeY)
	opts.GeoM.Rotate(angle)
	opts.GeoM.Translate(x, y)
	opts.GeoM.Concat(view)
	return opts
}

// renderPoliceCar paints a police car: a white sedan with a black bonnet and boot and a dark light bar on the roof.
// The lights themselves flash in the lighting pass.
func renderPoliceCar() *image.NRGBA {
	white := color.RGBA{R: 232, G: 232, B: 238, A: 255}
	img := renderCar(modelSedan, white, white, false, false)
	black := color.RGBA{R: 26, G: 28, B: 36, A: 255}
	for y := 2; y < 8; y++ {
		for _, x := range [...]int{1, 2, 3, 12, 13, 14, 15} {
			if img.NRGBAAt(x, y).A != 0 && img.NRGBAAt(x, y) != glassColour {
				img.SetNRGBA(x, y, scale(black, rowShade[y-1]))
			}
		}
	}
	bar := scale(color.RGBA{R: 38, G: 40, B: 52, A: 255}, 1)
	for y := 2; y < 8; y++ {
		img.SetNRGBA(7, y, bar)
		img.SetNRGBA(8, y, bar)
	}
	return img
}

// renderMobCar paints one of the mob's cars: a black sedan with a crimson stripe down the middle.
func renderMobCar() *image.NRGBA {
	jet := color.RGBA{R: 24, G: 26, B: 34, A: 255}
	crimson := color.RGBA{R: 176, G: 24, B: 38, A: 255}
	return renderCar(modelSedan, jet, crimson, true, false)
}

const (
	// The roof lights, in pixels from the top-left of a car sprite: the red one on the driver's side.
	sirenRedX, sirenRedY   = 7, 2
	sirenBlueX, sirenBlueY = 7, 5
)
