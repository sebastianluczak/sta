package drive

import (
	"image"
	"testing"
)

func TestRobberyIntegrationBegin(t *testing.T) {
	t.Run("initializes_robbery_state", func(t *testing.T) {
		ri := NewRobberyIntegration()
		interior := &Interior{
			Kind:   InteriorBank,
			Bounds: image.Rect(0, 0, 500, 500),
			Rooms:  []Room{},
			Guards: []*GuardState{},
			Alarm:  AlarmQuiet,
		}

		ri.BeginRobbery(interior)

		if !ri.IsActive {
			t.Errorf("IsActive = false, want true")
		}
		if ri.CurrentInterior != interior {
			t.Errorf("CurrentInterior not set correctly")
		}
		if ri.TimeInInterior != 0 {
			t.Errorf("TimeInInterior = %d, want 0", ri.TimeInInterior)
		}
		if ri.TotalLootValue != 0 {
			t.Errorf("TotalLootValue = %d, want 0", ri.TotalLootValue)
		}
		if len(ri.LootCarried) != 0 {
			t.Errorf("LootCarried len = %d, want 0", len(ri.LootCarried))
		}
		if ri.Alarm.Level != 0 {
			t.Errorf("Alarm.Level = %d, want 0", ri.Alarm.Level)
		}
	})
}

func TestRobberyIntegrationPickupLoot(t *testing.T) {
	tests := []struct {
		name       string
		isActive   bool
		interior   *Interior
		loot       *Loot
		shouldPass bool
	}{
		{
			name:     "pickup_when_active",
			isActive: true,
			interior: &Interior{
				Kind:   InteriorBank,
				Bounds: image.Rect(0, 0, 500, 500),
				Rooms:  []Room{},
				Guards: []*GuardState{},
				Alarm:  AlarmQuiet,
			},
			loot: &Loot{
				ID:     1,
				Type:   LootCash,
				Weight: 2.0,
				Value:  100,
			},
			shouldPass: true,
		},
		{
			name:       "refuse_when_inactive",
			isActive:   false,
			interior:   nil,
			loot:       &Loot{Type: LootCash, Weight: 2.0},
			shouldPass: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ri := NewRobberyIntegration()
			if tt.isActive {
				ri.BeginRobbery(tt.interior)
			}

			success := ri.TryPickupLoot(tt.loot)
			if success != tt.shouldPass {
				t.Errorf("TryPickupLoot() = %v, want %v", success, tt.shouldPass)
			}

			if tt.shouldPass {
				if ri.TotalLootValue != LootValue(tt.loot) {
					t.Errorf("TotalLootValue = %d, want %d", ri.TotalLootValue, LootValue(tt.loot))
				}
				if len(ri.LootCarried) != 1 {
					t.Errorf("LootCarried len = %d, want 1", len(ri.LootCarried))
				}
			}
		})
	}
}

func TestRobberyIntegrationDropLoot(t *testing.T) {
	t.Run("drop_single_loot", func(t *testing.T) {
		ri := NewRobberyIntegration()
		interior := &Interior{
			Kind:   InteriorBank,
			Bounds: image.Rect(0, 0, 500, 500),
			Rooms:  []Room{},
			Guards: []*GuardState{},
			Alarm:  AlarmQuiet,
		}
		ri.BeginRobbery(interior)

		loot := &Loot{
			ID:     1,
			Type:   LootCash,
			Weight: 2.0,
			Value:  100,
		}

		ri.TryPickupLoot(loot)
		ri.DropLoot(loot)

		if ri.TotalLootValue != 0 {
			t.Errorf("TotalLootValue = %d, want 0", ri.TotalLootValue)
		}
		if len(ri.LootCarried) != 0 {
			t.Errorf("LootCarried len = %d, want 0", len(ri.LootCarried))
		}
	})
}

func TestRobberyIntegrationDropAllLoot(t *testing.T) {
	t.Run("drop_all_loot", func(t *testing.T) {
		ri := NewRobberyIntegration()
		interior := &Interior{
			Kind:   InteriorBank,
			Bounds: image.Rect(0, 0, 500, 500),
			Rooms:  []Room{},
			Guards: []*GuardState{},
			Alarm:  AlarmQuiet,
		}
		ri.BeginRobbery(interior)

		loots := []*Loot{
			{ID: 1, Type: LootCash, Weight: 2.0, Value: 100},
			{ID: 2, Type: LootDocuments, Weight: 1.0, Value: 75},
			{ID: 3, Type: LootJewelry, Weight: 0.5, Value: 150},
		}

		for _, loot := range loots {
			ri.TryPickupLoot(loot)
		}

		expectedValue := 100 + 75 + 150
		if ri.TotalLootValue != expectedValue {
			t.Errorf("Before drop: TotalLootValue = %d, want %d", ri.TotalLootValue, expectedValue)
		}

		ri.DropAllLoot()

		if ri.TotalLootValue != 0 {
			t.Errorf("After drop: TotalLootValue = %d, want 0", ri.TotalLootValue)
		}
		if len(ri.LootCarried) != 0 {
			t.Errorf("After drop: LootCarried len = %d, want 0", len(ri.LootCarried))
		}
	})
}

func TestRobberyIntegrationAlarmUpdate(t *testing.T) {
	tests := []struct {
		name           string
		triggers       []RobberyTrigger
		wantStarted    bool
		wantAlertLevel int
	}{
		{
			name:           "guard_spotted_no_start",
			triggers:       []RobberyTrigger{TriggerGuardSpotted},
			wantStarted:    false,
			wantAlertLevel: 1,
		},
		{
			name:           "guard_shot_starts_robbery",
			triggers:       []RobberyTrigger{TriggerGuardShot},
			wantStarted:    true,
			wantAlertLevel: 2,
		},
		{
			name:           "alarm_button_starts_robbery",
			triggers:       []RobberyTrigger{TriggerAlarmButton},
			wantStarted:    true,
			wantAlertLevel: 2,
		},
		{
			name:           "vault_breach_starts_robbery",
			triggers:       []RobberyTrigger{TriggerVaultBreach},
			wantStarted:    true,
			wantAlertLevel: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ri := NewRobberyIntegration()
			interior := &Interior{
				Kind:   InteriorBank,
				Bounds: image.Rect(0, 0, 500, 500),
				Rooms:  []Room{},
				Guards: []*GuardState{},
				Alarm:  AlarmQuiet,
			}
			ri.BeginRobbery(interior)

			for _, trigger := range tt.triggers {
				ri.UpdateAlarm(trigger)
			}

			if ri.RobberyStarted != tt.wantStarted {
				t.Errorf("RobberyStarted = %v, want %v", ri.RobberyStarted, tt.wantStarted)
			}
			if ri.Alarm.Level != tt.wantAlertLevel {
				t.Errorf("Alarm.Level = %d, want %d", ri.Alarm.Level, tt.wantAlertLevel)
			}
		})
	}
}

func TestRobberyIntegrationUpdateTick(t *testing.T) {
	t.Run("advances_timers", func(t *testing.T) {
		ri := NewRobberyIntegration()
		interior := &Interior{
			Kind:   InteriorBank,
			Bounds: image.Rect(0, 0, 500, 500),
			Rooms:  []Room{},
			Guards: []*GuardState{},
			Alarm:  AlarmQuiet,
		}
		ri.BeginRobbery(interior)

		for i := 0; i < 10; i++ {
			ri.UpdateRobberyTick()
		}

		if ri.TimeInInterior != 10 {
			t.Errorf("TimeInInterior = %d, want 10", ri.TimeInInterior)
		}
		if ri.Alarm.Ticks != 10 {
			t.Errorf("Alarm.Ticks = %d, want 10", ri.Alarm.Ticks)
		}
	})

	t.Run("decrement_police_arrival", func(t *testing.T) {
		ri := NewRobberyIntegration()
		interior := &Interior{
			Kind:   InteriorBank,
			Bounds: image.Rect(0, 0, 500, 500),
			Rooms:  []Room{},
			Guards: []*GuardState{},
			Alarm:  AlarmQuiet,
		}
		ri.BeginRobbery(interior)
		ri.UpdateAlarm(TriggerGuardShot) // Triggers police

		initialArrival := ri.Alarm.PoliceArrival
		for i := 0; i < 50; i++ {
			ri.UpdateRobberyTick()
		}

		if ri.Alarm.PoliceArrival >= initialArrival {
			t.Errorf("PoliceArrival not decremented")
		}
	})
}

func TestRobberyIntegrationIsPlayerCaught(t *testing.T) {
	tests := []struct {
		name       string
		policeIn   bool
		arrivalTicks int64
		lockdown   bool
		wantCaught bool
	}{
		{
			name:       "not_caught_no_police",
			policeIn:   false,
			arrivalTicks: 100,
			lockdown:   false,
			wantCaught: false,
		},
		{
			name:       "not_caught_police_incoming",
			policeIn:   true,
			arrivalTicks: 100,
			lockdown:   false,
			wantCaught: false,
		},
		{
			name:       "caught_police_arrived",
			policeIn:   true,
			arrivalTicks: 0,
			lockdown:   false,
			wantCaught: true,
		},
		{
			name:       "caught_lockdown",
			policeIn:   false,
			arrivalTicks: 100,
			lockdown:   true,
			wantCaught: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ri := NewRobberyIntegration()
			ri.IsActive = true
			ri.Alarm.PoliceInbound = tt.policeIn
			ri.Alarm.PoliceArrival = tt.arrivalTicks
			ri.Alarm.LockdownActive = tt.lockdown

			caught := ri.IsPlayerCaught()
			if caught != tt.wantCaught {
				t.Errorf("IsPlayerCaught() = %v, want %v", caught, tt.wantCaught)
			}
		})
	}
}

func TestRobberyIntegrationGetSpeedPenalty(t *testing.T) {
	t.Run("returns_penalty_from_capacity", func(t *testing.T) {
		ri := NewRobberyIntegration()
		ri.CarryCapacity.CurrentWeight = 25.0
		ri.CarryCapacity.MaxWeight = 50.0
		ri.CarryCapacity.updateSpeedPenalty()

		penalty := ri.GetCurrentSpeedPenalty()
		if penalty < 0.79 || penalty > 0.81 {
			t.Errorf("GetCurrentSpeedPenalty() = %f, want ~0.80", penalty)
		}
	})
}

func TestRobberyIntegrationCompleteRobbery(t *testing.T) {
	t.Run("returns_loot_value_and_time", func(t *testing.T) {
		ri := NewRobberyIntegration()
		interior := &Interior{
			Kind:   InteriorBank,
			Bounds: image.Rect(0, 0, 500, 500),
			Rooms:  []Room{},
			Guards: []*GuardState{},
			Alarm:  AlarmQuiet,
		}
		ri.BeginRobbery(interior)

		loot := &Loot{ID: 1, Type: LootCash, Weight: 2.0, Value: 100}
		ri.TryPickupLoot(loot)

		for i := 0; i < 60; i++ {
			ri.UpdateRobberyTick()
		}

		value, time := ri.CompleteRobbery()

		if value != 100 {
			t.Errorf("Loot value = %d, want 100", value)
		}
		if time != 60 {
			t.Errorf("Time spent = %d, want 60", time)
		}
		if ri.IsActive {
			t.Errorf("IsActive = true, want false")
		}
		if !ri.EscapeSuccessful {
			t.Errorf("EscapeSuccessful = false, want true")
		}
	})
}

func TestRobberyIntegrationAbandonRobbery(t *testing.T) {
	t.Run("drops_loot_and_marks_failed", func(t *testing.T) {
		ri := NewRobberyIntegration()
		interior := &Interior{
			Kind:   InteriorBank,
			Bounds: image.Rect(0, 0, 500, 500),
			Rooms:  []Room{},
			Guards: []*GuardState{},
			Alarm:  AlarmQuiet,
		}
		ri.BeginRobbery(interior)

		loot := &Loot{ID: 1, Type: LootCash, Weight: 2.0, Value: 100}
		ri.TryPickupLoot(loot)

		ri.AbandonRobbery()

		if ri.IsActive {
			t.Errorf("IsActive = true, want false")
		}
		if ri.EscapeSuccessful {
			t.Errorf("EscapeSuccessful = true, want false")
		}
		if ri.TotalLootValue != 0 {
			t.Errorf("TotalLootValue = %d, want 0", ri.TotalLootValue)
		}
	})
}
