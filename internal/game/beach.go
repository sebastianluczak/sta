package game

import (
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/sebastianluczak/sta/internal/drive"
)

const (
	towelLength = 14
	towelWidth  = 8

	umbrellaRadius = 11
	// umbrellaShadowScale is how far an umbrella's shadow is thrown, against a building's.
	umbrellaShadowScale = 0.5
	// sinkShrink is how much smaller a car looks as it goes under, as a share of its size.
	sinkShrink = 0.3
	sinkDim    = 0.5 // And how much darker.
)

// towelPalette and umbrellaPalette are the bright colours of the beach, indexed by drive.Towel.Color.
var towelPalette = [drive.TowelColors]color.RGBA{
	{R: 232, G: 96, B: 84, A: 255},
	{R: 56, G: 176, B: 190, A: 255},
	{R: 242, G: 200, B: 70, A: 255},
	{R: 70, G: 110, B: 210, A: 255},
	{R: 236, G: 120, B: 170, A: 255},
	{R: 96, G: 190, B: 110, A: 255},
}

// renderTowel paints a towel from above: a coloured cloth with two pale stripes across each end and a fringe.
func renderTowel(base color.RGBA) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, towelLength, towelWidth))
	stripe := scale(rgb(240, 240, 236), 1)
	for y := range towelWidth {
		for x := range towelLength {
			ink := scale(base, 1)
			switch {
			case x < 2 || x >= towelLength-2:
				ink = scale(base, 0.8) // The fringed ends.
			case x == 3 || x == 4 || x == towelLength-4 || x == towelLength-5:
				ink = stripe
			}
			if y == 0 || y == towelWidth-1 {
				ink = scale(base, 0.85)
			} else if (x+y)%2 == 0 && ink == scale(base, 1) {
				ink = scale(base, 0.95) // The weave.
			}
			img.SetNRGBA(x, y, ink)
		}
	}
	return img
}

// renderUmbrella paints a beach umbrella from above: pie-slice panels alternating the colour and white, shaded to
// look domed, with the pole's tip at the centre.
func renderUmbrella(base color.RGBA) *image.NRGBA {
	size := 2*umbrellaRadius + 2
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	centre := float64(size) / 2
	const panels = 8
	for y := range size {
		for x := range size {
			dx, dy := float64(x)+0.5-centre, float64(y)+0.5-centre
			distance := math.Hypot(dx, dy)
			if distance > umbrellaRadius {
				continue
			}
			wedge := int((math.Atan2(dy, dx) + math.Pi) / (2 * math.Pi) * panels)
			ink := base
			if wedge%2 == 1 {
				ink = rgb(244, 244, 240)
			}
			// Domed: lit from the north-west, darker towards the rim.
			shade := 1.12 - 0.4*distance/umbrellaRadius - 0.1*(dx+dy)/umbrellaRadius
			img.SetNRGBA(x, y, scale(ink, shade))
		}
	}
	for _, p := range [...]image.Point{{size / 2, size / 2}, {size/2 - 1, size / 2}, {size / 2, size/2 - 1}, {size/2 - 1, size/2 - 1}} {
		img.SetNRGBA(p.X, p.Y, scale(rgb(70, 60, 54), 1))
	}
	return img
}

func newTowelSprites() ([drive.TowelColors]*ebiten.Image, [drive.TowelColors]*ebiten.Image) {
	var towels, umbrellas [drive.TowelColors]*ebiten.Image
	for i, base := range towelPalette {
		towels[i] = ebiten.NewImageFromImage(renderTowel(base))
		umbrellas[i] = ebiten.NewImageFromImage(renderUmbrella(base))
	}
	return towels, umbrellas
}

// drawTowels lays out the towels on the sand, under the people lying on them.
func (g *Game) drawTowels(screen *ebiten.Image, view ebiten.GeoM, visible image.Rectangle, filter ebiten.Filter) {
	for _, towel := range g.sim.City().Towels {
		if !image.Pt(int(towel.X), int(towel.Y)).In(visible) {
			continue
		}
		opts := ebiten.DrawImageOptions{Filter: filter}
		opts.GeoM.Translate(-towelLength/2.0, -towelWidth/2.0)
		opts.GeoM.Rotate(towel.Angle)
		opts.GeoM.Translate(towel.X, towel.Y)
		opts.GeoM.Concat(view)
		screen.DrawImage(g.towelSprites[towel.Color], &opts)
	}
}

// drawUmbrellas draws the beach umbrellas over everything on the sand, lit by the sky.
func (g *Game) drawUmbrellas(screen *ebiten.Image, view ebiten.GeoM, visible image.Rectangle, filter ebiten.Filter, sky skyState) {
	tint := propTint(sky)
	for _, towel := range g.sim.City().Towels {
		if !towel.Umbrella || !image.Pt(int(towel.X), int(towel.Y)).In(visible) {
			continue
		}
		half := float64(g.umbrellaSprites[towel.Color].Bounds().Dx()) / 2
		opts := ebiten.DrawImageOptions{Filter: filter}
		opts.GeoM.Translate(towel.X-half, towel.Y-half)
		opts.GeoM.Concat(view)
		opts.ColorScale.Scale(tint[0], tint[1], tint[2], 1)
		screen.DrawImage(g.umbrellaSprites[towel.Color], &opts)
	}
}

// sinkTint is the brightness a car is left with as it sinks: darker and a little bluer.
func sinkTint(sink float64) (r, gr, b float32) {
	dim := float32(1 - sinkDim*sink)
	return dim * float32(1-0.15*sink), dim, dim * float32(1+0.05*sink)
}

// sinkScale is how big a car looks as it goes under the water.
func sinkScale(sink float64) float64 { return 1 - sinkShrink*math.Min(1, math.Max(0, sink)) }
