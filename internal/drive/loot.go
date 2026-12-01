package drive

import (
	"fmt"
	"math"
)

// LootCapacity is how many items the player can carry at once.
const LootCapacity = 4

// Loot is something worth stealing from a warehouse and selling to the fence.
type Loot int

const (
	LootElectronics Loot = iota + 1
	LootWhiskey
	LootWatches
	LootArt
	lootKinds
)

type lootSpec struct {
	name   string
	value  int // What the fence pays.
	weight int // How common it is on the pallets, out of 100.
}

var lootSpecs = [lootKinds]lootSpec{
	LootElectronics: {"ELECTRONICS", 60, 40},
	LootWhiskey:     {"WHISKEY", 45, 30},
	LootWatches:     {"WATCHES", 120, 20},
	LootArt:         {"ARTWORK", 200, 10},
}

func (l Loot) valid() bool { return l > 0 && l < lootKinds }

// Name is what the loot is called on a prompt and in the HUD.
func (l Loot) Name() string {
	if !l.valid() {
		return ""
	}
	return lootSpecs[l].name
}

// Value is what the fence pays for it.
func (l Loot) Value() int {
	if !l.valid() {
		return 0
	}
	return lootSpecs[l].value
}

// lootFor picks what is on a pallet from a number in [0, 1): common things more often than rare ones.
func lootFor(roll float64) Loot {
	target := int(roll * 100)
	for l := LootElectronics; l < lootKinds; l++ {
		if target < lootSpecs[l].weight {
			return l
		}
		target -= lootSpecs[l].weight
	}
	return LootElectronics
}

// Carrying lists what the player is carrying. The slice is only valid until the next Step and is read-only.
func (s *Simulation) Carrying() []Loot { return s.loot }

// CarriedValue is what the fence would pay for everything the player is carrying.
func (s *Simulation) CarriedValue() int {
	total := 0
	for _, l := range s.loot {
		total += l.Value()
	}
	return total
}

// Looted reports whether a loot crate or vault of an interior has already been emptied.
func (s *Simulation) Looted(interior, piece int) bool { return s.looted[interior][piece] }

// lootReach is how close to a pallet the player must stand to take what is on it.
const lootReach = 8.0

// takeLoot puts what is on a pallet into the player's bag, if there is room.
func (s *Simulation) takeLoot(interior, piece int, l Loot) {
	if len(s.loot) >= LootCapacity {
		s.say(s.walker.X, s.walker.Y, "YOU CANNOT CARRY ANY MORE", true)
		return
	}
	if s.looted == nil {
		s.looted = map[int]map[int]bool{}
	}
	if s.looted[interior] == nil {
		s.looted[interior] = map[int]bool{}
	}
	s.looted[interior][piece] = true
	s.loot = append(s.loot, l)
	s.say(s.walker.X, s.walker.Y, fmt.Sprintf("GOT THE %s (%d/%d)", l.Name(), len(s.loot), LootCapacity), false)
}

const bankPayout = 1000

func (s *Simulation) robVault(interior, piece int) {
	if s.looted == nil {
		s.looted = map[int]map[int]bool{}
	}
	if s.looted[interior] == nil {
		s.looted[interior] = map[int]bool{}
	}
	if s.looted[interior][piece] {
		return
	}
	s.looted[interior][piece] = true
	s.coins += bankPayout
	s.earned += bankPayout
	s.payouts = append(s.payouts, Payout{Kind: PayoutBank, Amount: bankPayout, Multiplier: 1, X: s.walker.X, Y: s.walker.Y})
	s.commit(CrimeBankRobbery)
	if state := s.alarms[interior]; state != nil {
		state.raised = true
		for i := range s.crowds[interior] {
			guard := &s.crowds[interior][i]
			if guard.Role == RoleGuard && guard.Mood != MoodDown {
				s.raiseGuards(s.crowds[interior], guard, state, false)
				break
			}
		}
	}
	s.say(s.walker.X, s.walker.Y, "VAULT EMPTIED", false)
	// The story's bank job wants the take carried back to the cafe, not just the coins.
	if m := s.mission; m != nil && m.Kind == MissionStory && m.Stage == storyStageBank {
		s.loot = append(s.loot, LootArt, LootWatches)
		s.advanceStory()
	}
}

// sellLoot hands everything over to the fence and takes the money. The combo does not apply: the fence pays what the
// goods are worth.
func (s *Simulation) sellLoot(fenceX, fenceY float64) {
	total := s.CarriedValue()
	if total == 0 {
		return
	}
	s.coins += total
	s.earned += total
	if s.mission != nil && s.mission.Kind == MissionWarehouse {
		s.mission.Progress += total
	}
	s.payouts = append(s.payouts, Payout{Kind: PayoutLoot, Amount: total, Multiplier: 1, X: s.walker.X, Y: s.walker.Y})
	s.loot = s.loot[:0]
	s.say(fenceX, fenceY, fenceDeal[int(math.Abs(fenceX+fenceY))%len(fenceDeal)], false)
}

var fenceDeal = []string{"PLEASURE DOING BUSINESS.", "I NEVER SAW THIS. YOU NEVER SAW ME.", "NICE HAUL. WHERE FROM? DO NOT TELL ME."}

var fenceChatter = []string{"NOTHING TO SELL? THEN WHY ARE YOU HERE?", "BRING ME SOMETHING SHINY.", "THE WAREHOUSES ARE OUT SOUTH AND EAST. I HEAR THEY ARE UNGUARDED. THEY ARE NOT.", "I PAY CASH. NO QUESTIONS."}

// SetDaytime tells the simulation whether guarded buildings are on the day or night shift.
func (s *Simulation) SetDaytime(day bool) { s.daytime = day }
