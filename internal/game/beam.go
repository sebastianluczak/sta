package game

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

const (
	beamSpread = 30 * math.Pi / 180 // Half-angle of the wedge scanned for buildings.
	beamRays   = 96
	// beamRange only needs to outrun the beam sprite, which is cut off by its own fade.
	beamRange = 150
)

// shapeBeam redraws beamView as the headlight beam clipped to what the car can see, so buildings cast shadows.
func (g *Game) shapeBeam(x, y, heading float64) {
	reach := g.sim.City().LightSweep(x, y, heading, beamSpread, beamRange, beamRays)
	g.beamView.Clear()
	g.beamView.DrawTriangles(beamFan(reach, beamSpread, g.beamView.Bounds().Dy()), g.beamIndices, g.pixel, nil)
	g.beamView.DrawImage(g.beams, &ebiten.DrawImageOptions{Blend: ebiten.BlendSourceIn})
}

// beamFan returns a triangle fan, in beam-sprite pixels, covering the area lit around the car. It starts at the
// car's centre and ends each ray at its reach; rays span -spread..spread around the heading.
func beamFan(reach []float64, spread float64, height int) []ebiten.Vertex {
	vertex := func(x, y float64) ebiten.Vertex {
		return ebiten.Vertex{
			DstX: float32(x), DstY: float32(y),
			SrcX: 0.5, SrcY: 0.5,
			ColorR: 1, ColorG: 1, ColorB: 1, ColorA: 1,
		}
	}
	mid := float64(height) / 2
	fan := make([]ebiten.Vertex, 0, len(reach)+1)
	fan = append(fan, vertex(-carWidth/2, mid))
	for i, distance := range reach {
		sin, cos := math.Sincos(spread * (2*float64(i)/float64(len(reach)-1) - 1))
		fan = append(fan, vertex(distance*cos-carWidth/2, distance*sin+mid))
	}
	return fan
}

// fanIndices joins the vertices of a beamFan with the given number of rays into triangles.
func fanIndices(rays int) []uint16 {
	indices := make([]uint16, 0, 3*(rays-1))
	for i := 1; i < rays; i++ {
		indices = append(indices, 0, uint16(i), uint16(i+1))
	}
	return indices
}
