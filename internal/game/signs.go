package game

import (
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/sebastianluczak/sta/internal/drive"
)

const signHeight = 12

// roofSign is a glowing sign lying on a shop's roof.
type roofSign struct {
	image   *ebiten.Image
	centre  image.Point // In world pixels.
	rotated bool        // Turned a quarter turn, to read down a long, narrow roof.
	lot     image.Rectangle
}

// newSignImage draws a sign: a dark panel with a bright edge and a line of bright text.
func newSignImage(font *text.GoTextFaceSource, line string, edge color.RGBA) *ebiten.Image {
	width := 8*len(line) + 8
	sign := ebiten.NewImage(width, signHeight)
	fill(sign, image.Rect(0, 0, width, signHeight), color.RGBA{R: 8, G: 14, B: 28, A: 255})
	fill(sign, image.Rect(0, 0, width, 1), edge)
	fill(sign, image.Rect(0, signHeight-1, width, signHeight), edge)
	fill(sign, image.Rect(0, 0, 1, signHeight), edge)
	fill(sign, image.Rect(width-1, 0, width, signHeight), edge)

	opts := &text.DrawOptions{}
	opts.GeoM.Translate(4, 2)
	opts.ColorScale.ScaleWithColor(color.RGBA{R: 235, G: 250, B: 248, A: 255})
	text.Draw(sign, line, &text.GoTextFace{Source: font, Size: 8}, opts)
	return sign
}

// newSigns makes the signs for the city's shops.
func newSigns(city drive.City, font *text.GoTextFaceSource) []roofSign {
	var signs []roofSign
	for _, block := range city.Blocks {
		switch block.Kind {
		case drive.BlockRepair:
			signs = append(signs, roofSign{
				image:   newSignImage(font, "REPAIR 50", color.RGBA{R: 118, G: 222, B: 211, A: 255}),
				centre:  block.Lot.Min.Add(image.Pt(48, 96)),
				rotated: true,
				lot:     block.Lot,
			})
		case drive.BlockGunShop:
			signs = append(signs, roofSign{
				image:  newSignImage(font, "GUN SHOP", color.RGBA{R: 255, G: 90, B: 100, A: 255}),
				centre: block.Lot.Min.Add(image.Pt(96, 112)),
				lot:    block.Lot,
			})
		case drive.BlockBank:
			building := block.Buildings[0]
			signs = append(signs, roofSign{
				image:  newSignImage(font, "BANK", color.RGBA{R: 235, G: 195, B: 80, A: 255}),
				centre: building.Min.Add(building.Size().Div(2)),
				lot:    block.Lot,
			})
		}
	}
	return signs
}

// drawSigns lays each sign on its roof, lit by the sky by day and glowing after dark.
func (g *Game) drawSigns(screen *ebiten.Image, view ebiten.GeoM, visible image.Rectangle, sky skyState) {
	tint := propTint(sky)
	for _, sign := range g.signs {
		if !sign.lot.Overlaps(visible) {
			continue
		}
		bounds := sign.image.Bounds()
		place := func() ebiten.DrawImageOptions {
			var opts ebiten.DrawImageOptions
			opts.GeoM.Translate(-float64(bounds.Dx())/2, -float64(bounds.Dy())/2)
			if sign.rotated {
				opts.GeoM.Rotate(math.Pi / 2)
			}
			opts.GeoM.Translate(float64(sign.centre.X), float64(sign.centre.Y))
			opts.GeoM.Concat(view)
			return opts
		}
		body := place()
		body.ColorScale.Scale(tint[0], tint[1], tint[2], 1)
		screen.DrawImage(sign.image, &body)
		if sky.lamps > 0.05 {
			glow := place()
			glow.Blend = ebiten.BlendLighter
			glow.ColorScale.ScaleAlpha(float32(0.55 * sky.lamps))
			screen.DrawImage(sign.image, &glow)
		}
	}
}

// drawGunShopLot paints the gun shop's lot: plain concrete with a dark red mat in front of the door.
func drawGunShopLot(dst *ebiten.Image, lot image.Rectangle, door image.Rectangle) {
	mat := albedo(96, 30, 40)
	fill(dst, door, mat)
	edge := albedo(150, 70, 78)
	for _, side := range [...]image.Rectangle{
		image.Rect(door.Min.X, door.Min.Y, door.Max.X, door.Min.Y+1),
		image.Rect(door.Min.X, door.Min.Y, door.Min.X+1, door.Max.Y),
		image.Rect(door.Max.X-1, door.Min.Y, door.Max.X, door.Max.Y),
	} {
		fill(dst, side, edge)
	}
	// A short path from the door to the pavement.
	fill(dst, image.Rect(door.Min.X+8, lot.Min.Y+3, door.Max.X-8, door.Min.Y), albedo(70, 78, 96))
}
