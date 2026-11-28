package drive

import (
	"math"
)

// RobberyAction represents an action the player can take during a robbery.
type RobberyAction int

const (
	RobberyActionNone RobberyAction = iota
	RobberyActionPickupLoot
	RobberyActionDropLoot
	RobberyActionShoot
	RobberyActionExit
)

// interiorSimulationState manages interior-specific behavior during gameplay.
// This is called once per simulation tick when the player is in an interior.
type interiorSimulationState struct {
	robbery *RobberyIntegration
}

// stepInterior updates all interior-specific logic for one tick.
// This is called from Simulation.Step() when the player is in an interior.
func (s *Simulation) stepInterior() {
	if !s.inInterior || s.currentInterior == nil {
		return
	}

	interior := s.currentInterior

	// Update guards and their AI
	for i := 0; i < len(interior.Guards); i++ {
		guard := interior.Guards[i]
		s.stepGuardAI(guard, interior)
	}

	// Update alarm state based on player position and guard detection
	s.stepInteriorAlarm(interior)

	// Handle loot carrying and speed penalties
	if s.playerLoot > 0 {
		s.applyLootSpeedPenalty(interior)
	}

	// Update robbery timer and check for player capture
	// (This would be called by RobberyIntegration in a full implementation)
}

// stepGuardAI updates a single guard's behavior and detection state.
func (s *Simulation) stepGuardAI(guard *GuardState, interior *Interior) {
	switch guard.State {
	case GuardIdle:
		s.updateGuardIdle(guard, interior)
	case GuardPatrolling:
		s.updateGuardPatrolling(guard, interior)
	case GuardInvestigating:
		s.updateGuardInvestigating(guard, interior)
	case GuardAlerted:
		s.updateGuardAlerted(guard, interior)
	case GuardEngaging:
		s.updateGuardEngaging(guard, interior)
	case GuardCalling:
		s.updateGuardCalling(guard, interior)
	}
}

// updateGuardIdle handles idle guard behavior (waiting at post or start of patrol).
func (s *Simulation) updateGuardIdle(guard *GuardState, interior *Interior) {
	// If a patrol route is set, begin patrolling
	if len(guard.Route) > 0 {
		guard.State = GuardPatrolling
		guard.RouteIdx = 0
		return
	}

	// Check if player is visible from current position
	if s.canGuardSeePlayer(guard, interior) {
		guard.State = GuardAlerted
		interior.Alarm = AlarmSearching
		return
	}
}

// updateGuardPatrolling moves guard along their patrol route.
func (s *Simulation) updateGuardPatrolling(guard *GuardState, interior *Interior) {
	if len(guard.Route) == 0 {
		guard.State = GuardIdle
		return
	}

	// Move toward current waypoint
	target := guard.Route[guard.RouteIdx]
	targetX, targetY := float64(target.X), float64(target.Y)
	const walkSpeed = 30.0

	dx, dy := targetX-guard.X, targetY-guard.Y
	dist := hypot(dx, dy)

	if dist < 2.0 {
		// Reached waypoint, move to next
		guard.RouteIdx++
		if guard.RouteIdx >= len(guard.Route) {
			guard.RouteIdx = 0 // Loop patrol
		}
		return
	}

	// Walk toward waypoint
	guard.X += (dx / dist) * walkSpeed * stepSeconds
	guard.Y += (dy / dist) * walkSpeed * stepSeconds

	// Update facing direction
	guard.Angle = math.Atan2(dy, dx)

	// Check if player is visible during patrol
	if s.canGuardSeePlayer(guard, interior) {
		guard.State = GuardAlerted
		interior.Alarm = AlarmSearching
	}
}

// updateGuardInvestigating moves guard toward last known player position.
func (s *Simulation) updateGuardInvestigating(guard *GuardState, interior *Interior) {
	// Move toward player's last known position
	const investigateSpeed = 40.0
	playerX, playerY := s.walker.X, s.walker.Y

	dx, dy := playerX-guard.X, playerY-guard.Y
	dist := hypot(dx, dy)

	if dist < 2.0 {
		// Reached investigation point, check if player is nearby
		if dist < guard.FOV.Range {
			guard.State = GuardAlerted
			interior.Alarm = AlarmFullAlert
			return
		}
		// Lost trail, return to patrolling
		guard.State = GuardPatrolling
		return
	}

	// Move toward player position
	guard.X += (dx / dist) * investigateSpeed * stepSeconds
	guard.Y += (dy / dist) * investigateSpeed * stepSeconds
	guard.Angle = math.Atan2(dy, dx)

	// Check if player is now visible
	if s.canGuardSeePlayer(guard, interior) {
		guard.State = GuardAlerted
		interior.Alarm = AlarmFullAlert
	}
}

// updateGuardAlerted engages the player or fires if they're in range.
func (s *Simulation) updateGuardAlerted(guard *GuardState, interior *Interior) {
	playerX, playerY := s.walker.X, s.walker.Y

	// If player is out of range, go back to investigating
	dx, dy := playerX-guard.X, playerY-guard.Y
	dist := hypot(dx, dy)

	if dist > guard.FOV.Range*1.5 {
		guard.State = GuardInvestigating
		return
	}

	// Face the player
	guard.Angle = math.Atan2(dy, dx)

	// Fire if player is in line of sight
	if s.canGuardSeePlayer(guard, interior) {
		// Record a shot and trigger alarm escalation
		interior.Alarm = AlarmFullAlert

		// Attempt to shoot (simple accuracy model)
		const guardAccuracy = 0.6
		if s.rng.Float64() < guardAccuracy {
			s.playerHit(guard)
		}
	}
}

// updateGuardEngaging is for active combat (not yet fully implemented).
func (s *Simulation) updateGuardEngaging(guard *GuardState, interior *Interior) {
	// Similar to Alerted but with more aggressive behavior
	s.updateGuardAlerted(guard, interior)
}

// updateGuardCalling is for guards calling for backup (not yet fully implemented).
func (s *Simulation) updateGuardCalling(guard *GuardState, interior *Interior) {
	// Guard stays in place and waits for reinforcements
	interior.Alarm = AlarmFullAlert
}

// canGuardSeePlayer checks if the guard can see the player given FOV and obstacles.
func (s *Simulation) canGuardSeePlayer(guard *GuardState, interior *Interior) bool {
	playerX, playerY := s.walker.X, s.walker.Y

	// Check distance (must be within FOV range)
	dx, dy := playerX-guard.X, playerY-guard.Y
	dist := hypot(dx, dy)
	if dist > guard.FOV.Range {
		return false
	}

	// Check angle (must be within FOV cone)
	playerAngle := math.Atan2(dy, dx)
	angleDiff := angleDifference(playerAngle, guard.Angle)
	const fovHalfAngle = math.Pi / 4 // 45 degrees each side = 90 degree total FOV
	if math.Abs(angleDiff) > fovHalfAngle {
		return false
	}

	// TODO: Check line-of-sight (blocked by walls, fixtures, other guards)
	// For now, assume clear line of sight

	return true
}

// stepInteriorAlarm updates the alarm state based on events and time.
func (s *Simulation) stepInteriorAlarm(interior *Interior) {
	// If alarm level is high, escalate toward lockdown
	if interior.Alarm >= AlarmFullAlert {
		// Police should be en route or already spawned
		// This would be tracked by RobberyIntegration in a full implementation
	}

	// Decay alarm over time if no detection
	// (Simplified: guards keep alarm high as long as player is visible)
}

// applyLootSpeedPenalty reduces player speed based on loot weight being carried.
func (s *Simulation) applyLootSpeedPenalty(interior *Interior) {
	// This would be integrated with Walker speed calculation
	// For now, it's a placeholder for future implementation
}

// playerHit handles the player being shot by a guard.
func (s *Simulation) playerHit(guard *GuardState) {
	// TODO: Reduce player health, trigger pain animation, etc.
	// This would integrate with the existing damage system
}

// hypot computes sqrt(dx^2 + dy^2) for distance calculation.
func hypot(x, y float64) float64 {
	return math.Hypot(x, y)
}

// angleDifference computes the signed angular difference between two angles.
func angleDifference(a, b float64) float64 {
	diff := a - b
	for diff > math.Pi {
		diff -= 2 * math.Pi
	}
	for diff < -math.Pi {
		diff += 2 * math.Pi
	}
	return diff
}
