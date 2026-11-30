package game

import (
	_ "embed"
	"fmt"
	"image"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/sebastianluczak/sta/internal/drive"
)

const (
	// The slot counts must match the array lengths in interior.kage, and cover what the generator can produce.
	interiorBoxSlots  = 16
	interiorOpenSlots = 8
	interiorLampSlots = 6

	// warmReach is how close, in pixels, the player on foot must come to a building for its lamp light to be baked in
	// the background, so it is ready by the time they walk in.
	warmReach = 90

	// interiorZoom is how much closer the camera comes once the player is inside: enough to fill the screen with the
	// building while the street around it stays in view.
	interiorZoom        = 1.3
	interiorFadeSeconds = 0.55

	// indoorShare is how much of the sky's light is still bouncing about in the middle of a room.
	indoorShare = 0.6
	// toneWhite is what the interior's tone curve gives a surface lit at full strength; walkers are scaled by it.
	toneWhite = 0.7

	doorGlowReach = 26
)

//go:embed interior.kage
var interiorShaderSource []byte

// interiorArt is everything drawn once for a building's inside: the baked lamp light, on the CPU for the walker and as
// a texture for the shader.
type interiorArt struct {
	baked bakedLight
	light *ebiten.Image // The baked light packed for the shader.
}

// interiorSlot is one building's artwork, which is baked only when the player comes near: there are over a hundred
// buildings and most are never visited.
type interiorSlot struct {
	art     *interiorArt
	pending chan bakedLight // Set while a background bake is under way.
}

// interiorScene is the state of walking into buildings: the shader, each interior's artwork and how far the camera has
// moved from the street into the building the player is in or has just left.
type interiorScene struct {
	shader *ebiten.Shader
	slots  []interiorSlot
	active int     // The interior being entered or left.
	blend  float64 // 0 on the street, 1 once the camera has settled inside.
}

func newInteriorShader() (*ebiten.Shader, error) {
	shader, err := ebiten.NewShader(interiorShaderSource)
	if err != nil {
		return nil, fmt.Errorf("compile interior shader: %w", err)
	}
	return shader, nil
}

func newInteriorScene(city drive.City) (interiorScene, error) {
	shader, err := newInteriorShader()
	if err != nil {
		return interiorScene{}, err
	}
	for i, in := range city.Interiors {
		if len(in.Furniture) > interiorBoxSlots || len(in.Openings) > interiorOpenSlots || len(in.Lamps) > interiorLampSlots {
			return interiorScene{}, fmt.Errorf("interior %d has %d furniture, %d openings and %d lamps; the shader holds %d, %d and %d",
				i, len(in.Furniture), len(in.Openings), len(in.Lamps), interiorBoxSlots, interiorOpenSlots, interiorLampSlots)
		}
	}
	return interiorScene{shader: shader, slots: make([]interiorSlot, len(city.Interiors))}, nil
}

// upload turns a finished bake into the artwork for a slot.
func (s *interiorScene) upload(slot *interiorSlot, baked bakedLight) {
	slot.art = &interiorArt{baked: baked, light: ebiten.NewImageFromImage(baked.image())}
	slot.pending = nil
}

// art returns an interior's artwork, waiting for its background bake or baking it now if nobody asked for one early.
func (s *interiorScene) art(index int, in drive.Interior) *interiorArt {
	slot := &s.slots[index]
	if slot.art == nil {
		if slot.pending != nil {
			s.upload(slot, <-slot.pending)
		} else {
			s.upload(slot, bakeInterior(in))
		}
	}
	return slot.art
}

// warm starts baking, in the background, every interior the player is close to that has not been baked yet, and
// collects the ones that have finished.
func (s *interiorScene) warm(city drive.City, x, y float64) {
	near := image.Pt(int(x), int(y))
	for i := range s.slots {
		slot := &s.slots[i]
		switch {
		case slot.art != nil:
		case slot.pending != nil:
			select {
			case baked := <-slot.pending:
				s.upload(slot, baked)
			default:
			}
		case near.In(city.Interiors[i].Building.Inset(-warmReach)):
			pending := make(chan bakedLight, 1)
			slot.pending = pending
			go func() { pending <- bakeInterior(city.Interiors[i]) }()
		}
	}
}

// step moves the camera one tick towards the building the player is in, or back out to the street. Whoever is driving
// is always on the street.
func (s *interiorScene) step(index int, isInside bool) {
	if isInside {
		s.active = index
	}
	rate := 1.0 / (interiorFadeSeconds * drive.TicksPerSecond)
	if isInside {
		s.blend = min(1, s.blend+rate)
	} else {
		s.blend = max(0, s.blend-rate)
	}
}

// eased is the blend with its ends softened, so the camera glides in and settles.
func (s interiorScene) eased() float64 { return s.blend * s.blend * (3 - 2*s.blend) }

// interiorCamera pulls the camera from the player to the middle of the building, and closer, as t goes from 0 to 1.
func interiorCamera(pose drive.Car, in drive.Interior, zoom, t float64) (drive.Car, float64) {
	middleX := float64(in.Building.Min.X) + float64(in.Building.Dx())/2
	middleY := float64(in.Building.Min.Y) + float64(in.Building.Dy())/2
	pose.X += (middleX - pose.X) * t
	pose.Y += (middleY - pose.Y) * t
	return pose, zoom * (1 + (interiorZoom-1)*t)
}

// localRect expresses a world rectangle in building pixels, as the shader wants it: min x, min y, max x, max y.
func localRect(r image.Rectangle, building image.Rectangle) []float32 {
	r = r.Sub(building.Min)
	return []float32{float32(r.Min.X), float32(r.Min.Y), float32(r.Max.X), float32(r.Max.Y)}
}

// interiorLampPower is how brightly a shop's lamps burn: well down when daylight is doing much of the work.
func interiorLampPower(sky skyState) float64 { return 0.62 + 0.38*sky.lamps }

// interiorLight is the light on a floor point from the sky and the lamps, the way the shader adds it up.
func interiorLight(art *interiorArt, sky skyState, x, y float64) [3]float64 {
	lamp, open := art.baked.at(x, y)
	power := interiorLampPower(sky)
	var light [3]float64
	for c := range light {
		indoor := float64(sky.ambient[c]) * indoorShare
		light[c] = (indoor + float64(lamp[c])*power) * float64(open)
	}
	return light
}

// interiorTint is the colour a person standing in that light takes, using the interior shader's own tone curve.
func interiorTint(light [3]float64) [3]float32 {
	var tint [3]float32
	for c := range tint {
		tint[c] = float32(min(1, (1-math.Exp(-1.25*light[c]))/toneWhite))
	}
	return tint
}

// interiorUniforms describes one building's inside, the camera and the light to interior.kage.
func interiorUniforms(in drive.Interior, view ebiten.GeoM, sky skyState, opacity float64, looted func(piece int) bool) map[string]any {
	inverse := view
	inverse.Invert()
	originX, originY := inverse.Apply(0, 0)

	boxes := make([]float32, 4*interiorBoxSlots)
	kinds := make([]float32, interiorBoxSlots)
	heights := make([]float32, interiorBoxSlots)
	stock := make([]float32, interiorBoxSlots)
	for i, piece := range in.Furniture {
		copy(boxes[4*i:], localRect(piece.Rect, in.Building))
		kinds[i], heights[i], stock[i] = float32(piece.Kind), float32(piece.Height), float32(piece.Goods)
		if piece.Kind == drive.FurnitureLootCrate && (looted == nil || !looted(i)) {
			stock[i] = float32(piece.Loot) // What is on the pallet; left at zero once it has been taken.
		}
		if piece.Kind == drive.FurnitureVault && (looted == nil || !looted(i)) {
			stock[i] = 1
		}
	}
	openings := make([]float32, 4*interiorOpenSlots)
	openKinds := make([]float32, interiorOpenSlots)
	inward := make([]float32, 2*interiorOpenSlots)
	for i, opening := range in.Openings {
		copy(openings[4*i:], localRect(opening.Span, in.Building))
		openKinds[i] = float32(opening.Kind)
		inward[2*i], inward[2*i+1] = float32(opening.Inward.X), float32(opening.Inward.Y)
	}
	lamps := make([]float32, 2*interiorLampSlots)
	for i := range interiorLampSlots {
		lamps[2*i], lamps[2*i+1] = -1000, -1000
	}
	for i, lamp := range in.Lamps {
		at := lamp.Sub(in.Building.Min)
		lamps[2*i], lamps[2*i+1] = float32(at.X)+0.5, float32(at.Y)+0.5
	}

	var outdoor, indoor [3]float32
	for c := range outdoor {
		outdoor[c] = min(1, sky.ambient[c])
		indoor[c] = outdoor[c] * indoorShare
	}
	return map[string]any{
		"Origin":     []float32{float32(originX), float32(originY)},
		"Scale":      float32(view.Element(0, 0)),
		"Rect":       []float32{float32(in.Building.Min.X), float32(in.Building.Min.Y), float32(in.Building.Max.X), float32(in.Building.Max.Y)},
		"FloorRect":  localRect(in.Floor, in.Building),
		"Opacity":    float32(opacity),
		"Boxes":      boxes,
		"Kinds":      kinds,
		"Heights":    heights,
		"Goods":      stock,
		"Openings":   openings,
		"OpenKind":   openKinds,
		"OpenInward": inward,
		"Lamps":      lamps,
		"Outdoor":    outdoor[:],
		"Indoor":     indoor[:],
		"LampScale":  float32(lampEncode),
		"LampPower":  float32(interiorLampPower(sky)),
		"Sun":        sky.sun[:],
		"Moon":       sky.moon[:],
		"Main":       localRect(in.Main, in.Building),
		"FloorKind":  float32(in.Style),
		"Mat":        localRect(in.Mat, in.Building),
		"Seed":       float32(roofSeed(in.Building)),
	}
}

// warmShaders draws the interior shader once, onto a tiny image nobody sees. The graphics driver builds a shader the
// first time it is drawn, which takes over a second for this one on some machines: better spent behind the menu than
// the first time the player opens a door.
func (g *Game) warmShaders() {
	if len(g.sim.City().Interiors) == 0 {
		return
	}
	const size = 4
	in := g.sim.City().Interiors[0]
	var view ebiten.GeoM
	target := ebiten.NewImage(size, size)
	source := ebiten.NewImage(size, size)
	opts := ebiten.DrawRectShaderOptions{
		Images:   [4]*ebiten.Image{source},
		Uniforms: interiorUniforms(in, view, skyAt(g.hour), 1, nil),
	}
	target.DrawRectShader(size, size, g.interior.shader, &opts)
	target.Deallocate()
	source.Deallocate()
}

// walkerIndoors reports whether the player on foot is under a roof that has an inside.
func (g *Game) walkerIndoors() bool {
	_, isInside := g.sim.Inside()
	return isInside
}

// updateInterior moves the camera towards the building the player is in.
func (g *Game) updateInterior() {
	index, isInside := g.sim.Inside()
	if !g.sim.OnFoot() {
		g.interior.blend = 0
		return
	}
	walker := g.sim.Walker()
	g.interior.warm(g.sim.City(), walker.X, walker.Y)
	g.interior.step(index, isInside)
}

// drawInterior paints the inside of the building the camera has moved into over its roof, then the player walking
// about in it. The roof underneath only shows while the inside is still fading in or out.
func (g *Game) drawInterior(screen *ebiten.Image, view ebiten.GeoM, filter ebiten.Filter, sky skyState) {
	t := g.interior.eased()
	if t <= 0 || g.interior.active >= len(g.interior.slots) {
		return
	}
	in := g.sim.City().Interiors[g.interior.active]
	art := g.interior.art(g.interior.active, in)

	opts := ebiten.DrawRectShaderOptions{
		Images:   [4]*ebiten.Image{art.light},
		Uniforms: interiorUniforms(in, view, sky, t, func(piece int) bool { return g.sim.Looted(g.interior.active, piece) }),
	}
	opts.GeoM.Translate(float64(in.Building.Min.X), float64(in.Building.Min.Y))
	opts.GeoM.Concat(view)
	screen.DrawRectShader(in.Building.Dx(), in.Building.Dy(), g.interior.shader, &opts)

	g.drawOccupants(screen, view, filter, sky, art, g.interior.active, t)
	if !g.walkerIndoors() {
		return
	}
	walker := g.sim.Walker()
	if wasted, _ := g.sim.Wasted(); !wasted {
		g.shadePolygon(screen, view, sweepPolygon(discPoints(walker.X, walker.Y, pedShadowRadius, pedShadowSegments), 1.4, 2.2), 0.35)
	}
	tint := interiorTint(interiorLight(art, sky, walker.X, walker.Y))
	g.drawWalker(screen, view, filter, tint)
	g.drawGunInHand(screen, view, filter, tint)
}

// shadePolygon darkens the screen under a convex polygon given in world pixels.
func (g *Game) shadePolygon(screen *ebiten.Image, view ebiten.GeoM, hull []point, alpha float64) {
	vertices := make([]ebiten.Vertex, len(hull))
	indices := make([]uint16, 0, 3*len(hull))
	for i, corner := range hull {
		x, y := view.Apply(corner.x, corner.y)
		vertices[i] = ebiten.Vertex{DstX: float32(x), DstY: float32(y), SrcX: 0.5, SrcY: 0.5, ColorA: float32(alpha)}
	}
	for i := uint16(1); int(i)+1 < len(hull); i++ {
		indices = append(indices, 0, i, i+1)
	}
	if len(indices) > 0 {
		screen.DrawTriangles(vertices, indices, g.pixel, nil)
	}
}

// addInteriorSpill lets light out of the lit buildings' doors and windows into the street's light map after dark.
func (g *Game) addInteriorSpill(view ebiten.GeoM, visible image.Rectangle, sky skyState) {
	if sky.lamps < 0.01 {
		return
	}
	for _, in := range g.sim.City().Interiors {
		if !in.Building.Inset(-doorGlowReach).Overlaps(visible) {
			continue
		}
		for _, opening := range in.Openings {
			power, spacing := 0.8, 16.0
			if opening.Kind == drive.OpeningWindow {
				power = 0.45
			}
			centre := opening.Span.Min.Add(opening.Span.Size().Div(2))
			length := float64(max(opening.Span.Dx(), opening.Span.Dy()))
			count := max(1, int(length/spacing))
			along := image.Pt(opening.Inward.Y, opening.Inward.X) // Along the wall, whichever way it runs.
			for k := range count {
				offset := (float64(k) - float64(count-1)/2) * spacing
				x := float64(centre.X) - float64(opening.Inward.X)*5 + float64(along.X)*offset
				y := float64(centre.Y) - float64(opening.Inward.Y)*5 + float64(along.Y)*offset
				g.addLight(g.lights.spill, x, y, view, power*sky.lamps)
			}
		}
	}
}
