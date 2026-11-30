package game

import (
	"image"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/sebastianluczak/sta/internal/drive"
)

const (
	skidRearAxle  = 5.5  // How far behind the car's centre the rear wheels are, in world pixels.
	skidHalfTrack = 3.4  // How far each rear wheel is from the car's line.
	skidWidth     = 1.7  // How wide a tyre mark is.
	skidDarkest   = 0.62 // How opaque the marks of a full skid are.
	skidCapacity  = 1800 // The most mark segments kept: the oldest are rubbed out first.
	skidLifeTicks = 45 * drive.TicksPerSecond
	skidFadeFrom  = 0.55 // The share of a mark's life after which it fades.
	skidBreak     = 8.0  // A wheel that has moved further than this in a tick has been moved, not driven.
)

// skidSegment is a stretch of one tyre's mark: where it ran from and to, and how dark it was laid.
type skidSegment struct {
	x0, y0, x1, y1 float64
	strength       float64
	born           int
}

// skidMarks are the rubber the player's rear tyres have laid on the road.
type skidMarks struct {
	segments []skidSegment // A ring once it reaches skidCapacity.
	oldest   int           // Where the next segment goes when the ring is full.
	tick     int
	last     [2]struct {
		x, y float64
		down bool // The wheel was marking the road on the last tick.
	}
}

// carOnRoad reports whether the player's car is on tarmac, where tyres mark and squeal: not on the sand or in the sea.
func (g *Game) carOnRoad() bool {
	car := g.sim.Car()
	return !g.sim.PlayerInSea() && !g.sim.City().OnSand(car.X, car.Y)
}

// add keeps a segment, rubbing out the oldest if there is no room.
func (m *skidMarks) add(seg skidSegment) {
	if len(m.segments) < skidCapacity {
		m.segments = append(m.segments, seg)
		return
	}
	m.segments[m.oldest] = seg
	m.oldest = (m.oldest + 1) % skidCapacity
}

// step lays this tick's marks. A wheel marks the road from where it was a tick ago to where it is now, while the car's
// tyres scrub and it is on the road. skid is how hard they scrub, from 0 to 1.
func (m *skidMarks) step(car drive.Car, skid float64, onRoad bool) {
	m.tick++
	sin, cos := math.Sincos(car.Angle)
	for i, side := range [2]float64{-1, 1} {
		x := car.X - cos*skidRearAxle - sin*side*skidHalfTrack
		y := car.Y - sin*skidRearAxle + cos*side*skidHalfTrack
		wheel := &m.last[i]
		if skid > 0 && onRoad {
			if wheel.down && math.Hypot(x-wheel.x, y-wheel.y) < skidBreak {
				m.add(skidSegment{x0: wheel.x, y0: wheel.y, x1: x, y1: y, strength: skid, born: m.tick})
			}
			wheel.x, wheel.y, wheel.down = x, y, true
		} else {
			wheel.down = false
		}
	}
}

// opacity is how dark a segment is now: as dark as it was laid for most of its life, then fading to nothing.
func (m *skidMarks) opacity(seg skidSegment) float64 {
	age := float64(m.tick-seg.born) / skidLifeTicks
	if age >= 1 {
		return 0
	}
	fade := 1.0
	if age > skidFadeFrom {
		fade = (1 - age) / (1 - skidFadeFrom)
	}
	return skidDarkest * seg.strength * fade
}

// updateSkids lays the marks of this tick.
func (g *Game) updateSkids() {
	if g.sim.OnFoot() {
		g.skids.step(drive.Car{}, 0, false)
		return
	}
	car := g.sim.Car()
	g.skids.step(car, car.Skid(), g.carOnRoad())
}

// drawSkids draws the tyre marks in view, onto the ground and under everything that stands on it. All of them go in one
// draw call: each is a thin dark quad along its stretch of road.
func (g *Game) drawSkids(screen *ebiten.Image, view ebiten.GeoM, visible image.Rectangle) {
	m := &g.skids
	var vertices []ebiten.Vertex
	var indices []uint16
	half := skidWidth / 2 * view.Element(0, 0)
	for _, seg := range m.segments {
		if !image.Pt(int(seg.x1), int(seg.y1)).In(visible) {
			continue
		}
		alpha := float32(m.opacity(seg))
		if alpha <= 0 || len(vertices)+4 > math.MaxUint16 {
			continue
		}
		x0, y0 := view.Apply(seg.x0, seg.y0)
		x1, y1 := view.Apply(seg.x1, seg.y1)
		length := math.Hypot(x1-x0, y1-y0)
		if length == 0 {
			continue
		}
		nx, ny := -(y1-y0)/length*half, (x1-x0)/length*half
		first := uint16(len(vertices))
		for _, p := range [4][2]float64{{x0 + nx, y0 + ny}, {x0 - nx, y0 - ny}, {x1 - nx, y1 - ny}, {x1 + nx, y1 + ny}} {
			vertices = append(vertices, ebiten.Vertex{DstX: float32(p[0]), DstY: float32(p[1]), SrcX: 0.5, SrcY: 0.5, ColorA: alpha})
		}
		indices = append(indices, first, first+1, first+2, first, first+2, first+3)
	}
	if len(indices) > 0 {
		screen.DrawTriangles(vertices, indices, g.pixel, nil)
	}
}
