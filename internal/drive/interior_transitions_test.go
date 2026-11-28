package drive

import (
	"image"
	"testing"
)

func TestInteriorTransitionCreation(t *testing.T) {
	interior := MakeStore(image.Rect(0, 0, 200, 150))
	door := NewDoor(image.Rect(90, 90, 110, 110))
	targetRoom := &interior.Rooms[0]

	trans := NewInteriorTransition(door, interior, targetRoom, 50, 50, 100, 75)

	if trans.Door != door {
		t.Error("Door not set correctly")
	}
	if trans.Interior != interior {
		t.Error("Interior not set correctly")
	}
	if trans.WorldX != 50 || trans.WorldY != 50 {
		t.Error("World position not set correctly")
	}
	if trans.InteriorX != 100 || trans.InteriorY != 75 {
		t.Error("Interior position not set correctly")
	}
	if !trans.IsAccessible {
		t.Error("Transition should be accessible by default")
	}
}

func TestIsPlayerNearEntry(t *testing.T) {
	tests := []struct {
		name     string
		transX   float64
		transY   float64
		playerX  float64
		playerY  float64
		expected bool
	}{
		{
			name:     "player very close",
			transX:   100,
			transY:   100,
			playerX:  105,
			playerY:  100,
			expected: true,
		},
		{
			name:     "player at radius edge",
			transX:   100,
			transY:   100,
			playerX:  120,
			playerY:  100,
			expected: true,
		},
		{
			name:     "player just outside radius",
			transX:   100,
			transY:   100,
			playerX:  121,
			playerY:  100,
			expected: false,
		},
		{
			name:     "player far away",
			transX:   100,
			transY:   100,
			playerX:  200,
			playerY:  200,
			expected: false,
		},
		{
			name:     "player diagonal at radius",
			transX:   100,
			transY:   100,
			playerX:  114.14,
			playerY:  114.14,
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			interior := MakeStore(image.Rect(0, 0, 200, 150))
			door := NewDoor(image.Rect(int(tt.transX)-10, int(tt.transY)-10, int(tt.transX)+10, int(tt.transY)+10))
			trans := NewInteriorTransition(door, interior, &interior.Rooms[0], tt.transX, tt.transY, 100, 75)

			got := trans.IsPlayerNearEntry(tt.playerX, tt.playerY)
			if got != tt.expected {
				t.Errorf("IsPlayerNearEntry = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestCanEnterWithDoorOpen(t *testing.T) {
	interior := MakeStore(image.Rect(0, 0, 200, 150))
	door := NewDoor(image.Rect(40, 40, 60, 60))
	door.State = DoorOpen
	trans := NewInteriorTransition(door, interior, &interior.Rooms[0], 50, 50, 100, 75)

	can := trans.CanEnter(55, 50)
	if !can {
		t.Error("Should be able to enter through open door")
	}
}

func TestCannotEnterWithDoorClosed(t *testing.T) {
	interior := MakeStore(image.Rect(0, 0, 200, 150))
	door := NewDoor(image.Rect(40, 40, 60, 60))
	door.State = DoorClosed
	trans := NewInteriorTransition(door, interior, &interior.Rooms[0], 50, 50, 100, 75)

	can := trans.CanEnter(55, 50)
	if can {
		t.Error("Should not be able to enter through closed door")
	}
}

func TestCannotEnterWithDoorLocked(t *testing.T) {
	interior := MakeStore(image.Rect(0, 0, 200, 150))
	door := NewDoor(image.Rect(40, 40, 60, 60))
	door.State = DoorLocked
	trans := NewInteriorTransition(door, interior, &interior.Rooms[0], 50, 50, 100, 75)

	can := trans.CanEnter(55, 50)
	if can {
		t.Error("Should not be able to enter through locked door")
	}
}

func TestCanEnterThroughBrokenDoor(t *testing.T) {
	interior := MakeStore(image.Rect(0, 0, 200, 150))
	door := NewDoor(image.Rect(40, 40, 60, 60))
	door.State = DoorBroken
	trans := NewInteriorTransition(door, interior, &interior.Rooms[0], 50, 50, 100, 75)

	can := trans.CanEnter(55, 50)
	if !can {
		t.Error("Should be able to enter through broken door")
	}
}

func TestCannotEnterTooFar(t *testing.T) {
	interior := MakeStore(image.Rect(0, 0, 200, 150))
	door := NewDoor(image.Rect(40, 40, 60, 60))
	door.State = DoorOpen
	trans := NewInteriorTransition(door, interior, &interior.Rooms[0], 50, 50, 100, 75)

	can := trans.CanEnter(200, 200) // Far away
	if can {
		t.Error("Should not be able to enter from far away")
	}
}

func TestCannotEnterWhenNotAccessible(t *testing.T) {
	interior := MakeStore(image.Rect(0, 0, 200, 150))
	door := NewDoor(image.Rect(40, 40, 60, 60))
	door.State = DoorOpen
	trans := NewInteriorTransition(door, interior, &interior.Rooms[0], 50, 50, 100, 75)
	trans.IsAccessible = false

	can := trans.CanEnter(55, 50)
	if can {
		t.Error("Should not be able to enter when transition not accessible")
	}
}

func TestEnterInteriorViaTransitionSucceeds(t *testing.T) {
	sim := New()
	interior := MakeStore(image.Rect(0, 0, 200, 150))
	door := NewDoor(image.Rect(90, 90, 110, 110))
	door.State = DoorOpen
	trans := NewInteriorTransition(door, interior, &interior.Rooms[0], 100, 100, 50, 75)

	sim.walker.X = 105
	sim.walker.Y = 100
	sim.onFoot = true

	err := sim.EnterInteriorViaTransition(trans)
	if err != nil {
		t.Errorf("EnterInteriorViaTransition failed: %v", err)
	}
	if !sim.inInterior {
		t.Error("Should be in interior after entering")
	}
	if sim.currentInterior != interior {
		t.Error("Current interior not set correctly")
	}
	if sim.walker.X != 50 || sim.walker.Y != 75 {
		t.Error("Player interior position not set correctly")
	}
}

func TestEnterInteriorViaTransitionRequiresDoorOpen(t *testing.T) {
	sim := New()
	interior := MakeStore(image.Rect(0, 0, 200, 150))
	door := NewDoor(image.Rect(90, 90, 110, 110))
	door.State = DoorClosed // Door is closed
	trans := NewInteriorTransition(door, interior, &interior.Rooms[0], 100, 100, 50, 75)

	sim.walker.X = 105
	sim.walker.Y = 100
	sim.onFoot = true

	sim.EnterInteriorViaTransition(trans)
	if sim.inInterior {
		t.Error("Should not enter when door is closed")
	}
}

func TestExitInteriorViaTransitionSucceeds(t *testing.T) {
	sim := New()
	interior := MakeStore(image.Rect(0, 0, 200, 150))
	door := NewDoor(image.Rect(90, 90, 110, 110))
	trans := NewInteriorTransition(door, interior, &interior.Rooms[0], 100, 100, 50, 75)

	// First, enter the interior
	sim.walker.X = 105
	sim.walker.Y = 100
	sim.onFoot = true
	door.State = DoorOpen
	sim.EnterInteriorViaTransition(trans)
	if !sim.inInterior {
		t.Fatal("Failed to enter interior")
	}

	// Now exit
	err := sim.ExitInteriorViaTransition(trans)
	if err != nil {
		t.Errorf("ExitInteriorViaTransition failed: %v", err)
	}
	if sim.inInterior {
		t.Error("Should not be in interior after exiting")
	}
	if sim.currentInterior != nil {
		t.Error("Current interior should be nil after exiting")
	}
	if sim.walker.X != 100 || sim.walker.Y != 100 {
		t.Error("Player position not restored correctly")
	}
}

func TestExitClearsPlayerLoot(t *testing.T) {
	sim := New()
	interior := MakeStore(image.Rect(0, 0, 200, 150))
	door := NewDoor(image.Rect(90, 90, 110, 110))
	trans := NewInteriorTransition(door, interior, &interior.Rooms[0], 100, 100, 50, 75)

	// Enter and add loot
	sim.walker.X = 105
	sim.walker.Y = 100
	sim.onFoot = true
	door.State = DoorOpen
	sim.EnterInteriorViaTransition(trans)
	sim.playerLoot = 100

	if sim.playerLoot == 0 {
		t.Fatal("Failed to add loot")
	}

	// Exit
	sim.ExitInteriorViaTransition(trans)
	if sim.playerLoot != 0 {
		t.Error("Player loot should be cleared when exiting interior")
	}
}

func TestEnterInitializesGuardPatrols(t *testing.T) {
	sim := New()
	interior := MakeStore(image.Rect(0, 0, 200, 150))
	door := NewDoor(image.Rect(90, 90, 110, 110))
	door.State = DoorOpen
	trans := NewInteriorTransition(door, interior, &interior.Rooms[0], 100, 100, 50, 75)

	sim.walker.X = 105
	sim.walker.Y = 100
	sim.onFoot = true

	// Add guards to interior
	guard := NewGuard(100, 100)
	interior.AddGuard(guard)

	sim.EnterInteriorViaTransition(trans)

	// Guards should have patrol routes initialized
	if len(interior.Guards[0].Route) == 0 {
		t.Error("Guard patrol route not initialized on entering interior")
	}
}

func TestCannotExitWhenNotInInterior(t *testing.T) {
	sim := New()
	interior := MakeStore(image.Rect(0, 0, 200, 150))
	door := NewDoor(image.Rect(90, 90, 110, 110))
	trans := NewInteriorTransition(door, interior, &interior.Rooms[0], 100, 100, 50, 75)

	// Not in interior yet
	if sim.inInterior {
		t.Fatal("Should not be in interior")
	}

	// Try to exit (should be safe no-op)
	err := sim.ExitInteriorViaTransition(trans)
	if err != nil {
		t.Errorf("ExitInteriorViaTransition should not error when not in interior: %v", err)
	}
}

func TestFindExitTransition(t *testing.T) {
	interior := MakeStore(image.Rect(0, 0, 200, 150))
	door := NewDoor(image.Rect(90, 90, 110, 110))
	trans := NewInteriorTransition(door, interior, &interior.Rooms[0], 100, 100, 50, 75)

	exit := trans.FindExitTransition()
	if exit != trans {
		t.Error("FindExitTransition should return self for now")
	}
}
