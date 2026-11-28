package drive

import "image"

// EnterInterior transitions the player into an interior location.
// Clears the player's vehicle, sets up guards, and initializes interior state.
func (s *Simulation) EnterInterior(interior *Interior) {
	s.currentInterior = interior
	s.inInterior = true
	s.onFoot = true
	s.playerLoot = 0

	// Position player at interior entrance
	s.walker.X = float64(interior.Entrance.Min.X + interior.Entrance.Dx()/2)
	s.walker.Y = float64(interior.Entrance.Min.Y + interior.Entrance.Dy()/2)

	// Update guard FOV positions in case they've moved
	for _, guard := range interior.Guards {
		guard.UpdateFOVPos()
	}
}

// ExitInterior transitions the player out of the interior back to the open world.
func (s *Simulation) ExitInterior() {
	s.currentInterior = nil
	s.inInterior = false
	s.playerLoot = 0

	// Reset player to outside position (TODO: implement getInCar logic)
	// For now, the player is just on foot outside the interior
}

// IsInInterior returns true if the player is currently inside an interior.
func (s *Simulation) IsInInterior() bool {
	return s.inInterior && s.currentInterior != nil
}

// GetCurrentInterior returns the current interior, or nil if not in one.
func (s *Simulation) GetCurrentInterior() *Interior {
	return s.currentInterior
}

// PickupLoot adds loot to the player's collection.
// Returns the value picked up, or 0 if unable to carry more.
func (s *Simulation) PickupLoot(loot LootItem) int {
	const maxLootCarry = 500 // Weight limit

	// Simple weight check; real game might use a proper inventory
	if s.playerLoot+loot.Weight > maxLootCarry {
		return 0 // Can't carry this much
	}

	s.playerLoot += loot.Weight
	return loot.Value
}

// DropAllLoot converts held loot to wallet money (for robbery escapes).
func (s *Simulation) DropAllLoot() int {
	// In a real game, this might drop loot on the ground.
	// For now, just convert to coins and clear inventory.
	coinValue := s.playerLoot / 2 // Rough conversion: weight to coins
	s.coins += coinValue
	s.playerLoot = 0
	return coinValue
}

// GetPlayerLootWeight returns the weight of loot being carried.
func (s *Simulation) GetPlayerLootWeight() int {
	return s.playerLoot
}

// UpdateGuardDetection checks if any guards in the current interior can see the player.
// Sets wanted level and alarms based on detection.
func (s *Simulation) UpdateGuardDetection() {
	if !s.IsInInterior() {
		return
	}

	interior := s.currentInterior

	for _, guard := range interior.Guards {
		guard.UpdateFOVPos()

		// Build list of obstacles (doors, fixtures) for LOS check
		var obstacles []image.Rectangle
		for _, room := range interior.Rooms {
			for _, fixture := range room.Fixtures {
				if fixture.BlocksSight {
					obstacles = append(obstacles, fixture.Bounds)
				}
			}
		}

		// Check if guard can see player
		playerPos := image.Pt(int(s.walker.X), int(s.walker.Y))
		if canSee, inPeripheral := guard.FOV.CanSee(playerPos, obstacles); canSee {
			// Player was spotted!
			if !inPeripheral {
				// Direct vision: immediate alert
				interior.Alarm = AlarmFullAlert
				guard.State = GuardEngaging
			} else {
				// Peripheral vision: suspicious
				if interior.Alarm == AlarmQuiet {
					interior.Alarm = AlarmSearching
					guard.State = GuardInvestigating
				}
			}
		}
	}
}

// GuardsCanSeePlayer is a convenience that returns true if any guard in the interior can see the player.
func (s *Simulation) GuardsCanSeePlayer() bool {
	if !s.IsInInterior() {
		return false
	}

	interior := s.currentInterior
	playerPos := image.Pt(int(s.walker.X), int(s.walker.Y))

	var obstacles []image.Rectangle
	for _, room := range interior.Rooms {
		for _, fixture := range room.Fixtures {
			if fixture.BlocksSight {
				obstacles = append(obstacles, fixture.Bounds)
			}
		}
	}

	for _, guard := range interior.Guards {
		if canSee, _ := guard.FOV.CanSee(playerPos, obstacles); canSee {
			return true
		}
	}
	return false
}

// UpdateInteriorAlarm updates the interior alarm state based on time and noise.
func (s *Simulation) UpdateInteriorAlarm(deltaTime float64) {
	if !s.IsInInterior() {
		return
	}

	interior := s.currentInterior

	// Decay alarm over time if no active threats
	const alarmDecayRate = 0.1 // Per second
	switch interior.Alarm {
	case AlarmSearching:
		// Searching decays to quiet over time (unless player is spotted)
		if !s.GuardsCanSeePlayer() {
			// TODO: implement timer-based decay
		}
	case AlarmFullAlert:
		// Full alert stays until player escapes or is captured
		if !s.GuardsCanSeePlayer() {
			interior.Alarm = AlarmSearching
		}
	}
}
