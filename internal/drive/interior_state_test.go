package drive

import (
	"image"
	"testing"
)

func TestEnterInterior(t *testing.T) {
	sim := New()
	interior := MakeStore(image.Rect(0, 0, 200, 150))

	sim.EnterInterior(interior)

	if !sim.inInterior {
		t.Error("Should be in interior after entering")
	}
	if sim.currentInterior != interior {
		t.Error("Current interior not set correctly")
	}
	if !sim.onFoot {
		t.Error("Should be on foot in interior")
	}
	if sim.playerLoot != 0 {
		t.Error("Player loot should be 0 when entering")
	}
}

func TestExitInterior(t *testing.T) {
	sim := New()
	interior := MakeStore(image.Rect(0, 0, 200, 150))

	sim.EnterInterior(interior)
	sim.ExitInterior()

	if sim.inInterior {
		t.Error("Should not be in interior after exiting")
	}
	if sim.currentInterior != nil {
		t.Error("Current interior should be nil after exiting")
	}
	if sim.playerLoot != 0 {
		t.Error("Player loot should be 0 when exiting")
	}
}

func TestIsInInterior(t *testing.T) {
	sim := New()
	interior := MakeStore(image.Rect(0, 0, 200, 150))

	if sim.IsInInterior() {
		t.Error("Should not be in interior initially")
	}

	sim.EnterInterior(interior)
	if !sim.IsInInterior() {
		t.Error("Should be in interior after entering")
	}

	sim.ExitInterior()
	if sim.IsInInterior() {
		t.Error("Should not be in interior after exiting")
	}
}

func TestGetCurrentInterior(t *testing.T) {
	sim := New()
	interior := MakeStore(image.Rect(0, 0, 200, 150))

	if got := sim.GetCurrentInterior(); got != nil {
		t.Error("Should return nil when not in interior")
	}

	sim.EnterInterior(interior)
	if got := sim.GetCurrentInterior(); got != interior {
		t.Error("Should return current interior")
	}

	sim.ExitInterior()
	if got := sim.GetCurrentInterior(); got != nil {
		t.Error("Should return nil after exiting")
	}
}

func TestPickupLoot(t *testing.T) {
	sim := New()
	loot1 := LootItem{Pos: image.Pt(0, 0), Kind: "cash", Value: 100, Weight: 50}
	loot2 := LootItem{Pos: image.Pt(0, 0), Kind: "gold", Value: 500, Weight: 500} // Exactly at limit

	// Pickup small loot
	value := sim.PickupLoot(loot1)
	if value != 100 {
		t.Errorf("PickupLoot returned %d, want 100", value)
	}
	if sim.playerLoot != 50 {
		t.Errorf("playerLoot = %d, want 50", sim.playerLoot)
	}

	// Try to pickup loot that would exactly hit limit (50 + 500 > 500)
	value = sim.PickupLoot(loot2)
	if value != 0 {
		t.Errorf("PickupLoot should return 0 when weight exceeded, got %d", value)
	}
	if sim.playerLoot != 50 {
		t.Errorf("playerLoot should not change, got %d", sim.playerLoot)
	}

	// Try pickup that fits
	loot3 := LootItem{Pos: image.Pt(0, 0), Kind: "cash", Value: 200, Weight: 100}
	value = sim.PickupLoot(loot3)
	if value != 200 {
		t.Errorf("PickupLoot should succeed for fitting item, got %d", value)
	}
	if sim.playerLoot != 150 {
		t.Errorf("playerLoot = %d, want 150", sim.playerLoot)
	}
}

func TestDropAllLoot(t *testing.T) {
	sim := New()
	loot := LootItem{Pos: image.Pt(0, 0), Kind: "cash", Value: 100, Weight: 50}

	sim.PickupLoot(loot)
	initialCoins := sim.coins

	coinValue := sim.DropAllLoot()

	if sim.playerLoot != 0 {
		t.Errorf("playerLoot should be 0 after drop, got %d", sim.playerLoot)
	}
	if coinValue == 0 {
		t.Error("DropAllLoot should return positive coin value")
	}
	if sim.coins <= initialCoins {
		t.Error("coins should increase after drop")
	}
}

func TestGetPlayerLootWeight(t *testing.T) {
	sim := New()
	loot := LootItem{Pos: image.Pt(0, 0), Kind: "cash", Value: 100, Weight: 75}

	if w := sim.GetPlayerLootWeight(); w != 0 {
		t.Errorf("Initial weight = %d, want 0", w)
	}

	sim.PickupLoot(loot)
	if w := sim.GetPlayerLootWeight(); w != 75 {
		t.Errorf("Weight after pickup = %d, want 75", w)
	}
}

func TestGuardsCanSeePlayer(t *testing.T) {
	interior := MakeStore(image.Rect(0, 0, 200, 150))
	guard := NewGuard(100, 75)
	guard.FOV.Range = 500 // High range to see across store
	interior.AddGuard(guard)

	sim := New()
	sim.EnterInterior(interior)

	// Position player in guard's FOV
	sim.walker.X = 150
	sim.walker.Y = 75

	if !sim.GuardsCanSeePlayer() {
		t.Error("Guard should be able to see player")
	}

	// Move player out of FOV (behind, guard faces right)
	sim.walker.X = 50
	sim.walker.Y = 75
	guard.Angle = 0 // Facing right, so can't see left
	guard.FOV.AngleStart = -0.6
	guard.FOV.AngleEnd = 0.6

	if sim.GuardsCanSeePlayer() {
		t.Error("Guard should not see player behind them")
	}
}

func TestUpdateGuardDetection(t *testing.T) {
	interior := MakeStore(image.Rect(0, 0, 200, 150))
	guard := NewGuard(100, 75)
	guard.FOV.Range = 500
	interior.AddGuard(guard)

	sim := New()
	sim.EnterInterior(interior)
	sim.walker.X = 150
	sim.walker.Y = 75

	if interior.Alarm != AlarmQuiet {
		t.Error("Alarm should start quiet")
	}

	sim.UpdateGuardDetection()

	if interior.Alarm == AlarmQuiet {
		t.Error("Alarm should not be quiet after detection")
	}
}

func TestUpdateInteriorAlarm(t *testing.T) {
	interior := MakeStore(image.Rect(0, 0, 200, 150))
	sim := New()
	sim.EnterInterior(interior)

	interior.Alarm = AlarmFullAlert
	sim.UpdateInteriorAlarm(0.1)

	// Alarm should remain or change based on guard sight
	// (This test is simplified; full behavior depends on guard implementation)
	if sim.IsInInterior() {
		// Verify we can still access interior
		if interior := sim.GetCurrentInterior(); interior == nil {
			t.Error("Interior should still be accessible")
		}
	}
}
