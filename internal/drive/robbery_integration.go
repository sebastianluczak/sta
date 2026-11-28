package drive

import "image"

// RobberyIntegration tracks robbery state within the active Simulation
type RobberyIntegration struct {
	IsActive          bool              // Player is currently in interior
	CurrentInterior   *Interior         // The interior the player is exploring
	CarryCapacity     *CarryCapacity    // Player's carrying limits
	Alarm             *AlarmEscalation  // Interior alarm state
	LootCarried       []*Loot           // Loot items the player has picked up
	TimeInInterior    int64             // Ticks since entering interior
	RobberyStarted    bool              // Player committed to robbery (triggered alarm or stole)
	EscapeSuccessful  bool              // Player successfully exited with loot
	TotalLootValue    int               // Total value of loot currently held
	GuardsAlerted     int               // Count of guards actively chasing player
}

// NewRobberyIntegration creates a new robbery integration tracker
func NewRobberyIntegration() *RobberyIntegration {
	return &RobberyIntegration{
		IsActive:         false,
		CurrentInterior:  nil,
		CarryCapacity:    NewCarryCapacity(),
		Alarm:            NewAlarmEscalation(),
		LootCarried:      []*Loot{},
		TimeInInterior:   0,
		RobberyStarted:   false,
		EscapeSuccessful: false,
		TotalLootValue:   0,
		GuardsAlerted:    0,
	}
}

// BeginRobbery initializes robbery tracking for an interior
func (ri *RobberyIntegration) BeginRobbery(interior *Interior) {
	ri.IsActive = true
	ri.CurrentInterior = interior
	ri.TimeInInterior = 0
	ri.LootCarried = []*Loot{}
	ri.TotalLootValue = 0
	ri.Alarm = NewAlarmEscalation()
	ri.RobberyStarted = false
	ri.EscapeSuccessful = false
	ri.GuardsAlerted = 0
}

// TryPickupLoot attempts to pick up an item from the interior
func (ri *RobberyIntegration) TryPickupLoot(loot *Loot) bool {
	if !ri.IsActive || ri.CurrentInterior == nil {
		return false
	}

	if !ri.CarryCapacity.CanPickup(loot) {
		return false
	}

	ri.CarryCapacity.Pickup(loot)
	ri.LootCarried = append(ri.LootCarried, loot)
	ri.TotalLootValue += LootValue(loot)

	// Picking up items doesn't necessarily trigger alarm, but breaking/entering vault does
	return true
}

// DropLoot removes loot from player's carrying capacity
func (ri *RobberyIntegration) DropLoot(loot *Loot) {
	ri.CarryCapacity.Drop(loot)
	ri.TotalLootValue -= LootValue(loot)

	// Remove from carried list
	for i, l := range ri.LootCarried {
		if l == loot {
			ri.LootCarried = append(ri.LootCarried[:i], ri.LootCarried[i+1:]...)
			break
		}
	}
}

// DropAllLoot abandons all current loot
func (ri *RobberyIntegration) DropAllLoot() {
	for _, loot := range ri.LootCarried {
		ri.CarryCapacity.Drop(loot)
	}
	ri.LootCarried = []*Loot{}
	ri.TotalLootValue = 0
}

// UpdateAlarm processes an alarm trigger and escalates response
func (ri *RobberyIntegration) UpdateAlarm(trigger RobberyTrigger) {
	ri.Alarm.RecordTrigger(trigger)

	// Mark robbery as started on certain triggers
	switch trigger {
	case TriggerGuardShot, TriggerAlarmButton, TriggerVaultBreach:
		ri.RobberyStarted = true
	}

	// Update guard alert count based on alarm level
	if ri.Alarm.Level >= 2 {
		ri.GuardsAlerted = len(ri.CurrentInterior.Guards)
	}
}

// GetCurrentSpeedPenalty returns the speed multiplier based on carried load
func (ri *RobberyIntegration) GetCurrentSpeedPenalty() float64 {
	if ri.CarryCapacity == nil {
		return 1.0
	}
	return ri.CarryCapacity.SpeedPenalty
}

// IsPlayerCaught checks if player can still escape or if alarm is too severe
func (ri *RobberyIntegration) IsPlayerCaught() bool {
	// Caught if police are inbound and player hasn't escaped
	if ri.Alarm.PoliceInbound && ri.Alarm.PoliceArrival <= 0 {
		return true
	}

	// Or if lockdown is active
	if ri.Alarm.LockdownActive {
		return true
	}

	return false
}

// UpdateRobberyTick advances the robbery timer and checks escalations
func (ri *RobberyIntegration) UpdateRobberyTick() {
	if !ri.IsActive {
		return
	}

	ri.TimeInInterior++
	ri.Alarm.Ticks++

	// Decrement police arrival timer
	if ri.Alarm.PoliceInbound && ri.Alarm.PoliceArrival > 0 {
		ri.Alarm.PoliceArrival--
	}

	// Police spawn at world when arrival timer reaches 0
	if ri.Alarm.PoliceInbound && ri.Alarm.PoliceArrival == 0 {
		ri.Alarm.PoliceArrival = -1 // Mark as spawned
	}

	// Trigger lockdown if police arrive and player still inside
	if ri.Alarm.PoliceArrival < 0 && !ri.EscapeSuccessful {
		ri.Alarm.LockdownActive = true
	}

	// Optional: reduce alarm if no triggers for extended period
	if ri.Alarm.Level > 0 && ri.TimeInInterior%300 == 0 { // Every 5 seconds
		if ri.Alarm.TriggerCount < 2 {
			ri.Alarm.RecordTrigger(TriggerLouterRiddance)
		}
	}
}

// VerifyPlayerEscape checks if player can exit with current loot
func (ri *RobberyIntegration) VerifyPlayerEscape(playerPos [2]int) *EscapeVerification {
	if !ri.IsActive || ri.CurrentInterior == nil {
		return &EscapeVerification{CanEscape: false}
	}

	pos := image.Point{X: playerPos[0], Y: playerPos[1]}
	return VerifyEscape(ri.CurrentInterior, pos, ri.CarryCapacity)
}

// CompleteRobbery marks the robbery as successful and returns final stats
func (ri *RobberyIntegration) CompleteRobbery() (lootValue int, timeSpent int64) {
	ri.IsActive = false
	ri.EscapeSuccessful = true
	return ri.TotalLootValue, ri.TimeInInterior
}

// AbandonRobbery marks the robbery as failed
func (ri *RobberyIntegration) AbandonRobbery() {
	ri.IsActive = false
	ri.EscapeSuccessful = false
	ri.DropAllLoot()
}
