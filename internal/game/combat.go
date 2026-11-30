package game

import (
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/sabre-internal/personal.sebastian-luczak1-ctr/sta/internal/drive"
)

const (
	// tracerSeconds is how much of a round's path its streak shows: the time it covered just now.
	tracerSeconds = 0.022
)

// weaponKeys are the number keys that pick a weapon straight away, in the order of drive.Weapons.
var weaponKeys = [...]ebiten.Key{ebiten.Key1, ebiten.Key2, ebiten.Key3}

// combatKeys reads the weapon controls: Space fires, Tab cycles and the number keys pick.
func combatKeys(pressed func(ebiten.Key) bool, justPressed func(ebiten.Key) bool) (fire, next bool, selected drive.Weapon) {
	for i, key := range weaponKeys {
		if justPressed(key) {
			selected = drive.Weapons[i]
		}
	}
	return pressed(ebiten.KeySpace), justPressed(ebiten.KeyTab), selected
}

// gunSprite sizes, in pixels: a pistol, an SMG and a shotgun held out in front.
var gunLengths = map[drive.Weapon]int{drive.WeaponPistol: 3, drive.WeaponSMG: 5, drive.WeaponShotgun: 7}

// newGunSprites draws each weapon as a dark bar with a lighter top edge.
func newGunSprites() map[drive.Weapon]*ebiten.Image {
	sprites := map[drive.Weapon]*ebiten.Image{}
	for w, length := range gunLengths {
		img := ebiten.NewImage(length, 2)
		fill(img, image.Rect(0, 0, length, 2), color.RGBA{R: 34, G: 36, B: 44, A: 255})
		fill(img, image.Rect(0, 0, length, 1), color.RGBA{R: 84, G: 88, B: 100, A: 255})
		sprites[w] = img
	}
	return sprites
}

// handleCombatEvents turns this tick's shots and hits into muzzle flashes and sparks.
func (g *Game) handleCombatEvents() {
	for _, shot := range g.sim.Shots() {
		g.sparks.muzzle(shot)
	}
	for _, hit := range g.sim.BulletHits() {
		g.sparks.impact(hit)
	}
}

// drawBullets draws every round in flight as a short bright streak along its path.
func (g *Game) drawBullets(screen *ebiten.Image, view ebiten.GeoM, visible image.Rectangle) {
	for _, b := range g.sim.Bullets() {
		if !image.Pt(int(b.X), int(b.Y)).In(visible) {
			continue
		}
		length := math.Hypot(b.VX, b.VY) * tracerSeconds
		opts := ebiten.DrawImageOptions{Blend: ebiten.BlendLighter}
		opts.GeoM.Translate(-1, -0.5)
		opts.GeoM.Scale(length, 1)
		opts.GeoM.Rotate(math.Atan2(b.VY, b.VX))
		opts.GeoM.Translate(b.X, b.Y)
		opts.GeoM.Concat(view)
		if b.Cop {
			opts.ColorScale.Scale(1, 0.55, 0.3, 1)
		} else {
			opts.ColorScale.Scale(1, 0.92, 0.55, 1)
		}
		screen.DrawImage(g.pixel, &opts)
	}
}

// drawGunInHand draws the weapon the player holds, out in front of them on the right.
func (g *Game) drawGunInHand(screen *ebiten.Image, view ebiten.GeoM, filter ebiten.Filter, tint [3]float32) {
	sprite := g.gunSprites[g.sim.Weapon()]
	if sprite == nil || !g.sim.OnFoot() {
		return
	}
	walker := g.sim.Walker()
	drawGunAt(screen, view, filter, sprite, walker.X, walker.Y, walker.Heading, tint, 1)
}

// drawGunAt draws a gun held out in front of someone at a point facing a direction, a touch to their right.
func drawGunAt(screen *ebiten.Image, view ebiten.GeoM, filter ebiten.Filter, sprite *ebiten.Image, x, y, heading float64, tint [3]float32, alpha float32) {
	opts := ebiten.DrawImageOptions{Filter: filter}
	opts.ColorScale.Scale(tint[0]*alpha, tint[1]*alpha, tint[2]*alpha, alpha)
	opts.GeoM.Translate(0, -1)
	opts.GeoM.Rotate(heading)
	sin, cos := math.Sincos(heading)
	opts.GeoM.Translate(x+cos*3-sin*(-2.5), y+sin*3+cos*(-2.5))
	opts.GeoM.Concat(view)
	screen.DrawImage(sprite, &opts)
}
