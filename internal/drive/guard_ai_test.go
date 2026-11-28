package drive

import (
	"image"
	"math"
	"testing"
)

func TestGuardIdleToEngaging(t *testing.T) {
	interior := MakeStore(image.Rect(0, 0, 200, 150))
	guard := NewGuard(100, 75)
	guard.FOV.Range = 500
	interior.AddGuard(guard)

	playerPos := image.Pt(150, 75) // Guard can see player

	result := UpdateGuardAI(guard, playerPos, nil, interior, nil, 0.016)

	if result.State != GuardEngaging {
		t.Errorf("Guard state = %v, want GuardEngaging", result.State)
	}
	if interior.Alarm != AlarmFullAlert {
		t.Errorf("Alarm = %v, want AlarmFullAlert", interior.Alarm)
	}
}

func TestGuardPatrol(t *testing.T) {
	interior := MakeStore(image.Rect(0, 0, 200, 150))
	guard := NewGuard(50, 50)
	guard.SetPatrolRoute([]image.Point{
		image.Pt(50, 50),
		image.Pt(150, 50),
		image.Pt(150, 100),
		image.Pt(50, 100),
	})
	interior.AddGuard(guard)

	playerPos := image.Pt(300, 300) // Far away, not visible

	// Guard should move toward first waypoint
	initialX := guard.X
	for i := 0; i < 10; i++ {
		UpdateGuardAI(guard, playerPos, nil, interior, nil, 0.016)
	}

	if guard.X == initialX {
		t.Error("Guard should move while patrolling")
	}
	if guard.State != GuardPatrolling {
		t.Errorf("Guard state = %v, want GuardPatrolling", guard.State)
	}
}

func TestGuardInvestigate(t *testing.T) {
	interior := MakeStore(image.Rect(0, 0, 200, 150))
	guard := NewGuard(100, 75)
	guard.FOV.Range = 500
	// FOV cone: 120 degrees, centered at angle 0
	guard.FOV.AngleStart = -math.Pi / 3  // -60 degrees
	guard.FOV.AngleEnd = math.Pi / 3     // +60 degrees
	interior.AddGuard(guard)

	// Player at angle ~54 degrees (at edge of 120-degree FOV but still in peripheral)
	// This should trigger peripheral detection
	playerPos := image.Pt(185, 60)

	UpdateGuardAI(guard, playerPos, nil, interior, nil, 0.016)

	if guard.State != GuardInvestigating && guard.State != GuardEngaging {
		t.Errorf("Guard state = %v, want GuardInvestigating or GuardEngaging", guard.State)
	}
	if interior.Alarm == AlarmQuiet {
		t.Errorf("Alarm should be raised, got %v", interior.Alarm)
	}
}

func TestGuardMoveTowardWaypoint(t *testing.T) {
	guard := NewGuard(0, 0)
	target := image.Pt(100, 0)
	guard.Speed = 100 // pixels/second

	initialX := guard.X
	guard.MoveTowardWaypoint(target, 1.0) // Move for 1 second

	if guard.X <= initialX {
		t.Errorf("Guard should move toward target, X = %v", guard.X)
	}
	if guard.X > 100 {
		t.Errorf("Guard should not overshoot, X = %v", guard.X)
	}
}

func TestGuardIsAtWaypoint(t *testing.T) {
	guard := NewGuard(100, 100)
	waypoint := image.Pt(100, 100)

	if !isAtWaypoint(guard, waypoint, 15) {
		t.Error("Guard should be at waypoint")
	}

	// Move guard slightly away
	guard.X += 20
	if isAtWaypoint(guard, waypoint, 15) {
		t.Error("Guard should not be at waypoint")
	}

	// Move within threshold
	guard.X -= 10
	if !isAtWaypoint(guard, waypoint, 15) {
		t.Error("Guard should be at waypoint within threshold")
	}
}

func TestGuardFireAccuracy(t *testing.T) {
	interior := MakeStore(image.Rect(0, 0, 200, 150))
	guard := NewGuard(100, 75)
	interior.AddGuard(guard)

	playerPos := image.Pt(110, 75) // Very close, high accuracy

	hitCount := 0
	for i := 0; i < 100; i++ {
		result := GuardFire(guard, playerPos, interior)
		if result.Hit {
			hitCount++
		}
	}

	// At close range, should hit most shots
	if hitCount < 50 {
		t.Errorf("Guard hit count = %d, expected > 50 at close range", hitCount)
	}
}

func TestGuardFireDamage(t *testing.T) {
	interior := MakeStore(image.Rect(0, 0, 200, 150))
	guard := NewGuard(100, 75)
	interior.AddGuard(guard)

	playerPos := image.Pt(110, 75)
	result := GuardFire(guard, playerPos, interior)

	if result.Damage != 20 {
		t.Errorf("Damage = %d, want 20", result.Damage)
	}
}

func TestHandleGuardsDamage(t *testing.T) {
	playerHP := 100.0
	fires := []GuardFireResult{
		{Hit: true, Damage: 20},
		{Hit: false, Damage: 20},
		{Hit: true, Damage: 20},
	}

	damage := HandleGuardsDamage(&playerHP, fires)

	if damage != 40 {
		t.Errorf("Total damage = %d, want 40", damage)
	}
	if playerHP != 60 {
		t.Errorf("Player HP = %f, want 60", playerHP)
	}
}

func TestGuardsReactToNoise(t *testing.T) {
	interior := MakeStore(image.Rect(0, 0, 200, 150))
	guard1 := NewGuard(50, 50)
	guard2 := NewGuard(300, 300) // Far away

	interior.AddGuard(guard1)
	interior.AddGuard(guard2)

	guard1.State = GuardIdle
	guard2.State = GuardIdle
	interior.Alarm = AlarmQuiet

	noisePos := image.Pt(60, 50)
	GuardsReactToNoise(interior.Guards, noisePos, 1.0, interior)

	if guard1.State != GuardAlerted {
		t.Errorf("Nearby guard state = %v, want GuardAlerted", guard1.State)
	}
	if guard2.State == GuardAlerted {
		t.Errorf("Distant guard should not be alerted, state = %v", guard2.State)
	}
	if interior.Alarm != AlarmSearching {
		t.Errorf("Alarm = %v, want AlarmSearching", interior.Alarm)
	}
}

func TestInitializeGuardPatrols(t *testing.T) {
	interior := MakeBank(image.Rect(0, 0, 400, 300))
	guards := interior.Guards

	// Manually add guards
	g1 := NewGuard(100, 100)
	g2 := NewGuard(100, 100) // Same initial position
	interior.Guards = append(interior.Guards, g1, g2)

	InitializeGuardPatrols(interior, nil)

	// Guards should have patrol routes
	for _, guard := range interior.Guards {
		if len(guard.Route) == 0 {
			t.Error("Guard should have patrol route after initialization")
		}
		if guard.State != GuardPatrolling {
			t.Errorf("Guard state = %v, want GuardPatrolling", guard.State)
		}
	}

	// Guards should be spread apart
	if len(interior.Guards) >= 2 {
		g1 := interior.Guards[len(guards)]
		g2 := interior.Guards[len(guards)+1]
		dx := g2.X - g1.X
		dy := g2.Y - g1.Y
		dist := math.Sqrt(dx*dx + dy*dy)
		if dist < 10 {
			t.Errorf("Guards too close after init: distance = %f", dist)
		}
	}
}

func TestGuardEngagingPursues(t *testing.T) {
	interior := MakeStore(image.Rect(0, 0, 200, 150))
	guard := NewGuard(100, 100)
	guard.State = GuardEngaging
	guard.FOV.Range = 500
	interior.AddGuard(guard)

	playerPos := image.Pt(150, 100) // Player moving away

	initialX := guard.X
	for i := 0; i < 5; i++ {
		UpdateGuardAI(guard, playerPos, nil, interior, nil, 0.016)
	}

	// Guard should move closer to player
	if guard.X <= initialX {
		t.Errorf("Engaging guard should pursue player, X changed from %f to %f", initialX, guard.X)
	}
}

func TestGuardAngleUpdate(t *testing.T) {
	guard := NewGuard(100, 100)
	target := image.Pt(200, 100)

	guard.MoveTowardWaypoint(target, 0.016)

	// Guard should face the target
	expectedAngle := 0.0 // Facing right
	if math.Abs(guard.Angle-expectedAngle) > 0.1 {
		t.Errorf("Guard angle = %f, want %f", guard.Angle, expectedAngle)
	}
}
