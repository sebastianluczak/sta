package game

import (
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/sebastianluczak/sta/internal/drive"
)

const (
	carWidth  = 18
	carHeight = 10
)

// albedo converts a colour painted for a night-time screen into the surface colour that produces it under nightAmbient.
func albedo(r, g, b uint8) color.RGBA {
	channel := func(value uint8, ambient float64) uint8 { return uint8(min(255, float64(value)/ambient+0.5)) }
	return color.RGBA{
		R: channel(r, nightAmbient[0]),
		G: channel(g, nightAmbient[1]),
		B: channel(b, nightAmbient[2]),
		A: 255,
	}
}

func drawCity(city drive.City) *ebiten.Image {
	ground := ebiten.NewImage(city.Bounds.Dx(), city.Bounds.Dy())
	tex := newGroundTextures()
	tileFill(ground, ground.Bounds(), tex.asphalt)
	paintWear(ground, city.StreetsY, city.StreetsX, false)
	paintWear(ground, city.StreetsX, city.StreetsY, true)
	for _, deck := range city.Bridges {
		tileFill(ground, deck, tex.deck)
		drawExpansionJoints(ground, deck)
	}
	paintLanes(ground, city.StreetsY, city.StreetsX, false)
	paintLanes(ground, city.StreetsX, city.StreetsY, true)
	paintCrossings(ground, city)
	for _, block := range city.Blocks {
		if block.Kind == drive.BlockWater {
			continue
		}
		var door image.Rectangle
		for _, shop := range city.Shops {
			if shop.Door.In(block.Lot) {
				door = shop.Door
			}
		}
		drawLot(ground, block, door, tex)
	}
	drawStreetFurniture(ground, city)
	drawDoorsteps(ground, city)
	drawKerb(ground, city.Bounds)
	drawWater(ground, city)
	return ground
}

// doorstepColours tint the edge of the step outside a building's doors by what is inside, so shops can be told apart from
// the street. Like every colour handed to albedo they are painted for a night screen, so they stay well below white.
var doorstepColours = map[drive.InteriorKind]color.RGBA{
	drive.InteriorStore:     albedo(30, 80, 74),
	drive.InteriorCafe:      albedo(80, 44, 20),
	drive.InteriorOffice:    albedo(30, 44, 100),
	drive.InteriorLounge:    albedo(70, 28, 60),
	drive.InteriorWarehouse: albedo(86, 40, 10),
	drive.InteriorFence:     albedo(64, 18, 78),
	drive.InteriorBank:      albedo(90, 90, 26),
}

// doorstep is the pad of pavement just outside a door, a little wider than the door itself.
func doorstep(door drive.Opening) image.Rectangle {
	step := door.Span
	if door.Inward.X == 0 {
		step = image.Rect(step.Min.X-3, step.Min.Y, step.Max.X+3, step.Max.Y)
	} else {
		step = image.Rect(step.Min.X, step.Min.Y-3, step.Max.X, step.Max.Y+3)
	}
	return step.Add(door.Inward.Mul(-drive.WallThickness))
}

// drawDoorsteps lays a worn step outside every door of every building the player can enter, with a coloured lip for
// the kind of place it leads to. The gun shop has its own mat and path.
func drawDoorsteps(dst *ebiten.Image, city drive.City) {
	step := albedo(98, 104, 122)
	for _, in := range city.Interiors {
		lip, ok := doorstepColours[in.Kind]
		if !ok {
			continue
		}
		for _, opening := range in.Openings {
			if opening.Kind != drive.OpeningDoor {
				continue
			}
			pad := doorstep(opening)
			fill(dst, pad, step)
			outer := pad
			switch {
			case opening.Inward.Y > 0:
				outer.Max.Y = outer.Min.Y + 1
			case opening.Inward.Y < 0:
				outer.Min.Y = pad.Max.Y - 1
			case opening.Inward.X > 0:
				outer.Max.X = outer.Min.X + 1
			default:
				outer.Min.X = pad.Max.X - 1
			}
			fill(dst, outer, lip)
		}
	}
}

// drawWater leaves a shore line around every water body and cuts out the rest, so the animated water shader shows through.
// It then paints the bridge shadows and railings.
func drawWater(dst *ebiten.Image, city drive.City) {
	shore := albedo(70, 120, 140)
	for _, water := range city.Water {
		fill(dst, water, shore)
		dst.SubImage(openWater(water, city.Bounds)).(*ebiten.Image).Clear()
	}

	shadow := albedo(9, 24, 42)
	rail := albedo(126, 138, 158)
	for _, deck := range city.Bridges {
		fill(dst, image.Rect(deck.Min.X, deck.Min.Y-5, deck.Max.X, deck.Min.Y), shadow)
		fill(dst, image.Rect(deck.Min.X, deck.Max.Y, deck.Max.X, deck.Max.Y+5), shadow)
		fill(dst, image.Rect(deck.Min.X, deck.Min.Y, deck.Max.X, deck.Min.Y+3), rail)
		fill(dst, image.Rect(deck.Min.X, deck.Max.Y-3, deck.Max.X, deck.Max.Y), rail)
	}
}

// openWater is the deep part of a water body: its shore stops where the water runs out into the sea.
func openWater(water, land image.Rectangle) image.Rectangle {
	deep := water.Inset(2)
	if water.Min.X <= land.Min.X {
		deep.Min.X = water.Min.X
	}
	if water.Max.X >= land.Max.X {
		deep.Max.X = water.Max.X
	}
	if water.Min.Y <= land.Min.Y {
		deep.Min.Y = water.Min.Y
	}
	if water.Max.Y >= land.Max.Y {
		deep.Max.Y = water.Max.Y
	}
	return deep
}

// drawKerb edges the island with a low concrete kerb where the streets meet the beach; water drawn afterwards covers it
// at the river mouths. Cars drive over it onto the sand.
func drawKerb(dst *ebiten.Image, land image.Rectangle) {
	const kerb, lip = 2, 1
	concrete := albedo(112, 112, 108)
	shade := albedo(70, 70, 70)
	for _, edge := range [...]image.Rectangle{
		image.Rect(land.Min.X, land.Min.Y, land.Max.X, land.Min.Y+kerb),
		image.Rect(land.Min.X, land.Max.Y-kerb, land.Max.X, land.Max.Y),
		image.Rect(land.Min.X, land.Min.Y, land.Min.X+kerb, land.Max.Y),
		image.Rect(land.Max.X-kerb, land.Min.Y, land.Max.X, land.Max.Y),
	} {
		fill(dst, edge, concrete)
	}
	for _, edge := range [...]image.Rectangle{
		image.Rect(land.Min.X, land.Min.Y+kerb, land.Max.X, land.Min.Y+kerb+lip),
		image.Rect(land.Min.X, land.Max.Y-kerb-lip, land.Max.X, land.Max.Y-kerb),
		image.Rect(land.Min.X+kerb, land.Min.Y, land.Min.X+kerb+lip, land.Max.Y),
		image.Rect(land.Max.X-kerb-lip, land.Min.Y, land.Max.X-kerb, land.Max.Y),
	} {
		fill(dst, edge, shade)
	}
}

// poleSpriteSize is the square canvas of a pole sprite; the pole foot sits at its centre.
const poleSpriteSize = 32

// newPoleSprite draws a pole's foot and arm as seen from above, for an arm reaching from foot to head by arm.
// The lamp at the end of the arm is drawn separately because it glows.
func newPoleSprite(arm image.Point) *ebiten.Image {
	sprite := ebiten.NewImage(poleSpriteSize, poleSpriteSize)
	steel := albedo(58, 66, 84)
	base := image.Pt(poleSpriteSize/2, poleSpriteSize/2)
	head := base.Add(arm)
	fill(sprite, image.Rectangle{Min: base, Max: head}.Canon().Inset(-1), steel)
	fill(sprite, image.Rectangle{Min: base, Max: base}.Inset(-2), steel)
	return sprite
}

// newGlow builds a round light sprite that fades quadratically from peak alpha at the centre.
func newGlow(radius int, tint color.NRGBA, peak float64) *ebiten.Image {
	img := image.NewNRGBA(image.Rect(0, 0, 2*radius, 2*radius))
	for y := range 2 * radius {
		for x := range 2 * radius {
			distance := math.Hypot(float64(x)+0.5-float64(radius), float64(y)+0.5-float64(radius)) / float64(radius)
			falloff := max(0, 1-distance)
			tint.A = uint8(255 * peak * falloff * falloff)
			img.SetNRGBA(x, y, tint)
		}
	}
	return ebiten.NewImageFromImage(img)
}

func paintLanes(dst *ebiten.Image, lanes, crossings []int, vertical bool) {
	paint := albedo(113, 102, 84)
	const junction = 37
	for _, lane := range lanes {
		for i := 1; i < len(crossings); i++ {
			end := crossings[i] - junction
			for p := crossings[i-1] + junction; p+10 <= end; p += 20 {
				dash := image.Rect(p, lane, p+10, lane+1)
				if vertical {
					dash = image.Rectangle{
						Min: image.Pt(lane, p),
						Max: image.Pt(lane+1, p+10),
					}
				}
				fill(dst, dash, paint)
			}
		}
	}
}

func drawLot(dst *ebiten.Image, block drive.Block, door image.Rectangle, tex groundTextures) {
	lot := block.Lot
	tileFill(dst, lot, tex.pavement)
	surface := tex.concrete
	switch block.Kind {
	case drive.BlockPark:
		surface = tex.grass
	case drive.BlockParking:
		surface = tex.parking
	case drive.BlockRepair, drive.BlockGunShop:
		surface = tex.forecourt
	case drive.BlockWarehouse:
		surface = tex.yard
	}
	tileFill(dst, lot.Inset(3), surface)
	mid := lot.Min.Add(lot.Size().Div(2))
	switch block.Kind {
	case drive.BlockPark:
		drawParkPaths(dst, lot, mid, tex.gravel)
	case drive.BlockRepair:
		drawRepairBay(dst, lot, tex)
	case drive.BlockGunShop:
		drawGunShopLot(dst, lot, door)
	case drive.BlockParking:
		paint := albedo(89, 88, 106)
		rows, depth := drive.StallRows(lot)
		for _, x := range drive.StallDividers(lot) {
			for _, y := range rows {
				fill(dst, image.Rect(x, y-depth/2, x+1, y+depth/2), paint)
			}
		}
	}

	for _, lamp := range lampSpots(lot) {
		fill(dst, image.Rect(lamp.X-1, lamp.Y-1, lamp.X+1, lamp.Y+1), albedo(58, 66, 84))
	}
}

// lampSpots returns the centres of the four lamps standing in the corners of a lot.
func lampSpots(lot image.Rectangle) [4]image.Point {
	left, right := lot.Min.X+9, lot.Max.X-9
	top, bottom := lot.Min.Y+9, lot.Max.Y-9
	return [4]image.Point{{X: left, Y: top}, {X: right, Y: top}, {X: left, Y: bottom}, {X: right, Y: bottom}}
}

// lotLamps lists every car park lamp in the city; the lighting pass makes them glow after dark.
func lotLamps(city drive.City) []image.Point {
	var lamps []image.Point
	for _, block := range city.Blocks {
		if block.Kind != drive.BlockWater {
			spots := lampSpots(block.Lot)
			lamps = append(lamps, spots[:]...)
		}
	}
	return lamps
}

func drawLamps() (front, rear *ebiten.Image) {
	front = ebiten.NewImage(carWidth, carHeight)
	rear = ebiten.NewImage(carWidth, carHeight)
	headlight := color.RGBA{R: 255, G: 230, B: 157, A: 255}
	tailLight := color.RGBA{R: 255, G: 46, B: 50, A: 255}
	for _, y := range []int{2, 6} {
		fill(front, image.Rect(carWidth-2, y, carWidth, y+2), headlight)
		fill(rear, image.Rect(0, y, 2, y+2), tailLight)
	}
	return front, rear
}

func drawBeams() *ebiten.Image {
	const length, width = 124, 96
	img := image.NewNRGBA(image.Rect(0, 0, length, width))
	for x := range length {
		distance := float64(x) / length
		spread := 2 + 40*distance
		for y := range width {
			var strength float64
			for _, lamp := range []float64{-2, 2} {
				offset := math.Abs(float64(y) + 0.5 - width/2 - lamp*(1+3*distance))
				edge := max(0, 1-offset/spread)
				strength += edge * edge
			}
			alpha := min(1, strength) * (1 - distance) * (1 - distance)
			img.SetNRGBA(x, y, color.NRGBA{R: 255, G: 221, B: 153, A: uint8(215 * alpha)})
		}
	}
	return ebiten.NewImageFromImage(img)
}

// paintCrossings stripes the road where the pedestrian graph crosses a street.
func paintCrossings(dst *ebiten.Image, city drive.City) {
	paint := albedo(76, 82, 102)
	for i, node := range city.Nodes {
		for _, link := range node.Links {
			if !link.IsCrossing || link.To < i {
				continue
			}
			from, to := node.Pos, city.Nodes[link.To].Pos
			if from.Y == to.Y {
				for x := from.X + 10; x+4 <= to.X-10; x += 8 {
					fill(dst, image.Rect(x, from.Y-4, x+4, from.Y+4), paint)
				}
				continue
			}
			for y := from.Y + 10; y+4 <= to.Y-10; y += 8 {
				fill(dst, image.Rect(from.X-4, y, from.X+4, y+4), paint)
			}
		}
	}
}
