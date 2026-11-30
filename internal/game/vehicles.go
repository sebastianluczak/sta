package game

import (
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/sebastianluczak/sta/internal/drive"
)

// carShadowScale shortens car shadows against building shadows, since cars are very low.
const carShadowScale = 0.25

// vehicleBodies are the paint jobs of traffic and parked cars, as true surface colours.
var vehicleBodies = [drive.VehicleColors]color.RGBA{
	{R: 232, G: 232, B: 238, A: 255},
	{R: 168, G: 174, B: 184, A: 255},
	{R: 58, G: 62, B: 72, A: 255},
	{R: 52, G: 104, B: 190, A: 255},
	{R: 46, G: 150, B: 98, A: 255},
	{R: 236, G: 196, B: 52, A: 255},
	{R: 230, G: 122, B: 48, A: 255},
	{R: 40, G: 160, B: 170, A: 255},
	{R: 225, G: 70, B: 99, A: 255},  // The player's pink: drive.PlayerColour.
	{R: 124, G: 44, B: 176, A: 255}, // Plum.
	{R: 92, G: 96, B: 90, A: 255},   // Olive drab.
	{R: 20, G: 108, B: 88, A: 255},  // Deep teal.
}

// vehicleTransform places something drawn in a car's own pixel space, offset from its centre, into the world.
func vehicleTransform(v drive.Vehicle, view ebiten.GeoM, offsetX, offsetY float64) ebiten.DrawImageOptions {
	var opts ebiten.DrawImageOptions
	opts.GeoM.Translate(offsetX, offsetY)
	k := sinkScale(v.Sink)
	opts.GeoM.Scale(k, k)
	opts.GeoM.Rotate(v.Angle)
	opts.GeoM.Translate(v.X, v.Y)
	opts.GeoM.Concat(view)
	return opts
}

func isVehicleVisible(v drive.Vehicle, visible image.Rectangle) bool {
	return image.Pt(int(v.X), int(v.Y)).In(visible)
}

// drawVehicles draws the parked and moving cars flat-lit; the light map then lights them like everything else.
func (g *Game) drawVehicles(screen *ebiten.Image, view ebiten.GeoM, visible image.Rectangle, filter ebiten.Filter) {
	for _, group := range [...][]drive.Vehicle{g.sim.Parked(), g.sim.Traffic()} {
		for _, v := range group {
			if !isVehicleVisible(v, visible) {
				continue
			}
			g.counts.vehicles++
			opts := vehicleTransform(v, view, -carWidth/2, -carHeight/2)
			opts.Filter = filter
			scorch := float32(char(v.Fire, v.Wreck))
			sr, sg, sb := sinkTint(v.Sink)
			opts.ColorScale.Scale(scorch*sr, scorch*sg, scorch*sb, 1)
			sprite := g.vehicleSprites[v.Model][v.Color]
			switch {
			case v.Cop:
				sprite = g.copCar
			case v.Mob:
				sprite = g.mobCar
			}
			screen.DrawImage(sprite, &opts)
			if v.DoorOpen {
				door := doorTransform(v.X, v.Y, v.Angle, 1, view)
				door.Filter = filter
				door.ColorScale.Scale(scorch, scorch, scorch, 1)
				screen.DrawImage(g.doorSprites[v.Color], &door)
			}
		}
	}
}

// drawVehicleLights adds the moving cars' headlight pools and tail light glows to the light map.
func (g *Game) drawVehicleLights(view ebiten.GeoM, visible image.Rectangle, sky skyState) {
	reach := visible.Inset(-60)
	for _, v := range g.sim.Traffic() {
		if !isVehicleVisible(v, reach) || v.Health() <= 0 {
			continue
		}
		if v.Mob && sky.lamps > 0.05 {
			g.addLight(g.lights.siren[0], v.X, v.Y, view, 0.5*sky.lamps) // A cold red glow under the black paint.
		}
		if sky.lamps > 0.05 {
			opts := vehicleTransform(v, view, carWidth/2, -float64(g.beams.Bounds().Dy())/2)
			opts.Blend = ebiten.BlendLighter
			opts.Filter = ebiten.FilterLinear
			opts.ColorScale.ScaleAlpha(float32(0.6 * sky.lamps))
			g.lightmap.DrawImage(g.beams, &opts)
		}
		power := 0.45 * sky.lamps
		if v.IsBraking {
			power = 1
		}
		if power > 0.02 {
			sin, cos := math.Sincos(v.Angle)
			const behind = carWidth/2 + 4
			g.addLight(g.lights.tail, v.X-behind*cos, v.Y-behind*sin, view, power)
		}
	}
}

// drawVehicleLamps draws the lit head and tail lamps of the moving cars on top of the lit scene.
func (g *Game) drawVehicleLamps(screen *ebiten.Image, view ebiten.GeoM, visible image.Rectangle, filter ebiten.Filter, sky skyState) {
	for _, v := range g.sim.Traffic() {
		if !isVehicleVisible(v, visible) || v.Health() <= 0 {
			continue
		}
		if sky.lamps > 0.05 {
			opts := vehicleTransform(v, view, -carWidth/2, -carHeight/2)
			opts.Filter = filter
			opts.ColorScale.ScaleAlpha(float32(sky.lamps))
			screen.DrawImage(g.headlights, &opts)
		}
		alpha := 0.45 * sky.lamps
		if v.IsBraking {
			alpha = 1
		}
		if alpha > 0.02 {
			opts := vehicleTransform(v, view, -carWidth/2, -carHeight/2)
			opts.Filter = filter
			opts.ColorScale.ScaleAlpha(float32(alpha))
			screen.DrawImage(g.tailLights, &opts)
		}
	}
}

// carFootprint returns the corners of a car's body, for casting its shadow.
func carFootprint(x, y, angle float64) []point {
	sin, cos := math.Sincos(angle)
	corner := func(along, across float64) point {
		return point{x + along*cos - across*sin, y + along*sin + across*cos}
	}
	return []point{corner(-carWidth/2, -carHeight/2), corner(carWidth/2, -carHeight/2), corner(carWidth/2, carHeight/2), corner(-carWidth/2, carHeight/2)}
}
