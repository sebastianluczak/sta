package drive

import (
	"image"
	"testing"
)

func TestCarryCapacityPickup(t *testing.T) {
	tests := []struct {
		name       string
		capacity   *CarryCapacity
		loot       *Loot
		shouldPass bool
		want       CarryCapacity
	}{
		{
			name:     "empty_capacity_pickup_cash",
			capacity: NewCarryCapacity(),
			loot: &Loot{
				ID:     1,
				Type:   LootCash,
				Weight: 2.0,
				Value:  100,
			},
			shouldPass: true,
			want: CarryCapacity{
				MaxWeight:     50.0,
				CurrentWeight: 2.0,
				NumberOfItems: 1,
				MaxItems:      5,
			},
		},
		{
			name:     "refuse_exceeds_weight",
			capacity: &CarryCapacity{MaxWeight: 10, CurrentWeight: 9, NumberOfItems: 1},
			loot: &Loot{
				ID:     2,
				Type:   LootElectronics,
				Weight: 5.0,
				Value:  200,
			},
			shouldPass: false,
		},
		{
			name:     "refuse_exceeds_max_items",
			capacity: &CarryCapacity{MaxWeight: 50, CurrentWeight: 10, NumberOfItems: 5, MaxItems: 5},
			loot: &Loot{
				ID:     3,
				Type:   LootJewelry,
				Weight: 0.5,
				Value:  150,
			},
			shouldPass: false,
		},
		{
			name:     "accept_at_capacity_limit",
			capacity: &CarryCapacity{MaxWeight: 50, CurrentWeight: 48, NumberOfItems: 4, MaxItems: 5},
			loot: &Loot{
				ID:     4,
				Type:   LootDocuments,
				Weight: 2.0,
				Value:  75,
			},
			shouldPass: true,
		},
		{
			name:     "refuse_exactly_at_max_weight",
			capacity: &CarryCapacity{MaxWeight: 50, CurrentWeight: 50, NumberOfItems: 4, MaxItems: 5},
			loot: &Loot{
				ID:     5,
				Type:   LootCash,
				Weight: 1.0,
				Value:  100,
			},
			shouldPass: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			before := tt.capacity.CurrentWeight
			beforeItems := tt.capacity.NumberOfItems
			canPickup := tt.capacity.CanPickup(tt.loot)

			if canPickup != tt.shouldPass {
				t.Errorf("CanPickup() = %v, want %v", canPickup, tt.shouldPass)
			}

			if tt.shouldPass {
				tt.capacity.Pickup(tt.loot)
				if tt.capacity.CurrentWeight != before+tt.loot.Weight {
					t.Errorf("After pickup, weight = %f, want %f", tt.capacity.CurrentWeight, before+tt.loot.Weight)
				}
				if tt.capacity.NumberOfItems != beforeItems+1 {
					t.Errorf("After pickup, items = %d, want %d", tt.capacity.NumberOfItems, beforeItems+1)
				}
			}
		})
	}
}

func TestCarryCapacityDrop(t *testing.T) {
	tests := []struct {
		name     string
		capacity *CarryCapacity
		loot     *Loot
		want     CarryCapacity
	}{
		{
			name: "drop_single_item",
			capacity: &CarryCapacity{
				MaxWeight:     50.0,
				CurrentWeight: 5.0,
				NumberOfItems: 2,
				MaxItems:      5,
			},
			loot: &Loot{ID: 1, Weight: 2.0},
			want: CarryCapacity{
				MaxWeight:     50.0,
				CurrentWeight: 3.0,
				NumberOfItems: 1,
				MaxItems:      5,
			},
		},
		{
			name: "drop_last_item",
			capacity: &CarryCapacity{
				MaxWeight:     50.0,
				CurrentWeight: 2.0,
				NumberOfItems: 1,
				MaxItems:      5,
			},
			loot: &Loot{ID: 1, Weight: 2.0},
			want: CarryCapacity{
				MaxWeight:     50.0,
				CurrentWeight: 0.0,
				NumberOfItems: 0,
				MaxItems:      5,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.capacity.Drop(tt.loot)
			if tt.capacity.CurrentWeight != tt.want.CurrentWeight {
				t.Errorf("After drop, weight = %f, want %f", tt.capacity.CurrentWeight, tt.want.CurrentWeight)
			}
			if tt.capacity.NumberOfItems != tt.want.NumberOfItems {
				t.Errorf("After drop, items = %d, want %d", tt.capacity.NumberOfItems, tt.want.NumberOfItems)
			}
		})
	}
}

func TestSpeedPenaltyCalculation(t *testing.T) {
	tests := []struct {
		name           string
		currentWeight  float64
		maxWeight      float64
		wantPenalty    float64
		toleranceRange float64
	}{
		{
			name:          "no_weight_no_penalty",
			currentWeight: 0,
			maxWeight:     50,
			wantPenalty:   1.0,
			toleranceRange: 0.01,
		},
		{
			name:          "half_load_penalty",
			currentWeight: 25,
			maxWeight:     50,
			wantPenalty:   0.85,
			toleranceRange: 0.02,
		},
		{
			name:          "full_load_max_penalty",
			currentWeight: 50,
			maxWeight:     50,
			wantPenalty:   0.6,
			toleranceRange: 0.01,
		},
		{
			name:          "quarter_load",
			currentWeight: 12.5,
			maxWeight:     50,
			wantPenalty:   0.9,
			toleranceRange: 0.01,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cc := &CarryCapacity{
				MaxWeight:     tt.maxWeight,
				CurrentWeight: tt.currentWeight,
			}
			cc.updateSpeedPenalty()
			if diff := cc.SpeedPenalty - tt.wantPenalty; diff < -tt.toleranceRange || diff > tt.toleranceRange {
				t.Errorf("SpeedPenalty = %f, want ~%f", cc.SpeedPenalty, tt.wantPenalty)
			}
		})
	}
}

func TestAlarmEscalation(t *testing.T) {
	tests := []struct {
		name         string
		triggers     []RobberyTrigger
		wantLevel    int
		wantPolice   bool
		wantResponse bool
	}{
		{
			name:       "no_triggers",
			triggers:   []RobberyTrigger{},
			wantLevel:  0,
			wantPolice: false,
		},
		{
			name:       "guard_spotted_raises_suspicion",
			triggers:   []RobberyTrigger{TriggerGuardSpotted},
			wantLevel:  1,
			wantPolice: false,
		},
		{
			name:       "guard_shot_raises_alarm",
			triggers:   []RobberyTrigger{TriggerGuardShot},
			wantLevel:  2,
			wantPolice: true,
		},
		{
			name:       "alarm_button_max_alert",
			triggers:   []RobberyTrigger{TriggerAlarmButton},
			wantLevel:  2,
			wantPolice: true,
		},
		{
			name:       "vault_breach_fastest_response",
			triggers:   []RobberyTrigger{TriggerVaultBreach},
			wantLevel:  2,
			wantPolice: true,
		},
		{
			name:       "guard_killed_response",
			triggers:   []RobberyTrigger{TriggerGuardKilled},
			wantLevel:  2,
			wantPolice: false,
			wantResponse: true,
		},
		{
			name:       "multiple_triggers_max",
			triggers:   []RobberyTrigger{TriggerGuardSpotted, TriggerGuardShot, TriggerGuardKilled},
			wantLevel:  2,
			wantPolice: true,
			wantResponse: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ae := NewAlarmEscalation()
			for _, trigger := range tt.triggers {
				ae.RecordTrigger(trigger)
			}

			if ae.Level != tt.wantLevel {
				t.Errorf("Alarm level = %d, want %d", ae.Level, tt.wantLevel)
			}
			if ae.PoliceInbound != tt.wantPolice {
				t.Errorf("Police inbound = %v, want %v", ae.PoliceInbound, tt.wantPolice)
			}
			if tt.wantResponse && !ae.GuardResponse {
				t.Errorf("Guard response = %v, want true", ae.GuardResponse)
			}
		})
	}
}

func TestAlarmPoliceArrivalTime(t *testing.T) {
	tests := []struct {
		name        string
		triggers    []RobberyTrigger
		minArrival  int64
		maxArrival  int64
	}{
		{
			name:       "guard_shot_standard_arrival",
			triggers:   []RobberyTrigger{TriggerGuardShot},
			minArrival: 250,
			maxArrival: 350,
		},
		{
			name:       "vault_breach_fastest_arrival",
			triggers:   []RobberyTrigger{TriggerVaultBreach},
			minArrival: 150,
			maxArrival: 250,
		},
		{
			name:       "loud_weapon_accelerates_arrival",
			triggers:   []RobberyTrigger{TriggerGuardShot, TriggerLoudWeapon},
			minArrival: 100,
			maxArrival: 250,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ae := NewAlarmEscalation()
			for _, trigger := range tt.triggers {
				ae.RecordTrigger(trigger)
			}

			if ae.PoliceArrival < tt.minArrival || ae.PoliceArrival > tt.maxArrival {
				t.Errorf("Police arrival = %d ticks, want %d-%d", ae.PoliceArrival, tt.minArrival, tt.maxArrival)
			}
		})
	}
}

func TestVerifyEscapeBasic(t *testing.T) {
	tests := []struct {
		name           string
		setupInterior  func() *Interior
		playerPos      image.Point
		carriedLoot    *CarryCapacity
		wantCanEscape  bool
		wantPathClear  bool
	}{
		{
			name: "empty_interior_escape_clear",
			setupInterior: func() *Interior {
				interior := &Interior{
					Kind:   InteriorBank,
					Bounds: image.Rect(0, 0, 500, 500),
					Rooms: []Room{
						{
							Bounds: image.Rect(0, 0, 500, 500),
							Kind:   RoomMainHall,
							Doors: []*Door{
								{
									Bounds: image.Rect(100, 100, 120, 120),
									State:  DoorOpen,
								},
							},
						},
					},
					Guards: []*GuardState{},
					Alarm:  AlarmQuiet,
				}
				return interior
			},
			playerPos:     image.Point{X: 0, Y: 0},
			carriedLoot:   NewCarryCapacity(),
			wantCanEscape: true,
			wantPathClear: true,
		},
		{
			name: "exit_blocked_by_guard",
			setupInterior: func() *Interior {
				interior := &Interior{
					Kind:   InteriorBank,
					Bounds: image.Rect(0, 0, 500, 500),
					Rooms: []Room{
						{
							Bounds: image.Rect(0, 0, 500, 500),
							Kind:   RoomMainHall,
							Doors: []*Door{
								{
									Bounds: image.Rect(100, 100, 120, 120),
									State:  DoorOpen,
								},
							},
						},
					},
					Guards: []*GuardState{
						{
							X:      95,
							Y:      95,
							Health: 100,
						},
					},
					Alarm: AlarmQuiet,
				}
				return interior
			},
			playerPos:     image.Point{X: 0, Y: 0},
			carriedLoot:   NewCarryCapacity(),
			wantCanEscape: false,
			wantPathClear: false,
		},
		{
			name: "exit_door_closed_cannot_escape",
			setupInterior: func() *Interior {
				interior := &Interior{
					Kind:   InteriorBank,
					Bounds: image.Rect(0, 0, 500, 500),
					Rooms: []Room{
						{
							Bounds: image.Rect(0, 0, 500, 500),
							Kind:   RoomMainHall,
							Doors: []*Door{
								{
									Bounds: image.Rect(100, 100, 120, 120),
									State:  DoorClosed,
								},
							},
						},
					},
					Guards: []*GuardState{},
					Alarm:  AlarmQuiet,
				}
				return interior
			},
			playerPos:     image.Point{X: 0, Y: 0},
			carriedLoot:   NewCarryCapacity(),
			wantCanEscape: false,
			wantPathClear: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			interior := tt.setupInterior()
			ev := VerifyEscape(interior, tt.playerPos, tt.carriedLoot)

			if ev.CanEscape != tt.wantCanEscape {
				t.Errorf("CanEscape = %v, want %v", ev.CanEscape, tt.wantCanEscape)
			}
			if ev.PathClear != tt.wantPathClear {
				t.Errorf("PathClear = %v, want %v", ev.PathClear, tt.wantPathClear)
			}
		})
	}
}

func TestVerifyEscapeWithLoot(t *testing.T) {
	tests := []struct {
		name        string
		currentLoad float64
		maxLoad     float64
		distance    int
		wantTime    int64
		tolerance   int64
	}{
		{
			name:        "no_load_fast_escape",
			currentLoad: 0,
			maxLoad:     50,
			distance:    260,
			wantTime:    2,
			tolerance:   1,
		},
		{
			name:        "half_load_slower_escape",
			currentLoad: 25,
			maxLoad:     50,
			distance:    260,
			wantTime:    3,
			tolerance:   1,
		},
		{
			name:        "full_load_slowest_escape",
			currentLoad: 50,
			maxLoad:     50,
			distance:    260,
			wantTime:    4,
			tolerance:   1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			interior := &Interior{
				Kind:   InteriorBank,
				Bounds: image.Rect(0, 0, 500, 500),
				Rooms: []Room{
					{
						Bounds: image.Rect(0, 0, 500, 500),
						Kind:   RoomMainHall,
						Doors: []*Door{
							{
								Bounds: image.Rect(260, 0, 280, 20),
								State:  DoorOpen,
							},
						},
					},
				},
				Guards: []*GuardState{},
				Alarm:  AlarmQuiet,
			}

			capacity := &CarryCapacity{
				MaxWeight:     tt.maxLoad,
				CurrentWeight: tt.currentLoad,
			}
			capacity.updateSpeedPenalty()

			ev := VerifyEscape(interior, image.Point{X: 0, Y: 0}, capacity)

			if diff := ev.EstimatedEscapeTime - tt.wantTime; diff < -tt.tolerance || diff > tt.tolerance {
				t.Errorf("EstimatedEscapeTime = %d, want ~%d", ev.EstimatedEscapeTime, tt.wantTime)
			}
		})
	}
}

func TestIsLootInPlayerReach(t *testing.T) {
	tests := []struct {
		name     string
		player   image.Point
		loot     image.Point
		distance int
		inReach  bool
	}{
		{
			name:     "right_on_player",
			player:   image.Point{X: 0, Y: 0},
			loot:     image.Point{X: 0, Y: 0},
			inReach:  true,
		},
		{
			name:     "at_20px_boundary",
			player:   image.Point{X: 0, Y: 0},
			loot:     image.Point{X: 20, Y: 0},
			inReach:  true,
		},
		{
			name:     "just_beyond_20px",
			player:   image.Point{X: 0, Y: 0},
			loot:     image.Point{X: 21, Y: 0},
			inReach:  false,
		},
		{
			name:     "diagonal_in_reach",
			player:   image.Point{X: 0, Y: 0},
			loot:     image.Point{X: 14, Y: 14},
			inReach:  true,
		},
		{
			name:     "diagonal_out_of_reach",
			player:   image.Point{X: 0, Y: 0},
			loot:     image.Point{X: 15, Y: 15},
			inReach:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			inReach := IsLootInPlayerReach(tt.player, tt.loot)
			if inReach != tt.inReach {
				t.Errorf("IsLootInPlayerReach() = %v, want %v", inReach, tt.inReach)
			}
		})
	}
}

func TestLootValueAndWeight(t *testing.T) {
	tests := []struct {
		name       string
		lootType   LootType
		wantValue  int
		wantWeight float64
	}{
		{
			name:       "cash",
			lootType:   LootCash,
			wantValue:  100,
			wantWeight: 2.0,
		},
		{
			name:       "documents",
			lootType:   LootDocuments,
			wantValue:  75,
			wantWeight: 1.0,
		},
		{
			name:       "jewelry",
			lootType:   LootJewelry,
			wantValue:  150,
			wantWeight: 0.5,
		},
		{
			name:       "electronics",
			lootType:   LootElectronics,
			wantValue:  200,
			wantWeight: 5.0,
		},
		{
			name:       "weapon",
			lootType:   LootWeapon,
			wantValue:  50,
			wantWeight: 3.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			loot := &Loot{Type: tt.lootType}
			if value := LootValue(loot); value != tt.wantValue {
				t.Errorf("LootValue() = %d, want %d", value, tt.wantValue)
			}
			if weight := LootWeight(loot); weight != tt.wantWeight {
				t.Errorf("LootWeight() = %f, want %f", weight, tt.wantWeight)
			}
		})
	}
}

func TestLootPickupMultipleItems(t *testing.T) {
	t.Run("pickup_sequence_respects_limits", func(t *testing.T) {
		cc := NewCarryCapacity()
		loots := []*Loot{
			{ID: 1, Type: LootCash, Weight: 2.0},
			{ID: 2, Type: LootDocuments, Weight: 1.0},
			{ID: 3, Type: LootJewelry, Weight: 0.5},
			{ID: 4, Type: LootElectronics, Weight: 5.0},
			{ID: 5, Type: LootWeapon, Weight: 3.0},
		}

		expectedItems := 0
		expectedWeight := 0.0

		for i, loot := range loots {
			if cc.CanPickup(loot) {
				cc.Pickup(loot)
				expectedItems++
				expectedWeight += loot.Weight
			}

			if cc.NumberOfItems != expectedItems {
				t.Errorf("After pickup %d: items = %d, want %d", i+1, cc.NumberOfItems, expectedItems)
			}
			if diff := cc.CurrentWeight - expectedWeight; diff < -0.01 || diff > 0.01 {
				t.Errorf("After pickup %d: weight = %f, want %f", i+1, cc.CurrentWeight, expectedWeight)
			}
		}

		// Should have picked up 4 items (total weight ~8.5, within 50 limit)
		// 5th item (3.0) would bring total to 11.5, still within limit, but max items is 5
		if expectedItems < 4 {
			t.Errorf("Expected to pick up at least 4 items, got %d", expectedItems)
		}
	})
}
