package drive

import "image"

// InteriorKind defines the type of interior location.
type InteriorKind int

const (
	InteriorUnknown InteriorKind = iota
	InteriorBank
	InteriorStore
	InteriorBar
	InteriorOffice
)

// RoomKind defines what type of room this is within an interior.
type RoomKind int

const (
	RoomCorridor RoomKind = iota
	RoomVault
	RoomSecurityOffice
	RoomMainHall
	RoomBackRoom
	RoomEntrance
)

// Room represents a single room within an interior space.
type Room struct {
	Bounds   image.Rectangle
	Kind     RoomKind
	Doors    []*Door
	Fixtures []Fixture // Desks, counters, etc.
	Loot     []LootItem
}

// LootItem represents something of value in a room.
type LootItem struct {
	Pos      image.Point
	Kind     string // "cash", "gold", "jewelry", etc.
	Value    int    // Money equivalent
	Weight   int    // How much loot affects player movement speed
	Quantity int    // Stack count
}

// Fixture is a physical object in the room (desk, counter, etc.) that can block movement/sight.
type Fixture struct {
	Bounds      image.Rectangle
	BlocksSight bool
	Climbable   bool // Can player climb on it to reach higher areas?
}

// Interior represents a complete interior location (bank, store, etc.).
type Interior struct {
	Bounds     image.Rectangle
	Kind       InteriorKind
	Rooms      []Room
	Entrance   image.Rectangle // Where the player enters/exits
	Guards     []*GuardState
	Alarm      AlarmState
	LitByLamps bool // If true, well-lit; easier to be spotted
}

// AlarmState tracks the interior's alert status.
type AlarmState int

const (
	AlarmQuiet AlarmState = iota
	AlarmSearching
	AlarmFullAlert
)

// GuardState represents a guard within the interior.
type GuardState struct {
	X, Y     float64 // Position in interior coordinates
	Angle    float64 // Facing direction
	State    GuardAIState
	FOV      FOVCone
	Speed    float64
	Health   int
	Armed    bool
	Route    []image.Point // Patrol waypoints
	RouteIdx int
}

// GuardAIState describes what the guard is currently doing.
type GuardAIState int

const (
	GuardIdle GuardAIState = iota
	GuardPatrolling
	GuardInvestigating
	GuardAlerted
	GuardEngaging
	GuardCalling
)

// NewInterior creates a new interior location.
func NewInterior(kind InteriorKind, bounds image.Rectangle) *Interior {
	return &Interior{
		Bounds: bounds,
		Kind:   kind,
		Rooms:  []Room{},
		Guards: []*GuardState{},
		Alarm:  AlarmQuiet,
	}
}

// AddRoom adds a room to the interior.
func (i *Interior) AddRoom(room Room) {
	i.Rooms = append(i.Rooms, room)
}

// AddGuard adds a guard to the interior.
func (i *Interior) AddGuard(guard *GuardState) {
	i.Guards = append(i.Guards, guard)
}

// RoomAtPos returns the room at a given position, or nil if outside any room.
func (i *Interior) RoomAtPos(pos image.Point) *Room {
	for idx := range i.Rooms {
		if pos.In(i.Rooms[idx].Bounds) {
			return &i.Rooms[idx]
		}
	}
	return nil
}

// IsExitDoor checks if a door leads outside (exits the interior).
func (i *Interior) IsExitDoor(d *Door) bool {
	// A door is an exit if it's near the entrance bounds
	return d.Bounds.Overlaps(i.Entrance)
}

// NewGuard creates a new guard with a basic FOV cone.
func NewGuard(x, y float64) *GuardState {
	const guardFOVRange = 150.0
	const guardFOVAngle = 1.2 // ~120 degrees total FOV

	return &GuardState{
		X:      x,
		Y:      y,
		Angle:  0,
		State:  GuardIdle,
		Speed:  60, // pixels/second
		Health: 100,
		Armed:  true,
		Route:  []image.Point{},
		FOV: FOVCone{
			Pos:        image.Pt(int(x), int(y)),
			AngleStart: -guardFOVAngle / 2,
			AngleEnd:   guardFOVAngle / 2,
			Range:      guardFOVRange,
			Peripheral: 0.3,
		},
	}
}

// SetPatrolRoute sets the guard's patrol waypoints.
func (g *GuardState) SetPatrolRoute(waypoints []image.Point) {
	g.Route = waypoints
	g.RouteIdx = 0
	g.State = GuardPatrolling
}

// UpdateFOVPos updates the guard's FOV position based on their current coordinates.
func (g *GuardState) UpdateFOVPos() {
	g.FOV.Pos = image.Pt(int(g.X), int(g.Y))
}

// NewRoom creates a new room with the given bounds and kind.
func NewRoom(bounds image.Rectangle, kind RoomKind) Room {
	return Room{
		Bounds:   bounds,
		Kind:     kind,
		Doors:    []*Door{},
		Fixtures: []Fixture{},
		Loot:     []LootItem{},
	}
}

// AddDoor adds a door to the room.
func (r *Room) AddDoor(door *Door) {
	r.Doors = append(r.Doors, door)
}

// AddFixture adds a fixture to the room.
func (r *Room) AddFixture(fixture Fixture) {
	r.Fixtures = append(r.Fixtures, fixture)
}

// AddLoot adds a loot item to the room.
func (r *Room) AddLoot(loot LootItem) {
	r.Loot = append(r.Loot, loot)
}

// BlocksAt checks if any fixture blocks a position.
func (r *Room) BlocksAt(pos image.Point) bool {
	for _, fix := range r.Fixtures {
		if pos.In(fix.Bounds) {
			return true
		}
	}
	return false
}

// FixtureBetween checks if any fixture blocks the line of sight between two points.
func (r *Room) FixtureBetween(start, end image.Point) bool {
	for _, fix := range r.Fixtures {
		if !fix.BlocksSight {
			continue
		}
		if lineSegmentIntersectsRect(start, end, fix.Bounds) {
			return true
		}
	}
	return false
}

// MakeBank creates a bank interior with vault and security.
func MakeBank(bounds image.Rectangle) *Interior {
	interior := NewInterior(InteriorBank, bounds)

	// Entrance room
	entrance := NewRoom(bounds.Inset(10), RoomEntrance)
	entrance.AddDoor(NewDoor(image.Rect(bounds.Min.X+10, bounds.Min.Y, bounds.Min.X+40, bounds.Min.Y+32)))
	interior.AddRoom(entrance)

	// Main hall with security cameras and counters
	mainHall := NewRoom(image.Rect(bounds.Min.X, bounds.Min.Y+50, bounds.Max.X, bounds.Min.Y+150), RoomMainHall)
	mainHall.AddDoor(NewDoor(image.Rect(bounds.Max.X-40, bounds.Min.Y+100, bounds.Max.X, bounds.Min.Y+120)))
	interior.AddRoom(mainHall)

	// Security office
	secOffice := NewRoom(image.Rect(bounds.Min.X+20, bounds.Min.Y+160, bounds.Min.X+120, bounds.Max.Y-20), RoomSecurityOffice)
	interior.AddRoom(secOffice)

	// Vault
	vault := NewRoom(image.Rect(bounds.Min.X+140, bounds.Min.Y+100, bounds.Min.X+280, bounds.Max.Y-20), RoomVault)
	vault.AddLoot(LootItem{
		Pos:      image.Pt(bounds.Min.X+200, bounds.Min.Y+150),
		Kind:     "cash",
		Value:    5000,
		Weight:   50,
		Quantity: 1,
	})
	interior.AddRoom(vault)

	// Entrance area
	interior.Entrance = image.Rect(bounds.Min.X+10, bounds.Min.Y, bounds.Min.X+40, bounds.Min.Y+32)

	return interior
}

// MakeStore creates a generic store interior.
func MakeStore(bounds image.Rectangle) *Interior {
	interior := NewInterior(InteriorStore, bounds)

	// Main sales floor
	mainHall := NewRoom(bounds, RoomMainHall)
	mainHall.AddDoor(NewDoor(image.Rect(bounds.Min.X, bounds.Min.Y+20, bounds.Min.X+40, bounds.Min.Y+60)))
	mainHall.AddLoot(LootItem{
		Pos:      image.Pt((bounds.Min.X+bounds.Max.X)/2, (bounds.Min.Y+bounds.Max.Y)/2),
		Kind:     "cash",
		Value:    500,
		Weight:   20,
		Quantity: 1,
	})
	interior.AddRoom(mainHall)

	interior.Entrance = image.Rect(bounds.Min.X, bounds.Min.Y+20, bounds.Min.X+40, bounds.Min.Y+60)

	return interior
}
