package drive

import (
	"image"
	"math"
	"math/rand/v2"
)

// GuardUpdateResult contains the outcome of a guard update.
type GuardUpdateResult struct {
	Position  image.Point
	State     GuardAIState
	HasFired  bool
	DebugInfo string
}

// UpdateGuardAI updates a single guard's state and behavior for one tick.
// Implements Hotline Miami-style guard AI with patrol, investigation, and combat.
func UpdateGuardAI(guard *GuardState, playerPos image.Point, obstacles []image.Rectangle, interior *Interior, rng *rand.Rand, deltaTime float64) GuardUpdateResult {
	result := GuardUpdateResult{
		Position: image.Pt(int(guard.X), int(guard.Y)),
		State:    guard.State,
	}

	// Update FOV position
	guard.UpdateFOVPos()

	// Check if guard can see player
	canSee, inPeripheral := guard.FOV.CanSee(playerPos, obstacles)

	// State machine
	switch guard.State {
	case GuardIdle:
		if canSee {
			if !inPeripheral {
				// Direct vision: immediate engagement
				guard.State = GuardEngaging
				interior.Alarm = AlarmFullAlert
			} else {
				// Suspicious: start investigating
				guard.State = GuardInvestigating
				if interior.Alarm == AlarmQuiet {
					interior.Alarm = AlarmSearching
				}
			}
		}

	case GuardPatrolling:
		// Follow patrol route
		if len(guard.Route) > 0 {
			guard.MoveTowardWaypoint(guard.Route[guard.RouteIdx], deltaTime)
			if isAtWaypoint(guard, guard.Route[guard.RouteIdx], 15) {
				guard.RouteIdx = (guard.RouteIdx + 1) % len(guard.Route)
			}
		}

		// Check for player
		if canSee {
			if !inPeripheral {
				guard.State = GuardEngaging
				interior.Alarm = AlarmFullAlert
			} else {
				guard.State = GuardInvestigating
				if interior.Alarm == AlarmQuiet {
					interior.Alarm = AlarmSearching
				}
			}
		}

	case GuardInvestigating:
		// Move toward last known position
		guard.MoveTowardWaypoint(playerPos, deltaTime)

		if canSee {
			// Spot confirmed
			guard.State = GuardEngaging
			interior.Alarm = AlarmFullAlert
		} else if isAtWaypoint(guard, playerPos, 50) {
			// Reached investigation point, resume patrol or idle
			guard.State = GuardPatrolling
			if interior.Alarm == AlarmSearching {
				interior.Alarm = AlarmQuiet
			}
		}

	case GuardAlerted:
		// Someone heard noise nearby; look around
		if canSee {
			guard.State = GuardEngaging
			interior.Alarm = AlarmFullAlert
		} else {
			// No sign of player, resume patrol
			guard.State = GuardPatrolling
		}

	case GuardEngaging:
		// Pursue and engage player
		guard.MoveTowardWaypoint(playerPos, deltaTime*1.5) // Faster when engaging

		if canSee {
			// Keep engaging; check if can fire
			angleToPlayer := math.Atan2(float64(playerPos.Y-int(guard.Y)), float64(playerPos.X-int(guard.X)))
			if math.Abs(angleToPlayer-guard.Angle) < 0.3 { // Within shooting angle
				result.HasFired = true
				guard.State = GuardEngaging // Keep engaging
			}
		} else {
			// Lost sight: investigate last position
			guard.State = GuardInvestigating
		}

	case GuardCalling:
		// Guard called police; stay alert and try to stall player
		if canSee {
			guard.MoveTowardWaypoint(playerPos, deltaTime)
		}
	}

	result.State = guard.State
	result.Position = image.Pt(int(guard.X), int(guard.Y))

	return result
}

// MoveTowardWaypoint moves the guard toward a target position.
func (g *GuardState) MoveTowardWaypoint(target image.Point, deltaTime float64) {
	if target.X == int(g.X) && target.Y == int(g.Y) {
		return // Already at target
	}

	dx := float64(target.X) - g.X
	dy := float64(target.Y) - g.Y
	dist := math.Sqrt(dx*dx + dy*dy)

	if dist == 0 {
		return
	}

	// Update angle to face target
	g.Angle = math.Atan2(dy, dx)

	// Move toward target
	moveDistance := g.Speed * deltaTime
	if moveDistance > dist {
		moveDistance = dist // Don't overshoot
	}

	g.X += (dx / dist) * moveDistance
	g.Y += (dy / dist) * moveDistance
}

// isAtWaypoint checks if the guard is close enough to a waypoint.
func isAtWaypoint(g *GuardState, waypoint image.Point, threshold float64) bool {
	dx := float64(waypoint.X) - g.X
	dy := float64(waypoint.Y) - g.Y
	dist := math.Sqrt(dx*dx + dy*dy)
	return dist <= threshold
}

// InitializeGuardPatrols sets up guard patrol routes for an interior.
// Generates predictable patrol paths that players can learn.
func InitializeGuardPatrols(interior *Interior, rng *rand.Rand) {
	for i, guard := range interior.Guards {
		// Create a patrol route based on room connections
		if len(interior.Rooms) > 0 {
			route := generatePatrolRoute(interior, int(guard.X), int(guard.Y), rng)
			guard.SetPatrolRoute(route)
		}

		// Assign initial positions to avoid clustering
		if i > 0 {
			// Space guards apart
			offsetX := float64((i % 2) * 60)
			offsetY := float64((i / 2) * 60)
			guard.X += offsetX
			guard.Y += offsetY
		}
	}
}

// generatePatrolRoute creates a simple patrol path that visits multiple rooms.
func generatePatrolRoute(interior *Interior, startX, startY int, rng *rand.Rand) []image.Point {
	var route []image.Point

	// Visit rooms in order
	for _, room := range interior.Rooms {
		// Add a waypoint in each room
		center := image.Pt(
			room.Bounds.Min.X+room.Bounds.Dx()/2,
			room.Bounds.Min.Y+room.Bounds.Dy()/2,
		)
		route = append(route, center)
	}

	// Add return to start
	route = append(route, image.Pt(startX, startY))

	if len(route) == 0 {
		// Fallback: return a single point
		route = []image.Point{image.Pt(startX, startY)}
	}

	return route
}

// GuardFireResult describes the outcome of a guard's shot.
type GuardFireResult struct {
	Position image.Point
	Damage   int
	Hit      bool
}

// GuardFire handles a guard shooting at the player.
// Returns hit information if successful.
func GuardFire(guard *GuardState, playerPos image.Point, interior *Interior) GuardFireResult {
	const guardAccuracy = 0.75 // 75% chance to hit at close range
	const guardDamage = 20

	result := GuardFireResult{
		Position: image.Pt(int(guard.X), int(guard.Y)),
		Damage:   guardDamage,
	}

	// Accuracy degradation with distance
	dx := float64(playerPos.X - int(guard.X))
	dy := float64(playerPos.Y - int(guard.Y))
	dist := math.Sqrt(dx*dx + dy*dy)
	const maxAccuracyRange = 200.0
	accuracy := guardAccuracy
	if dist > maxAccuracyRange {
		accuracy *= maxAccuracyRange / dist
	}

	// Roll for hit
	result.Hit = randomChance(accuracy)
	return result
}

// randomChance returns true with probability p (0-1).
func randomChance(p float64) bool {
	return rand.Float64() < p
}

// HandleGuardsDamage applies damage from guard fire to the player.
// Scales damage based on difficulty or time in alarm.
func HandleGuardsDamage(playerHP *float64, guardFires []GuardFireResult) int {
	totalDamage := 0
	for _, fire := range guardFires {
		if fire.Hit {
			totalDamage += fire.Damage
		}
	}
	*playerHP -= float64(totalDamage)
	return totalDamage
}

// GuardsReactToNoise updates guard states based on noise in the interior.
// Loud actions (kicking doors, gunshots) alert nearby guards.
func GuardsReactToNoise(guards []*GuardState, noisePos image.Point, noiseLevel float64, interior *Interior) {
	const noiseRange = 300.0 // How far guards can hear

	for _, guard := range guards {
		dx := float64(noisePos.X - int(guard.X))
		dy := float64(noisePos.Y - int(guard.Y))
		dist := math.Sqrt(dx*dx + dy*dy)

		if dist <= noiseRange*noiseLevel {
			// Guard hears the noise
			if guard.State == GuardIdle || guard.State == GuardPatrolling {
				guard.State = GuardAlerted
				if interior.Alarm == AlarmQuiet {
					interior.Alarm = AlarmSearching
				}
			}
		}
	}
}
