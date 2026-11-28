package game

import (
	"image"
	"image/color"
	"math"
	"math/rand/v2"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/sabre-internal/personal.sebastian-luczak1-ctr/sta/internal/drive"
)

const (
	sparkCap     = 1200
	sparkDrag    = 3.0  // Fraction of its speed a spark loses per second.
	sparkGlows   = 120  // Only this many sparks light their surroundings, to keep the light map cheap.
	flashSeconds = 0.14 // How long the bright flash at the point of impact lasts.
	sparkSpread  = 2.2  // Radians the sparks fan out over, centred on the way back from the obstacle.

	blastFlashSeconds = 0.4               // How long the flash of an explosion lasts.
	ringSeconds       = 0.45              // How long a shockwave takes to spread and fade.
	ringReach         = drive.ShockRadius // How far, in world pixels, a shockwave spreads: as far as it throws people.
)

// sparkKind says how a particle moves and how it is drawn.
type sparkKind uint8

const (
	kindSpark   sparkKind = iota // A hot streak thrown off by a collision.
	kindDrink                    // A tiny red drop of spilled strawberry drink.
	kindFlame                    // A lick of flame.
	kindSmoke                    // A puff of dark smoke.
	kindDebris                   // A dark chunk thrown out by an explosion.
	kindSparkle                  // A glint of teal from a freshly repaired car.
	kindSpray                    // A droplet of seawater thrown up.
	kindBubble                   // A bubble rising from something sinking.
)

type spark struct {
	x, y, vx, vy  float64
	life, maxLife float64
	kind          sparkKind
}

type flash struct {
	x, y          float64
	life, maxLife float64
	blast         bool // The flash of an explosion rather than of a collision.
	small         bool // The brief flash at a gun's muzzle or where a round hits.
}

// ring is a shockwave spreading out from an explosion.
type ring struct {
	x, y, age float64
	reach     float64 // How far it spreads; zero means the full reach of a blast.
	water     bool    // A ripple on the sea rather than a shockwave.
}

// sparkShower holds every live particle, flash and shockwave. It knows nothing about drawing.
type sparkShower struct {
	sparks  []spark
	flashes []flash
	rings   []ring
	rng     *rand.Rand
}

func newSparkShower() sparkShower {
	return sparkShower{rng: rand.New(rand.NewPCG(31, 1990))}
}

func (s *sparkShower) add(p spark) {
	s.sparks = append(s.sparks, p)
	if extra := len(s.sparks) - sparkCap; extra > 0 {
		s.sparks = s.sparks[extra:]
	}
}

// emit throws a particle from (x, y) in a random direction at a speed between low and high.
func (s *sparkShower) emit(kind sparkKind, x, y, low, high, minLife, maxLife float64) {
	angle := s.rng.Float64() * 2 * math.Pi
	speed := low + (high-low)*s.rng.Float64()
	life := minLife + (maxLife-minLife)*s.rng.Float64()
	sin, cos := math.Sincos(angle)
	s.add(spark{x: x, y: y, vx: cos * speed, vy: sin * speed, life: life, maxLife: life, kind: kind})
}

// burst throws sparks back off the point of impact; harder hits throw more, faster sparks.
func (s *sparkShower) burst(hit drive.Impact) {
	count := int(min(42, max(8, hit.Speed/4)))
	away := math.Atan2(-hit.DirY, -hit.DirX)
	for range count {
		angle := away + (s.rng.Float64()-0.5)*sparkSpread
		speed := 35 + s.rng.Float64()*(60+0.6*hit.Speed)
		life := 0.25 + 0.45*s.rng.Float64()
		sin, cos := math.Sincos(angle)
		s.add(spark{x: hit.X, y: hit.Y, vx: cos * speed, vy: sin * speed, life: life, maxLife: life})
	}
	s.flashes = append(s.flashes, flash{x: hit.X, y: hit.Y, life: flashSeconds, maxLife: flashSeconds})
}

// drinkBurst flings a handful of tiny red drops in every direction from where someone's drink was knocked out of
// their hand. There is no pool: the drops just fall and vanish.
func (s *sparkShower) drinkBurst(x, y float64) {
	for range 16 {
		s.emit(kindDrink, x, y, 20, 75, 0.45, 0.95)
	}
}

// muzzle throws a few sparks out of a gun's barrel and flashes the light.
func (s *sparkShower) muzzle(shot drive.Shot) {
	for range 5 {
		angle := shot.Angle + (s.rng.Float64()-0.5)*0.7
		speed := 90 + 110*s.rng.Float64()
		life := 0.08 + 0.1*s.rng.Float64()
		sin, cos := math.Sincos(angle)
		s.add(spark{x: shot.X, y: shot.Y, vx: cos * speed, vy: sin * speed, life: life, maxLife: life})
	}
	s.flashes = append(s.flashes, flash{x: shot.X, y: shot.Y, life: 0.06, maxLife: 0.06, small: true})
}

// impact throws sparks off a wall or car a round has hit, or a puff of dust off a person.
func (s *sparkShower) impact(hit drive.BulletHit) {
	if hit.Surface == drive.SurfacePerson {
		for range 3 {
			s.emit(kindSmoke, hit.X, hit.Y, 4, 18, 0.4, 0.7)
		}
		return
	}
	count := 4
	if hit.Surface == drive.SurfaceCar {
		count = 7
	}
	for range count {
		s.emit(kindSpark, hit.X, hit.Y, 30, 110, 0.12, 0.3)
	}
	s.flashes = append(s.flashes, flash{x: hit.X, y: hit.Y, life: 0.05, maxLife: 0.05, small: true})
}

// flames licks a little fire up from a burning car.
func (s *sparkShower) flames(x, y float64) {
	for range 2 {
		s.emit(kindFlame, x+(s.rng.Float64()-0.5)*9, y+(s.rng.Float64()-0.5)*6, 2, 14, 0.35, 0.75)
	}
}

// smoke lets a puff of dark smoke drift up from a damaged car.
func (s *sparkShower) smoke(x, y float64) {
	s.emit(kindSmoke, x+(s.rng.Float64()-0.5)*7, y+(s.rng.Float64()-0.5)*5, 3, 14, 1.2, 2.2)
}

// splashIn throws up a fountain of spray where something has hit the sea.
func (s *sparkShower) splashIn(x, y float64) {
	for range 24 {
		s.emit(kindSpray, x, y, 25, 90, 0.3, 0.75)
	}
	s.rings = append(s.rings, ring{x: x, y: y, reach: 22, water: true})
}

// spray flicks a few droplets off something moving through the sea.
func (s *sparkShower) spray(x, y float64) {
	for range 2 {
		s.emit(kindSpray, x+(s.rng.Float64()-0.5)*8, y+(s.rng.Float64()-0.5)*6, 8, 40, 0.25, 0.55)
	}
}

// bubble lets a bubble rise where something is going under.
func (s *sparkShower) bubble(x, y float64) {
	s.emit(kindBubble, x+(s.rng.Float64()-0.5)*10, y+(s.rng.Float64()-0.5)*8, 2, 9, 0.8, 1.5)
}

// ripple sends a ring out across the sea from a point.
func (s *sparkShower) ripple(x, y float64) {
	s.rings = append(s.rings, ring{x: x, y: y, reach: 18, water: true})
}

// repairBurst throws a ring of glittering sparkles off a car that has just been repaired.
func (s *sparkShower) repairBurst(x, y float64) {
	for range 30 {
		s.emit(kindSparkle, x, y, 15, 70, 0.5, 1.1)
	}
}

// explosion is the fireball, smoke, flying wreckage, flash and shockwave of a car blowing up.
func (s *sparkShower) explosion(x, y float64) {
	for range 50 {
		s.emit(kindFlame, x, y, 20, 125, 0.35, 0.9)
	}
	for range 24 {
		s.emit(kindSmoke, x, y, 5, 40, 1.5, 3)
	}
	for range 26 {
		s.emit(kindDebris, x, y, 40, 170, 0.8, 1.6)
	}
	for range 20 {
		s.emit(kindSpark, x, y, 60, 190, 0.3, 0.8)
	}
	s.flashes = append(s.flashes, flash{x: x, y: y, life: blastFlashSeconds, maxLife: blastFlashSeconds, blast: true})
	s.rings = append(s.rings, ring{x: x, y: y})
}

// step moves everything on by one tick and drops what has burnt out.
func (s *sparkShower) step() {
	const dt = 1.0 / drive.TicksPerSecond
	live := s.sparks[:0]
	for _, sp := range s.sparks {
		sp.life -= dt
		if sp.life <= 0 {
			continue
		}
		drag := sparkDrag
		switch sp.kind {
		case kindFlame:
			drag = 4
			// Flames flicker: they are shoved about at random as they rise.
			sp.vx += (s.rng.Float64() - 0.5) * 50 * dt * 60 / 10
			sp.vy += (s.rng.Float64() - 0.5) * 50 * dt * 60 / 10
		case kindSmoke:
			drag = 1.2
			sp.vx += 5 * dt // A breath of wind drifts the smoke east.
		case kindDebris:
			drag = 1.6
		}
		sp.x += sp.vx * dt
		sp.y += sp.vy * dt
		slowdown := 1 - drag*dt
		sp.vx *= slowdown
		sp.vy *= slowdown
		live = append(live, sp)
	}
	s.sparks = live

	flashes := s.flashes[:0]
	for _, f := range s.flashes {
		if f.life -= dt; f.life > 0 {
			flashes = append(flashes, f)
		}
	}
	s.flashes = flashes

	rings := s.rings[:0]
	for _, r := range s.rings {
		if r.age += dt; r.age < ringSeconds {
			rings = append(rings, r)
		}
	}
	s.rings = rings
}

// heat is 1 for a fresh particle and falls to 0 as it burns out.
func (sp spark) heat() float64 { return sp.life / sp.maxLife }

// flameColour runs from white-hot yellow through orange to a dull red as a flame dies.
func flameColour(heat float64) (r, g, b float64) {
	switch {
	case heat > 0.66:
		return 1, 0.95, 0.55
	case heat > 0.33:
		return 1, 0.55, 0.12
	default:
		return 0.75, 0.14, 0.05
	}
}

// drawSquare paints a particle as a square of the given size, centred on a world point.
func (g *Game) drawSquare(screen *ebiten.Image, view ebiten.GeoM, x, y, size float64, blend ebiten.Blend, r, gr, b, a float64) {
	opts := ebiten.DrawImageOptions{Blend: blend}
	opts.GeoM.Scale(size, size)
	opts.GeoM.Translate(x-size/2, y-size/2)
	opts.GeoM.Concat(view)
	opts.ColorScale.Scale(float32(r*a), float32(gr*a), float32(b*a), float32(a))
	screen.DrawImage(g.pixel, &opts)
}

// drawSparks draws every particle: smoke first, so flames and sparks burn in front of it.
func (g *Game) drawSparks(screen *ebiten.Image, view ebiten.GeoM, visible image.Rectangle) {
	for _, pass := range [...]bool{true, false} {
		for _, sp := range g.sparks.sparks {
			if (sp.kind == kindSmoke) != pass || !image.Pt(int(sp.x), int(sp.y)).In(visible) {
				continue
			}
			g.counts.particles++
			heat := sp.heat()
			alpha := min(1, heat*2.2)
			switch sp.kind {
			case kindDrink:
				g.drawSquare(screen, view, sp.x, sp.y, 1, ebiten.Blend{}, 0.62, 0.05, 0.14, alpha)
			case kindFlame:
				r, gr, b := flameColour(heat)
				g.drawSquare(screen, view, sp.x, sp.y, 1+2.4*heat, ebiten.BlendLighter, r, gr, b, min(1, heat*1.8))
			case kindSmoke:
				g.drawSquare(screen, view, sp.x, sp.y, 2+5*(1-heat), ebiten.Blend{}, 0.1, 0.1, 0.11, 0.4*heat)
			case kindDebris:
				g.drawSquare(screen, view, sp.x, sp.y, 1.6, ebiten.Blend{}, 0.14, 0.12, 0.13, min(1, heat*3))
			case kindSpray:
				g.drawSquare(screen, view, sp.x, sp.y, 1.2+0.6*heat, ebiten.Blend{}, 0.86, 0.94, 1, min(1, heat*1.8))
			case kindBubble:
				g.drawSquare(screen, view, sp.x, sp.y, 1.6, ebiten.Blend{}, 0.8, 0.92, 1, 0.55*min(1, heat*2))
			case kindSparkle:
				// Twinkling: each sparkle blinks on and off as it fades.
				if int(sp.life*30)%2 == 0 {
					g.drawSquare(screen, view, sp.x, sp.y, 1.4+0.8*heat, ebiten.BlendLighter, 0.55, 1, 0.95, min(1, heat*2))
				}
			default:
				length := min(5, max(1.2, math.Hypot(sp.vx, sp.vy)*0.045))
				opts := ebiten.DrawImageOptions{Blend: ebiten.BlendLighter}
				opts.GeoM.Scale(length, 1)
				opts.GeoM.Rotate(math.Atan2(sp.vy, sp.vx))
				opts.GeoM.Translate(sp.x, sp.y)
				opts.GeoM.Concat(view)
				r, gr, b := 1.0, 0.45+0.5*heat, 0.1+0.65*heat*heat
				opts.ColorScale.Scale(float32(r*alpha), float32(gr*alpha), float32(b*alpha), float32(alpha))
				screen.DrawImage(g.pixel, &opts)
			}
		}
	}
}

// drawRings draws the shockwaves as thin rings that spread out and fade.
func (g *Game) drawRings(screen *ebiten.Image, view ebiten.GeoM) {
	scale := view.Element(0, 0)
	for _, r := range g.sparks.rings {
		t := r.age / ringSeconds
		spread := 1 - (1-t)*(1-t)
		cx, cy := view.Apply(r.x, r.y)
		alpha := 0.85 * (1 - t)
		reach, width, ink := ringReach, 5*(1-t), color.NRGBA{R: 255, G: 224, B: 170, A: uint8(255 * alpha)}
		if r.reach > 0 {
			reach = r.reach
		}
		if r.water {
			width, ink = 1.6*(1-t), color.NRGBA{R: 214, G: 236, B: 255, A: uint8(200 * alpha)}
		}
		vector.StrokeCircle(screen, float32(cx), float32(cy), float32(reach*spread*scale), float32(max(1, width*scale)), ink, true)
	}
}

// drawSparkLights lets the flashes, the sparks and the flames light up the ground around them.
func (g *Game) drawSparkLights(view ebiten.GeoM, visible image.Rectangle) {
	for _, f := range g.sparks.flashes {
		sprite := g.lights.flash
		switch {
		case f.blast:
			sprite = g.lights.blast
		case f.small:
			sprite = g.lights.muzzle
		}
		g.addLight(sprite, f.x, f.y, view, f.life/f.maxLife)
	}
	glowing := 0
	for _, sp := range g.sparks.sparks {
		if glowing == sparkGlows {
			break
		}
		if sp.kind != kindSpark || !image.Pt(int(sp.x), int(sp.y)).In(visible) {
			continue
		}
		g.addLight(g.lights.spark, sp.x, sp.y, view, 0.8*sp.heat())
		glowing++
	}
}
