package game

import (
	"image"
	"image/color"
	"math"
	"math/rand/v2"

	"github.com/hajimehoshi/ebiten/v2"
)

// textureTile is the side of every ground texture tile. Each tile wraps around, so copies laid side by side show no seam.
const textureTile = 128

// cellHash is a repeatable pseudo-random number in [0, 1) for an integer lattice point.
func cellHash(x, y int, seed uint64) float64 {
	h := uint64(x)*0x9E3779B97F4A7C15 ^ uint64(y)*0xC2B2AE3D27D4EB4F ^ (seed+1)*0x165667B19E3779F9
	h ^= h >> 29
	h *= 0xBF58476D1CE4E5B9
	h ^= h >> 32
	return float64(h>>11) / (1 << 53)
}

// tileNoise is smooth value noise with one lattice point every cell pixels, wrapping at the tile's edges. cell must
// divide textureTile.
func tileNoise(x, y, cell int, seed uint64) float64 {
	period := textureTile / cell
	fx, fy := float64(x)/float64(cell), float64(y)/float64(cell)
	ix, iy := int(fx), int(fy)
	tx, ty := fx-float64(ix), fy-float64(iy)
	tx, ty = tx*tx*(3-2*tx), ty*ty*(3-2*ty)
	at := func(i, j int) float64 { return cellHash(i%period, j%period, seed) }
	top := at(ix, iy)*(1-tx) + at(ix+1, iy)*tx
	bottom := at(ix, iy+1)*(1-tx) + at(ix+1, iy+1)*tx
	return top*(1-ty) + bottom*ty
}

// tileCracks marks the pixels of a few hairline cracks that wander across the tile and wrap around its edges.
func tileCracks(count int, seed uint64) *[textureTile][textureTile]bool {
	var cracks [textureTile][textureTile]bool
	rng := rand.New(rand.NewPCG(seed, 3))
	for range count {
		x, y := rng.Float64()*textureTile, rng.Float64()*textureTile
		angle := rng.Float64() * 2 * math.Pi
		for range 18 + rng.IntN(30) {
			angle += (rng.Float64() - 0.5) * 0.9
			x += math.Cos(angle)
			y += math.Sin(angle)
			cracks[(int(y)%textureTile+textureTile)%textureTile][(int(x)%textureTile+textureTile)%textureTile] = true
		}
	}
	return &cracks
}

// shade is base lit by factor, as a pixel of a tile.
func shade(base color.RGBA, factor float64) color.NRGBA { return scale(base, factor) }

// newAsphaltTile paints worn tarmac: fine grain, loose stones, resurfaced patches, hairline cracks and, where stains is
// above zero, dark oil. base is a surface colour.
func newAsphaltTile(base color.RGBA, seed uint64, stains float64) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, textureTile, textureTile))
	cracks := tileCracks(3, seed)
	for y := range textureTile {
		for x := range textureTile {
			v := 1 + 0.10*(cellHash(x, y, seed)-0.5)
			v *= 0.94 + 0.12*tileNoise(x, y, 32, seed+1)
			v *= 0.97 + 0.06*tileNoise(x, y, 8, seed+2)
			switch stone := cellHash(x, y, seed+3); {
			case stone > 0.988:
				v *= 1.28
			case stone < 0.008:
				v *= 0.78
			}
			if tileNoise(x, y, 32, seed+4) > 0.8 {
				v *= 0.93
			}
			if oil := tileNoise(x, y, 16, seed+5); stains > 0 && oil > 0.74 {
				v *= 1 - stains*0.3*min(1, (oil-0.74)/0.2)
			}
			if cracks[y][x] {
				v *= 0.6
			}
			img.SetNRGBA(x, y, shade(base, v))
		}
	}
	return img
}

// newConcreteTile paints poured slabs of the given size with joints, a lit lip on each slab's north-west edges, damp
// stains and cracks. wear, from 0 to 1, says how stained and cracked they are. slab must divide textureTile.
func newConcreteTile(base color.RGBA, seed uint64, slab int, wear float64) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, textureTile, textureTile))
	cracks := tileCracks(int(1+4*wear), seed)
	for y := range textureTile {
		for x := range textureTile {
			v := 0.95 + 0.10*cellHash(x/slab, y/slab, seed)
			v *= 0.96 + 0.08*cellHash(x, y, seed+1)
			v *= 0.95 + 0.10*tileNoise(x, y, 32, seed+2)
			if stain := tileNoise(x, y, 16, seed+3); stain > 0.76 {
				v *= 1 - wear*0.32*min(1, (stain-0.76)/0.2)
			}
			switch lx, ly := x%slab, y%slab; {
			case lx == 0 || ly == 0:
				v *= 0.72
			case lx == 1 || ly == 1:
				v *= 1.07
			}
			if cracks[y][x] {
				v *= 0.62
			}
			img.SetNRGBA(x, y, shade(base, v))
		}
	}
	return img
}

// flowerColours are the petals scattered in the grass.
var flowerColours = [...]color.RGBA{
	albedo(235, 232, 214),
	albedo(236, 196, 70),
	albedo(226, 118, 158),
	albedo(170, 140, 226),
}

// newGrassTile paints a mown lawn: faint stripes, clumps, blade flecks and the odd flower.
func newGrassTile(base color.RGBA, seed uint64) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, textureTile, textureTile))
	for y := range textureTile {
		for x := range textureTile {
			v := 0.92 + 0.16*tileNoise(x, y, 32, seed)
			if (y/16)%2 == 0 {
				v *= 1.04
			} else {
				v *= 0.96
			}
			if tileNoise(x, y, 8, seed+1) > 0.66 {
				v *= 0.9
			}
			switch blade := cellHash(x, y, seed+2); {
			case blade < 0.08:
				v *= 0.85
			case blade > 0.92:
				v *= 1.15
			}
			ink := shade(base, v)
			if flower := cellHash(x, y, seed+3); flower > 0.9968 {
				ink = shade(flowerColours[int(cellHash(x, y, seed+4)*float64(len(flowerColours)))], 1)
			}
			img.SetNRGBA(x, y, ink)
		}
	}
	return img
}

// newGravelTile paints a packed path of small pebbles.
func newGravelTile(base color.RGBA, seed uint64) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, textureTile, textureTile))
	for y := range textureTile {
		for x := range textureTile {
			v := 0.88 + 0.24*cellHash(x/2, y/2, seed)
			v *= 0.95 + 0.10*cellHash(x, y, seed+1)
			v *= 0.94 + 0.12*tileNoise(x, y, 16, seed+2)
			if cellHash(x, y, seed+3) > 0.985 {
				v *= 0.7
			}
			img.SetNRGBA(x, y, shade(base, v))
		}
	}
	return img
}

// groundTextures holds one tile for every surface of the baked ground.
type groundTextures struct {
	asphalt, deck, parking   *ebiten.Image
	pavement, concrete, yard *ebiten.Image
	forecourt                *ebiten.Image
	grass, gravel            *ebiten.Image
}

func newGroundTextures() groundTextures {
	tile := func(img *image.NRGBA) *ebiten.Image { return ebiten.NewImageFromImage(img) }
	return groundTextures{
		asphalt:   tile(newAsphaltTile(albedo(32, 36, 51), 11, 0.35)),
		deck:      tile(newAsphaltTile(albedo(44, 48, 66), 12, 0)),
		parking:   tile(newAsphaltTile(albedo(41, 44, 57), 13, 0.6)),
		pavement:  tile(newConcreteTile(albedo(76, 87, 105), 21, 8, 0.4)),
		concrete:  tile(newConcreteTile(albedo(42, 49, 63), 22, 16, 0.5)),
		yard:      tile(newConcreteTile(albedo(42, 49, 63), 23, 32, 1)),
		forecourt: tile(newConcreteTile(albedo(52, 58, 72), 24, 16, 0.3)),
		grass:     tile(newGrassTile(albedo(29, 62, 54), 31)),
		gravel:    tile(newGravelTile(albedo(78, 99, 87), 32)),
	}
}

// tileFill covers rect with copies of tile that line up with the world, so neighbouring rectangles of the same surface
// join without a seam.
func tileFill(dst *ebiten.Image, rect image.Rectangle, tile *ebiten.Image) {
	size := tile.Bounds().Dx()
	rect = rect.Intersect(dst.Bounds())
	if rect.Empty() {
		return
	}
	clip := dst.SubImage(rect).(*ebiten.Image)
	for y := rect.Min.Y - rect.Min.Y%size; y < rect.Max.Y; y += size {
		for x := rect.Min.X - rect.Min.X%size; x < rect.Max.X; x += size {
			var opts ebiten.DrawImageOptions
			opts.GeoM.Translate(float64(x), float64(y))
			clip.DrawImage(tile, &opts)
		}
	}
}
