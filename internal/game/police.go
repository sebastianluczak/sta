package game

import (
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

const sirenTicks = 9 // How long each colour of the roof lights stays lit.

// sirenPhase is which of the roof lights is lit: 0 red, 1 blue, alternating.
func sirenPhase(tick int) int { return (tick / sirenTicks) % 2 }

// drawCops draws the officers on foot, in the same scene as the pedestrians.
func (g *Game) drawCops(screen *ebiten.Image, view ebiten.GeoM, visible image.Rectangle, filter ebiten.Filter) {
	for _, cop := range g.sim.Cops() {
		if !image.Pt(int(cop.X), int(cop.Y)).In(visible) {
			continue
		}
		sprite := g.peds.walk[copLook][strideFrame(cop.Stride)]
		if cop.Down {
			sprite = g.peds.down[copLook]
		}
		opts := ebiten.DrawImageOptions{Filter: filter}
		opts.GeoM.Translate(-pedSpriteSize/2.0, -pedSpriteSize/2.0)
		opts.GeoM.Rotate(cop.Heading)
		opts.GeoM.Translate(cop.X, cop.Y)
		opts.GeoM.Concat(view)
		screen.DrawImage(sprite, &opts)
	}
}

// sirenOffset is where a police car's red or blue light sits, in world pixels from the car's centre.
func sirenOffset(phase int) (x, y float64) {
	if phase == 0 {
		return sirenRedX + 0.5 - carWidth/2.0, sirenRedY + 0.5 - carHeight/2.0
	}
	return sirenBlueX + 0.5 - carWidth/2.0, sirenBlueY + 0.5 - carHeight/2.0
}

// drawSirenLights lights the ground red and blue around every police car that is out after the player.
func (g *Game) drawSirenLights(view ebiten.GeoM, visible image.Rectangle) {
	if g.sim.Wanted().Stars == 0 {
		return
	}
	phase := sirenPhase(g.ticks)
	for _, v := range g.sim.Traffic() {
		if !v.Cop || v.Health() <= 0 || !isVehicleVisible(v, visible.Inset(-40)) {
			continue
		}
		ox, oy := sirenOffset(phase)
		sin, cos := math.Sincos(v.Angle)
		g.addLight(g.lights.siren[phase], v.X+ox*cos-oy*sin, v.Y+ox*sin+oy*cos, view, 0.9)
	}
}

// drawSirenLamps draws the lit roof light itself, bright, on top of the lit scene.
func (g *Game) drawSirenLamps(screen *ebiten.Image, view ebiten.GeoM, visible image.Rectangle, filter ebiten.Filter) {
	if g.sim.Wanted().Stars == 0 {
		return
	}
	phase := sirenPhase(g.ticks)
	for _, v := range g.sim.Traffic() {
		if !v.Cop || v.Health() <= 0 || !isVehicleVisible(v, visible) {
			continue
		}
		ox, oy := sirenOffset(phase)
		opts := vehicleTransform(v, view, ox-1, oy-1)
		opts.Blend = ebiten.BlendLighter
		opts.Filter = filter
		screen.DrawImage(g.sirenLamps[phase], &opts)
	}
}

func newSirenLamps() [2]*ebiten.Image {
	red, blue := ebiten.NewImage(2, 2), ebiten.NewImage(2, 2)
	red.Fill(color.RGBA{R: 255, G: 70, B: 80, A: 255})
	blue.Fill(color.RGBA{R: 80, G: 120, B: 255, A: 255})
	return [2]*ebiten.Image{red, blue}
}

// drawBusted fades the screen to blue and announces the arrest.
func (g *Game) drawBusted(screen *ebiten.Image) {
	busted, seconds := g.sim.Busted()
	if !busted {
		return
	}
	b := screen.Bounds()
	u, _, _, _ := hudSizes(b.Dy())
	veil := ebiten.DrawImageOptions{}
	veil.GeoM.Scale(float64(b.Dx()), float64(b.Dy()))
	fadeIn := min(1, seconds/1.2)
	veil.ColorScale.Scale(0, float32(0.12*fadeIn), float32(0.4*fadeIn), float32(0.6*fadeIn))
	screen.DrawImage(g.pixel, &veil)

	const word = "BUSTED"
	size := float64(8 * 4 * u)
	width, _ := measureText(word, g.face(size))
	x, y := math.Round((float64(b.Dx())-width)/2), math.Round(float64(b.Dy())*0.4)
	shadow := float64(2 * u)
	g.drawTextAt(screen, word, size, x+shadow, y+shadow, color.NRGBA{A: uint8(220 * fadeIn)})
	g.drawTextAt(screen, word, size, x, y, color.NRGBA{R: 90, G: 150, B: 255, A: uint8(255 * fadeIn)})
	g.drawLifeSummary(screen, y+size*1.5, fadeIn)
}

// starPoints is the outline of a five-pointed star, alternately at the outer and inner radius.
func starPoints(cx, cy, outer float64) []point {
	points := make([]point, 10)
	for i := range points {
		radius := outer
		if i%2 == 1 {
			radius = outer * 0.42
		}
		angle := -math.Pi/2 + float64(i)*math.Pi/5
		points[i] = point{cx + radius*math.Cos(angle), cy + radius*math.Sin(angle)}
	}
	return points
}

// star fills a five-pointed star, as a fan of triangles around its centre.
func (h *hud) star(cx, cy, outer float64, ink color.NRGBA) {
	outline := starPoints(cx, cy, outer)
	vertices := make([]ebiten.Vertex, 0, len(outline)+1)
	colour := func(x, y float64) ebiten.Vertex {
		a := float32(ink.A) / 255
		return ebiten.Vertex{DstX: float32(x), DstY: float32(y), SrcX: 0.5, SrcY: 0.5,
			ColorR: float32(ink.R) / 255 * a, ColorG: float32(ink.G) / 255 * a, ColorB: float32(ink.B) / 255 * a, ColorA: a}
	}
	vertices = append(vertices, colour(cx, cy))
	for _, p := range outline {
		vertices = append(vertices, colour(p.x, p.y))
	}
	indices := make([]uint16, 0, 3*len(outline))
	for i := range outline {
		next := (i + 1) % len(outline)
		indices = append(indices, 0, uint16(i+1), uint16(next+1))
	}
	h.dst.DrawTriangles(vertices, indices, h.g.pixel, nil)
}

// wantedCardHeight is how tall the wanted card is, or nothing when the player is not wanted.
func (h *hud) wantedCardHeight() float64 {
	if h.g.sim.Wanted().Stars == 0 {
		return 0
	}
	return 2*h.pad + h.label*2.2 + h.gap*0.5 + h.label
}

// wantedStates are the two things the wanted card says under the stars.
var wantedStates = [...]string{"SEARCHING", "SPOTTED"}

// wantedLine is the card's caption for a state.
func wantedLine(state string) string { return "WANTED  " + state }

// wantedCardWidth is how wide the wanted card is: wide enough for its five stars and for the longer of its two
// captions, so the box never changes size, and the text never overflows it, whichever is showing.
func (h *hud) wantedCardWidth() float64 {
	width := 5 * h.label * 1.1 * 2.2
	for _, state := range wantedStates {
		width = max(width, h.width(wantedLine(state), h.label))
	}
	return width + 2*h.pad
}

// wantedCard shows the player's stars under the clock. They shine steadily while the police can see the player and
// flash while the police are looking for them.
func (h *hud) wantedCard() {
	wanted := h.g.sim.Wanted()
	if wanted.Stars == 0 {
		return
	}
	starSize := h.label * 1.1
	width := h.wantedCardWidth()
	height := h.wantedCardHeight()
	x, y := h.margin, h.margin+h.clockCardHeight()+h.gap*0.6
	h.panel(rect(x, y, width, height), color.RGBA{R: 90, G: 150, B: 255, A: 255}, 1)

	flashing := !wanted.Seen && (h.g.ticks/12)%2 == 0
	for i := range 5 {
		cx, cy := x+h.pad+starSize*1.1+float64(i)*starSize*2.2, y+h.pad+h.label*1.1
		ink := fade(hudBright, 0.14)
		if i < wanted.Stars && !flashing {
			ink = fade(coinGold, 1)
		}
		h.star(cx, cy, starSize, ink)
	}
	state := wantedStates[0]
	if wanted.Seen {
		state = wantedStates[1]
	}
	h.text(wantedLine(state), h.label, x+h.pad, y+h.pad+h.label*2.2+h.gap*0.5, hudDim)
}

// arrestCard warns the player that an officer has them and shows how long until the cuffs go on.
func (h *hud) arrestCard() {
	progress := h.g.sim.Arrest()
	if progress <= 0 {
		return
	}
	title := "BEING ARRESTED"
	width := h.width(title, h.clock) + 2*h.pad
	height := 2*h.pad + h.clock + h.gap*0.5 + h.label*0.7
	x, y := (h.w-width)/2, h.h*0.6
	blue := color.RGBA{R: 90, G: 150, B: 255, A: 255}
	h.panel(rect(x, y, width, height), blue, 1)
	h.text(title, h.clock, x+h.pad, y+h.pad, hudBright)
	barY := y + h.pad + h.clock + h.gap*0.5
	fill(h.dst, rect(x+h.pad, barY, width-2*h.pad, h.label*0.7), fade(hudBright, 0.12))
	fill(h.dst, rect(x+h.pad, barY, (width-2*h.pad)*progress, h.label*0.7), fade(blue, 1))
}

// waterCard warns the player that their car is going under, or that they are drowning, and how long they have.
func (h *hud) waterCard() {
	sink, drown := h.g.sim.Sinking(), h.g.sim.Drowning()
	title, progress := "", 0.0
	switch {
	case sink > 0:
		title, progress = "SINKING  GET OUT", sink
	case drown > 0:
		title, progress = "DROWNING  SWIM BACK", drown
	default:
		return
	}
	width := h.width(title, h.clock) + 2*h.pad
	height := 2*h.pad + h.clock + h.gap*0.5 + h.label*0.7
	x, y := (h.w-width)/2, h.h*0.5
	sea := color.RGBA{R: 90, G: 170, B: 255, A: 255}
	h.panel(rect(x, y, width, height), sea, 1)
	ink := hudBright
	if (h.g.ticks/8)%2 == 0 && progress > 0.5 {
		ink = menuPink
	}
	h.text(title, h.clock, x+h.pad, y+h.pad, ink)
	barY := y + h.pad + h.clock + h.gap*0.5
	fill(h.dst, rect(x+h.pad, barY, width-2*h.pad, h.label*0.7), fade(hudBright, 0.12))
	fill(h.dst, rect(x+h.pad, barY, (width-2*h.pad)*progress, h.label*0.7), fade(menuPink, 1))
}
