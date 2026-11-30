package game

import (
	"fmt"
	"image"
	"image/color"
	"io"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/sabre-internal/personal.sebastian-luczak1-ctr/sta/internal/drive"
)

const (
	boothPixels      = 7 // The size of a telephone booth's footprint: it must match the city's.
	boothShadowScale = 0.35
	// ringPeriod is how long one cycle of the ring takes: two short bursts and then a pause.
	ringPeriod = 3.0
	// ringAudible is how far away a ringing phone can be heard.
	ringAudible = 600.0
)

var (
	markerGoal   = color.RGBA{R: 255, G: 200, B: 60, A: 255}
	markerTarget = color.RGBA{R: 225, G: 70, B: 99, A: 255}
	markerPhone  = color.RGBA{R: 255, G: 244, B: 150, A: 255}
	minimapBooth = color.RGBA{R: 150, G: 232, B: 240, A: 255}
)

// markerInk is the colour of a kind of marker.
func markerInk(kind drive.MarkerKind) color.RGBA {
	switch kind {
	case drive.MarkerTarget:
		return markerTarget
	case drive.MarkerPhone:
		return markerPhone
	}
	return markerGoal
}

// newBoothSprite draws a telephone booth from above: a red roof with a lighter edge along the street side, a pale
// window pane and the dark shape of the phone inside.
func newBoothSprite() *ebiten.Image {
	img := ebiten.NewImage(boothPixels, boothPixels)
	fill(img, image.Rect(0, 0, boothPixels, boothPixels), color.RGBA{R: 112, G: 20, B: 30, A: 255})
	fill(img, image.Rect(1, 1, boothPixels-1, boothPixels-1), color.RGBA{R: 196, G: 38, B: 50, A: 255})
	fill(img, image.Rect(1, 1, boothPixels-1, 2), color.RGBA{R: 238, G: 96, B: 102, A: 255})
	fill(img, image.Rect(2, 2, boothPixels-2, 3), color.RGBA{R: 226, G: 238, B: 250, A: 255})
	fill(img, image.Rect(3, 3, boothPixels-3, boothPixels-2), color.RGBA{R: 30, G: 34, B: 44, A: 255})
	return img
}

// drawBooths draws the telephone booths in view. A ringing one flashes and sends out rings.
func (g *Game) drawBooths(screen *ebiten.Image, view ebiten.GeoM, visible image.Rectangle, filter ebiten.Filter, sky skyState) {
	tint := propTint(sky)
	ringing, isRinging := g.sim.Ringing()
	zoom := view.Element(0, 0)
	for i, booth := range g.sim.City().Booths {
		if !booth.Rect.Overlaps(visible) {
			continue
		}
		opts := ebiten.DrawImageOptions{Filter: filter}
		opts.GeoM.Translate(float64(booth.Rect.Min.X), float64(booth.Rect.Min.Y))
		opts.GeoM.Concat(view)
		opts.ColorScale.Scale(tint[0], tint[1], tint[2], 1)
		screen.DrawImage(g.boothSprite, &opts)
		if !isRinging || i != ringing {
			continue
		}
		if g.ticks/7%2 == 0 {
			flash := opts
			flash.Blend = ebiten.BlendLighter
			flash.ColorScale.Reset()
			flash.ColorScale.Scale(0.55, 0.5, 0.2, 0)
			screen.DrawImage(g.boothSprite, &flash)
		}
		cx, cy := booth.Centre()
		sx, sy := view.Apply(cx, cy)
		for k := range 3 {
			phase := math.Mod(float64(g.ticks)/50+float64(k)/3, 1)
			vector.StrokeCircle(screen, float32(sx), float32(sy), float32((5+20*phase)*zoom), float32(max(1, zoom/2)),
				fade(markerPhone, 0.85*(1-phase)), true)
		}
	}
}

// addBoothGlow lights the street round the booths after dark, and flickers a ringing one.
func (g *Game) addBoothGlow(view ebiten.GeoM, visible image.Rectangle, sky skyState) {
	if sky.lamps < 0.3 {
		return
	}
	ringing, isRinging := g.sim.Ringing()
	for i, booth := range g.sim.City().Booths {
		if !booth.Rect.Inset(-doorGlowReach).Overlaps(visible) {
			continue
		}
		power := 0.35
		if isRinging && i == ringing && g.ticks/7%2 == 0 {
			power = 1
		}
		cx, cy := booth.Centre()
		g.addLight(g.lights.spill, cx, cy, view, power*sky.lamps)
	}
}

// ringSample is the sound of a ringing telephone at a moment in its cycle: two bursts of a bell, then silence.
func ringSample(t float64) float64 {
	t = math.Mod(t, ringPeriod)
	var gate float64
	switch {
	case t < 0.4:
		gate = 1
	case t >= 0.6 && t < 1.0:
		gate = 1
	default:
		return 0
	}
	// Soften the start and end of each burst so it does not click.
	burst := math.Mod(t, 0.6)
	gate *= math.Min(1, math.Min(burst, 0.4-burst)/0.01)
	warble := 0.5 + 0.5*math.Copysign(1, math.Sin(2*math.Pi*25*t))
	bell := math.Sin(2*math.Pi*1000*t) + 0.35*math.Sin(2*math.Pi*2000*t)
	return 0.26 * gate * warble * bell
}

// ringVolume is how loudly a ringing phone is heard from a distance away: full beside it, and not at all from far off.
func ringVolume(distance float64) float64 {
	closeness := math.Max(0, 1-distance/ringAudible)
	return 0.9 * closeness * closeness
}

// phoneRing is the endless sound of a telephone ringing.
type phoneRing struct{ pos int64 }

func (r *phoneRing) Read(buf []byte) (int, error) {
	const rate, bytesPerSample = 44100, 8
	n := len(buf) / bytesPerSample * bytesPerSample
	for i := range n / bytesPerSample {
		putStereo(buf, i, float32(ringSample(float64(r.pos)/rate)))
		r.pos++
	}
	return n, nil
}

// putStereo writes one sample, the same in both channels, as 32-bit floats.
func putStereo(buf []byte, i int, v float32) {
	bits := math.Float32bits(v)
	for ch := range 2 {
		offset := 8*i + ch*4
		buf[offset], buf[offset+1], buf[offset+2], buf[offset+3] = byte(bits), byte(bits>>8), byte(bits>>16), byte(bits>>24)
	}
}

// note is one tone of a jingle.
type note struct{ freq, seconds float64 }

var (
	passJingle = []note{{523, 0.11}, {659, 0.11}, {784, 0.11}, {1047, 0.34}}
	failJingle = []note{{330, 0.18}, {262, 0.18}, {196, 0.38}}
)

// jingleLength is how long a run of notes lasts.
func jingleLength(notes []note) float64 {
	total := 0.0
	for _, n := range notes {
		total += n.seconds
	}
	return total
}

// jingleSample is the sound of a run of notes at a time after it started: a plucked tone for each, fading away.
func jingleSample(notes []note, t float64) float64 {
	for _, n := range notes {
		if t < n.seconds {
			return 0.3 * math.Min(1, t/0.01) * math.Exp(-3*t) * math.Sin(2*math.Pi*n.freq*t)
		}
		t -= n.seconds
	}
	return 0
}

// jingle plays a run of notes once, and ends.
type jingle struct {
	notes []note
	pos   int64
}

func (j *jingle) Read(buf []byte) (int, error) {
	const rate, bytesPerSample = 44100, 8
	total := jingleLength(j.notes)
	n := len(buf) / bytesPerSample * bytesPerSample
	for i := range n / bytesPerSample {
		t := float64(j.pos) / rate
		if t >= total {
			return i * bytesPerSample, io.EOF
		}
		putStereo(buf, i, float32(jingleSample(j.notes, t)))
		j.pos++
	}
	return n, nil
}

// updateRing keeps a ringing phone's sound going while one rings, as loud as the player is close to it, and stops it
// when it is answered, goes unanswered, or the game is paused.
func (g *Game) updateRing() {
	booth, ringing := g.sim.Ringing()
	if !ringing || g.audioContext == nil || g.mode != screenPlaying {
		g.stopRing()
		return
	}
	if g.ring == nil {
		player, err := g.audioContext.NewPlayerF32(&phoneRing{})
		if err != nil {
			return
		}
		player.Play()
		g.ring = player
	}
	bx, by := g.sim.City().Booths[booth].Centre()
	view := g.sim.Viewpoint()
	g.ring.SetVolume(ringVolume(math.Hypot(bx-view.X, by-view.Y)))
}

func (g *Game) stopRing() {
	if g.ring == nil {
		return
	}
	g.ring.PauseAndStopReading()
	g.ring = nil
}

// playJingle plays a short tune, if there is anywhere to play it.
func (g *Game) playJingle(notes []note) {
	if g.audioContext == nil {
		return
	}
	player, err := g.audioContext.NewPlayerF32(&jingle{notes: notes})
	if err != nil {
		return
	}
	player.Play()
}

// banner is the big announcement that a mission has begun, been passed or failed.
type banner struct {
	title, detail string
	ink           color.RGBA
	left, total   float64
}

// bannerFor is the announcement for something that happened to a mission.
func bannerFor(event drive.MissionEvent) banner {
	switch event.Kind {
	case drive.MissionPassed:
		return banner{title: "MISSION PASSED", detail: fmt.Sprintf("+%s COINS", formatCoins(event.Reward)), ink: markerGoal, left: 4, total: 4}
	case drive.MissionFailed:
		return banner{title: "MISSION FAILED", detail: event.Reason, ink: menuPink, left: 4, total: 4}
	}
	return banner{title: "NEW MISSION", detail: event.Title, ink: menuTeal, left: 2.5, total: 2.5}
}

// handleMissionEvents announces what has happened to the player's job.
func (g *Game) handleMissionEvents() {
	for _, event := range g.sim.MissionEvents() {
		g.banner = bannerFor(event)
		switch event.Kind {
		case drive.MissionPassed:
			g.playJingle(passJingle)
		case drive.MissionFailed:
			g.playJingle(failJingle)
		}
	}
	g.banner.left = max(0, g.banner.left-1.0/drive.TicksPerSecond)
}

// bannerAlpha fades an announcement in quickly and out slowly.
func bannerAlpha(left, total float64) float64 {
	if total <= 0 || left <= 0 {
		return 0
	}
	return math.Min(1, math.Min((total-left)/0.2, left/0.6))
}

// drawBanner announces a mission starting, passing or failing, near the top of the screen.
func (g *Game) drawBanner(screen *ebiten.Image) {
	alpha := bannerAlpha(g.banner.left, g.banner.total)
	if alpha <= 0 {
		return
	}
	b := screen.Bounds()
	u, label, clock, _ := hudSizes(b.Dy())
	size := float64(8 * 3 * u)
	y := math.Round(float64(b.Dy()) * 0.16)
	for _, line := range [...]struct {
		text string
		size float64
		ink  color.RGBA
	}{{g.banner.title, size, g.banner.ink}, {g.banner.detail, clock, hudBright}} {
		width, _ := measureText(line.text, g.face(line.size))
		x := math.Round((float64(b.Dx()) - width) / 2)
		g.drawTextAt(screen, line.text, line.size, x+float64(2*u), y+float64(2*u), color.NRGBA{A: uint8(220 * alpha)})
		g.drawTextAt(screen, line.text, line.size, x, y, fade(line.ink, alpha))
		y += line.size + label*0.5
	}
}

// formatTimer is a number of seconds as minutes and seconds.
func formatTimer(seconds float64) string {
	whole := int(math.Ceil(math.Max(0, seconds)))
	return fmt.Sprintf("%d:%02d", whole/60, whole%60)
}

// missionCard shows the job the player is on: what it is, what to do now, what it pays and how long is left.
func (h *hud) missionCard() {
	m, ok := h.g.sim.Mission()
	if !ok {
		return
	}
	timer := formatTimer(m.Left)
	reward := fmt.Sprintf("REWARD %s", formatCoins(m.Reward))
	titleRow := h.width(m.Title, h.clock) + h.gap*2 + h.width(timer, h.clock)
	inner := max(titleRow, h.width(m.Objective, h.label), h.width(reward, h.label))
	width, height := inner+2*h.pad, 2*h.pad+h.clock+2*(h.gap*0.5+h.label)
	x := math.Round((h.w - width) / 2)
	h.panel(rect(x, h.margin, width, height), markerGoal, 1)

	left, top := x+h.pad, h.margin+h.pad
	h.text(m.Title, h.clock, left, top, hudBright)
	timerInk := hudBright
	if m.Left < 30 {
		timerInk = menuPink
	}
	h.text(timer, h.clock, left+inner-h.width(timer, h.clock), top, timerInk)
	h.text(m.Objective, h.label, left, top+h.clock+h.gap*0.5, hudDim)
	h.text(reward, h.label, left, top+h.clock+h.gap*0.5+h.label+h.gap*0.5, coinGold)
}

// minimapBlip places a marker within the part of the map the card shows, as fractions of its width and height. A marker
// beyond the edge is pinned just inside it, so there is always something pointing the way.
func minimapBlip(x, y float64, crop image.Rectangle) (fx, fy float64, pinned bool) {
	mx := x/minimapScale + minimapMargin
	my := y/minimapScale + minimapMargin
	fx = (mx - float64(crop.Min.X)) / float64(crop.Dx())
	fy = (my - float64(crop.Min.Y)) / float64(crop.Dy())
	const edge = 0.07
	px, py := math.Min(math.Max(fx, edge), 1-edge), math.Min(math.Max(fy, edge), 1-edge)
	return px, py, px != fx || py != fy
}

// drawMinimapMarkers puts the job's markers, and a ringing phone, on the minimap card.
func (h *hud) drawMinimapMarkers(crop image.Rectangle, left, top, mapW, height float64) {
	for _, marker := range h.g.sim.Markers() {
		fx, fy, pinned := minimapBlip(marker.X, marker.Y, crop)
		cx, cy := left+fx*mapW, top+fy*height
		ink := markerInk(marker.Kind)
		radius := h.label * 0.5
		if marker.Kind == drive.MarkerPhone {
			radius *= 0.85 + 0.3*math.Sin(float64(h.g.ticks)/4)
		}
		if pinned {
			radius *= 0.8
		}
		vector.FillCircle(h.dst, float32(cx), float32(cy), float32(radius+float64(h.u)), hudBright, true)
		vector.FillCircle(h.dst, float32(cx), float32(cy), float32(radius), ink, true)
	}
}

// edgeArrow says where, and which way round, an arrow should be drawn to point at a spot on the screen. A spot that is
// on the screen needs no arrow; one off it gets an arrow at the edge, facing it.
func edgeArrow(x, y, width, height, margin float64) (ax, ay, angle float64, offscreen bool) {
	cx, cy := width/2, height/2
	dx, dy := x-cx, y-cy
	if math.Abs(dx) <= cx-margin && math.Abs(dy) <= cy-margin {
		return x, y, 0, false
	}
	scale := math.Min((cx-margin)/math.Max(math.Abs(dx), 1e-9), (cy-margin)/math.Max(math.Abs(dy), 1e-9))
	return cx + dx*scale, cy + dy*scale, math.Atan2(dy, dx), true
}

// fillTriangle paints a solid triangle on the screen.
func (g *Game) fillTriangle(screen *ebiten.Image, a, b, c point, ink color.NRGBA) {
	vertex := func(p point) ebiten.Vertex {
		return ebiten.Vertex{
			DstX: float32(p.x), DstY: float32(p.y), SrcX: 0.5, SrcY: 0.5,
			ColorR: float32(ink.R) / 255, ColorG: float32(ink.G) / 255, ColorB: float32(ink.B) / 255, ColorA: float32(ink.A) / 255,
		}
	}
	screen.DrawTriangles([]ebiten.Vertex{vertex(a), vertex(b), vertex(c)}, []uint16{0, 1, 2}, g.pixel, nil)
}

// drawMarkers points the player at what their job wants: a pulsing ring and a chevron over it if it is on the screen,
// and an arrow at the screen's edge if it is not.
func (g *Game) drawMarkers(screen *ebiten.Image, view ebiten.GeoM) {
	b := screen.Bounds()
	u, label, _, _ := hudSizes(b.Dy())
	zoom := view.Element(0, 0)
	pulse := 0.5 + 0.5*math.Sin(float64(g.ticks)/8)
	for _, marker := range g.sim.Markers() {
		sx, sy := view.Apply(marker.X, marker.Y)
		ink := markerInk(marker.Kind)
		ax, ay, angle, off := edgeArrow(sx, sy, float64(b.Dx()), float64(b.Dy()), label*3)
		if off {
			size := label * 1.4
			sin, cos := math.Sincos(angle)
			tip := point{ax + cos*size, ay + sin*size}
			left := point{ax - cos*size*0.5 - sin*size*0.7, ay - sin*size*0.5 + cos*size*0.7}
			right := point{ax - cos*size*0.5 + sin*size*0.7, ay - sin*size*0.5 - cos*size*0.7}
			g.fillTriangle(screen, point{tip.x + 1, tip.y + 1}, point{left.x + 1, left.y + 1}, point{right.x + 1, right.y + 1}, color.NRGBA{A: 190})
			g.fillTriangle(screen, tip, left, right, fade(ink, 0.55+0.45*pulse))
			continue
		}
		radius := (11 + 4*pulse) * zoom
		vector.StrokeCircle(screen, float32(sx), float32(sy), float32(radius), float32(2*u), fade(ink, 0.9), true)
		top := sy - radius - 3*zoom
		size := 5 * zoom
		g.fillTriangle(screen, point{sx, top}, point{sx - size, top - size*1.4}, point{sx + size, top - size*1.4}, fade(ink, 0.95))
	}
}
