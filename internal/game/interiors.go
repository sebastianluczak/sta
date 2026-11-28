package game

import (
	"fmt"
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/sabre-internal/personal.sebastian-luczak1-ctr/sta/internal/drive"
)

// interiorRenderer handles all interior-specific rendering logic.
type interiorRenderer struct {
	wallSprites    map[drive.InteriorKind]*ebiten.Image
	floorSprites   map[drive.InteriorKind]*ebiten.Image
	doorSprite     *ebiten.Image
	wallColor      color.Color
	floorColor     color.Color
	shadowDistance float64 // How far from the wall shadows project.
	fogColor       color.Color
}

// newInteriorRenderer creates the interior rendering system.
func newInteriorRenderer() *interiorRenderer {
	return &interiorRenderer{
		wallSprites:    make(map[drive.InteriorKind]*ebiten.Image),
		floorSprites:   make(map[drive.InteriorKind]*ebiten.Image),
		wallColor:      color.RGBA{R: 60, G: 60, B: 60, A: 255},    // Dark grey walls
		floorColor:     color.RGBA{R: 100, G: 100, B: 100, A: 255}, // Medium grey floors
		shadowDistance: 4,
		fogColor:       color.RGBA{R: 20, G: 20, B: 20, A: 100}, // Semi-transparent darkness
	}
}

// interiorView is the camera for one frame indoors. worldX/worldY is the focal point, and centerX/centerY is
// where that point lands on the screen (the same convention as the outdoor camera view). Zoom is animated by
// camera.go so entering and leaving the building glides instead of cutting.
type interiorView struct {
	zoom             float64
	centerX, centerY float64 // Screen position of the focal point.
	worldX, worldY   float64 // World point in the middle of the screen.
	visible          image.Rectangle
}

// fitZoom is the scale at which the whole footprint fits the screen. A small margin keeps the walls off the
// screen edges. The scale is clamped so tiny buildings do not blow up into blurry art.
func fitZoom(bounds image.Rectangle, screen image.Rectangle, resolution int) float64 {
	if bounds.Empty() || screen.Empty() {
		return 1
	}
	const margin = 0.9
	fit := min(
		float64(screen.Dx())/(float64(bounds.Dx())*margin),
		float64(screen.Dy())/(float64(bounds.Dy())*margin),
	)
	return min(max(fit, 1), float64(resolution))
}

// newInteriorView frames the building and follows the walker inside it, clamping to the walls. At the moment of
// entry zoom may still be the outdoor scale, in which case the camera stays centred on the building rather than
// showing a corner of the map.
func newInteriorView(interior *drive.Interior, playerX, playerY float64, screen image.Rectangle, zoom float64) interiorView {
	const pad = 40
	halfW, halfH := float64(screen.Dx())/(2*zoom), float64(screen.Dy())/(2*zoom)

	bounds := interior.Bounds
	minX, minY := float64(bounds.Min.X)-pad, float64(bounds.Min.Y)-pad
	maxX, maxY := float64(bounds.Max.X)+pad, float64(bounds.Max.Y)+pad
	worldX, worldY := playerX, playerY
	if halfW*2 <= maxX-minX {
		worldX = math.Max(minX+halfW, math.Min(maxX-halfW, worldX))
	} else {
		worldX = float64(bounds.Min.X + bounds.Dx()/2)
	}
	if halfH*2 <= maxY-minY {
		worldY = math.Max(minY+halfH, math.Min(maxY-halfH, worldY))
	} else {
		worldY = float64(bounds.Min.Y + bounds.Dy()/2)
	}

	return interiorView{
		zoom:    zoom,
		centerX: float64(screen.Dx()) / 2,
		centerY: float64(screen.Dy()) / 2,
		worldX:  worldX,
		worldY:  worldY,
		visible: image.Rect(int(worldX-halfW), int(worldY-halfH), int(worldX+halfW), int(worldY+halfH)),
	}
}

// interiorTransform is the world-to-screen transform for an interior view.
func interiorTransform(view interiorView) ebiten.GeoM {
	var geo ebiten.GeoM
	geo.Translate(-view.worldX, -view.worldY)
	geo.Scale(view.zoom, view.zoom)
	geo.Translate(view.centerX, view.centerY)
	return geo
}

// drawInterior renders an interior space to the screen.
// This is called instead of the normal outdoor draw pipeline when the player is inside.
func (g *Game) drawInterior(screen *ebiten.Image, interior *drive.Interior) {
	walker := g.sim.Walker()

	sky := skyAt(g.hour)
	camera := newInteriorView(interior, walker.X, walker.Y, screen.Bounds(), g.interiorZoom)
	filter := worldFilter(camera.zoom)
	view := interiorTransform(camera)

	// Vector shapes are drawn at native resolution into a layer that is then
	// magnified with the same camera transform as the world sprites. Drawing them
	// directly at full screen resolution would leave a 400px room tiny in the
	// corner of a 1536px frame.
	// The layer spans the camera's visible world area so walls are never clipped
	// when the interior is larger than one native screen.
	layerW := max(drive.Width, camera.visible.Max.X)
	layerH := max(drive.Height, camera.visible.Max.Y)
	layer := ebiten.NewImage(layerW, layerH)
	g.drawInteriorGeometry(layer, interior, sky)
	opts := ebiten.DrawImageOptions{GeoM: view, Filter: filter}
	screen.DrawImage(layer, &opts)
	layer.Dispose()

	// Draw the player (walker)
	g.drawWalker(screen, view, filter)

	// Draw gun in hand if equipped
	g.drawGunInHand(screen, view, filter)

	// Draw particle effects (sparks, etc.)
	g.drawSparks(screen, view, camera.visible)
	g.drawBullets(screen, view, camera.visible)

	// Draw HUD
	g.drawInteriorHUD(screen, interior, walker, sky)
}

// drawInteriorGeometry draws the vector shapes of an interior at native resolution.
func (g *Game) drawInteriorGeometry(dst *ebiten.Image, interior *drive.Interior, sky skyState) {
	g.drawInteriorFloor(dst, interior, sky)
	g.drawInteriorWalls(dst, interior, sky)
	g.drawInteriorDoors(dst, interior, sky)
	g.drawInteriorLoot(dst, interior, sky)
	g.drawInteriorGuards(dst, interior, sky)
}

// drawInteriorFloor renders the floor of an interior space.
func (g *Game) drawInteriorFloor(screen *ebiten.Image, interior *drive.Interior, sky skyState) {
	// Fill the entire interior bounds with floor color
	w := interior.Bounds.Dx()
	h := interior.Bounds.Dy()

	// Floor is a solid color base
	tint := propTint(sky)

	floorColor := color.RGBA{
		R: uint8(float32(100) * tint[0]),
		G: uint8(float32(100) * tint[1]),
		B: uint8(float32(100) * tint[2]),
		A: 255,
	}

	vector.DrawFilledRect(screen, float32(interior.Bounds.Min.X), float32(interior.Bounds.Min.Y),
		float32(w), float32(h), floorColor, false)
}

// drawInteriorWalls renders the walls of an interior space, including room separators.
func (g *Game) drawInteriorWalls(screen *ebiten.Image, interior *drive.Interior, sky skyState) {
	const wallThickness = 2

	tint := propTint(sky)
	wallColor := g.interiorWallColor(tint)

	// Draw perimeter walls
	bounds := interior.Bounds
	perimeter := [][4]float32{
		// Top wall
		{float32(bounds.Min.X), float32(bounds.Min.Y), float32(bounds.Max.X), float32(bounds.Min.Y + wallThickness)},
		// Bottom wall
		{float32(bounds.Min.X), float32(bounds.Max.Y - wallThickness), float32(bounds.Max.X), float32(bounds.Max.Y)},
		// Left wall
		{float32(bounds.Min.X), float32(bounds.Min.Y), float32(bounds.Min.X + wallThickness), float32(bounds.Max.Y)},
		// Right wall
		{float32(bounds.Max.X - wallThickness), float32(bounds.Min.Y), float32(bounds.Max.X), float32(bounds.Max.Y)},
	}

	for _, wall := range perimeter {
		vector.DrawFilledRect(screen, wall[0], wall[1], wall[2]-wall[0], wall[3]-wall[1], wallColor, false)
	}

	// Draw room separators and internal walls
	for i := 0; i < len(interior.Rooms); i++ {
		room := &interior.Rooms[i]
		// Draw walls on each side of the room
		if room.Bounds.Min.X > bounds.Min.X {
			// Left wall separator (excluding door gaps)
			g.drawWallWithDoors(screen, float32(room.Bounds.Min.X), float32(room.Bounds.Min.Y),
				float32(wallThickness), float32(room.Bounds.Dy()), room, wallColor)
		}
		if room.Bounds.Max.X < bounds.Max.X {
			// Right wall separator
			g.drawWallWithDoors(screen, float32(room.Bounds.Max.X-wallThickness), float32(room.Bounds.Min.Y),
				float32(wallThickness), float32(room.Bounds.Dy()), room, wallColor)
		}
		if room.Bounds.Min.Y > bounds.Min.Y {
			// Top wall separator
			g.drawWallWithDoors(screen, float32(room.Bounds.Min.X), float32(room.Bounds.Min.Y),
				float32(room.Bounds.Dx()), float32(wallThickness), room, wallColor)
		}
		if room.Bounds.Max.Y < bounds.Max.Y {
			// Bottom wall separator
			g.drawWallWithDoors(screen, float32(room.Bounds.Min.X), float32(room.Bounds.Max.Y-wallThickness),
				float32(room.Bounds.Dx()), float32(wallThickness), room, wallColor)
		}
	}
}

// drawWallWithDoors renders a wall segment, drawing around door openings.
func (g *Game) drawWallWithDoors(screen *ebiten.Image, x, y, w, h float32, room *drive.Room, wallColor color.Color) {
	// For now, simplify: just draw the full wall. Door gaps would require clipping.
	// This is a placeholder; actual implementation would need to track door positions
	// and draw wall segments between them.
	vector.DrawFilledRect(screen, x, y, w, h, wallColor, false)
}

// drawInteriorDoors renders all doors (exits) in an interior.
func (g *Game) drawInteriorDoors(screen *ebiten.Image, interior *drive.Interior, sky skyState) {
	tint := propTint(sky)

	for i := 0; i < len(interior.Rooms); i++ {
		room := &interior.Rooms[i]
		for j := 0; j < len(room.Doors); j++ {
			door := room.Doors[j]

			// Draw door frame
			doorColor := color.RGBA{R: 139, G: 69, B: 19, A: 255} // Brown wood
			if door.State == drive.DoorOpen || door.State == drive.DoorBroken {
				doorColor = color.RGBA{R: 100, G: 50, B: 0, A: 150} // Darker/translucent if open
			}

			// Scale door color by sky tint
			r := uint8(float32(doorColor.R) * tint[0])
			g := uint8(float32(doorColor.G) * tint[1])
			b := uint8(float32(doorColor.B) * tint[2])
			doorColor = color.RGBA{R: r, G: g, B: b, A: doorColor.A}

			w := door.Bounds.Dx()
			h := door.Bounds.Dy()
			x := float32(door.Bounds.Min.X)
			y := float32(door.Bounds.Min.Y)

			vector.DrawFilledRect(screen, x, y, float32(w), float32(h), doorColor, false)
		}
	}
}

// drawInteriorLoot renders loot items in the interior.
func (g *Game) drawInteriorLoot(screen *ebiten.Image, interior *drive.Interior, sky skyState) {
	tint := propTint(sky)
	lootColor := color.RGBA{R: 255, G: 215, B: 0, A: 255} // Gold

	// Iterate through all rooms and their loot items
	for i := 0; i < len(interior.Rooms); i++ {
		room := &interior.Rooms[i]
		for j := 0; j < len(room.Loot); j++ {
			item := &room.Loot[j]

			// Scale loot color by sky tint
			r := uint8(float32(lootColor.R) * tint[0])
			grn := uint8(float32(lootColor.G) * tint[1])
			b := uint8(float32(lootColor.B) * tint[2])
			itemColor := color.RGBA{R: r, G: grn, B: b, A: lootColor.A}

			x, y := float32(item.Pos.X), float32(item.Pos.Y)
			const lootSize = 4

			vector.DrawFilledCircle(screen, x, y, lootSize, itemColor, false)
		}
	}
}

// drawInteriorGuards renders guards and their field-of-view cones in debug mode.
func (g *Game) drawInteriorGuards(screen *ebiten.Image, interior *drive.Interior, sky skyState) {
	tint := propTint(sky)
	guardColor := color.RGBA{R: 200, G: 50, B: 50, A: 200} // Red guards

	// Scale guard color by sky tint
	r := uint8(float32(guardColor.R) * tint[0])
	grn := uint8(float32(guardColor.G) * tint[1])
	b := uint8(float32(guardColor.B) * tint[2])
	guardColor = color.RGBA{R: r, G: grn, B: b, A: guardColor.A}

	for i := 0; i < len(interior.Guards); i++ {
		guard := interior.Guards[i]

		// Draw guard as a small circle
		vector.DrawFilledCircle(screen, float32(guard.X), float32(guard.Y), 3, guardColor, false)

		// Draw FOV cone in debug mode (if showFOV is set)
		if false { // TODO: add debug flag for FOV display
			g.drawGuardFOV(screen, guard, interior, tint)
		}
	}
}

// drawGuardFOV renders the field-of-view cone for a single guard.
func (g *Game) drawGuardFOV(screen *ebiten.Image, guard *drive.GuardState, interior *drive.Interior, tint [3]float32) {
	fovColor := color.RGBA{R: 255, G: 100, B: 100, A: 50} // Pale red FOV cone

	// Scale by tint
	r := uint8(float32(fovColor.R) * tint[0])
	grn := uint8(float32(fovColor.G) * tint[1])
	b := uint8(float32(fovColor.B) * tint[2])
	fovColor = color.RGBA{R: r, G: grn, B: b, A: fovColor.A}

	// Draw FOV range circle
	vector.StrokeCircle(screen, float32(guard.X), float32(guard.Y),
		float32(guard.FOV.Range), 1, fovColor, false)

	// TODO: Draw FOV angle wedge using Bezier curves or line segments
}

// drawInteriorHUD renders interior-specific HUD elements.
func (g *Game) drawInteriorHUD(screen *ebiten.Image, interior *drive.Interior, walker drive.Walker, sky skyState) {
	h := g.newHUD(screen, sky)
	x, y := h.margin, h.margin

	line := func(text string) {
		h.text(text, h.label, x, y, hudBright)
		y += h.label + h.pad
	}

	line(interiorKindName(interior.Kind))
	alarmText := "Alarm: Idle"
	if int(interior.Alarm) > 0 {
		alarmText = "Alarm: " + alarmStateName(interior.Alarm)
	}
	line(alarmText)
	line(fmt.Sprintf("Guards: %d", len(interior.Guards)))
	if room := interior.RoomAtPos(image.Pt(int(walker.X), int(walker.Y))); room != nil {
		line("Room: " + roomKindName(room.Kind))
	}
}

// interiorFloorColor returns the floor color tinted by the current sky.
func (g *Game) interiorFloorColor(sky skyState) color.Color {
	tint := propTint(sky)
	r := uint8(float32(100) * tint[0])
	gb := uint8(float32(100) * tint[1])
	b := uint8(float32(100) * tint[2])
	return color.RGBA{R: r, G: gb, B: b, A: 255}
}

// interiorWallColor returns the wall color tinted by the current sky.
func (g *Game) interiorWallColor(tint [3]float32) color.Color {
	r := uint8(float32(60) * tint[0])
	gb := uint8(float32(60) * tint[1])
	b := uint8(float32(60) * tint[2])
	return color.RGBA{R: r, G: gb, B: b, A: 255}
}

// interiorKindName returns a human-readable name for an interior kind.
func interiorKindName(kind drive.InteriorKind) string {
	switch kind {
	case drive.InteriorBank:
		return "Bank"
	case drive.InteriorStore:
		return "Store"
	case drive.InteriorBar:
		return "Bar"
	case drive.InteriorOffice:
		return "Office"
	default:
		return "Unknown"
	}
}

// alarmStateName returns a human-readable name for an alarm state.
func alarmStateName(state drive.AlarmState) string {
	switch state {
	case drive.AlarmQuiet:
		return "Quiet"
	case drive.AlarmSearching:
		return "Searching"
	case drive.AlarmFullAlert:
		return "Full Alert"
	default:
		return "Unknown"
	}
}

// roomKindName returns a human-readable name for a room kind.
func roomKindName(kind drive.RoomKind) string {
	switch kind {
	case drive.RoomCorridor:
		return "Corridor"
	case drive.RoomVault:
		return "Vault"
	case drive.RoomSecurityOffice:
		return "Security"
	case drive.RoomMainHall:
		return "Main Hall"
	case drive.RoomBackRoom:
		return "Back Room"
	case drive.RoomEntrance:
		return "Entrance"
	default:
		return "Room"
	}
}

// drawInteriorMinimap renders the interior layout on a minimap format.
// It draws the interior bounds, rooms, doors, guards, and loot.
// The scale parameter controls how many world pixels map to one minimap pixel.
func drawInteriorMinimap(dst *ebiten.Image, interior *drive.Interior, playerX, playerY float64, scale float64) {
	if interior == nil {
		return
	}

	// Draw rooms
	for _, room := range interior.Rooms {
		roomRect := room.Bounds
		if !roomRect.Empty() {
			// Convert world coordinates to minimap coordinates
			x0 := float32(float64(roomRect.Min.X) / scale)
			y0 := float32(float64(roomRect.Min.Y) / scale)
			x1 := float32(float64(roomRect.Max.X) / scale)
			y1 := float32(float64(roomRect.Max.Y) / scale)
			w := x1 - x0
			h := y1 - y0

			// Draw room fill (semi-transparent based on alarm state)
			roomColor := color.RGBA{R: 80, G: 80, B: 100, A: 200} // Blue-ish room
			if interior.Alarm == drive.AlarmSearching {
				roomColor = color.RGBA{R: 150, G: 100, B: 80, A: 200} // Orange-ish when searching
			} else if interior.Alarm == drive.AlarmFullAlert {
				roomColor = color.RGBA{R: 200, G: 80, B: 80, A: 200} // Red when full alert
			}
			vector.FillRect(dst, x0, y0, w, h, roomColor, false)

			// Draw room outline
			vector.StrokeRect(dst, x0, y0, w, h, 1, color.RGBA{R: 150, G: 150, B: 150, A: 255}, false)

			// Draw loot in this room
			for i := range room.Loot {
				loot := &room.Loot[i]
				lx := float32(float64(loot.Pos.X) / scale)
				ly := float32(float64(loot.Pos.Y) / scale)
				// Draw loot as small dots
				vector.FillCircle(dst, lx, ly, 2, color.RGBA{R: 255, G: 215, B: 0, A: 255}, true)
			}
		}
	}

	// Draw doors
	for _, room := range interior.Rooms {
		for _, door := range room.Doors {
			doorX := float32(float64(door.Bounds.Min.X) / scale)
			doorY := float32(float64(door.Bounds.Min.Y) / scale)
			doorW := float32(float64(door.Bounds.Dx()) / scale)
			doorH := float32(float64(door.Bounds.Dy()) / scale)

			// Draw door as a line
			doorColor := color.RGBA{R: 100, G: 150, B: 200, A: 255} // Blue door
			if door.State == drive.DoorLocked {
				doorColor = color.RGBA{R: 255, G: 100, B: 100, A: 255} // Red if locked
			}

			if doorW > doorH {
				// Horizontal door
				vector.StrokeLine(dst, doorX, doorY+doorH/2, doorX+doorW, doorY+doorH/2, 1.5, doorColor, false)
			} else {
				// Vertical door
				vector.StrokeLine(dst, doorX+doorW/2, doorY, doorX+doorW/2, doorY+doorH, 1.5, doorColor, false)
			}
		}
	}

	// Draw guards
	for _, guard := range interior.Guards {
		gx := float32(float64(guard.X) / scale)
		gy := float32(float64(guard.Y) / scale)

		// Draw guard as a circle with color based on state
		guardColor := color.RGBA{R: 100, G: 180, B: 100, A: 255} // Green for idle/patrolling
		if guard.State == drive.GuardAlerted {
			guardColor = color.RGBA{R: 255, G: 150, B: 50, A: 255} // Orange for alerted
		} else if guard.State == drive.GuardEngaging {
			guardColor = color.RGBA{R: 255, G: 50, B: 50, A: 255} // Red for engaging
		}
		vector.FillCircle(dst, gx, gy, 3, guardColor, true)

		// Draw guard FOV cone (if visible)
		if guard.FOV.Range > 0 {
			// Draw a small arc representing FOV
			// For MVP, just draw a small line in the facing direction
			fovLength := float32(guard.FOV.Range / scale)
			fovAngle := float32(guard.Angle)
			endX := gx + fovLength*float32(math.Cos(float64(fovAngle)))
			endY := gy + fovLength*float32(math.Sin(float64(fovAngle)))
			vector.StrokeLine(dst, gx, gy, endX, endY, 1, guardColor, false)
		}
	}

	// Draw player
	px := float32(float64(playerX) / scale)
	py := float32(float64(playerY) / scale)
	vector.FillCircle(dst, px, py, 4, color.RGBA{R: 50, G: 200, B: 255, A: 255}, true)
}
