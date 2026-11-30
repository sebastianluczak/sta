package game

import (
	"image"
	"image/color"
	"math"
	"runtime"
	"sync"

	"github.com/sabre-internal/personal.sebastian-luczak1-ctr/sta/internal/drive"
)

const (
	lampStrength = 2.2   // Light a lamp gives the floor straight below it, before falloff.
	lampFalloff  = 34.0  // Distance at which a lamp has dropped to a quarter of that.
	lampReach    = 130.0 // Beyond this a lamp gives nothing.
	lampTube     = 2.5   // Radius of a lamp's glowing tube; sampling it softens shadow edges.
	lampEncode   = 3.0   // The baked lamp image holds the light divided by this, so it fits a byte.
)

// lampWarmth is the colour of the ceiling lamps: a warm white.
var lampWarmth = [3]float64{1.0, 0.86, 0.62}

// bakedLight is what the ceiling lamps leave on a room's floor and furniture. The lamps and the furniture never move, so
// it is worked out once: one value per pixel of the building's footprint.
type bakedLight struct {
	origin image.Point // The building's top-left corner in world pixels.
	size   image.Point
	lamp   []float32 // Lamp light, red green blue per pixel, shadowed by the furniture.
	open   []float32 // How open the pixel is to the room, from 1 in the middle down towards 0 hard against a wall.
}

type solidBox struct{ lo, hi [3]float64 }

// segmentHitsBox reports whether the straight line from a to b passes through the box.
func segmentHitsBox(a, b [3]float64, box solidBox) bool {
	tmin, tmax := 0.0, 1.0
	for axis := range a {
		d := b[axis] - a[axis]
		if math.Abs(d) < 1e-9 {
			if a[axis] < box.lo[axis] || a[axis] > box.hi[axis] {
				return false
			}
			continue
		}
		t0, t1 := (box.lo[axis]-a[axis])/d, (box.hi[axis]-a[axis])/d
		if t0 > t1 {
			t0, t1 = t1, t0
		}
		tmin, tmax = max(tmin, t0), min(tmax, t1)
		if tmin >= tmax {
			return false
		}
	}
	return true
}

// rectGap is how far a point is from a rectangle: zero on or inside it.
func rectGap(x, y float64, r image.Rectangle) float64 {
	dx := max(float64(r.Min.X)-x, 0, x-float64(r.Max.X))
	dy := max(float64(r.Min.Y)-y, 0, y-float64(r.Max.Y))
	return math.Hypot(dx, dy)
}

// bakeInterior casts a ray from every pixel of the room to every lamp, through the furniture, and records the light that
// arrives. Furniture tops are lit from their own height, so they are not left in the shadow of the box they belong to.
func bakeInterior(in drive.Interior) bakedLight {
	size := in.Building.Size()
	baked := bakedLight{
		origin: in.Building.Min,
		size:   size,
		lamp:   make([]float32, 3*size.X*size.Y),
		open:   make([]float32, size.X*size.Y),
	}
	boxes := make([]solidBox, len(in.Furniture))
	for i, piece := range in.Furniture {
		boxes[i] = solidBox{
			lo: [3]float64{float64(piece.Rect.Min.X), float64(piece.Rect.Min.Y), 0},
			hi: [3]float64{float64(piece.Rect.Max.X), float64(piece.Rect.Max.Y), float64(piece.Height)},
		}
	}
	tube := [...][2]float64{{0, 0}, {lampTube, 0}, {-lampTube, 0}, {0, lampTube}, {0, -lampTube}}

	row := func(ty int) {
		y := float64(in.Building.Min.Y+ty) + 0.5
		for tx := range size.X {
			x := float64(in.Building.Min.X+tx) + 0.5
			surface, top := 0.0, -1
			for i, piece := range in.Furniture {
				if image.Pt(int(x), int(y)).In(piece.Rect) && float64(piece.Height) >= surface {
					surface, top = float64(piece.Height), i
				}
			}
			from := [3]float64{x, y, surface + 0.2}
			var light [3]float64
			for _, lamp := range in.Lamps {
				lx, ly := float64(lamp.X)+0.5, float64(lamp.Y)+0.5
				dx, dy, dz := lx-x, ly-y, drive.LampHeight-from[2]
				distance := math.Sqrt(dx*dx + dy*dy + dz*dz)
				if distance >= lampReach {
					continue
				}
				seen := 0.0
				for _, offset := range tube {
					to := [3]float64{lx + offset[0], ly + offset[1], drive.LampHeight}
					blocked := false
					for i, box := range boxes {
						if i != top && segmentHitsBox(from, to, box) {
							blocked = true
							break
						}
					}
					if !blocked {
						seen += 1.0 / float64(len(tube))
					}
				}
				falloff := distance / lampFalloff
				reach := 1 - (distance/lampReach)*(distance/lampReach)
				strength := lampStrength * (dz / distance) / (1 + falloff*falloff) * reach * seen
				for c := range light {
					light[c] += strength * lampWarmth[c]
				}
			}
			at := ty*size.X + tx
			for c := range light {
				baked.lamp[3*at+c] = float32(light[c])
			}
			baked.open[at] = float32(openness(in, x, y, top >= 0))
		}
	}

	var wg sync.WaitGroup
	rows := make(chan int)
	for range runtime.NumCPU() {
		wg.Go(func() {
			for ty := range rows {
				row(ty)
			}
		})
	}
	for ty := range size.Y {
		rows <- ty
	}
	close(rows)
	wg.Wait()
	return baked
}

// openness is 1 where nothing crowds a point and falls towards a floor of about a half hard against a wall or a piece
// of furniture, the way a corner collects less light. A furniture top is open: nothing stands on it. interior.kage
// repeats this falloff per pixel; keep the two in step.
func openness(in drive.Interior, x, y float64, onTop bool) float64 {
	if onTop {
		return 1
	}
	open := 1.0
	crowd := func(gap, height, strength float64) {
		open *= 1 - strength*math.Exp(-gap/(2.2+0.1*height))
	}
	floor := in.Floor
	wall := min(x-float64(floor.Min.X), float64(floor.Max.X)-x, y-float64(floor.Min.Y), float64(floor.Max.Y)-y)
	crowd(max(wall, 0), 40, 0.55)
	for _, piece := range in.Furniture {
		crowd(rectGap(x, y, piece.Rect), float64(piece.Height), 0.5)
	}
	return open
}

// at returns the baked lamp light and openness at a world point.
func (b bakedLight) at(x, y float64) (lamp [3]float32, open float32) {
	tx := min(max(int(math.Floor(x))-b.origin.X, 0), b.size.X-1)
	ty := min(max(int(math.Floor(y))-b.origin.Y, 0), b.size.Y-1)
	i := ty*b.size.X + tx
	return [3]float32{b.lamp[3*i], b.lamp[3*i+1], b.lamp[3*i+2]}, b.open[i]
}

// image holds the lamp light as an opaque image for the interior shader, one pixel to each building pixel.
func (b bakedLight) image() *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, b.size.X, b.size.Y))
	byteOf := func(v float64) uint8 { return uint8(min(255, max(0, v*255+0.5))) }
	for ty := range b.size.Y {
		for tx := range b.size.X {
			i := ty*b.size.X + tx
			img.SetRGBA(tx, ty, color.RGBA{
				R: byteOf(float64(b.lamp[3*i]) / lampEncode),
				G: byteOf(float64(b.lamp[3*i+1]) / lampEncode),
				B: byteOf(float64(b.lamp[3*i+2]) / lampEncode),
				A: 255,
			})
		}
	}
	return img
}
