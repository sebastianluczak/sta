package game

import (
	_ "embed"
	"fmt"
	"image"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/sabre-internal/personal.sebastian-luczak1-ctr/sta/internal/drive"
)

const (
	spillLamps      = 4   // Must match the length of the Lamps array in spill.kage.
	spillReach      = 110 // How far away a street lamp can still glint in a pool.
	spillLampHeight = 30  // How high, in world pixels, a lamp head sits above the ground.
	spillExtent     = 2.7 // The shader draws within this many radii of the pool's centre.
	spillScale      = 0.7 // Overall size of every pool; lower for smaller puddles.
)

//go:embed spill.kage
var spillShaderSource []byte

func newSpillShader() (*ebiten.Shader, error) {
	shader, err := ebiten.NewShader(spillShaderSource)
	if err != nil {
		return nil, fmt.Errorf("compile spill shader: %w", err)
	}
	return shader, nil
}

// spillRadius gives each pool its own size, from its seed.
func spillRadius(seed float64) float64 {
	_, fraction := math.Modf(math.Abs(seed) * 0.618)
	return spillScale * (11 + 6*fraction)
}

// spillUniforms describes one pool, the sky above it and the lamps beside it to spill.kage.
func spillUniforms(spill drive.Spill, view ebiten.GeoM, sky skyState, poles []drive.Pole) map[string]any {
	inverse := view
	inverse.Invert()
	originX, originY := inverse.Apply(0, 0)

	lamps := make([]float32, 4*spillLamps)
	for i, pole := range poles[:min(len(poles), spillLamps)] {
		copy(lamps[4*i:], []float32{
			float32(float64(pole.Head.X) - spill.X),
			float32(float64(pole.Head.Y) - spill.Y),
			spillLampHeight,
			float32(sky.lamps),
		})
	}
	// An empty slot must still be a valid light: a lamp far overhead at no brightness.
	for i := len(poles); i < spillLamps; i++ {
		lamps[4*i+2] = spillLampHeight
	}
	return map[string]any{
		"Origin": []float32{float32(originX), float32(originY)},
		"Scale":  float32(view.Element(0, 0)),
		"Center": []float32{float32(spill.X), float32(spill.Y)},
		"Angle":  float32(spill.Angle),
		"Radius": float32(spillRadius(spill.Seed)),
		"Seed":   float32(math.Mod(spill.Seed, 64)),
		"Age":    float32(spill.Age),
		"Lamps":  lamps,
		"Sun":    sky.sun[:],
		"Moon":   sky.moon[:],
		"Sky":    []float32{sky.ambient[0], sky.ambient[1], sky.ambient[2]},
	}
}

// drawSpills draws the pools lying in view, onto the ground and under everything that stands on it.
func (g *Game) drawSpills(screen *ebiten.Image, view ebiten.GeoM, visible image.Rectangle, sky skyState) {
	for _, spill := range g.sim.Spills() {
		if !image.Pt(int(spill.X), int(spill.Y)).In(visible) {
			continue
		}
		half := spillExtent * spillRadius(spill.Seed)
		size := int(math.Ceil(2 * half))
		opts := ebiten.DrawRectShaderOptions{
			Uniforms: spillUniforms(spill, view, sky, g.sim.City().PolesNear(spill.X, spill.Y, spillReach, spillLamps)),
		}
		opts.GeoM.Translate(spill.X-half, spill.Y-half)
		opts.GeoM.Concat(view)
		screen.DrawRectShader(size, size, g.spillShader, &opts)
	}
}
