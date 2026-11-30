package game

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/sabre-internal/personal.sebastian-luczak1-ctr/sta/internal/drive"
)

const (
	// effectRange is how far from the camera fires still bother making smoke and flames.
	effectRange = 520.0
	// burnSeconds mirrors the simulation's fuse, so a car chars as it burns.
	burnSeconds = 5.0
	// A wreck smoulders for a while after the explosion.
	smoulderSeconds = 14.0
	shakeDecay      = 1.8 // Per second.
	shakeRange      = 600.0
)

// char is the brightness a car's paint is left with after burning for a number of seconds: fresh at first, nearly
// black once it has exploded.
func char(burned float64, isWreck bool) float64 {
	if isWreck {
		return 0.2
	}
	return 1 - 0.6*min(1, max(0, burned)/burnSeconds)
}

// shakeFor is how hard an explosion shakes the camera: strongest right on top of the camera, nothing beyond range.
func shakeFor(distance float64) float64 {
	return min(1, max(0, 1-distance/shakeRange))
}

// shakeOffset is the camera's wobble in screen pixels for a shake strength at a tick: it dies away faster than the
// shake itself, so the last of it is a tremor and not a lurch.
func shakeOffset(strength float64, tick int, unit int) (dx, dy float64) {
	amplitude := strength * strength * 7 * float64(unit)
	t := float64(tick)
	return math.Sin(t*1.9) * amplitude, math.Cos(t*2.7) * amplitude
}

// emitEffects lets every damaged car in range smoke, and every burning one flame, as often as its state calls for.
func (g *Game) emitEffects() {
	view := g.sim.Viewpoint()
	near := func(x, y float64) bool { return math.Hypot(x-view.X, y-view.Y) < effectRange }
	every := func(x float64, n int) bool { return (g.ticks+int(x))%n == 0 }

	emit := func(x, y float64, v drive.Vehicle) {
		switch {
		case v.Wreck:
			if v.WreckAge < smoulderSeconds && every(x, 7) {
				g.sparks.smoke(x, y)
			}
		case v.Burning():
			g.sparks.flames(x, y)
			if every(x, 3) {
				g.sparks.smoke(x, y)
			}
		case v.Smoking():
			// The worse the damage, the thicker the smoke.
			if every(x, 4+int(v.Health()/10)) {
				g.sparks.smoke(x, y)
			}
		}
	}
	if !g.sim.OnFoot() {
		car := g.sim.Car()
		vehicle := drive.Vehicle{Damage: drive.MaxHealth - g.sim.CarHealth()}
		if left, burning := g.sim.CarBurning(); burning {
			vehicle.Fire = burnSeconds - left
		}
		emit(car.X, car.Y, vehicle)
	}
	for _, group := range [...][]drive.Vehicle{g.sim.Traffic(), g.sim.Parked()} {
		for _, v := range group {
			if (v.Wreck || v.Smoking() || v.Burning()) && near(v.X, v.Y) {
				emit(v.X, v.Y, v)
			}
		}
	}
}

// emitWaterEffects kicks up spray from whoever is in the sea, bubbles from whatever is sinking and rings across the
// surface; a splash throws up the first spray as something hits the water.
func (g *Game) emitWaterEffects() {
	view := g.sim.Viewpoint()
	inSea := g.sim.PlayerInSea()
	if inSea && !g.wasInSea {
		g.sparks.splashIn(view.X, view.Y)
	}
	g.wasInSea = inSea
	if inSea {
		if g.ticks%3 == 0 {
			g.sparks.spray(view.X, view.Y)
		}
		if g.sim.Sinking() > 0 || g.sim.Drowning() > 0 {
			if g.ticks%5 == 0 {
				g.sparks.bubble(view.X, view.Y)
			}
			if g.ticks%30 == 0 {
				g.sparks.ripple(view.X, view.Y)
			}
		}
	}
	for _, v := range g.sim.Parked() {
		if v.Sink > 0 && math.Hypot(v.X-view.X, v.Y-view.Y) < effectRange {
			if (g.ticks+int(v.X))%6 == 0 {
				g.sparks.bubble(v.X, v.Y)
			}
			if (g.ticks+int(v.Y))%36 == 0 {
				g.sparks.ripple(v.X, v.Y)
			}
		}
	}
}

// handleExplosions turns the simulation's explosions into fireballs and shakes the camera for the ones nearby.
func (g *Game) handleExplosions() {
	view := g.sim.Viewpoint()
	for _, blast := range g.sim.Explosions() {
		g.sparks.explosion(blast.X, blast.Y)
		g.shake = max(g.shake, shakeFor(math.Hypot(blast.X-view.X, blast.Y-view.Y)))
	}
	g.shake = max(0, g.shake-shakeDecay/drive.TicksPerSecond)
}

// drawFireLights makes every burning car light up its surroundings with a flickering orange glow.
func (g *Game) drawFireLights(view ebiten.GeoM, camera cameraView) {
	flicker := func(x float64) float64 { return 0.7 + 0.3*math.Sin(float64(g.ticks)*0.6+x*0.37) }
	for _, group := range [...][]drive.Vehicle{g.sim.Traffic(), g.sim.Parked()} {
		for _, v := range group {
			if v.Burning() && isVehicleVisible(v, camera.visible.Inset(-40)) {
				g.addLight(g.lights.fire, v.X, v.Y, view, flicker(v.X))
			}
		}
	}
	if _, burning := g.sim.CarBurning(); burning {
		car := g.sim.Car()
		g.addLight(g.lights.fire, car.X, car.Y, view, flicker(car.X))
	}
}

// deathWord is what the screen says when the player dies.
func deathWord(cause drive.DeathCause) string {
	if cause == drive.DeathDrowned {
		return "DROWNED"
	}
	return "WASTED"
}

// drawWasted fades the screen to red and announces the player's death.
func (g *Game) drawWasted(screen *ebiten.Image) {
	wasted, seconds := g.sim.Wasted()
	if !wasted {
		return
	}
	b := screen.Bounds()
	u, _, _, _ := hudSizes(b.Dy())
	veil := ebiten.DrawImageOptions{}
	veil.GeoM.Scale(float64(b.Dx()), float64(b.Dy()))
	fadeIn := min(1, seconds/1.2)
	veil.ColorScale.Scale(float32(0.35*fadeIn), 0, 0, float32(0.55*fadeIn))
	screen.DrawImage(g.pixel, &veil)

	word := deathWord(g.sim.DeathCause())
	size := float64(8 * 4 * u)
	face := g.face(size)
	width, _ := measureText(word, face)
	x, y := math.Round((float64(b.Dx())-width)/2), math.Round(float64(b.Dy())*0.4)
	shadow := float64(2 * u)
	g.drawTextAt(screen, word, size, x+shadow, y+shadow, color.NRGBA{A: uint8(220 * fadeIn)})
	g.drawTextAt(screen, word, size, x, y, color.NRGBA{R: 214, G: 30, B: 42, A: uint8(255 * fadeIn)})
	g.drawLifeSummary(screen, y+size*1.5, fadeIn)
}
