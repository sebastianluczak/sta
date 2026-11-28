package drive

import (
	"image"
	"testing"
)

func TestInteriorCreation(t *testing.T) {
	bounds := image.Rect(0, 0, 400, 300)
	interior := NewInterior(InteriorBank, bounds)

	if interior.Kind != InteriorBank {
		t.Errorf("Kind = %v, want InteriorBank", interior.Kind)
	}
	if interior.Bounds != bounds {
		t.Errorf("Bounds = %v, want %v", interior.Bounds, bounds)
	}
	if interior.Alarm != AlarmQuiet {
		t.Errorf("Alarm = %v, want AlarmQuiet", interior.Alarm)
	}
	if len(interior.Rooms) != 0 {
		t.Errorf("Rooms = %d, want 0", len(interior.Rooms))
	}
}

func TestRoomCreation(t *testing.T) {
	bounds := image.Rect(0, 0, 100, 100)
	room := NewRoom(bounds, RoomMainHall)

	if room.Bounds != bounds {
		t.Errorf("Bounds = %v, want %v", room.Bounds, bounds)
	}
	if room.Kind != RoomMainHall {
		t.Errorf("Kind = %v, want RoomMainHall", room.Kind)
	}
	if len(room.Doors) != 0 {
		t.Errorf("Doors = %d, want 0", len(room.Doors))
	}
}

func TestRoomAddDoor(t *testing.T) {
	room := NewRoom(image.Rect(0, 0, 100, 100), RoomMainHall)
	door := NewDoor(image.Rect(10, 0, 40, 32))

	room.AddDoor(door)

	if len(room.Doors) != 1 {
		t.Errorf("Doors = %d, want 1", len(room.Doors))
	}
	if room.Doors[0] != door {
		t.Error("Door not properly added to room")
	}
}

func TestRoomAddFixture(t *testing.T) {
	room := NewRoom(image.Rect(0, 0, 100, 100), RoomMainHall)
	fixture := Fixture{
		Bounds:      image.Rect(20, 20, 50, 50),
		BlocksSight: true,
	}

	room.AddFixture(fixture)

	if len(room.Fixtures) != 1 {
		t.Errorf("Fixtures = %d, want 1", len(room.Fixtures))
	}
	if room.Fixtures[0] != fixture {
		t.Error("Fixture not properly added to room")
	}
}

func TestRoomAddLoot(t *testing.T) {
	room := NewRoom(image.Rect(0, 0, 100, 100), RoomVault)
	loot := LootItem{
		Pos:      image.Pt(50, 50),
		Kind:     "cash",
		Value:    1000,
		Weight:   30,
		Quantity: 1,
	}

	room.AddLoot(loot)

	if len(room.Loot) != 1 {
		t.Errorf("Loot = %d, want 1", len(room.Loot))
	}
	if room.Loot[0] != loot {
		t.Error("Loot not properly added to room")
	}
}

func TestRoomBlocksAt(t *testing.T) {
	room := NewRoom(image.Rect(0, 0, 100, 100), RoomMainHall)
	fixture := Fixture{
		Bounds: image.Rect(20, 20, 50, 50),
	}
	room.AddFixture(fixture)

	tests := []struct {
		name string
		pos  image.Point
		want bool
	}{
		{
			name: "Position inside fixture",
			pos:  image.Pt(30, 30),
			want: true,
		},
		{
			name: "Position outside fixture",
			pos:  image.Pt(10, 10),
			want: false,
		},
		{
			name: "Position at fixture edge",
			pos:  image.Pt(20, 20),
			want: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := room.BlocksAt(tt.pos)
			if got != tt.want {
				t.Errorf("BlocksAt(%v) = %v, want %v", tt.pos, got, tt.want)
			}
		})
	}
}

func TestRoomFixtureBetween(t *testing.T) {
	room := NewRoom(image.Rect(0, 0, 100, 100), RoomMainHall)
	fixture := Fixture{
		Bounds:      image.Rect(40, 40, 60, 60),
		BlocksSight: true,
	}
	room.AddFixture(fixture)

	tests := []struct {
		name  string
		start image.Point
		end   image.Point
		want  bool
	}{
		{
			name:  "Line passes through fixture",
			start: image.Pt(0, 50),
			end:   image.Pt(100, 50),
			want:  true,
		},
		{
			name:  "Line misses fixture",
			start: image.Pt(0, 20),
			end:   image.Pt(100, 20),
			want:  false,
		},
		{
			name:  "Line ends in fixture",
			start: image.Pt(0, 0),
			end:   image.Pt(50, 50),
			want:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := room.FixtureBetween(tt.start, tt.end)
			if got != tt.want {
				t.Errorf("FixtureBetween(%v, %v) = %v, want %v", tt.start, tt.end, got, tt.want)
			}
		})
	}
}

func TestInteriorRoomAtPos(t *testing.T) {
	interior := NewInterior(InteriorBank, image.Rect(0, 0, 400, 300))
	room1 := NewRoom(image.Rect(0, 0, 200, 150), RoomMainHall)
	room2 := NewRoom(image.Rect(200, 0, 400, 150), RoomVault)

	interior.AddRoom(room1)
	interior.AddRoom(room2)

	tests := []struct {
		name string
		pos  image.Point
		want int // Index into rooms, -1 for nil
	}{
		{
			name: "Position in first room",
			pos:  image.Pt(100, 75),
			want: 0,
		},
		{
			name: "Position in second room",
			pos:  image.Pt(300, 75),
			want: 1,
		},
		{
			name: "Position outside all rooms",
			pos:  image.Pt(200, 200),
			want: -1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := interior.RoomAtPos(tt.pos)
			if tt.want == -1 {
				if got != nil {
					t.Errorf("RoomAtPos(%v) = %v, want nil", tt.pos, got)
				}
			} else {
				if got == nil {
					t.Errorf("RoomAtPos(%v) = nil, want room", tt.pos)
				} else if got.Kind != interior.Rooms[tt.want].Kind {
					t.Errorf("RoomAtPos(%v) returned wrong room", tt.pos)
				}
			}
		})
	}
}

func TestGuardCreation(t *testing.T) {
	guard := NewGuard(100, 150)

	if guard.X != 100 || guard.Y != 150 {
		t.Errorf("Position = (%v, %v), want (100, 150)", guard.X, guard.Y)
	}
	if guard.State != GuardIdle {
		t.Errorf("State = %v, want GuardIdle", guard.State)
	}
	if guard.Health != 100 {
		t.Errorf("Health = %v, want 100", guard.Health)
	}
	if !guard.Armed {
		t.Error("Guard should be armed")
	}
}

func TestGuardUpdateFOVPos(t *testing.T) {
	guard := NewGuard(0, 0)
	guard.X = 100
	guard.Y = 150

	guard.UpdateFOVPos()

	if guard.FOV.Pos.X != 100 || guard.FOV.Pos.Y != 150 {
		t.Errorf("FOV.Pos = %v, want (100, 150)", guard.FOV.Pos)
	}
}

func TestGuardSetPatrolRoute(t *testing.T) {
	guard := NewGuard(0, 0)
	route := []image.Point{
		image.Pt(50, 50),
		image.Pt(100, 100),
		image.Pt(150, 50),
	}

	guard.SetPatrolRoute(route)

	if guard.State != GuardPatrolling {
		t.Errorf("State = %v, want GuardPatrolling", guard.State)
	}
	if len(guard.Route) != 3 {
		t.Errorf("Route length = %d, want 3", len(guard.Route))
	}
	if guard.RouteIdx != 0 {
		t.Errorf("RouteIdx = %d, want 0", guard.RouteIdx)
	}
}

func TestMakeBank(t *testing.T) {
	bounds := image.Rect(0, 0, 400, 300)
	bank := MakeBank(bounds)

	if bank.Kind != InteriorBank {
		t.Errorf("Kind = %v, want InteriorBank", bank.Kind)
	}
	if len(bank.Rooms) == 0 {
		t.Error("Bank should have rooms")
	}
	
	// Check vault has loot
	var vaultFound bool
	for _, room := range bank.Rooms {
		if room.Kind == RoomVault && len(room.Loot) > 0 {
			vaultFound = true
			break
		}
	}
	if !vaultFound {
		t.Error("Bank vault should have loot")
	}
}

func TestMakeStore(t *testing.T) {
	bounds := image.Rect(0, 0, 200, 150)
	store := MakeStore(bounds)

	if store.Kind != InteriorStore {
		t.Errorf("Kind = %v, want InteriorStore", store.Kind)
	}
	if len(store.Rooms) == 0 {
		t.Error("Store should have rooms")
	}
	if len(store.Rooms[0].Loot) == 0 {
		t.Error("Store should have loot")
	}
}

func TestInteriorAddGuard(t *testing.T) {
	interior := NewInterior(InteriorBank, image.Rect(0, 0, 400, 300))
	guard := NewGuard(100, 100)

	interior.AddGuard(guard)

	if len(interior.Guards) != 1 {
		t.Errorf("Guards = %d, want 1", len(interior.Guards))
	}
	if interior.Guards[0] != guard {
		t.Error("Guard not properly added to interior")
	}
}
