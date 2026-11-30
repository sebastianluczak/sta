package game

import (
	_ "embed"
	"fmt"
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/sebastianluczak/sta/internal/drive"
)

//go:embed roof.kage
var roofShaderSource []byte

func newRoofShader() (*ebiten.Shader, error) {
	shader, err := ebiten.NewShader(roofShaderSource)
	if err != nil {
		return nil, fmt.Errorf("compile roof shader: %w", err)
	}
	return shader, nil
}

// roofTones are the base colours of downtown roofs; warehouses are all one dull tone.
var roofTones = [...]color.RGBA{
	albedo(43, 64, 91),
	albedo(68, 49, 87),
	albedo(39, 72, 82),
}

// roofTone picks a building's base colour from where it stands in the city.
func roofTone(block, building int, kind drive.BlockKind) color.RGBA {
	switch kind {
	case drive.BlockWarehouse:
		return albedo(58, 61, 76)
	case drive.BlockRepair:
		return albedo(30, 92, 128)
	case drive.BlockGunShop:
		return albedo(70, 28, 36)
	case drive.BlockBank:
		return albedo(88, 82, 50)
	}
	return roofTones[(block+building)%len(roofTones)]
}

// roofSeed turns a building's position into a number in [0, 64) that makes its roof unlike the others.
func roofSeed(roof image.Rectangle) float64 {
	h := uint32(roof.Min.X)*73856093 ^ uint32(roof.Min.Y)*19349663
	h ^= h >> 13
	h *= 0x5bd1e995
	h ^= h >> 15
	return float64(h&0xffff) / 1024
}

// roofUniforms describes one roof, the camera and the light to roof.kage.
func roofUniforms(view ebiten.GeoM, roof image.Rectangle, tone color.RGBA, isWarehouse bool, sky skyState) map[string]any {
	inverse := view
	inverse.Invert()
	originX, originY := inverse.Apply(0, 0)
	kind := float32(0)
	if isWarehouse {
		kind = 1
	}
	return map[string]any{
		"Origin":  []float32{float32(originX), float32(originY)},
		"Scale":   float32(view.Element(0, 0)),
		"Rect":    []float32{float32(roof.Min.X), float32(roof.Min.Y), float32(roof.Max.X), float32(roof.Max.Y)},
		"Seed":    float32(roofSeed(roof)),
		"Kind":    kind,
		"Tone":    []float32{float32(tone.R) / 255, float32(tone.G) / 255, float32(tone.B) / 255},
		"Ambient": []float32{min(1, sky.ambient[0]), min(1, sky.ambient[1]), min(1, sky.ambient[2])},
		"Sun":     sky.sun[:],
		"Moon":    sky.moon[:],
	}
}

// drawRoofs paints the roof of every building in view over the lit scene.
func (g *Game) drawRoofs(screen *ebiten.Image, view ebiten.GeoM, visible image.Rectangle, sky skyState) {
	for i, block := range g.sim.City().Blocks {
		for j, roof := range block.Buildings {
			if !roof.Overlaps(visible) {
				continue
			}
			g.counts.roofs++
			opts := ebiten.DrawRectShaderOptions{
				Uniforms: roofUniforms(view, roof, roofTone(i, j, block.Kind), block.Kind == drive.BlockWarehouse || block.Kind == drive.BlockRepair, sky),
			}
			opts.GeoM.Translate(float64(roof.Min.X), float64(roof.Min.Y))
			opts.GeoM.Concat(view)
			screen.DrawRectShader(roof.Dx(), roof.Dy(), g.roofShader, &opts)
		}
	}
}
