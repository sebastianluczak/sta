package drive

import (
	"image"
	"math"
	"testing"
)

func TestDoorStateTransitions(t *testing.T) {
	tests := []struct {
		name       string
		initialOp  func(*Door)
		operation  func(*Door) bool
		wantState  DoorState
		wantResult bool
	}{
		{
			name:       "Open closed door",
			initialOp:  func(d *Door) { d.State = DoorClosed },
			operation:  func(d *Door) bool { return d.Open() },
			wantState:  DoorOpen,
			wantResult: true,
		},
		{
			name:       "Open already open door",
			initialOp:  func(d *Door) { d.State = DoorOpen },
			operation:  func(d *Door) bool { return d.Open() },
			wantState:  DoorOpen,
			wantResult: true,
		},
		{
			name:       "Open locked door fails",
			initialOp:  func(d *Door) { d.State = DoorLocked },
			operation:  func(d *Door) bool { return d.Open() },
			wantState:  DoorLocked,
			wantResult: false,
		},
		{
			name:       "Close open door",
			initialOp:  func(d *Door) { d.State = DoorOpen },
			operation:  func(d *Door) bool { return d.Close() },
			wantState:  DoorClosed,
			wantResult: true,
		},
		{
			name:       "Close broken door fails",
			initialOp:  func(d *Door) { d.State = DoorBroken },
			operation:  func(d *Door) bool { return d.Close() },
			wantState:  DoorBroken,
			wantResult: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			door := NewDoor(image.Rect(0, 0, 32, 64))
			tt.initialOp(door)
			result := tt.operation(door)

			if result != tt.wantResult {
				t.Errorf("operation returned %v, want %v", result, tt.wantResult)
			}
			if door.State != tt.wantState {
				t.Errorf("state = %v, want %v", door.State, tt.wantState)
			}
		})
	}
}

func TestDoorLockUnlock(t *testing.T) {
	door := NewDoor(image.Rect(0, 0, 32, 64))

	// Initially closed and unlocked
	if door.State != DoorClosed {
		t.Errorf("initial state = %v, want DoorClosed", door.State)
	}

	// Lock it
	door.Lock()
	if door.State != DoorLocked {
		t.Errorf("after Lock, state = %v, want DoorLocked", door.State)
	}

	// Try to open locked door (should fail)
	if door.Open() {
		t.Error("Open() should fail on locked door")
	}

	// Unlock it
	door.Unlock()
	if door.State != DoorClosed {
		t.Errorf("after Unlock, state = %v, want DoorClosed", door.State)
	}

	// Now opening should work
	if !door.Open() {
		t.Error("Open() should succeed on unlocked door")
	}
}

func TestDoorKickDown(t *testing.T) {
	tests := []struct {
		name        string
		initialOp   func(*Door)
		kickCount   int
		wantBroken  bool
		wantMinNoise float64
	}{
		{
			name:        "Single kick on healthy door",
			initialOp:   func(d *Door) { d.Health = 100 },
			kickCount:   1,
			wantBroken:  false,
			wantMinNoise: 1.5,
		},
		{
			name:        "Multiple kicks break door",
			initialOp:   func(d *Door) { d.Health = 100 },
			kickCount:   5,
			wantBroken:  true,
			wantMinNoise: 1.5,
		},
		{
			name:        "Kick broken door returns true",
			initialOp:   func(d *Door) { d.State = DoorBroken },
			kickCount:   1,
			wantBroken:  true,
			wantMinNoise: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			door := NewDoor(image.Rect(0, 0, 32, 64))
			tt.initialOp(door)

			var lastResult bool
			for i := 0; i < tt.kickCount; i++ {
				lastResult = door.KickDown()
			}

			if tt.wantBroken && door.State != DoorBroken {
				t.Errorf("after %d kicks, state = %v, want DoorBroken", tt.kickCount, door.State)
			}
			if tt.wantBroken && lastResult != true {
				t.Errorf("final KickDown() = %v, want true", lastResult)
			}
			if door.NoiseMade < tt.wantMinNoise {
				t.Errorf("NoiseMade = %v, want >= %v", door.NoiseMade, tt.wantMinNoise)
			}
		})
	}
}

func TestDoorShoot(t *testing.T) {
	tests := []struct {
		name       string
		initialOp  func(*Door)
		shotCount  int
		wantBroken bool
	}{
		{
			name:       "Single shot on healthy door",
			initialOp:  func(d *Door) { d.Health = 100 },
			shotCount:  1,
			wantBroken: false,
		},
		{
			name:       "Multiple shots break door",
			initialOp:  func(d *Door) { d.Health = 100 },
			shotCount:  7,
			wantBroken: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			door := NewDoor(image.Rect(0, 0, 32, 64))
			tt.initialOp(door)

			for i := 0; i < tt.shotCount; i++ {
				door.Shoot()
			}

			if tt.wantBroken && door.State != DoorBroken {
				t.Errorf("after %d shots, state = %v, want DoorBroken", tt.shotCount, door.State)
			}
			if tt.wantBroken && door.Health != 0 {
				t.Errorf("after breaking, Health = %v, want 0", door.Health)
			}
		})
	}
}

func TestDoorIsPassable(t *testing.T) {
	tests := []struct {
		state     DoorState
		wantPass  bool
	}{
		{DoorOpen, true},
		{DoorClosed, false},
		{DoorLocked, false},
		{DoorBroken, true},
	}

	for _, tt := range tests {
		door := NewDoor(image.Rect(0, 0, 32, 64))
		door.State = tt.state

		if got := door.IsPassable(); got != tt.wantPass {
			t.Errorf("IsPassable() with state %v = %v, want %v", tt.state, got, tt.wantPass)
		}
	}
}

func TestDoorRepair(t *testing.T) {
	door := NewDoor(image.Rect(0, 0, 32, 64))

	// Damage it
	door.Health = 25
	door.State = DoorBroken

	// Repair
	door.Repair()

	if door.State != DoorClosed {
		t.Errorf("after Repair, state = %v, want DoorClosed", door.State)
	}
	if door.Health != 100 {
		t.Errorf("after Repair, Health = %v, want 100", door.Health)
	}
}

func TestDoorNoise(t *testing.T) {
	tests := []struct {
		name         string
		operation    func(*Door)
		wantMinNoise float64
	}{
		{
			name:         "Open door makes noise",
			operation:    func(d *Door) { d.Open() },
			wantMinNoise: 0.2,
		},
		{
			name:         "Close door makes noise",
			operation:    func(d *Door) { d.Close() },
			wantMinNoise: 0.3,
		},
		{
			name:         "Kick door makes loud noise",
			operation:    func(d *Door) { d.KickDown() },
			wantMinNoise: 1.5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			door := NewDoor(image.Rect(0, 0, 32, 64))
			door.NoiseMade = 0
			tt.operation(door)

			if door.NoiseMade < tt.wantMinNoise {
				t.Errorf("NoiseMade = %v, want >= %v", door.NoiseMade, tt.wantMinNoise)
			}
		})
	}
}

func TestDoorFOVBlocking(t *testing.T) {
	door := NewDoor(image.Rect(0, 0, 32, 64))
	door.FOVBlockAngle = [2]float64{math.Pi / 4, 3 * math.Pi / 4}
	door.BlocksLOS = true

	cone := FOVCone{
		Pos:        image.Pt(0, 0),
		AngleStart: 0,
		AngleEnd:   math.Pi,
		Range:      100,
		Peripheral: 0.1,
	}

	// Closed door should block FOV
	door.State = DoorClosed
	door.UpdateFOVBlocking(&cone)
	if len(cone.BlockedRanges) == 0 {
		t.Error("closed door should block FOV")
	}

	// Open door should not block FOV
	cone.BlockedRanges = cone.BlockedRanges[:0]
	door.State = DoorOpen
	door.UpdateFOVBlocking(&cone)
	if len(cone.BlockedRanges) > 0 {
		t.Error("open door should not block FOV")
	}
}
