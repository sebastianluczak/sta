package game

import (
	"image"
	"image/color"
	"math"
	"math/rand/v2"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/sebastianluczak/sta/internal/drive"
)

// treeShadowScale shortens tree shadows against building shadows, since trees are much lower.
const treeShadowScale = 0.6

// treeRadii are the canopy radii of the tree sprite variants.
var treeRadii = [...]int{7, 8, 9}

type tree struct {
	at      image.Point // Canopy centre in world pixels.
	variant int         // Index into treeRadii.
}

// parkTrees plants a loose grid of trees in each quarter of every park, nudged so no two rows line up.
func parkTrees(city drive.City) []tree {
	var trees []tree
	for _, block := range city.Blocks {
		if block.Kind != drive.BlockPark {
			continue
		}
		mid := block.Lot.Min.Add(block.Lot.Size().Div(2))
		for _, dy := range [...]int{-72, -38, 38, 72} {
			for _, dx := range [...]int{-68, -34, 34, 68} {
				rng := rand.New(rand.NewPCG(uint64(mid.X+dx), uint64(mid.Y+dy)))
				trees = append(trees, tree{
					at:      image.Pt(mid.X+dx+rng.IntN(9)-4, mid.Y+dy+rng.IntN(9)-4),
					variant: rng.IntN(len(treeRadii)),
				})
			}
		}
	}
	return trees
}

type lobe struct{ x, y, r float64 }

// drawTreeCanopy paints a tree from above as a cluster of rounded leaf lobes, lit from the north-west.
// The colours are surface colours: the light map darkens them at night.
func drawTreeCanopy(radius int, seed uint64) *image.NRGBA {
	rim := color.NRGBA{R: 30, G: 82, B: 52, A: 255}
	base := color.NRGBA{R: 44, G: 112, B: 62, A: 255}
	mid := color.NRGBA{R: 62, G: 142, B: 72, A: 255}
	highlight := color.NRGBA{R: 104, G: 176, B: 88, A: 255}
	ladder := [...]color.NRGBA{rim, base, mid, highlight}

	size := 2*radius + 2
	centre := float64(size) / 2
	r := float64(radius)
	rng := rand.New(rand.NewPCG(seed, 7))
	lobes := []lobe{{centre, centre, 0.78 * r}}
	const outer = 6
	for i := range outer {
		angle := 2 * math.Pi * (float64(i) + 0.5*rng.Float64()) / outer
		reach := (0.5 + 0.15*rng.Float64()) * r
		lobes = append(lobes, lobe{centre + reach*math.Cos(angle), centre + reach*math.Sin(angle), (0.45 + 0.15*rng.Float64()) * r})
	}

	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	for y := range size {
		for x := range size {
			px, py := float64(x)+0.5, float64(y)+0.5
			var top *lobe
			for i := range lobes {
				if math.Hypot(px-lobes[i].x, py-lobes[i].y) <= lobes[i].r {
					top = &lobes[i]
				}
			}
			if top == nil {
				continue
			}
			lx, ly := (px-top.x)/top.r, (py-top.y)/top.r
			light := -(lx + ly) / math.Sqrt2
			if math.Hypot(lx, ly) > 0.82 {
				img.SetNRGBA(x, y, rim)
				continue
			}
			// Single leaves catch more or less light than their neighbours, a step either way on the ladder.
			shift := 0
			switch leaf := cellHash(x, y, seed+7); {
			case leaf < 0.16:
				shift = -1
			case leaf > 0.86:
				shift = 1
			}
			tone := 1
			switch {
			case light > 0.5:
				tone = 3
			case light > -0.15:
				tone = 2
			}
			img.SetNRGBA(x, y, ladder[max(0, min(len(ladder)-1, tone+shift))])
		}
	}
	return img
}

func newTreeSprites() [len(treeRadii)]*ebiten.Image {
	var sprites [len(treeRadii)]*ebiten.Image
	for variant, radius := range treeRadii {
		sprites[variant] = ebiten.NewImageFromImage(drawTreeCanopy(radius, uint64(variant)+1))
	}
	return sprites
}

// drawTrees draws the canopies in view, centred on their trees.
func (g *Game) drawTrees(screen *ebiten.Image, view ebiten.GeoM, visible image.Rectangle, filter ebiten.Filter) {
	for _, tree := range g.trees {
		if !tree.at.In(visible) {
			continue
		}
		g.counts.trees++
		sprite := g.treeSprites[tree.variant]
		half := float64(sprite.Bounds().Dx()) / 2
		opts := ebiten.DrawImageOptions{Filter: filter}
		opts.GeoM.Translate(float64(tree.at.X)-half, float64(tree.at.Y)-half)
		opts.GeoM.Concat(view)
		screen.DrawImage(sprite, &opts)
	}
}

// circlePoints approximates a circle with a polygon.
func circlePoints(centre image.Point, radius float64, sides int) []point {
	return discPoints(float64(centre.X), float64(centre.Y), radius, sides)
}

// discPoints approximates a circle with a polygon around a centre that need not be on a whole pixel.
func discPoints(x, y, radius float64, sides int) []point {
	points := make([]point, sides)
	for i := range points {
		sin, cos := math.Sincos(2 * math.Pi * float64(i) / float64(sides))
		points[i] = point{x + radius*cos, y + radius*sin}
	}
	return points
}
