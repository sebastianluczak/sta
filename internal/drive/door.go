package drive

import "image"

// DoorState describes whether a door is open, closed, or locked.
type DoorState int

const (
	DoorClosed DoorState = iota
	DoorOpen
	DoorLocked
	DoorBroken // Kicked down or destroyed.
)

// Door represents a passageway between two interior spaces or between interior and exterior.
type Door struct {
	// Bounds is the door's location and size (closed position).
	Bounds image.Rectangle

	// State is whether the door is open, closed, locked, or broken.
	State DoorState

	// BlocksLOS, when true, means a closed door blocks line of sight.
	// Open or broken doors don't block anything.
	BlocksLOS bool

	// SoundPropagation, when true, means sound carries through this door when open.
	SoundPropagation bool

	// FOVBlockAngle is the angular range this door blocks when closed.
	// Stored as [angleStart, angleEnd]; used in FOV cone blocking.
	FOVBlockAngle [2]float64

	// Health tracks door durability; 0 means the door is fully destroyed.
	// When kicked or shot, Health decreases.
	Health int

	// NoiseMade tracks the sound generated when opening/closing/kicking this door.
	// Higher values alert guards in nearby areas.
	NoiseMade float64
}

// IsPassable returns true if the door can be walked/driven through.
func (d *Door) IsPassable() bool {
	return d.State == DoorOpen || d.State == DoorBroken
}

// Open changes the door state to open (if not locked).
func (d *Door) Open() bool {
	if d.State == DoorLocked || d.State == DoorBroken {
		return false
	}
	d.State = DoorOpen
	d.NoiseMade = 0.3 // Quiet opening sound
	return true
}

// Close changes the door state to closed.
func (d *Door) Close() bool {
	if d.State == DoorBroken {
		return false
	}
	d.State = DoorClosed
	d.NoiseMade = 0.4 // Slightly audible closing sound
	return true
}

// Lock sets the door to locked state.
func (d *Door) Lock() {
	if d.State != DoorBroken {
		d.State = DoorLocked
	}
}

// Unlock sets the door to closed state (unlocked).
func (d *Door) Unlock() {
	if d.State != DoorBroken {
		d.State = DoorClosed
	}
}

// KickDown attempts to break the door by kicking it.
// Returns true if the door broke, false if it resisted.
func (d *Door) KickDown() bool {
	const kickDamage = 25

	if d.State == DoorBroken {
		return true
	}

	d.Health -= kickDamage
	d.NoiseMade = 2.0 // Very loud noise!

	if d.Health <= 0 {
		d.State = DoorBroken
		d.Health = 0
		return true
	}

	return false
}

// Shoot damages the door.
// Returns true if the door broke.
func (d *Door) Shoot() bool {
	const bulletDamage = 15

	if d.State == DoorBroken {
		return true
	}

	d.Health -= bulletDamage
	d.NoiseMade = 1.5 // Loud noise

	if d.Health <= 0 {
		d.State = DoorBroken
		d.Health = 0
		return true
	}

	return false
}

// UpdateFOVBlocking updates the FOV cone's blocked ranges based on this door's state.
// Should be called after the door state changes, or during simulation update.
func (d *Door) UpdateFOVBlocking(cone *FOVCone) {
	if d.BlocksLOS && d.State == DoorClosed {
		cone.BlockAngleRange(d.FOVBlockAngle[0], d.FOVBlockAngle[1])
	}
	// Open or broken doors don't block FOV.
}

// Repair restores the door to a closed, unlocked state.
func (d *Door) Repair() {
	d.State = DoorClosed
	d.Health = 100
}

// NewDoor creates a new door at the given bounds.
func NewDoor(bounds image.Rectangle) *Door {
	return &Door{
		Bounds:           bounds,
		State:            DoorClosed,
		BlocksLOS:        true,
		SoundPropagation: true,
		Health:           100,
		FOVBlockAngle:    [2]float64{0, 0}, // Will be set by level design
	}
}
