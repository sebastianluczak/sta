package drive

import (
	"image"
	"math"
)

// LootType defines the category of loot for carrying mechanics
type LootType string

const (
	LootCash        LootType = "cash"
	LootDocuments   LootType = "documents"
	LootJewelry     LootType = "jewelry"
	LootElectronics LootType = "electronics"
	LootWeapon      LootType = "weapon"
)

// Loot represents a collectible item in an interior
type Loot struct {
	ID       int
	Type     LootType
	Position image.Point
	Weight   float64 // in arbitrary units (affects carrying penalty)
	Value    int     // points/money value
	Taken    bool    // whether player has picked it up
}

// CarriedLoot represents loot currently held by the player
type CarriedLoot struct {
	Loot         *Loot
	PickupTime   int64       // when it was picked up (ticks since interior entry)
	DropPosition image.Point // where it will be dropped if abandoned
	DropTime     int64       // when it will be dropped (ticks)
}

// RobberyStat tracks robbery progress and rewards
type RobberyStat struct {
	InteriorID       int
	TotalLootValue   int
	LootCollected    int
	LootEscaped      int // successfully got to exit with
	TimeElapsed      int64
	AlertLevel       int // 0=quiet, 1=suspicious, 2=alerted
	GuardsEngaged    int
	GuardsDefeated   int
	EscapeRoute      []image.Point // waypoints to exit
	EscapeSuccessful bool
}

// CarryCapacity defines speed/weight tradeoffs for carrying loot
type CarryCapacity struct {
	MaxWeight        float64
	CurrentWeight    float64
	SpeedPenalty     float64 // multiplier: 1.0 = no penalty, 0.5 = 50% speed
	AccelerationRate float64 // forward/back acceleration when loaded
	RotationRate     float64 // turning speed when loaded
	NumberOfItems    int
	MaxItems         int // hard limit (UI/animation consideration)
}

// NewCarryCapacity creates a new carry capacity tracker
func NewCarryCapacity() *CarryCapacity {
	return &CarryCapacity{
		MaxWeight:        50.0,
		CurrentWeight:    0.0,
		SpeedPenalty:     1.0,
		AccelerationRate: 0.4,  // base is ~0.3, reduced while loaded
		RotationRate:     0.08, // base is ~0.1, reduced while loaded
		NumberOfItems:    0,
		MaxItems:         5,
	}
}

// CanPickup checks if loot can be picked up given current carrying capacity
func (cc *CarryCapacity) CanPickup(loot *Loot) bool {
	if cc.NumberOfItems >= cc.MaxItems {
		return false
	}
	if cc.CurrentWeight+loot.Weight > cc.MaxWeight {
		return false
	}
	return true
}

// Pickup adds loot to the carrier and updates weight
func (cc *CarryCapacity) Pickup(loot *Loot) {
	if !cc.CanPickup(loot) {
		return
	}
	cc.CurrentWeight += loot.Weight
	cc.NumberOfItems++
	cc.updateSpeedPenalty()
}

// Drop removes loot from the carrier
func (cc *CarryCapacity) Drop(loot *Loot) {
	cc.CurrentWeight -= loot.Weight
	if cc.CurrentWeight < 0 {
		cc.CurrentWeight = 0
	}
	cc.NumberOfItems--
	if cc.NumberOfItems < 0 {
		cc.NumberOfItems = 0
	}
	cc.updateSpeedPenalty()
}

// updateSpeedPenalty recalculates speed penalty based on current weight
func (cc *CarryCapacity) updateSpeedPenalty() {
	if cc.MaxWeight == 0 {
		cc.SpeedPenalty = 1.0
		return
	}
	loadRatio := cc.CurrentWeight / cc.MaxWeight
	// At 0% load: 1.0x speed (no penalty)
	// At 50% load: 0.85x speed
	// At 100% load: 0.6x speed (40% penalty)
	cc.SpeedPenalty = 1.0 - (loadRatio * 0.4)
	if cc.SpeedPenalty < 0.6 {
		cc.SpeedPenalty = 0.6
	}
}

// RobberyTrigger describes an action that affects alarm level
type RobberyTrigger int

const (
	TriggerGuardSpotted   RobberyTrigger = iota // player in guard FOV
	TriggerGuardShot                            // guard fired at player
	TriggerAlarmButton                          // player triggered silent alarm
	TriggerVaultBreach                          // vault door opened
	TriggerCameraSpotted                        // security camera saw player
	TriggerLoudWeapon                           // player fired loud weapon
	TriggerGuardKilled                          // guard died
	TriggerLouterRiddance                       // time passed without alerts
)

// AlarmEscalation tracks alarm progression for robbery
type AlarmEscalation struct {
	Level          int
	Ticks          int64
	LastTrigger    RobberyTrigger
	TriggerCount   int
	PoliceInbound  bool
	PoliceArrival  int64 // ticks until police spawn
	GuardResponse  bool  // guards actively chasing/shooting
	LockdownActive bool  // all doors locked, exits blocked
}

// NewAlarmEscalation creates a new alarm tracker
func NewAlarmEscalation() *AlarmEscalation {
	return &AlarmEscalation{
		Level:          0,
		Ticks:          0,
		TriggerCount:   0,
		PoliceInbound:  false,
		GuardResponse:  false,
		LockdownActive: false,
	}
}

// RecordTrigger updates alarm based on trigger event
func (ae *AlarmEscalation) RecordTrigger(trigger RobberyTrigger) {
	ae.LastTrigger = trigger
	ae.TriggerCount++

	switch trigger {
	case TriggerGuardSpotted:
		if ae.Level < 1 {
			ae.Level = 1 // suspicious
		}
	case TriggerGuardShot, TriggerAlarmButton:
		ae.Level = 2 // alerted
		if !ae.PoliceInbound {
			ae.PoliceInbound = true
			ae.PoliceArrival = 300 // 5 seconds at 60 ticks/sec
		}
	case TriggerVaultBreach:
		ae.Level = 2
		ae.PoliceInbound = true
		ae.PoliceArrival = 200 // faster response
	case TriggerCameraSpotted:
		if ae.Level < 2 {
			ae.Level = 2
		}
	case TriggerLoudWeapon:
		ae.Level = 2
		if ae.PoliceInbound {
			ae.PoliceArrival = int64(float64(ae.PoliceArrival) * 0.7) // faster
		}
	case TriggerGuardKilled:
		ae.Level = 2
		ae.GuardResponse = true
	case TriggerLouterRiddance:
		// Reduce level if time passes without triggers
		if ae.Level > 0 && ae.TriggerCount < 2 {
			ae.Level = 0
			ae.PoliceInbound = false
		}
	}
}

// EscapeVerification checks if player can escape with loot
type EscapeVerification struct {
	Interior            *Interior
	PlayerPos           image.Point
	ExitDoor            *Door
	Transition          *InteriorTransition
	PathClear           bool
	GuardsBlocking      []*GuardState
	CanEscape           bool
	EstimatedEscapeTime int64
}

// VerifyEscape checks if player can reach exit with current load
func VerifyEscape(interior *Interior, playerPos image.Point, carryCapacity *CarryCapacity) *EscapeVerification {
	ev := &EscapeVerification{
		Interior:       interior,
		PlayerPos:      playerPos,
		GuardsBlocking: []*GuardState{},
	}

	// Find exit door (always at position 0 or matching entrance)
	var exitDoor *Door
	for _, room := range interior.Rooms {
		for _, door := range room.Doors {
			if door.State == DoorOpen {
				exitDoor = door
				break
			}
		}
		if exitDoor != nil {
			break
		}
	}

	if exitDoor == nil {
		ev.CanEscape = false
		return ev
	}

	ev.ExitDoor = exitDoor

	// Calculate distance to exit
	exitCenter := exitDoor.Bounds.Min
	dx := float64(exitCenter.X - playerPos.X)
	dy := float64(exitCenter.Y - playerPos.Y)
	distanceToExit := math.Sqrt(dx*dx + dy*dy)

	// Check if guards are blocking path (within 100px of direct line to exit)
	var blockingGuards []*GuardState
	for _, guard := range interior.Guards {
		if guard.Health <= 0 {
			continue
		}
		gx := guard.X
		gy := guard.Y

		// Distance from guard to exit line
		if distanceToExit > 0 {
			// Point-to-line distance
			guardDist := math.Abs((dy*(gx-float64(playerPos.X)) - dx*(gy-float64(playerPos.Y))) / distanceToExit)
			if guardDist < 100 && guardDist > 0 {
				blockingGuards = append(blockingGuards, guard)
			}
		}
	}

	ev.GuardsBlocking = blockingGuards
	ev.PathClear = len(blockingGuards) == 0

	// Estimate escape time based on distance and speed penalty
	baseSpeed := 130.0 // base player speed
	penalizedSpeed := baseSpeed * carryCapacity.SpeedPenalty
	if penalizedSpeed < 10 {
		penalizedSpeed = 10
	}

	ev.EstimatedEscapeTime = int64(distanceToExit / penalizedSpeed)
	ev.CanEscape = ev.PathClear && exitDoor.State == DoorOpen

	return ev
}

// LootDropBehavior defines what happens when loot is left behind
type LootDropBehavior struct {
	LootID      int
	DropPos     image.Point
	Despawn     int64 // ticks until it disappears
	Recoverable bool
	FoundBy     *GuardState // if a guard finds it
}

// LootValue returns the value contribution of a loot item
func LootValue(loot *Loot) int {
	baseValue := map[LootType]int{
		LootCash:        100,
		LootDocuments:   75,
		LootJewelry:     150,
		LootElectronics: 200,
		LootWeapon:      50,
	}
	return baseValue[loot.Type]
}

// LootWeight returns the weight (carrying penalty) of a loot item
func LootWeight(loot *Loot) float64 {
	baseWeight := map[LootType]float64{
		LootCash:        2.0,
		LootDocuments:   1.0,
		LootJewelry:     0.5,
		LootElectronics: 5.0,
		LootWeapon:      3.0,
	}
	return baseWeight[loot.Type]
}

// IsLootInPlayerReach checks if loot is close enough to pick up (20px)
func IsLootInPlayerReach(playerPos image.Point, lootPos image.Point) bool {
	dx := float64(playerPos.X - lootPos.X)
	dy := float64(playerPos.Y - lootPos.Y)
	distSq := dx*dx + dy*dy
	return distSq <= 400 // 20 * 20
}
