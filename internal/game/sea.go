package game

import (
	_ "embed"
	"fmt"
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/sabre-internal/personal.sebastian-luczak1-ctr/sta/internal/drive"
)

//go:embed water.kage
var waterShaderSource []byte

func newWaterShader() (*ebiten.Shader, error) {
	shader, err := ebiten.NewShader(waterShaderSource)
	if err != nil {
		return nil, fmt.Errorf("compile water shader: %w", err)
	}
	return shader, nil
}

// waterUniforms describes the camera to water.kage so it can work out the world position of every screen pixel.
func waterUniforms(view ebiten.GeoM, land image.Rectangle, mouths []image.Rectangle, seconds float64) map[string]any {
	inverse := view
	inverse.Invert()
	originX, originY := inverse.Apply(0, 0)
	// Slots with no river parked far away, where they can never be the nearest mouth.
	const maxMouths = 4
	packed := make([]float32, 4*maxMouths)
	for i := range packed {
		packed[i] = -1e6
	}
	for i, mouth := range mouths[:min(len(mouths), maxMouths)] {
		copy(packed[4*i:], []float32{float32(mouth.Min.X), float32(mouth.Min.Y), float32(mouth.Max.X), float32(mouth.Max.Y)})
	}
	return map[string]any{
		"Mouths":       packed,
		"Time":         float32(seconds),
		"Origin":       []float32{float32(originX), float32(originY)},
		"Scale":        float32(view.Element(0, 0)),
		"Land":         []float32{float32(land.Min.X), float32(land.Min.Y), float32(land.Max.X), float32(land.Max.Y)},
		"NightAmbient": []float32{float32(nightAmbient[0]), float32(nightAmbient[1]), float32(nightAmbient[2])},
		"BeachWidth":   float32(drive.BeachWidth),
	}
}

// riverMouths lists the water bodies that reach the island's edge, where they open into the sea.
func riverMouths(city drive.City) []image.Rectangle {
	var mouths []image.Rectangle
	for _, water := range city.Water {
		if water.Min.X <= city.Bounds.Min.X || water.Max.X >= city.Bounds.Max.X ||
			water.Min.Y <= city.Bounds.Min.Y || water.Max.Y >= city.Bounds.Max.Y {
			mouths = append(mouths, water)
		}
	}
	return mouths
}

// drawSea paints every body of water, the open sea included, behind the baked land.
func (g *Game) drawSea(screen *ebiten.Image, view ebiten.GeoM, land image.Rectangle) {
	bounds := screen.Bounds()
	screen.DrawRectShader(bounds.Dx(), bounds.Dy(), g.waterShader, &ebiten.DrawRectShaderOptions{
		Uniforms: waterUniforms(view, land, g.mouths, float64(g.ticks)/drive.TicksPerSecond),
	})
}
