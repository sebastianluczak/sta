package game

import (
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/sebastianluczak/sta/internal/drive"
)

const (
	// streetHalfWidth is half the width of a street, which is where the next street's junction box begins.
	streetHalfWidth = 32
	// wheelTrackOffset is how far the wheel tracks sit from the centre of a lane.
	wheelTrackOffset = 4
	// wearPiece is the length of one stretch of worn tarmac; each gets its own darkness.
	wearPiece = 32
)

// paintWear darkens the two wheel tracks of every lane, in pieces of varying strength, so the tarmac looks driven on.
func paintWear(dst *ebiten.Image, lanes, crossings []int, vertical bool) {
	for _, lane := range lanes {
		for i := 1; i < len(crossings); i++ {
			start, end := crossings[i-1]+streetHalfWidth, crossings[i]-streetHalfWidth
			for _, side := range [...]int{-16, 16} {
				for _, wheel := range [...]int{-wheelTrackOffset, wheelTrackOffset} {
					across := lane + side + wheel
					for p := start; p < end; p += wearPiece {
						alpha := 0.05 + 0.09*cellHash(p/wearPiece, across, uint64(lane))
						strip := image.Rect(p, across-1, min(p+wearPiece, end), across+1)
						if vertical {
							strip = image.Rect(across-1, p, across+1, min(p+wearPiece, end))
						}
						fill(dst, strip, color.NRGBA{A: uint8(255 * alpha)})
					}
				}
			}
		}
	}
}

// drawExpansionJoints cuts a joint across a bridge deck every so often, the way a road gives for the bridge's movement.
func drawExpansionJoints(dst *ebiten.Image, deck image.Rectangle) {
	const spacing = 48
	dark, lip := albedo(18, 20, 30), albedo(70, 76, 96)
	if deck.Dx() >= deck.Dy() {
		for x := deck.Min.X + spacing/2; x < deck.Max.X; x += spacing {
			fill(dst, image.Rect(x, deck.Min.Y, x+1, deck.Max.Y), dark)
			fill(dst, image.Rect(x+1, deck.Min.Y, x+2, deck.Max.Y), lip)
		}
		return
	}
	for y := deck.Min.Y + spacing/2; y < deck.Max.Y; y += spacing {
		fill(dst, image.Rect(deck.Min.X, y, deck.Max.X, y+1), dark)
		fill(dst, image.Rect(deck.Min.X, y+1, deck.Max.X, y+2), lip)
	}
}

// drawParkPaths lays the two gravel paths across a park, each edged with a dark border.
func drawParkPaths(dst *ebiten.Image, lot image.Rectangle, mid image.Point, gravel *ebiten.Image) {
	const half = 6
	edge := albedo(46, 62, 54)
	vertical := image.Rect(mid.X-half, lot.Min.Y+3, mid.X+half, lot.Max.Y-3)
	horizontal := image.Rect(lot.Min.X+3, mid.Y-half, lot.Max.X-3, mid.Y+half)
	for _, path := range [...]image.Rectangle{vertical, horizontal} {
		tileFill(dst, path, gravel)
	}
	// The edging sits on the grass beside each path, so it stops where the other path crosses.
	for _, y := range [...]int{horizontal.Min.Y, horizontal.Max.Y - 1} {
		fill(dst, image.Rect(lot.Min.X+3, y, vertical.Min.X, y+1), edge)
		fill(dst, image.Rect(vertical.Max.X, y, lot.Max.X-3, y+1), edge)
	}
	for _, x := range [...]int{vertical.Min.X, vertical.Max.X - 1} {
		fill(dst, image.Rect(x, lot.Min.Y+3, x+1, horizontal.Min.Y), edge)
		fill(dst, image.Rect(x, horizontal.Max.Y, x+1, lot.Max.Y-3), edge)
	}
}

// newManholeSprite paints a round iron cover seen from above: a rim, a cross of ribs and a lit north-west edge.
func newManholeSprite() *ebiten.Image {
	const size = 9
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	rim, plate, rib := scale(albedo(70, 74, 90), 1), scale(albedo(30, 32, 44), 1), scale(albedo(52, 56, 72), 1)
	for y := range size {
		for x := range size {
			dx, dy := float64(x)+0.5-size/2.0, float64(y)+0.5-size/2.0
			distance := math.Hypot(dx, dy)
			switch {
			case distance > 4.4:
				continue
			case distance > 3.4:
				img.SetNRGBA(x, y, rim)
			case x == size/2 || y == size/2 || x+y == size-1 || x == y:
				img.SetNRGBA(x, y, rib)
			default:
				img.SetNRGBA(x, y, plate)
			}
		}
	}
	return ebiten.NewImageFromImage(img)
}

// newDrainSprite paints a storm drain grating of the given size: a frame around dark slots.
func newDrainSprite(horizontal bool) *ebiten.Image {
	const long, short = 8, 3
	w, h := long, short
	if !horizontal {
		w, h = short, long
	}
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	frame, slot, bar := scale(albedo(64, 68, 84), 1), scale(albedo(10, 12, 18), 1), scale(albedo(46, 50, 64), 1)
	for y := range h {
		for x := range w {
			along := x
			if !horizontal {
				along = y
			}
			switch {
			case along == 0 || along == long-1 || (horizontal && (y == 0 || y == h-1)) || (!horizontal && (x == 0 || x == w-1)):
				img.SetNRGBA(x, y, frame)
			case along%2 == 0:
				img.SetNRGBA(x, y, bar)
			default:
				img.SetNRGBA(x, y, slot)
			}
		}
	}
	return ebiten.NewImageFromImage(img)
}

// drawStreetFurniture sets iron manhole covers into the roads and storm drains in the gutters along the pavement.
func drawStreetFurniture(dst *ebiten.Image, city drive.City) {
	manhole := newManholeSprite()
	put := func(sprite *ebiten.Image, x, y int) {
		var opts ebiten.DrawImageOptions
		opts.GeoM.Translate(float64(x), float64(y))
		dst.DrawImage(sprite, &opts)
	}
	for _, x := range city.StreetsX {
		for _, y := range city.StreetsY {
			if cellHash(x, y, 91) > 0.35 {
				put(manhole, x+16-4, y+64-4)
			}
			if cellHash(x, y, 92) > 0.35 {
				put(manhole, x-16-4, y-64-4)
			}
		}
	}

	across, along := newDrainSprite(true), newDrainSprite(false)
	for _, block := range city.Blocks {
		if block.Kind == drive.BlockWater {
			continue
		}
		lot := block.Lot
		for _, x := range [...]int{lot.Min.X + lot.Dx()/4, lot.Max.X - lot.Dx()/4} {
			put(across, x-4, lot.Min.Y-5)
			put(across, x-4, lot.Max.Y+2)
		}
		for _, y := range [...]int{lot.Min.Y + lot.Dy()/4, lot.Max.Y - lot.Dy()/4} {
			put(along, lot.Min.X-5, y-4)
			put(along, lot.Max.X+2, y-4)
		}
	}
}
