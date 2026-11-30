package game

import (
	"image"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/sabre-internal/personal.sebastian-luczak1-ctr/sta/internal/drive"
)

const (
	pedStepLength = 4  // Distance walked per animation frame.
	cullMargin    = 32 // Props this far outside the screen are still drawn.
)

// strideFrame picks the walking animation frame for the distance a pedestrian has walked.
func strideFrame(stride float64) int { return int(stride/pedStepLength) % 2 }

// newPoleSprites draws one sprite per distinct arm direction the city's poles use.
func newPoleSprites(poles []drive.Pole) map[image.Point]*ebiten.Image {
	sprites := map[image.Point]*ebiten.Image{}
	for _, pole := range poles {
		arm := pole.Head.Sub(pole.Base)
		if sprites[arm] == nil {
			sprites[arm] = newPoleSprite(arm)
		}
	}
	return sprites
}

// isOnScreen reports whether a world point is near enough to the car to be seen at the current zoom.
func (g *Game) isOnScreen(car drive.Car, x, y float64) bool { return g.isWithin(car, x, y, cullMargin) }

// isWithin reports whether a world point is within margin pixels of the screen at the current zoom.
func (g *Game) isWithin(car drive.Car, x, y, margin float64) bool {
	return math.Abs(x-car.X) <= drive.Width/2/g.zoom+margin && math.Abs(y-car.Y) <= drive.Height/2/g.zoom+margin
}

// drawPedestrians draws the people on the street; the headlight beam is drawn afterwards so it lights them.
func (g *Game) drawPedestrians(screen *ebiten.Image, car drive.Car, view ebiten.GeoM, filter ebiten.Filter) {
	for _, ped := range g.sim.Pedestrians() {
		if !g.isOnScreen(car, ped.X, ped.Y) {
			continue
		}
		sprite := g.peds.walk[ped.Look][strideFrame(ped.Stride)]
		if ped.State == drive.PedDown || ped.Sunbathing {
			sprite = g.peds.down[ped.Look]
		}
		opts := ebiten.DrawImageOptions{Filter: filter}
		opts.GeoM.Translate(-pedSpriteSize/2.0, -pedSpriteSize/2.0)
		opts.GeoM.Rotate(ped.Heading)
		opts.GeoM.Translate(ped.X, ped.Y)
		opts.GeoM.Concat(view)
		screen.DrawImage(sprite, &opts)
	}
}

// drawWalker draws the player on foot, in the pink jacket that matches the car.
func (g *Game) drawWalker(screen *ebiten.Image, view ebiten.GeoM, filter ebiten.Filter, tint [3]float32) {
	if !g.sim.OnFoot() {
		return
	}
	walker := g.sim.Walker()
	opts := ebiten.DrawImageOptions{Filter: filter}
	opts.ColorScale.Scale(tint[0], tint[1], tint[2], 1)
	opts.GeoM.Translate(-pedSpriteSize/2.0, -pedSpriteSize/2.0)
	opts.GeoM.Rotate(walker.Heading)
	opts.GeoM.Translate(walker.X, walker.Y)
	opts.GeoM.Concat(view)
	screen.DrawImage(g.peds.walk[playerLook][strideFrame(walker.Stride)], &opts)
}

// drawPoleHeads draws each lamp's arm and bulb last: they hang over the road, so the car passes beneath them.
// The arms take the sky's light but never fall fully dark; the bulbs light up as the lamps come on.
func (g *Game) drawPoleHeads(screen *ebiten.Image, car drive.Car, view ebiten.GeoM, filter ebiten.Filter, sky skyState) {
	tint := propTint(sky)
	for _, pole := range g.sim.City().Poles {
		if !g.isOnScreen(car, float64(pole.Base.X), float64(pole.Base.Y)) {
			continue
		}
		opts := ebiten.DrawImageOptions{Filter: filter}
		opts.GeoM.Translate(float64(pole.Base.X-poleSpriteSize/2), float64(pole.Base.Y-poleSpriteSize/2))
		opts.GeoM.Concat(view)
		opts.ColorScale.Scale(tint[0], tint[1], tint[2], 1)
		screen.DrawImage(g.poleHeads[pole.Head.Sub(pole.Base)], &opts)

		bulb := ebiten.DrawImageOptions{Filter: filter}
		bulb.GeoM.Translate(float64(pole.Head.X-bulbSize/2), float64(pole.Head.Y-bulbSize/2))
		bulb.GeoM.Concat(view)
		// An unlit lens is a faint dot; a lit one is fully bright.
		bulb.ColorScale.ScaleAlpha(float32(0.35 + 0.65*sky.lamps))
		screen.DrawImage(g.lights.bulb, &bulb)
	}
}

// propTint is the light on things drawn after the light map: the sky's colour, kept bright enough to see.
func propTint(sky skyState) [3]float32 {
	var tint [3]float32
	for c := range tint {
		tint[c] = min(1, sky.ambient[c]+0.3)
	}
	return tint
}
