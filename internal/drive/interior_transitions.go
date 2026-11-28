package drive

// InteriorTransition represents a door linking an interior to the world.
// Located in a room and accessible from both sides.
type InteriorTransition struct {
	// Door that controls access
	Door *Door

	// Interior that this transition leads to
	Interior *Interior

	// Room in the interior that player enters
	TargetRoom *Room

	// Position in the world (where door is in city)
	WorldX, WorldY float64

	// Position where player enters the interior (where door opens inside)
	InteriorX, InteriorY float64

	// Is currently accessible (door unlocked/open)
	IsAccessible bool
}

// NewInteriorTransition creates a transition from world to interior.
func NewInteriorTransition(door *Door, interior *Interior, targetRoom *Room, worldX, worldY, interiorX, interiorY float64) *InteriorTransition {
	return &InteriorTransition{
		Door:         door,
		Interior:     interior,
		TargetRoom:   targetRoom,
		WorldX:       worldX,
		WorldY:       worldY,
		InteriorX:    interiorX,
		InteriorY:    interiorY,
		IsAccessible: true,
	}
}

// IsPlayerNearEntry checks if player is within reach of this transition.
// Player must be close to the world-side door position.
func (t *InteriorTransition) IsPlayerNearEntry(playerX, playerY float64) bool {
	dx := playerX - t.WorldX
	dy := playerY - t.WorldY
	distSq := dx*dx + dy*dy // No sqrt for performance
	return distSq <= 20*20   // 20 pixel radius (inclusive)
}

// CanEnter checks if player can enter this interior.
// Requires: accessibility, door state, and player position.
func (t *InteriorTransition) CanEnter(playerX, playerY float64) bool {
	if !t.IsAccessible {
		return false
	}
	if !t.IsPlayerNearEntry(playerX, playerY) {
		return false
	}
	// Check door state
	switch t.Door.State {
	case DoorOpen, DoorBroken:
		return true
	default:
		return false
	}
}

// EnterInteriorViaTransition transitions player into the interior via a door.
// Extends the basic EnterInterior with door-specific positioning.
func (sim *Simulation) EnterInteriorViaTransition(transition *InteriorTransition) error {
	// Check if we can enter through this door
	walkX := sim.walker.X
	walkY := sim.walker.Y

	if !transition.CanEnter(walkX, walkY) {
		return nil // Cannot enter; silently fail
	}

	// Call base EnterInterior
	sim.EnterInterior(transition.Interior)

	// Override position to door entry point
	sim.walker.X = transition.InteriorX
	sim.walker.Y = transition.InteriorY

	// Initialize guard AI for this interior
	InitializeGuardPatrols(sim.currentInterior, sim.rng)

	return nil
}

// ExitInteriorViaTransition transitions player from interior back to world via a door.
// Extends the basic ExitInterior with door-specific positioning.
func (sim *Simulation) ExitInteriorViaTransition(transition *InteriorTransition) error {
	if !sim.inInterior || sim.currentInterior == nil {
		return nil
	}

	// Call base ExitInterior
	sim.ExitInterior()

	// Position player at world exit point
	sim.walker.X = transition.WorldX
	sim.walker.Y = transition.WorldY

	return nil
}

// FindExitTransition finds the matching exit door for entering an interior.
// Used when exiting to find the correct world position.
func (t *InteriorTransition) FindExitTransition() *InteriorTransition {
	// In a full implementation, we'd track paired transitions.
	// For now, return self (exit through same door).
	return t
}

// UpdateInteriorTransitions checks if player is near a door and can interact.
// Called each tick when in-world.
func (sim *Simulation) UpdateInteriorTransitions(inp Input) {
	if sim.inInterior {
		return // Player is inside; no transitions active
	}

	// Check if player is near any interior entrance
	// (In a full implementation, we'd maintain a list of active transitions)
	// For now, this is a placeholder for the interaction check.

	if inp.Use {
		// Try to enter the nearest interior (if one exists)
		// This would be hooked into UI interaction system
	}
}
