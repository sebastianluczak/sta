package drive

import "math"

// Crime is something the police care about.
type Crime int

const (
	CrimeCrash      Crime = iota + 1 // Wrecking another car.
	CrimeHit                         // Running someone over.
	CrimeShot                        // Firing a weapon in the street.
	CrimeShootPed                    // Hitting a bystander with a bullet.
	CrimeCarjack                     // Taking a car with someone in it.
	CrimeShootCop                    // Hitting a police officer or car with a bullet.
	CrimeCopDown                     // Putting an officer on the ground.
	CrimeRunOverCop                  // Running an officer over.
	CrimeShopAlarm                   // Firing a gun inside a building, with someone there to call the police.
	CrimeTrespass                    // Being caught by a warehouse guard.
	CrimeGuardDown                   // Putting a security guard on the ground.
	CrimeBankRobbery
)

// crimeHeat is how much heat each crime adds.
var crimeHeat = map[Crime]float64{
	CrimeCrash: 3, CrimeHit: 10, CrimeShot: 3, CrimeShootPed: 20,
	CrimeCarjack: 15, CrimeShootCop: 10, CrimeCopDown: 80, CrimeRunOverCop: 90, CrimeShopAlarm: 25, CrimeTrespass: 20, CrimeGuardDown: 30,
	CrimeBankRobbery: 80,
}

const (
	maxHeat     = 320.0
	loseSeconds = 12.0 // Out of the police's sight this long, once they have found the player, and the heat starts to drain.
	// firstContactSeconds is how long the heat holds if the police never find the player at all.
	firstContactSeconds = 45.0
	coolRate            = 6.0 // Heat lost per second once the police have lost you.
	// copSight is how far an officer can see the player, if nothing stands in between.
	copSight = 280.0
)

// starHeat is the heat at which each star is earned, one to five.
var starHeat = [5]float64{10, 40, 90, 160, 250}

// Wanted is how much the police want the player.
type Wanted struct {
	Stars int     // 0 to 5.
	Heat  float64 // The number the stars come from.
	Seen  bool    // An officer can see the player right now.
}

// Wanted returns the player's wanted level.
func (s *Simulation) Wanted() Wanted {
	return Wanted{Stars: s.stars(), Heat: s.heat, Seen: s.copsSee}
}

func (s *Simulation) stars() int {
	stars := 0
	for _, threshold := range starHeat {
		if s.heat >= threshold {
			stars++
		}
	}
	return stars
}

// commit records a crime, raising the heat and telling the police the player is still at it.
func (s *Simulation) commit(c Crime) {
	s.heat = math.Min(maxHeat, s.heat+crimeHeat[c])
	s.unseen = 0
}

// stepWanted cools the heat once the police have lost sight of the player for long enough.
func (s *Simulation) stepWanted() {
	if s.stars() == 0 {
		s.heat, s.unseen, s.spotted = math.Max(0, s.heat), 0, false
		return
	}
	if s.copsSee {
		s.unseen, s.spotted = 0, true
		return
	}
	limit := loseSeconds
	if !s.spotted {
		limit = firstContactSeconds // The police are still on their way: give them time to arrive.
	}
	if s.unseen += stepSeconds; s.unseen > limit {
		s.heat = math.Max(0, s.heat-coolRate*stepSeconds)
	}
}
