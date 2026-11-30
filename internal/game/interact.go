package game

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/sebastianluczak/sta/internal/drive"
)

// saidFadeSeconds is how long the end of a spoken line takes to fade.
const (
	saidFadeSeconds = 0.4
	maxStack        = 4 // How many lines can stack above one spot.
)

// shopTitle is the name over a shop's menu and on the prompt at its counter.
func shopTitle(kind drive.ShopKind) string {
	switch kind {
	case drive.ShopGuns:
		return "GUN SHOP"
	case drive.ShopStore:
		return "CORNER STORE"
	case drive.ShopCafe:
		return "CAFE"
	case drive.ShopBar:
		return "LOUNGE BAR"
	}
	return "SHOP"
}

// interactionLabel is what the prompt says the use key will do.
func interactionLabel(act drive.Interaction) string {
	switch act.Kind {
	case drive.InteractShop:
		return shopTitle(act.Shop)
	case drive.InteractShelf:
		if act.Price == 0 {
			return "BUY " + act.Goods.Name()
		}
		return fmt.Sprintf("BUY %s %d", act.Goods.Name(), act.Price)
	case drive.InteractTalk:
		return "TALK"
	case drive.InteractAnswer:
		return "ANSWER PHONE"
	case drive.InteractLoot:
		return fmt.Sprintf("TAKE %s %d", act.Loot.Name(), act.Price)
	case drive.InteractSell:
		return fmt.Sprintf("SELL LOOT %d", act.Price)
	case drive.InteractVault:
		return fmt.Sprintf("ROB VAULT %d", act.Price)
	}
	return ""
}

// shopItemText is the name and the small print of a line in a shop's menu.
func shopItemText(item drive.ShopItem, owned int) (name, detail string) {
	switch item.Kind {
	case drive.ItemWeapon:
		return item.Weapon.Name(), fmt.Sprintf("%s  %d ROUNDS", item.Weapon.Blurb(), item.Rounds)
	case drive.ItemAmmo:
		return item.Weapon.Name() + " AMMO", fmt.Sprintf("+%d ROUNDS  YOU HAVE %d", item.Rounds, owned)
	default:
		return item.Goods.Name(), item.Goods.Blurb()
	}
}

// updateHeals shows the lift of health the player has just got.
func (g *Game) updateHeals() {
	for _, heal := range g.sim.Heals() {
		g.sparks.repairBurst(heal.X, heal.Y)
	}
}

// saidOnScreen reports whether a speaker at a screen point is near enough to the screen for their line to be shown: lines
// are pushed in from the edges to stay readable, but never from far away, where they would hang over the wrong place.
func saidOnScreen(sx, sy, boxW, boxH float64, bounds image.Rectangle) bool {
	return sx >= float64(bounds.Min.X)-boxW/2 && sx <= float64(bounds.Max.X)+boxW/2 &&
		sy >= float64(bounds.Min.Y) && sy <= float64(bounds.Max.Y)+boxH
}

// drawSaid shows what people are saying, and the shops' refusals, in a box over their heads.
func (g *Game) drawSaid(screen *ebiten.Image, view ebiten.GeoM) {
	bounds := screen.Bounds()
	u, label, _, _ := hudSizes(bounds.Dy())
	size := float64(label)
	pad := size * 0.6
	var placed []image.Rectangle
	for _, line := range g.sim.Said() {
		alpha := math.Min(1, line.Left/saidFadeSeconds)
		sx, sy := view.Apply(line.X, line.Y-6)
		width, _ := measureText(line.Text, g.face(label))
		boxW, boxH := width+2*pad, size+2*pad
		if !saidOnScreen(sx, sy, boxW, boxH, bounds) {
			continue
		}
		x := math.Min(math.Max(sx-boxW/2, 4), float64(bounds.Dx())-boxW-4)
		y := math.Max(sy-boxH-float64(2*u), 4)
		// Lines said near each other stack upwards instead of covering one another.
		for range maxStack {
			box := image.Rect(int(x), int(y), int(x+boxW), int(y+boxH)).Inset(-u)
			if !slices.ContainsFunc(placed, box.Overlaps) {
				break
			}
			y -= boxH + float64(2*u)
		}
		placed = append(placed, image.Rect(int(x), int(y), int(x+boxW), int(y+boxH)))

		edge := menuTeal
		if line.Bad {
			edge = menuPink
		}
		vector.FillRect(screen, float32(x), float32(y), float32(boxW), float32(boxH), color.NRGBA{R: 8, G: 14, B: 28, A: uint8(225 * alpha)}, false)
		vector.StrokeRect(screen, float32(x), float32(y), float32(boxW), float32(boxH), float32(u), fade(edge, alpha), false)
		// A small tail towards the speaker.
		tailX := float32(math.Min(math.Max(sx, x+pad), x+boxW-pad))
		vector.FillRect(screen, tailX-float32(u), float32(y+boxH), float32(2*u), float32(2*u), fade(edge, alpha), false)
		g.drawTextAt(screen, line.Text, label, math.Round(x+pad), math.Round(y+pad), fade(hudBright, alpha))
	}
}

// occupantSprite picks the picture of someone inside a building: hands in the air when frozen with fright, otherwise
// the walking frame for how far they have walked, or standing still when sitting down.
func (g *Game) occupantSprite(o drive.Occupant) *ebiten.Image {
	look := o.Look % drive.PedLooks
	frame := strideFrame(o.Stride)
	if o.Seated {
		frame = 0
	}
	handsUp := o.Mood == drive.MoodHandsUp
	switch {
	case o.Mood == drive.MoodDown && o.Uniform != drive.UniformNone:
		return g.peds.staffDown[o.Uniform]
	case o.Mood == drive.MoodDown:
		return g.peds.down[look]
	case o.Uniform != drive.UniformNone && handsUp:
		return g.peds.staffHandsUp[o.Uniform]
	case o.Uniform != drive.UniformNone:
		return g.peds.staff[o.Uniform][frame]
	case handsUp:
		return g.peds.handsUp[look]
	}
	return g.peds.walk[look][frame]
}

// drawOccupants draws the people in the building the camera is in, lit by its lamps. They fade in and out with the
// interior, so nobody is left standing in the street.
func (g *Game) drawOccupants(screen *ebiten.Image, view ebiten.GeoM, filter ebiten.Filter, sky skyState, art *interiorArt, index int, opacity float64) {
	for _, o := range g.sim.Occupants(index) {
		sprite := g.occupantSprite(o)
		tint := interiorTint(interiorLight(art, sky, o.X, o.Y))
		alpha := float32(opacity)
		opts := ebiten.DrawImageOptions{Filter: filter}
		opts.ColorScale.Scale(tint[0]*alpha, tint[1]*alpha, tint[2]*alpha, alpha)
		opts.GeoM.Translate(-pedSpriteSize/2.0, -pedSpriteSize/2.0)
		opts.GeoM.Rotate(o.Heading)
		opts.GeoM.Translate(o.X, o.Y)
		opts.GeoM.Concat(view)
		if !o.Seated {
			g.shadePolygon(screen, view, sweepPolygon(discPoints(o.X, o.Y, pedShadowRadius, pedShadowSegments), 1.4, 2.2), 0.35*opacity)
		}
		screen.DrawImage(sprite, &opts)
		if o.Role == drive.RoleGuard && o.Mood != drive.MoodDown && (o.Mood == drive.MoodAlert || o.Weapon == drive.WeaponSMG) {
			weapon := o.Weapon
			if weapon == drive.WeaponNone {
				weapon = drive.WeaponPistol
			}
			drawGunAt(screen, view, filter, g.gunSprites[weapon], o.X, o.Y, o.Heading, tint, alpha)
		}
	}
}
