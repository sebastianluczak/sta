package drive

import (
	"image"
	"math"
)

// FOVCone represents a guard's or NPC's field of view.
// The cone emanates from the guard's position and covers the angle range [AngleStart, AngleEnd].
type FOVCone struct {
	// Pos is the center of the vision cone (usually a guard's position).
	Pos image.Point

	// AngleStart and AngleEnd define the cone's angular range in radians.
	// The cone spans from AngleStart counterclockwise to AngleEnd (wraps around 2π as needed).
	AngleStart, AngleEnd float64

	// Range is the maximum distance the guard can see.
	Range float64

	// Peripheral is the angle in radians beyond AngleStart/AngleEnd where peripheral vision kicks in.
	// Objects in peripheral vision are detected with reduced accuracy/awareness.
	Peripheral float64

	// Obstructed tracks which angle ranges are blocked by doors or walls.
	// When a door is closed, entire cone segments are blocked.
	BlockedRanges []angleRange
}

// angleRange represents a blocked angular range.
type angleRange struct {
	Start, End float64
}

// CanSee checks if a point is visible within the FOV cone, accounting for obstacles.
// Returns (visible, inPeripheral).
//
// A point is visible if:
// 1. It falls within the FOV range (distance <= Range)
// 2. It falls within the angular range [AngleStart, AngleEnd]
// 3. It is not in a blocked range (door, wall)
// 4. No obstacles between pos and target (line of sight check)
func (fc *FOVCone) CanSee(target image.Point, obstacles []image.Rectangle) (visible, inPeripheral bool) {
	// Distance check
	dx := float64(target.X - fc.Pos.X)
	dy := float64(target.Y - fc.Pos.Y)
	dist := math.Sqrt(dx*dx + dy*dy)
	if dist > fc.Range {
		return false, false
	}

	// Calculate angle to target
	angle := math.Atan2(dy, dx)
	angleNorm := normalizeAngle(angle)

	// Check if angle is in the main cone
	inCone := angleInRange(angleNorm, fc.AngleStart, fc.AngleEnd)
	if !inCone {
		return false, false
	}

	// Check if angle is blocked
	for _, br := range fc.BlockedRanges {
		if angleInRange(angleNorm, br.Start, br.End) {
			return false, false
		}
	}

	// Line of sight check
	if !hasLineOfSight(fc.Pos, target, obstacles) {
		return false, false
	}

	// Check if in peripheral zone
	inPeripheral = isInPeripheral(angleNorm, fc.AngleStart, fc.AngleEnd, fc.Peripheral)

	return true, inPeripheral
}

// BlockAngleRange blocks a range of angles (e.g., from a closed door).
func (fc *FOVCone) BlockAngleRange(start, end float64) {
	fc.BlockedRanges = append(fc.BlockedRanges, angleRange{Start: start, End: end})
}

// UnblockAllRanges clears all blocked ranges (e.g., when a door opens).
func (fc *FOVCone) UnblockAllRanges() {
	fc.BlockedRanges = fc.BlockedRanges[:0]
}

// normalizeAngle wraps an angle to [0, 2π).
func normalizeAngle(angle float64) float64 {
	for angle < 0 {
		angle += 2 * math.Pi
	}
	for angle >= 2*math.Pi {
		angle -= 2 * math.Pi
	}
	return angle
}

// angleInRange checks if an angle is within a range [start, end].
// Handles wrapping: if start > end, the range wraps around 0.
func angleInRange(angle, start, end float64) bool {
	angle = normalizeAngle(angle)
	start = normalizeAngle(start)
	end = normalizeAngle(end)

	if start <= end {
		return angle >= start && angle <= end
	}
	// Wraps around 2π
	return angle >= start || angle <= end
}

// isInPeripheral checks if an angle is within the peripheral zone.
func isInPeripheral(angle, start, end, peripheral float64) bool {
	angle = normalizeAngle(angle)
	start = normalizeAngle(start)
	end = normalizeAngle(end)

	// Peripheral extends peripheral degrees beyond start and end
	startPeripheral := normalizeAngle(start - peripheral)
	endPeripheral := normalizeAngle(end + peripheral)

	// Check if in extended range but not in main range
	inExtended := angleInRange(angle, startPeripheral, endPeripheral)
	inMain := angleInRange(angle, start, end)

	return inExtended && !inMain
}

// hasLineOfSight performs a simple line-of-sight check using axis-aligned rectangle obstacles.
// Returns true if the line from start to end is not blocked by any obstacles.
func hasLineOfSight(start, end image.Point, obstacles []image.Rectangle) bool {
	if len(obstacles) == 0 {
		return true
	}

	// Simple segment-rectangle intersection test.
	// For each obstacle, check if the line segment from start to end intersects it.
	for _, obs := range obstacles {
		if lineSegmentIntersectsRect(start, end, obs) {
			return false
		}
	}
	return true
}

// lineSegmentIntersectsRect checks if a line segment from start to end intersects a rectangle.
// Uses Cohen-Sutherland line clipping algorithm for efficiency.
func lineSegmentIntersectsRect(start, end image.Point, rect image.Rectangle) bool {
	// Expand rectangle slightly to account for edge cases
	rect = rect.Inset(-1)

	// Parametric line: P(t) = start + t*(end - start), 0 <= t <= 1
	dx := end.X - start.X
	dy := end.Y - start.Y

	// Check if line passes through rectangle using separating axis theorem
	// (simplified 2D case)

	// Get the closest point on the line segment to the rectangle center
	if dx == 0 && dy == 0 {
		// Degenerate case: start == end
		return start.X >= rect.Min.X && start.X < rect.Max.X &&
			start.Y >= rect.Min.Y && start.Y < rect.Max.Y
	}

	// Use parametric bounds
	tMin, tMax := 0.0, 1.0

	// X-axis constraints
	if dx != 0 {
		t0 := float64(rect.Min.X-start.X) / float64(dx)
		t1 := float64(rect.Max.X-start.X) / float64(dx)
		if t0 > t1 {
			t0, t1 = t1, t0
		}
		tMin = math.Max(tMin, t0)
		tMax = math.Min(tMax, t1)
	} else if start.X < rect.Min.X || start.X > rect.Max.X {
		return false // Line is vertical and outside rect horizontally
	}

	// Y-axis constraints
	if dy != 0 {
		t0 := float64(rect.Min.Y-start.Y) / float64(dy)
		t1 := float64(rect.Max.Y-start.Y) / float64(dy)
		if t0 > t1 {
			t0, t1 = t1, t0
		}
		tMin = math.Max(tMin, t0)
		tMax = math.Min(tMax, t1)
	} else if start.Y < rect.Min.Y || start.Y > rect.Max.Y {
		return false // Line is horizontal and outside rect vertically
	}

	// Also check if the degenerate case (start == end) is inside the rectangle
	if dx == 0 && dy == 0 {
		return start.X >= rect.Min.X && start.X < rect.Max.X &&
			start.Y >= rect.Min.Y && start.Y < rect.Max.Y
	}

	return tMin <= tMax
}
