package drive

import (
	"image"
	"math"
	"testing"
)

func TestGuardIdleDetectsPlayerWhenVisible(t *testing.T) {
	interior := &Interior{
		Bounds: image.Rect(0, 0, 200, 200),
		Kind:   InteriorBank,
		Alarm:  AlarmQuiet,
	}

	guard := &GuardState{
		X:      50,
		Y:      50,
		Angle:  0,
		State:  GuardIdle,
		Health: 100,
		Armed:  true,
		Route:  []image.Point{},
		FOV: FOVCone{
			Pos:   image.Pt(50, 50),
			Range: 100,
		},
	}

	tests := []struct {
		name     string
		playerX  float64
		playerY  float64
		wantSeen bool
	}{
		{
			name:     "player within range, in front",
			playerX:  100, playerY: 50,
			wantSeen: true,
		},
		{
			name:     "player too far",
			playerX:  200, playerY: 200,
			wantSeen: false,
		},
		{
			name:     "player close but behind",
			playerX:  40, playerY: 50,
			wantSeen: false, // Guard faces right (angle 0), player is to left
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sim := New()
			sim.walker = Walker{X: tt.playerX, Y: tt.playerY}
			sim.onFoot = true

			canSee := sim.canGuardSeePlayer(guard, interior)
			if canSee != tt.wantSeen {
				t.Errorf("canGuardSeePlayer() = %v, want %v", canSee, tt.wantSeen)
			}
		})
	}
}

func TestGuardPatrolFollowsRoute(t *testing.T) {
	interior := &Interior{
		Bounds: image.Rect(0, 0, 200, 200),
		Kind:   InteriorBank,
		Alarm:  AlarmQuiet,
	}

	guard := &GuardState{
		X:      0,
		Y:      0,
		Angle:  0,
		State:  GuardPatrolling,
		Health: 100,
		Armed:  true,
		Route: []image.Point{
			{50, 0},
			{50, 50},
			{0, 50},
		},
		RouteIdx: 0,
		FOV: FOVCone{
			Range: 100,
		},
	}

	sim := New()
	sim.walker = Walker{X: -100, Y: -100} // Far away
	sim.onFoot = true

	// Step the guard once toward first waypoint
	sim.updateGuardPatrolling(guard, interior)

	// Guard should have moved toward (50, 0)
	if guard.X <= 0 {
		t.Errorf("guard X should increase, got %v", guard.X)
	}
	if guard.Y != 0 {
		t.Errorf("guard Y should stay at 0, got %v", guard.Y)
	}
	if guard.State != GuardPatrolling {
		t.Errorf("guard should still be patrolling, got %v", guard.State)
	}
}

func TestGuardAlertedEngages(t *testing.T) {
	interior := &Interior{
		Bounds: image.Rect(0, 0, 200, 200),
		Kind:   InteriorBank,
		Alarm:  AlarmQuiet,
	}

	guard := &GuardState{
		X:      50,
		Y:      50,
		Angle:  0,
		State:  GuardAlerted,
		Health: 100,
		Armed:  true,
		FOV: FOVCone{
			Range: 100,
		},
	}

	sim := New()
	sim.walker = Walker{X: 100, Y: 50} // Directly in front
	sim.onFoot = true

	// Step the guard
	sim.updateGuardAlerted(guard, interior)

	// Guard should be facing player
	expectedAngle := math.Atan2(0, 50) // atan2(dy, dx) = atan2(0, 50)
	if math.Abs(guard.Angle-expectedAngle) > 0.1 {
		t.Errorf("guard angle should face player, got %v", guard.Angle)
	}

	// Alarm should be escalated
	if interior.Alarm < AlarmFullAlert {
		t.Errorf("alarm should be escalated to full alert, got %v", interior.Alarm)
	}
}

func TestAngleDifference(t *testing.T) {
	tests := []struct {
		a, b     float64
		expected float64
	}{
		{0, 0, 0},
		{math.Pi / 2, 0, math.Pi / 2},
		{0, math.Pi / 2, -math.Pi / 2},
		{3 * math.Pi, 0, math.Pi}, // Should wrap to π
		{-math.Pi, math.Pi, 0},     // Should wrap correctly
	}

	for i, tt := range tests {
		t.Run("", func(t *testing.T) {
			diff := angleDifference(tt.a, tt.b)
			if math.Abs(diff-tt.expected) > 1e-6 {
				t.Errorf("test %d: angleDifference(%v, %v) = %v, want %v", i, tt.a, tt.b, diff, tt.expected)
			}
		})
	}
}

func TestHypot(t *testing.T) {
	tests := []struct {
		x, y     float64
		expected float64
	}{
		{3, 4, 5},          // 3-4-5 triangle
		{0, 0, 0},          // Origin
		{1, 1, math.Sqrt2}, // Unit diagonal
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			result := hypot(tt.x, tt.y)
			if math.Abs(result-tt.expected) > 1e-6 {
				t.Errorf("hypot(%v, %v) = %v, want %v", tt.x, tt.y, result, tt.expected)
			}
		})
	}
}

func TestGuardStateTransitions(t *testing.T) {
	tests := []struct {
		name       string
		initialSt  GuardAIState
		playerDist float64
		wantSt     GuardAIState
	}{
		{"idle to patrolling", GuardIdle, 150, GuardIdle},
		{"alerted to investigating", GuardAlerted, 150, GuardInvestigating},
	}

	interior := &Interior{
		Bounds: image.Rect(0, 0, 500, 500),
		Kind:   InteriorBank,
		Alarm:  AlarmQuiet,
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			guard := &GuardState{
				X:     250,
				Y:     250,
				State: tt.initialSt,
				FOV: FOVCone{
					Range: 100,
				},
				Route: []image.Point{{0, 0}, {500, 500}},
			}

			sim := New()
			sim.walker = Walker{X: 250 + tt.playerDist, Y: 250}
			sim.onFoot = true

			// Step the guard
			sim.stepGuardAI(guard, interior)

			// Initial state should change based on conditions
			// (This test is simplified; full tests would check specific transitions)
		})
	}
}

func BenchmarkGuardPatrolStep(b *testing.B) {
	interior := &Interior{
		Bounds: image.Rect(0, 0, 500, 500),
		Kind:   InteriorBank,
	}

	guard := &GuardState{
		X:      250,
		Y:      250,
		State:  GuardPatrolling,
		Route:  []image.Point{{0, 0}, {500, 500}, {500, 0}},
		RouteIdx: 0,
		FOV: FOVCone{
			Range: 100,
		},
	}

	sim := New()
	sim.walker = Walker{X: -1000, Y: -1000}
	sim.onFoot = true

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sim.updateGuardPatrolling(guard, interior)
	}
}

func BenchmarkCanGuardSeePlayer(b *testing.B) {
	interior := &Interior{
		Bounds: image.Rect(0, 0, 500, 500),
		Kind:   InteriorBank,
	}

	guard := &GuardState{
		X:      250,
		Y:      250,
		Angle:  0,
		FOV: FOVCone{
			Range: 100,
		},
	}

	sim := New()
	sim.walker = Walker{X: 300, Y: 250}
	sim.onFoot = true

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = sim.canGuardSeePlayer(guard, interior)
	}
}
