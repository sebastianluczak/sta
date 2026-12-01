package game

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/sebastianluczak/sta/internal/drive"
)

const (
	minimapScale  = 8   // World pixels per minimap pixel.
	minimapMargin = 200 // Sea drawn around the island, so the map still has something to show at the coast.
	minimapViewW  = 200 // How much of the minimap, in its own pixels, the HUD shows at once.
	minimapViewH  = 125
	segments      = 20 // Segments in the speedometer bar.
	// kmhPerPixelSecond turns the simulation's speed into the number on the speedometer: a car is about 4.5 m long.
	kmhPerPixelSecond = 0.9
	helpSeconds       = 14.0
)

var (
	hudBright = color.RGBA{R: 238, G: 242, B: 255, A: 255}
	hudDim    = color.RGBA{R: 132, G: 146, B: 176, A: 255}
	hudFaint  = color.RGBA{R: 70, G: 82, B: 110, A: 255}
	hudPanel  = color.NRGBA{R: 8, G: 12, B: 22, A: 176}
)

// hudUnit is how many times the HUD's 8-pixel font grid is enlarged at a render height: the text stays about the
// same fraction of the screen whatever the resolution.
func hudUnit(height int) int { return max(1, int(math.Round(float64(height)/512))) }

// hud draws the heads-up display onto the finished frame at its full resolution.
type hud struct {
	g   *Game
	dst *ebiten.Image
	sky skyState

	w, h                float64
	u                   int     // Pixel multiplier from hudUnit.
	label, clock, value float64 // Text sizes, all multiples of the font's 8-pixel grid.
	margin, pad, gap    float64
}

// hudSizes returns the text sizes for a render height: small labels, the clock and the big speed and count numbers.
// All are multiples of 8 so the pixel font stays crisp.
func hudSizes(height int) (u int, label, clock, value float64) {
	u = hudUnit(height)
	return u, float64(8 * u), float64(8 * (u + 1)), float64(8 * (u + 2))
}

func (g *Game) newHUD(dst *ebiten.Image, sky skyState) *hud {
	b := dst.Bounds()
	u, label, clock, value := hudSizes(b.Dy())
	return &hud{
		g: g, dst: dst, sky: sky,
		w: float64(b.Dx()), h: float64(b.Dy()),
		u:     u,
		label: label, clock: clock, value: value,
		margin: label * 1.5, pad: label * 0.75, gap: label,
	}
}

func (h *hud) text(line string, size, x, y float64, ink color.Color) {
	h.g.drawTextAt(h.dst, line, size, math.Round(x), math.Round(y), ink)
}

func (h *hud) width(line string, size float64) float64 {
	w, _ := text.Measure(line, h.g.face(size), 0)
	return w
}

func rect(x, y, w, hgt float64) image.Rectangle {
	return image.Rect(int(math.Round(x)), int(math.Round(y)), int(math.Round(x+w)), int(math.Round(y+hgt)))
}

// panel draws a card: a dark glass background, a faint outline and a coloured bar along the top.
func (h *hud) panel(r image.Rectangle, accent color.RGBA, alpha float64) {
	bg := hudPanel
	bg.A = uint8(float64(bg.A) * alpha)
	fill(h.dst, r, bg)
	edge := fade(hudBright, 0.1*alpha)
	u := h.u
	fill(h.dst, image.Rect(r.Min.X, r.Max.Y-u, r.Max.X, r.Max.Y), edge)
	fill(h.dst, image.Rect(r.Min.X, r.Min.Y, r.Min.X+u, r.Max.Y), edge)
	fill(h.dst, image.Rect(r.Max.X-u, r.Min.Y, r.Max.X, r.Max.Y), edge)
	fill(h.dst, image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+2*u), fade(accent, alpha))
}

func rgba(r, g, b uint8) color.RGBA { return color.RGBA{R: r, G: g, B: b, A: 255} }

// fade returns a colour at a fraction of full opacity.
func fade(c color.RGBA, alpha float64) color.NRGBA {
	return color.NRGBA{R: c.R, G: c.G, B: c.B, A: uint8(255 * min(1, max(0, alpha)))}
}

func phaseName(hour float64) string {
	switch {
	case hour >= 5 && hour < 8:
		return "DAWN"
	case hour >= 8 && hour < 17:
		return "DAY"
	case hour >= 17 && hour < 20:
		return "DUSK"
	default:
		return "NIGHT"
	}
}

func speedLabel(speedIndex int) string {
	if multiplier := timeSpeeds[speedIndex]; multiplier > 0 {
		return fmt.Sprintf("X%d", multiplier)
	}
	return "PAUSED"
}

// kmh is the number on the speedometer for a speed in pixels per second.
func kmh(speed float64) int { return int(math.Round(math.Abs(speed) * kmhPerPixelSecond)) }

// litSegments is how many of the speedometer's segments glow at a speed.
func litSegments(speed float64) int {
	return int(math.Ceil(min(1, math.Abs(speed)/drive.MaxSpeed) * segments))
}

// engineSegments is how many of the ten engine bar segments glow for a car's health.
func engineSegments(health float64) int {
	return int(math.Ceil(min(1, max(0, health/drive.MaxHealth)) * 10))
}

// engineColour is teal for a healthy engine, amber for a poor one and pink for one about to give out.
func engineColour(health float64) color.RGBA {
	switch {
	case health > 60:
		return menuTeal
	case health > 30:
		return menuAmber
	default:
		return menuPink
	}
}

func segmentColour(i int) color.RGBA {
	switch fraction := float64(i+1) / segments; {
	case fraction <= 0.6:
		return menuTeal
	case fraction <= 0.85:
		return menuAmber
	default:
		return menuPink
	}
}

// drawHUD draws every card of the heads-up display.
func (g *Game) drawHUD(screen *ebiten.Image, sky skyState) {
	h := g.newHUD(screen, sky)
	h.clockCard()
	h.missionCard()
	h.wantedCard()
	h.waterCard()
	h.repairCard()
	h.arrestCard()
	mapBottom := h.minimapCard()
	districtBottom := h.districtCard(mapBottom)
	walletBottom := h.walletCard(districtBottom)
	h.struckCard(walletBottom)
	h.speedCard()
	h.prompt()
	h.help()
	h.g.drawBanner(h.dst)
}

// clockCard shows the time of day with a sun or moon, the part of the day and the clock speed.
func (h *hud) clockCard() {
	timeText := formatClock(h.g.hour)
	phase := phaseName(h.g.hour) + "  " + speedLabel(h.g.timeSpeed)
	lived := fmt.Sprintf("LIVED %s DAYS", formatDays(h.g.life.days()))
	iconSize := h.clock
	inner := max(iconSize+h.gap+h.width(timeText, h.clock), h.width(phase, h.label), h.width(lived, h.label))
	width, height := inner+2*h.pad, h.clockCardHeight()
	r := rect(h.margin, h.margin, width, height)
	h.panel(r, menuAmber, 1)

	x, y := h.margin+h.pad, h.margin+h.pad
	h.sunOrMoon(x+iconSize/2, y+h.clock/2, iconSize/2)
	h.text(timeText, h.clock, x+iconSize+h.gap, y, hudBright)
	h.text(phase, h.label, x, y+h.clock+h.gap*0.5, hudDim)
	h.text(lived, h.label, x, y+h.clock+h.gap*0.5+h.label+h.gap*0.5, hudDim)
}

// sunOrMoon draws the sun by day and the moon once the street lamps are on.
func (h *hud) sunOrMoon(cx, cy, radius float64) {
	if h.sky.lamps > 0.5 {
		vector.FillCircle(h.dst, float32(cx), float32(cy), float32(radius*0.8), color.RGBA{R: 206, G: 218, B: 244, A: 255}, true)
		for _, crater := range [...][3]float64{{-0.25, -0.2, 0.22}, {0.3, 0.15, 0.16}, {-0.05, 0.4, 0.12}} {
			vector.FillCircle(h.dst, float32(cx+crater[0]*radius), float32(cy+crater[1]*radius), float32(crater[2]*radius), color.RGBA{R: 150, G: 168, B: 204, A: 255}, true)
		}
		return
	}
	sun := color.RGBA{R: 255, G: 206, B: 96, A: 255}
	vector.FillCircle(h.dst, float32(cx), float32(cy), float32(radius*0.55), sun, true)
	for i := range 8 {
		sin, cos := math.Sincos(float64(i) * math.Pi / 4)
		vector.StrokeLine(h.dst,
			float32(cx+cos*radius*0.75), float32(cy+sin*radius*0.75),
			float32(cx+cos*radius), float32(cy+sin*radius),
			float32(h.u), sun, true)
	}
}

// minimapCard shows the city around the player, north up, with the traffic as dots. It returns the card's bottom edge.
func (h *hud) minimapCard() float64 {
	g := h.g
	mapH := math.Round(h.h * 0.2)
	mapW := math.Round(mapH * minimapViewW / minimapViewH)
	border := float64(2 * h.u)
	cardW, cardH := mapW+2*border, mapH+2*border
	x0, y0 := h.w-h.margin-cardW, h.margin
	h.panel(rect(x0, y0, cardW, cardH), menuTeal, 1)

	view := g.sim.Viewpoint()
	cx := int(math.Floor(view.X/minimapScale)) + minimapMargin
	cy := int(math.Floor(view.Y/minimapScale)) + minimapMargin
	crop := image.Rect(cx-minimapViewW/2, cy-minimapViewH/2, cx+minimapViewW/2, cy+minimapViewH/2)
	if !crop.In(g.minimap.Bounds()) {
		return y0 + cardH
	}
	left, top := x0+border, y0+border+2*float64(h.u)
	height := mapH - 2*float64(h.u)
	scaleX, scaleY := mapW/minimapViewW, height/minimapViewH
	opts := ebiten.DrawImageOptions{}
	opts.GeoM.Scale(scaleX, scaleY)
	opts.GeoM.Translate(left, top)
	h.dst.DrawImage(g.minimap.SubImage(crop).(*ebiten.Image), &opts)

	dot := float64(2 * h.u)
	for _, v := range g.sim.Traffic() {
		mx := v.X/minimapScale + minimapMargin
		my := v.Y/minimapScale + minimapMargin
		if mx < float64(crop.Min.X) || mx >= float64(crop.Max.X) || my < float64(crop.Min.Y) || my >= float64(crop.Max.Y) {
			continue
		}
		ink := fade(hudBright, 0.8)
		if v.Mob {
			ink = fade(markerTarget, 1)
		}
		fill(h.dst, rect(left+(mx-float64(crop.Min.X))*scaleX-dot/2, top+(my-float64(crop.Min.Y))*scaleY-dot/2, dot, dot), ink)
	}

	h.drawMinimapMarkers(crop, left, top, mapW, height)
	centreX, centreY := left+mapW/2, top+height/2
	if g.sim.OnFoot() {
		vector.FillCircle(h.dst, float32(centreX), float32(centreY), float32(h.label*0.5), hudBright, true)
		vector.FillCircle(h.dst, float32(centreX), float32(centreY), float32(h.label*0.34), menuPink, true)
	} else {
		arrow := ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
		arrow.GeoM.Translate(-minimapArrowSize/2.0, -minimapArrowSize/2.0)
		k := h.label * 1.5 / minimapArrowSize
		arrow.GeoM.Scale(k, k)
		arrow.GeoM.Rotate(view.Angle)
		arrow.GeoM.Translate(centreX, centreY)
		h.dst.DrawImage(g.minimapArrow, &arrow)
	}
	h.text("N", h.label, x0+cardW/2-h.label/2, y0+border+2*float64(h.u)+h.label*0.3, fade(hudBright, 0.65))
	return y0 + cardH
}

// districtCard names the part of the city the player is in, and the street if it is one of the named ones. The
// street and the district go on their own rows, so the card stays the width of the minimap above it. It returns
// the card's bottom edge.
func (h *hud) districtCard(top float64) float64 {
	view := h.g.sim.Viewpoint()
	street, district, ok := districtLabel(h.g.sim.City(), view.X, view.Y)
	if !ok {
		return top
	}
	cardW := math.Round(h.h*0.2*minimapViewW/minimapViewH) + float64(4*h.u)
	rows := 1
	if street != "" {
		rows = 2
	}
	height := 2*h.pad + float64(rows)*h.label + float64(rows-1)*(h.gap*0.5)
	x := h.w - h.margin - cardW
	y := top + h.gap*0.6
	accent := menuTeal
	if street != "" {
		accent = menuAmber
	}
	h.panel(rect(x, y, cardW, height), accent, 1)
	inner := cardW - 2*h.pad
	size := h.fitSize(street, inner)
	if street != "" {
		h.centred(street, size, x, cardW, y+h.pad, hudBright)
		h.centred(district, size, x, cardW, y+h.pad+size+h.gap*0.5, hudDim)
	} else {
		h.centred(district, size, x, cardW, y+h.pad, hudBright)
	}
	return y + height
}

// fitSize is the largest text size, at or below the label size, at which the longest line fits a width. The pixel
// font stays legible a little below its grid, so a long name shrinks rather than widening the card.
func (h *hud) fitSize(line string, width float64) float64 {
	size := h.label
	for size > 6 && h.width(line, size) > width {
		size--
	}
	return size
}

// centred draws a line centred across a card of a width at x.
func (h *hud) centred(line string, size, x, cardW, y float64, ink color.Color) {
	lineW := h.width(line, size)
	h.text(line, size, x+cardW/2-lineW/2, y, ink)
}

// districtLabel is what the district card says at a point: the street (empty if it is not a named one) and the
// district. It reports false off the blocks, where there is nothing to name.
func districtLabel(city drive.City, x, y float64) (street, district string, ok bool) {
	d, ok := city.DistrictAt(x, y)
	if !ok {
		return "", "", false
	}
	street, _ = city.StreetAt(x, y)
	return street, d.Name, true
}

// struckCard counts the pedestrians knocked down.
func (h *hud) struckCard(top float64) {
	mapH := math.Round(h.h * 0.2)
	cardW := math.Round(mapH*minimapViewW/minimapViewH) + float64(4*h.u)
	y := top + h.gap*0.6
	height := 2*h.pad + h.label + h.gap*0.5 + h.value
	h.panel(rect(h.w-h.margin-cardW, y, cardW, height), menuPink, 1)
	x := h.w - h.margin - cardW + h.pad
	h.text("STRUCK", h.label, x, y+h.pad, hudDim)
	h.text(fmt.Sprintf("%d", h.g.sim.Struck()), h.value, x, y+h.pad+h.label+h.gap*0.5, menuAmber)
}

// speedCard shows the speedometer while driving, and just a note that the player is walking otherwise.
func (h *hud) speedCard() {
	g := h.g
	if g.sim.OnFoot() {
		h.footCard()
		return
	}

	speed := g.sim.Car().Pace()
	digits := fmt.Sprintf("%03d", kmh(speed))
	digitsW := h.width(digits, h.value)
	barW := digitsW + h.gap + h.width("KM/H", h.label)
	barH := h.label * 0.8
	width := barW + 2*h.pad
	height := 2*h.pad + h.value + h.gap*0.6 + barH + 2*(h.gap*0.6+h.label)
	x, y := h.margin, h.h-h.margin-height
	h.panel(rect(x, y, width, height), menuTeal, 1)

	innerX, innerY := x+h.pad, y+h.pad
	zeros := min(strings.IndexFunc(digits, func(r rune) bool { return r != '0' }), 2)
	if zeros < 0 {
		zeros = 2
	}
	h.text(digits[:zeros], h.value, innerX, innerY, hudFaint)
	h.text(digits[zeros:], h.value, innerX+float64(zeros)*h.value, innerY, hudBright)
	h.text("KM/H", h.label, innerX+digitsW+h.gap, innerY+h.value-h.label, hudDim)

	barY := innerY + h.value + h.gap*0.6
	segmentGap := float64(h.u)
	segmentW := (barW - segmentGap*(segments-1)) / segments
	lit := litSegments(speed)
	for i := range segments {
		ink := fade(hudBright, 0.1)
		if i < lit {
			ink = fade(segmentColour(i), 1)
		}
		fill(h.dst, rect(innerX+float64(i)*(segmentW+segmentGap), barY, segmentW, barH), ink)
	}

	engineY := barY + barH + h.gap*0.6
	if left, burning := g.sim.CarBurning(); burning {
		ink := menuPink
		if (g.ticks/8)%2 == 0 {
			ink = menuAmber
		}
		h.text(fmt.Sprintf("ON FIRE  %.1f", left), h.label, innerX, engineY, ink)
	} else {
		health := g.sim.CarHealth()
		h.text("ENGINE", h.label, innerX, engineY, hudDim)
		barX := innerX + h.width("ENGINE", h.label) + h.gap*0.6
		engineW := innerX + barW - barX
		engineGap := float64(h.u)
		engineSeg := (engineW - engineGap*9) / 10
		lit := engineSegments(health)
		for i := range 10 {
			ink := fade(hudBright, 0.1)
			if i < lit {
				ink = fade(engineColour(health), 1)
			}
			fill(h.dst, rect(barX+float64(i)*(engineSeg+engineGap), engineY+h.label*0.1, engineSeg, h.label*0.8), ink)
		}
	}

	rowY := engineY + h.label + h.gap*0.6
	lamp := color.RGBA(hudFaint)
	if g.isHeadlightsOn {
		lamp = menuAmber
	}
	vector.FillCircle(h.dst, float32(innerX+h.label*0.35), float32(rowY+h.label/2), float32(h.label*0.32), lamp, true)
	h.text("LIGHTS", h.label, innerX+h.label, rowY, hudDim)
}

// prompt offers the one action that is available right now: getting out of a stopped car, or into a nearby one.
func (h *hud) prompt() {
	g := h.g
	var action string
	accent := menuTeal
	switch {
	case !g.sim.OnFoot() && g.sim.CanGetOut():
		action = "GET OUT"
		if _, burning := g.sim.CarBurning(); burning {
			action = "GET OUT!"
			accent = menuPink
		}
	case g.sim.OnFoot() && g.sim.CarWithinReach():
		action = "GET IN"
	default:
		act, ok := g.sim.Interaction()
		if !ok {
			return
		}
		action = interactionLabel(act)
	}

	capW := h.width("ENTER", h.label) + h.pad
	capH := h.label + h.pad
	textW := h.width(action, h.clock)
	width := 2*h.pad + capW + h.gap + textW
	height := 2*h.pad + max(capH, h.clock)
	x, y := (h.w-width)/2, h.h-h.margin-height
	h.panel(rect(x, y, width, height), accent, 1)

	glow := 0.82 + 0.18*math.Sin(float64(g.ticks)/9)
	capX, capY := x+h.pad, y+h.pad+(max(capH, h.clock)-capH)/2
	fill(h.dst, rect(capX, capY, capW, capH), fade(hudBright, glow))
	fill(h.dst, rect(capX, capY+capH-float64(2*h.u), capW, float64(2*h.u)), fade(hudDim, 1))
	h.text("ENTER", h.label, capX+h.pad/2, capY+h.pad/2-float64(h.u), color.RGBA{R: 14, G: 18, B: 30, A: 255})
	h.text(action, h.clock, capX+capW+h.gap, y+h.pad+(max(capH, h.clock)-h.clock)/2, hudBright)
}

var helpLines = [...][2]string{
	{"WASD / ARROWS", "MOVE"},
	{"ENTER / F", "USE / GET IN / OUT"},
	{"SPACE", "FIRE / HANDBRAKE"},
	{"TAB / 1-3", "WEAPON"},
	{"L", "LIGHTS"},
	{"M", "MUTE SOUND"},
	{"- / +", "RESOLUTION"},
	{"T", "TIME SPEED"},
	{"N", "SKIP 3 HOURS"},
	{"R", "RESET"},
	{"ESC", "MENU"},
	{"F3", "DEBUG STATS"},
	{"H", "HIDE HELP"},
}

// help lists the controls for the first moments of a game, and whenever H asks for them.
func (h *hud) help() {
	g := h.g
	alpha := 1.0
	if !g.helpPinned {
		alpha = min(1, g.helpTimer/2)
	}
	if alpha <= 0 {
		text := "H  HELP"
		h.text(text, h.label, h.w-h.margin-h.width(text, h.label), h.h-h.margin-h.label, fade(hudDim, 0.7))
		return
	}

	keyW := 0.0
	for _, line := range helpLines {
		keyW = max(keyW, h.width(line[0], h.label))
	}
	valueW := 0.0
	for _, line := range helpLines {
		valueW = max(valueW, h.width(line[1], h.label))
	}
	rowH := h.label + h.gap*0.45
	width := 2*h.pad + keyW + h.gap + valueW
	height := 2*h.pad + h.label + h.gap*0.6 + rowH*float64(len(helpLines)) - h.gap*0.45
	x, y := h.w-h.margin-width, h.h-h.margin-height
	h.panel(rect(x, y, width, height), menuAmber, alpha)

	h.text("CONTROLS", h.label, x+h.pad, y+h.pad, fade(menuAmber, alpha))
	for i, line := range helpLines {
		rowY := y + h.pad + h.label + h.gap*0.6 + rowH*float64(i)
		h.text(line[0], h.label, x+h.pad, rowY, fade(hudBright, alpha))
		h.text(line[1], h.label, x+h.pad+keyW+h.gap, rowY, fade(hudDim, alpha))
	}
}

// updateHelp counts down the time the help card stays up by itself and applies the H key.
func (g *Game) updateHelp(toggle bool) {
	if toggle {
		g.helpPinned = !g.helpPinned
		g.helpTimer = 0
	}
	g.helpTimer = max(0, g.helpTimer-1.0/drive.TicksPerSecond)
}

const minimapArrowSize = 9

// newMinimapArrow draws the player's marker on the minimap: a pink arrowhead with a white edge, pointing east.
func newMinimapArrow() *ebiten.Image {
	img := image.NewNRGBA(image.Rect(0, 0, minimapArrowSize, minimapArrowSize))
	for y := range minimapArrowSize {
		for x := range minimapArrowSize {
			// A triangle with its tip at the right-middle and its base on the left edge.
			half := float64(minimapArrowSize-1) / 2
			reach := (float64(minimapArrowSize-1) - float64(x)) / float64(minimapArrowSize-1)
			offset := math.Abs(float64(y) - half)
			switch {
			case offset > reach*half+0.5:
			case offset > reach*half-0.6 || x == 0:
				img.SetNRGBA(x, y, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
			default:
				img.SetNRGBA(x, y, color.NRGBA{R: 225, G: 70, B: 99, A: 255})
			}
		}
	}
	return ebiten.NewImageFromImage(img)
}

var (
	minimapSea      = color.RGBA{R: 12, G: 30, B: 56, A: 255}
	minimapSand     = color.RGBA{R: 190, G: 170, B: 120, A: 255}
	minimapRoad     = color.RGBA{R: 58, G: 62, B: 80, A: 255}
	minimapLot      = color.RGBA{R: 86, G: 94, B: 112, A: 255}
	minimapPark     = color.RGBA{R: 46, G: 104, B: 66, A: 255}
	minimapParking  = color.RGBA{R: 74, G: 78, B: 92, A: 255}
	minimapDowntown = color.RGBA{R: 120, G: 150, B: 176, A: 255}
	minimapWarehous = color.RGBA{R: 112, G: 116, B: 134, A: 255}
	minimapRepair   = color.RGBA{R: 60, G: 190, B: 200, A: 255}
	minimapGunShop  = color.RGBA{R: 210, G: 70, B: 80, A: 255}
	minimapEnter    = color.RGBA{R: 240, G: 190, B: 90, A: 255} // A building the player can walk into.
	minimapLoot     = color.RGBA{R: 232, G: 112, B: 52, A: 255} // A warehouse worth robbing.
	minimapFence    = color.RGBA{R: 206, G: 84, B: 214, A: 255} // The fence, who buys what has been stolen.
	minimapBank     = color.RGBA{R: 225, G: 205, B: 70, A: 255}
	minimapDoor     = color.RGBA{R: 255, G: 255, B: 255, A: 255} // Its front door.
	minimapWater    = color.RGBA{R: 26, G: 64, B: 104, A: 255}
)

// renderMinimap paints the whole city at a small scale: streets, lots, parks, buildings, water and bridges,
// with a margin of sea all round.
func renderMinimap(city drive.City) *image.RGBA {
	floorDiv := func(v int) int { return int(math.Floor(float64(v) / minimapScale)) }
	ceilDiv := func(v int) int { return int(math.Ceil(float64(v) / minimapScale)) }
	toMap := func(r image.Rectangle) image.Rectangle {
		return image.Rect(floorDiv(r.Min.X)+minimapMargin, floorDiv(r.Min.Y)+minimapMargin,
			ceilDiv(r.Max.X)+minimapMargin, ceilDiv(r.Max.Y)+minimapMargin)
	}
	img := image.NewRGBA(image.Rect(0, 0, ceilDiv(city.Bounds.Dx())+2*minimapMargin, ceilDiv(city.Bounds.Dy())+2*minimapMargin))
	paint := func(r image.Rectangle, c color.RGBA) {
		for y := max(r.Min.Y, 0); y < min(r.Max.Y, img.Bounds().Dy()); y++ {
			for x := max(r.Min.X, 0); x < min(r.Max.X, img.Bounds().Dx()); x++ {
				img.SetRGBA(x, y, c)
			}
		}
	}
	paint(img.Bounds(), minimapSea)
	paint(toMap(city.Bounds.Inset(-drive.BeachWidth)), minimapSand)
	paint(toMap(city.Bounds), minimapRoad)
	// Lots first, then the gang tint, then buildings: the tint colours the ground
	// of each territory while buildings keep their own colours on top.
	for _, block := range city.Blocks {
		if block.Kind == drive.BlockWater {
			continue
		}
		lot := minimapLot
		switch block.Kind {
		case drive.BlockPark:
			lot = minimapPark
		case drive.BlockParking:
			lot = minimapParking
		case drive.BlockRepair:
			lot = minimapRepair
		case drive.BlockGunShop:
			lot = minimapGunShop
		}
		paint(toMap(block.Lot), lot)
	}
	paintGangAreas(img, city, toMap)
	for _, block := range city.Blocks {
		if block.Kind == drive.BlockWater {
			continue
		}
		for j, building := range block.Buildings {
			roof := minimapDowntown
			if block.Kind == drive.BlockWarehouse {
				roof = minimapWarehous
			}
			enterable := j < len(block.Interiors) && block.Interiors[j] >= 0
			if enterable && block.Kind != drive.BlockGunShop {
				roof = minimapEnter
				switch city.Interiors[block.Interiors[j]].Kind {
				case drive.InteriorWarehouse:
					roof = minimapLoot
				case drive.InteriorFence:
					roof = minimapFence
				case drive.InteriorBank:
					roof = minimapBank
				}
			}
			paint(toMap(building), roof)
			if enterable {
				door := city.Interiors[block.Interiors[j]].Openings[0].Span
				middle := door.Min.Add(door.Size().Div(2))
				paint(toMap(image.Rectangle{Min: middle, Max: middle.Add(image.Pt(1, 1))}), minimapDoor)
			}
		}
	}
	for _, water := range city.Water {
		paint(toMap(water), minimapWater)
	}
	for _, booth := range city.Booths {
		x, y := booth.Centre()
		at := image.Pt(int(x), int(y))
		paint(toMap(image.Rectangle{Min: at, Max: at.Add(image.Pt(1, 1))}), minimapBooth)
	}
	for _, deck := range city.Bridges {
		paint(toMap(deck), minimapRoad)
	}
	return img
}

// gangAreaShare is how strongly a gang's colour tints its area on the minimap.
const gangAreaShare = 0.5

// paintGangAreas tints each gang's territory over the finished map. A block's
// area reaches to the middle of its roads, so neighbouring gangs meet at the
// centre of the crossing and the whole region reads as one crew's turf.
func paintGangAreas(img *image.RGBA, city drive.City, toMap func(image.Rectangle) image.Rectangle) {
	for _, area := range city.GangAreas() {
		tint := color.RGBA{R: area.Color[0], G: area.Color[1], B: area.Color[2], A: 255}
		blendRect(img, toMap(area.Rect), tint, gangAreaShare)
	}
}

// blendRect mixes a colour into a rectangle of the image, toward the tint.
func blendRect(img *image.RGBA, r image.Rectangle, tint color.RGBA, share float64) {
	r = r.Intersect(img.Bounds())
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			old := img.RGBAAt(x, y)
			img.SetRGBA(x, y, color.RGBA{
				R: uint8(float64(old.R)*(1-share) + float64(tint.R)*share + 0.5),
				G: uint8(float64(old.G)*(1-share) + float64(tint.G)*share + 0.5),
				B: uint8(float64(old.B)*(1-share) + float64(tint.B)*share + 0.5),
				A: 255,
			})
		}
	}
}

// footCard shows the player on foot: their health, and the weapon they hold with its ammunition.
func (h *hud) footCard() {
	g := h.g
	hp := g.sim.HP() / drive.MaxHP * drive.MaxHealth
	weapon := g.sim.Weapon()
	weaponLine := "UNARMED"
	if weapon != drive.WeaponNone {
		weaponLine = fmt.Sprintf("%s  %d", weapon.Name(), g.sim.Ammo(weapon))
	}
	hint := ""
	if weapon != drive.WeaponNone {
		hint = "SPACE  FIRE"
	}

	inner := max(h.width("ON FOOT", h.clock)+h.label+h.gap, h.width(weaponLine, h.clock), h.width("HEALTH", h.label)+h.gap*0.6+h.label*7)
	width := inner + 2*h.pad
	height := 2*h.pad + h.clock + 2*(h.gap*0.6+h.label)
	if weapon != drive.WeaponNone {
		height += h.gap*0.6 + h.label
	}
	carrying := len(g.sim.Carrying()) > 0
	if carrying {
		height += h.gap*0.6 + h.label
	}
	x, y := h.margin, h.h-h.margin-height
	h.panel(rect(x, y, width, height), menuPink, 1)

	innerX, innerY := x+h.pad, y+h.pad
	vector.FillCircle(h.dst, float32(innerX+h.label/2), float32(innerY+h.clock/2), float32(h.label*0.4), menuPink, true)
	h.text("ON FOOT", h.clock, innerX+h.label+h.gap*0.6, innerY, hudBright)

	healthY := innerY + h.clock + h.gap*0.6
	h.text("HEALTH", h.label, innerX, healthY, hudDim)
	barX := innerX + h.width("HEALTH", h.label) + h.gap*0.6
	barW := innerX + inner - barX
	segGap := float64(h.u)
	seg := (barW - segGap*9) / 10
	lit := engineSegments(hp)
	for i := range 10 {
		ink := fade(hudBright, 0.1)
		if i < lit {
			ink = fade(engineColour(hp), 1)
		}
		fill(h.dst, rect(barX+float64(i)*(seg+segGap), healthY+h.label*0.1, seg, h.label*0.8), ink)
	}

	nextY := healthY + h.label + h.gap*0.6
	if loot := g.sim.Carrying(); len(loot) > 0 {
		// Show the loot the player is carrying, including the number of items, capacity, and total value.
		h.text(fmt.Sprintf("LOOT %d/%d  %d", len(loot), drive.LootCapacity, g.sim.CarriedValue()), h.label, innerX, nextY, coinGold)
		nextY += h.label + h.gap*0.6
	}
	weaponY := nextY
	ink := hudBright
	if weapon == drive.WeaponNone {
		ink = hudDim
	} else if g.sim.Ammo(weapon) == 0 {
		ink = menuPink
	}
	h.text(weaponLine, h.clock, innerX, weaponY, ink)
	if hint != "" {
		// Show the hint for firing the weapon if the player has one equipped.
		h.text(hint, h.label, innerX, weaponY+h.clock+h.gap*0.6, hudDim)
	}
}
