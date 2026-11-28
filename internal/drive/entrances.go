package drive

import (
	"image"
	"math"
)

const (
	// entranceReach is how close the player must stand to a door to use it.
	entranceReach = 22.0
	// entranceStandOff is how far in front of the building the player stands at the door.
	entranceStandOff = 6.0
)

// Entrance is a door in the outside world that leads into a building. Its interior is built the first time the
// player walks in, so entering the same building twice shows the same rooms and the same guards.
type Entrance struct {
	Building image.Rectangle // The outside footprint whose interior this door opens into.
	Door     image.Rectangle // The painted door, on the building's wall.
	Stand    image.Point     // Where the player stands outside, facing the door.
	Kind     InteriorKind
	index    int

	interior *Interior // Built on first entry; nil until then.
}

// BuildingRect returns the world rectangle the camera should fit when inside.
func (e *Entrance) BuildingRect() image.Rectangle { return e.Building }

// newEntrances puts a door on the south wall of every building the player can walk up to. Downtown and warehouse
// lots have enough pavement below the footprint for the player to stand at the door; the gun shop's own door is
// already a shop, so it is left out.
func newEntrances(city City) []Entrance {
	var entrances []Entrance
	for i, block := range city.Blocks {
		if block.Kind == BlockWater || block.Kind == BlockPark || block.Kind == BlockGunShop {
			continue
		}
		for j, building := range block.Buildings {
			kind := InteriorStore
			if block.Kind == BlockGunShop || block.Kind == BlockRepair || (i+j)%9 == 0 {
				kind = InteriorBank
			}
			// Align the street door with the room the inside layout puts on the south wall.
			proto := interiorLayout(kind, building)
			entryX := selectEntryX(proto, building)
			entrances = append(entrances, Entrance{
				Building: building,
				Door:     image.Rect(entryX-8, building.Max.Y-3, entryX+8, building.Max.Y),
				Stand:    image.Pt(entryX, building.Max.Y+entranceStandOff),
				Kind:     kind,
				index:    len(entrances),
			})
		}
	}
	return entrances
}

// interiorFor builds (once) the inside of this building. Interiors live in the building's own world coordinates so
// the camera can frame the exact footprint the player walked into. The room layout is shifted from the origin to
// that footprint; the entrance sits just inside the south wall, next to the player's outside standing point.
func (e *Entrance) interiorFor() *Interior {
	if e.interior != nil {
		return e.interior
	}
	bounds := e.Building
	layout := interiorLayout(e.Kind, bounds)
	// Put the entrance inside the room that actually touches the south wall. The detailed layouts split that
	// wall between several rooms, so using the building's midpoint can land in a doorway or between rooms.
	entryX := selectEntryX(layout, bounds)
	layout.Entrance = image.Rect(entryX-10, bounds.Max.Y-12, entryX+10, bounds.Max.Y-2)
	e.interior = layout
	return layout
}

// selectEntryX returns an x coordinate inside a room that touches the building's south wall.
func selectEntryX(interior *Interior, bounds image.Rectangle) int {
	for _, room := range interior.Rooms {
		if room.Bounds.Max.Y >= bounds.Max.Y-1 && room.Bounds.Dx() >= 12 {
			x := room.Bounds.Min.X + room.Bounds.Dx()/2
			if x < bounds.Max.X-10 && x > bounds.Min.X+10 {
				return clampInt(x, bounds.Min.X+12, bounds.Max.X-12)
			}
		}
	}
	return (bounds.Min.X + bounds.Max.X) / 2
}

func clampInt(v, lo, hi int) int {
	return min(hi, max(lo, v))
}

func shiftRect(r image.Rectangle, by image.Point) image.Rectangle {
	return r.Add(by)
}

// interiorLayout builds the room layout for a building at its world coordinates.
func interiorLayout(kind InteriorKind, bounds image.Rectangle) *Interior {
	layout := DetailedStore(image.Rect(0, 0, bounds.Dx(), bounds.Dy()))
	if kind == InteriorBank {
		layout = DetailedBank(image.Rect(0, 0, bounds.Dx(), bounds.Dy()))
	}
	layout.Bounds = bounds
	for i := range layout.Rooms {
		room := &layout.Rooms[i]
		room.Bounds = shiftRect(room.Bounds, bounds.Min)
		for _, door := range room.Doors {
			door.Bounds = shiftRect(door.Bounds, bounds.Min)
		}
		for k := range room.Fixtures {
			room.Fixtures[k].Bounds = shiftRect(room.Fixtures[k].Bounds, bounds.Min)
		}
		for k := range room.Loot {
			room.Loot[k].Pos = room.Loot[k].Pos.Add(bounds.Min)
		}
	}
	for _, guard := range layout.Guards {
		guard.X += float64(bounds.Min.X)
		guard.Y += float64(bounds.Min.Y)
		guard.FOV.Pos = image.Pt(int(guard.X), int(guard.Y))
	}
	return layout
}

// nearEntrance returns the closest door the player can reach from (x, y), or nil.
func (c City) nearEntrance(x, y float64) *Entrance {
	var best *Entrance
	bestDist := entranceReach * entranceReach
	for i := range c.Entrances {
		e := &c.Entrances[i]
		dx, dy := x-float64(e.Stand.X), y-float64(e.Stand.Y)
		if d := dx*dx + dy*dy; d <= bestDist {
			best, bestDist = e, d
		}
	}
	return best
}

// InteriorNearby reports the entrance the player is standing at, if any. Only safe, on-foot players can use a door.
func (s *Simulation) InteriorNearby() (*Entrance, bool) {
	if s.onFoot && !s.inInterior && !s.wasted && !s.busted {
		if e := s.city.nearEntrance(s.walker.X, s.walker.Y); e != nil {
			return e, true
		}
	}
	return nil, false
}

// EnterInteriorAt walks through an entrance. The player is positioned just inside the door, on foot, and the
// building's interior is created if it has not been visited yet.
func (s *Simulation) EnterInteriorAt(e *Entrance) bool {
	if e == nil {
		return false
	}
	if _, ok := s.InteriorNearby(); !ok {
		return false
	}
	interior := e.interiorFor()
	s.activeEntrance = e
	s.worldExit = image.Pt(int(s.walker.X), int(s.walker.Y))
	s.EnterInterior(interior)
	// EnterInterior uses the layout's own entrance; stand at the world-side doorway instead.
	s.walker.X = float64(interior.Entrance.Min.X + interior.Entrance.Dx()/2)
	s.walker.Y = float64(interior.Entrance.Min.Y + interior.Entrance.Dy()/2 - 1)
	InitializeGuardPatrols(interior, s.rng)
	return true
}

// ExitInteriorToWorld leaves the building and puts the player back where they were standing outside.
func (s *Simulation) ExitInteriorToWorld() bool {
	if !s.inInterior || s.currentInterior == nil {
		return false
	}
	exit := s.worldExit
	if s.activeEntrance != nil {
		exit = s.activeEntrance.Stand
	}
	s.ExitInterior()
	s.walker.X, s.walker.Y = float64(exit.X), float64(exit.Y)
	s.activeEntrance = nil
	return true
}

// InteriorBounds returns the rectangle the camera should frame while inside, or the empty rectangle outside.
func (s *Simulation) InteriorBounds() image.Rectangle {
	if !s.inInterior || s.currentInterior == nil {
		return image.Rectangle{}
	}
	return s.currentInterior.Bounds
}

// entranceDistance is how far (x, y) is from a door's standing point, for tests and prompts.
func entranceDistance(e *Entrance, x, y float64) float64 {
	return math.Hypot(x-float64(e.Stand.X), y-float64(e.Stand.Y))
}
