package game

import (
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/sabre-internal/personal.sebastian-luczak1-ctr/sta/internal/drive"
)

const (
	pedSpriteSize = 9

	// pedShadowScale shortens pedestrians' shadows against buildings': people are tall for their size but much lower
	// than a building. A person lying down throws hardly any.
	pedShadowScale    = 0.4
	pedDownShadow     = 0.1
	pedShadowRadius   = 2.8
	pedShadowSegments = 8
)

// playerLook is the pedestrian outfit reserved for the player on foot, after the ones the simulation hands out, and
// copLook the police officers' uniform after that.
const (
	playerLook = drive.PedLooks
	copLook    = playerLook + 1
)

type hairStyle int

const (
	hairShort hairStyle = iota
	hairLong
	hairBun
	hairCap
	hairBald
)

type accessory int

const (
	accNone accessory = iota
	accBackpack
	accShoulderBag
)

// pedLook is everything that makes one outfit different from another.
type pedLook struct {
	shirt, pants, hair, skin color.RGBA
	style                    hairStyle
	accessory                accessory
	cap                      color.RGBA // Used only with hairCap; zero means a darker shade of the shirt.
	badge                    bool       // Gold epaulettes on the shoulders.
}

// pedLooks has one entry per outfit the simulation hands out, then the player's.
var pedLooks = [copLook + 1]pedLook{
	{shirt: rgb(231, 111, 81), pants: rgb(50, 68, 110), hair: rgb(74, 48, 34), skin: rgb(224, 172, 140), style: hairShort, accessory: accBackpack},
	{shirt: rgb(233, 196, 106), pants: rgb(40, 44, 60), hair: rgb(24, 20, 24), skin: rgb(141, 92, 64), style: hairLong},
	{shirt: rgb(42, 157, 143), pants: rgb(150, 130, 98), hair: rgb(140, 70, 40), skin: rgb(240, 200, 170), style: hairCap, accessory: accShoulderBag},
	{shirt: rgb(138, 177, 125), pants: rgb(90, 92, 100), hair: rgb(170, 170, 176), skin: rgb(212, 160, 128), style: hairShort},
	{shirt: rgb(160, 132, 200), pants: rgb(36, 36, 48), hair: rgb(226, 196, 110), skin: rgb(232, 190, 160), style: hairBun, accessory: accShoulderBag},
	{shirt: rgb(232, 232, 240), pants: rgb(30, 40, 80), hair: rgb(24, 20, 24), skin: rgb(96, 62, 44), style: hairShort, accessory: accBackpack},
	// The player: a pink jacket and a white cap.
	{shirt: rgb(225, 70, 99), pants: rgb(34, 40, 62), hair: rgb(38, 28, 30), skin: rgb(224, 172, 140), style: hairCap, cap: rgb(236, 236, 240)},
	// A police officer: a navy uniform and cap with a gold badge.
	{shirt: rgb(30, 52, 104), pants: rgb(20, 28, 56), hair: rgb(40, 30, 28), skin: rgb(224, 172, 140), style: hairCap, cap: rgb(22, 34, 74), badge: true},
}

// staffLooks are the uniforms of the people behind counters and at desks, indexed by drive.Uniform; entry 0 is unused.
var staffLooks = [drive.UniformKinds]pedLook{
	drive.UniformApron:     {shirt: rgb(62, 150, 100), pants: rgb(48, 52, 66), hair: rgb(90, 56, 36), skin: rgb(224, 172, 140), style: hairShort},
	drive.UniformGunsmith:  {shirt: rgb(96, 84, 52), pants: rgb(36, 38, 34), hair: rgb(30, 24, 20), skin: rgb(200, 150, 120), style: hairCap, cap: rgb(150, 30, 40)},
	drive.UniformBartender: {shirt: rgb(26, 26, 36), pants: rgb(18, 20, 28), hair: rgb(214, 176, 96), skin: rgb(236, 196, 166), style: hairBun},
	drive.UniformOffice:    {shirt: rgb(236, 238, 246), pants: rgb(44, 52, 84), hair: rgb(34, 26, 26), skin: rgb(150, 100, 72), style: hairShort},
	drive.UniformGuard:     {shirt: rgb(110, 132, 96), pants: rgb(52, 56, 48), hair: rgb(30, 24, 24), skin: rgb(214, 164, 132), style: hairCap, cap: rgb(20, 22, 20), accessory: accShoulderBag},
	drive.UniformFence:     {shirt: rgb(96, 44, 110), pants: rgb(30, 24, 36), hair: rgb(20, 16, 20), skin: rgb(200, 160, 130), style: hairCap, cap: rgb(44, 32, 50)},
}

func rgb(r, g, b uint8) color.RGBA { return color.RGBA{R: r, G: g, B: b, A: 255} }

// shoulderShade lights the middle of the shoulders and darkens the edges, the way rowShade does for cars.
var shoulderShade = [7]float64{0.82, 0.95, 1.08, 1.12, 1.08, 0.95, 0.82}

type pedCanvas struct{ img *image.NRGBA }

func (c pedCanvas) set(x, y int, ink color.NRGBA) {
	if image.Pt(x, y).In(c.img.Bounds()) {
		c.img.SetNRGBA(x, y, ink)
	}
}

func (c pedCanvas) rect(x0, y0, x1, y1 int, ink color.NRGBA) {
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			c.set(x, y, ink)
		}
	}
}

// disc fills the pixels whose centres lie within radius of (cx, cy), measured in pixels from the canvas corner.
func (c pedCanvas) disc(cx, cy, radius float64, ink func(x, y int) color.NRGBA) {
	for y := range c.img.Bounds().Dy() {
		for x := range c.img.Bounds().Dx() {
			if math.Hypot(float64(x)+0.5-cx, float64(y)+0.5-cy) <= radius {
				c.set(x, y, ink(x, y))
			}
		}
	}
}

func (l pedLook) capColour() color.RGBA {
	if l.cap != (color.RGBA{}) {
		return l.cap
	}
	return rgb(uint8(float64(l.shirt.R)*0.6), uint8(float64(l.shirt.G)*0.6), uint8(float64(l.shirt.B)*0.6))
}

// frameHandsUp is the frame number of the pose with both arms in the air, after the two walking frames.
const frameHandsUp = 2

// renderPed paints a pedestrian seen from above, facing +x, in one of the two walking frames, where the arms and the
// feet swap places from one frame to the next, or with both hands in the air.
func renderPed(look pedLook, frame int) *image.NRGBA {
	c := pedCanvas{img: image.NewNRGBA(image.Rect(0, 0, pedSpriteSize, pedSpriteSize))}
	shoe := scale(rgb(28, 24, 30), 1)
	sleeve := scale(look.shirt, 0.82)
	hand := scale(look.skin, 1)

	// Feet peek out in front and behind, one forward and one back.
	forward, back := 3, 5 // The rows of the left and right foot.
	if frame == 1 {
		forward, back = 5, 3
	}
	c.set(7, forward, shoe)
	c.set(0, back, shoe)
	c.set(6, forward, scale(look.pants, 0.9))
	c.set(1, back, scale(look.pants, 0.9))

	if frame == frameHandsUp {
		// Hands up: both arms reach out past the shoulders to either side of the face.
		for _, y := range [...]int{0, 8} {
			for _, x := range [...]int{3, 4, 5} {
				c.set(x, y, sleeve)
			}
			c.set(6, y, hand)
			c.set(7, y, hand)
		}
	} else {
		// Arms swing opposite to the feet.
		armForward, armBack := 8, 0
		if frame == 1 {
			armForward, armBack = 0, 8
		}
		for _, x := range [...]int{4, 5} {
			c.set(x, armForward, sleeve)
		}
		c.set(6, armForward, hand)
		for _, x := range [...]int{3, 2} {
			c.set(x, armBack, sleeve)
		}
		c.set(1, armBack, hand)
	}

	// The torso: five deep and seven across the shoulders, rounded and shaded.
	for y := 1; y < 8; y++ {
		for x := 2; x < 7; x++ {
			if (x == 2 || x == 6) && (y == 1 || y == 7) {
				continue
			}
			shade := shoulderShade[y-1]
			if x == 6 {
				shade *= 1.06 // The chest catches the light.
			}
			c.set(x, y, scale(look.shirt, shade))
		}
	}
	if look.badge {
		// Gold epaulettes on both shoulders: from above the head hides the chest.
		c.set(4, 1, scale(rgb(240, 200, 70), 1))
		c.set(4, 7, scale(rgb(240, 200, 70), 1))
	}
	if look.accessory == accBackpack {
		c.rect(1, 2, 3, 7, scale(look.shirt, 0.5))
		c.rect(1, 3, 2, 6, scale(look.shirt, 0.65))
	}
	if look.accessory == accShoulderBag {
		strap := scale(rgb(70, 46, 30), 1)
		for _, p := range [...]image.Point{{3, 2}, {4, 3}, {4, 4}, {5, 5}, {5, 6}} {
			c.set(p.X, p.Y, strap)
		}
		c.rect(3, 6, 6, 8, scale(rgb(104, 70, 44), 1))
	}

	// The head, a little forward of centre, with hair on the back and a face at the front.
	hairInk, skinInk := scale(look.hair, 1), scale(look.skin, 1)
	c.disc(4.9, 4.5, 2.4, func(x, _ int) color.NRGBA {
		isBack := x <= 4
		switch look.style {
		case hairCap:
			return scale(look.capColour(), 1)
		case hairBald:
			return skinInk
		default:
			if isBack {
				return hairInk
			}
			return skinInk
		}
	})
	switch look.style {
	case hairLong:
		c.rect(2, 3, 4, 6, hairInk)
		c.set(2, 2, hairInk)
		c.set(2, 6, hairInk)
	case hairBun:
		c.rect(2, 4, 4, 5, scale(look.hair, 1.15))
		c.set(1, 4, scale(look.hair, 1.15))
	case hairCap:
		brim := scale(look.capColour(), 0.7)
		c.rect(7, 4, 9, 5, brim) // One row, so the feet stay visible either side.
	}
	return c.img
}

// renderPedDown paints a pedestrian knocked flat, head towards +x: legs, a sprawled torso with arms flung out, and
// the head.
func renderPedDown(look pedLook) *image.NRGBA {
	c := pedCanvas{img: image.NewNRGBA(image.Rect(0, 0, pedSpriteSize, pedSpriteSize))}
	shoe := scale(rgb(28, 24, 30), 1)

	c.rect(0, 3, 3, 6, scale(look.pants, 1))
	c.set(0, 3, shoe)
	c.set(0, 5, shoe)
	c.set(1, 4, scale(look.pants, 0.8))

	for y := 2; y < 7; y++ {
		shade := shoulderShade[y]
		c.rect(3, y, 6, y+1, scale(look.shirt, shade))
	}
	sleeve, hand := scale(look.shirt, 0.82), scale(look.skin, 1)
	c.rect(3, 1, 5, 2, sleeve)
	c.rect(3, 7, 5, 8, sleeve)
	c.set(5, 1, hand)
	c.set(5, 7, hand)
	c.set(4, 0, hand)
	c.set(4, 8, hand)

	hairInk, skinInk := scale(look.hair, 1), scale(look.skin, 1)
	c.disc(7.2, 4.5, 1.8, func(x, _ int) color.NRGBA {
		switch look.style {
		case hairCap:
			return scale(look.capColour(), 1)
		case hairBald:
			return skinInk
		}
		if x <= 6 {
			return hairInk
		}
		return skinInk
	})
	return c.img
}

// pedSprites holds every outfit's two walking frames and its knocked-down pose, all facing +x.
type pedSprites struct {
	walk  [copLook + 1][2]*ebiten.Image
	down  [copLook + 1]*ebiten.Image
	staff [drive.UniformKinds][2]*ebiten.Image

	staffDown [drive.UniformKinds]*ebiten.Image // A uniform's wearer knocked flat.

	handsUp      [drive.PedLooks]*ebiten.Image     // The crowd's outfits with their hands in the air.
	staffHandsUp [drive.UniformKinds]*ebiten.Image // The same for each uniform.
}

func newPedSprites() pedSprites {
	var sprites pedSprites
	for i, look := range pedLooks {
		for frame := range 2 {
			sprites.walk[i][frame] = ebiten.NewImageFromImage(renderPed(look, frame))
		}
		sprites.down[i] = ebiten.NewImageFromImage(renderPedDown(look))
	}
	for i, look := range pedLooks[:drive.PedLooks] {
		sprites.handsUp[i] = ebiten.NewImageFromImage(renderPed(look, frameHandsUp))
	}
	for uniform := drive.UniformApron; uniform < drive.UniformKinds; uniform++ {
		for frame := range 2 {
			sprites.staff[uniform][frame] = ebiten.NewImageFromImage(renderPed(staffLooks[uniform], frame))
		}
		sprites.staffHandsUp[uniform] = ebiten.NewImageFromImage(renderPed(staffLooks[uniform], frameHandsUp))
		sprites.staffDown[uniform] = ebiten.NewImageFromImage(renderPedDown(staffLooks[uniform]))
	}
	return sprites
}
