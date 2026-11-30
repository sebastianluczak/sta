package game

import (
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

func textureTiles() map[string]func() (*image.NRGBA, color.RGBA) {
	return map[string]func() (*image.NRGBA, color.RGBA){
		"asphalt": func() (*image.NRGBA, color.RGBA) {
			base := albedo(32, 36, 51)
			return newAsphaltTile(base, 11, 0.35), base
		},
		"concrete": func() (*image.NRGBA, color.RGBA) {
			base := albedo(42, 49, 63)
			return newConcreteTile(base, 22, 16, 0.5), base
		},
		"grass": func() (*image.NRGBA, color.RGBA) {
			base := albedo(29, 62, 54)
			return newGrassTile(base, 31), base
		},
		"gravel": func() (*image.NRGBA, color.RGBA) {
			base := albedo(78, 99, 87)
			return newGravelTile(base, 32), base
		},
	}
}

func luma(c color.NRGBA) float64 { return 0.299*float64(c.R) + 0.587*float64(c.G) + 0.114*float64(c.B) }

func TestTexturesAreDeterministic(t *testing.T) {
	for name, make := range textureTiles() {
		first, _ := make()
		second, _ := make()
		if string(first.Pix) != string(second.Pix) {
			t.Errorf("%s tile differs between two builds", name)
		}
	}
}

func TestTexturesKeepTheirBaseColour(t *testing.T) {
	for name, make := range textureTiles() {
		img, base := make()
		var sum float64
		for y := range textureTile {
			for x := range textureTile {
				sum += luma(img.NRGBAAt(x, y))
			}
		}
		mean := sum / (textureTile * textureTile)
		want := 0.299*float64(base.R) + 0.587*float64(base.G) + 0.114*float64(base.B)
		if math.Abs(mean-want)/want > 0.12 {
			t.Errorf("%s tile averages luma %.1f, want within 12%% of its base colour's %.1f", name, mean, want)
		}
	}
}

func TestTexturesHaveDetail(t *testing.T) {
	for name, make := range textureTiles() {
		img, _ := make()
		seen := map[color.NRGBA]bool{}
		for y := range textureTile {
			for x := range textureTile {
				seen[img.NRGBAAt(x, y)] = true
			}
		}
		if len(seen) < 24 {
			t.Errorf("%s tile has only %d distinct colours, want a textured surface", name, len(seen))
		}
	}
}

// A tile that wraps steps across its edge no more sharply than it does across any other slab boundary: the 16-pixel
// columns where its joints fall.
func TestTexturesWrapWithoutASeam(t *testing.T) {
	for name, make := range textureTiles() {
		img, _ := make()
		step := func(x, y int) float64 {
			return math.Abs(luma(img.NRGBAAt(x, y)) - luma(img.NRGBAAt((x+1)%textureTile, y)))
		}
		var inside, edge float64
		for y := range textureTile {
			for x := 15; x < textureTile-1; x += 16 {
				inside += step(x, y)
			}
			edge += step(textureTile-1, y)
		}
		inside /= textureTile * (textureTile/16 - 1)
		edge /= textureTile
		if edge > 1.5*inside+2 {
			t.Errorf("%s tile shows a seam: edge step %.2f against %.2f at its other boundaries", name, edge, inside)
		}
	}
}

func TestTileFillAcceptsAnyRectangle(t *testing.T) {
	ground := newGroundTextures()
	dst := ebiten.NewImage(300, 200)
	for _, rect := range [...]image.Rectangle{
		dst.Bounds(),
		image.Rect(37, 53, 190, 201),
		image.Rect(-40, -40, 20, 20),
		image.Rect(250, 150, 900, 900),
		image.Rect(10, 10, 10, 90),
		{},
	} {
		tileFill(dst, rect, ground.concrete)
	}
}
