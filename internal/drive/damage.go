package drive

import (
	"math"
	"slices"
)

const (
	// MaxHealth is a car's health when new. Damage builds up to it, and a car with none left breaks down.
	MaxHealth = 100.0

	smokeBelow     = 40.0 // A car smokes once its health falls below this.
	burnSeconds    = 5.0  // From catching fire to exploding.
	crashSafeSpeed = 20.0 // Bumps slower than this do no harm.
	crashPerSpeed  = 0.45 // Damage per pixel/second above that.
	victimShare    = 0.9  // The car that gets hit takes this share of the damage the player's car takes.
	blastRadius    = 46.0
	// ShockRadius is how far a blast throws pedestrians and officers to the ground: the whole of the shockwave the game
	// draws, which reaches well past where it damages cars.
	ShockRadius     = 72.0
	blastDamage     = 85.0 // Damage to a car right at the centre of an explosion, falling away to nothing at the edge.
	lethalRadius    = 30.0 // Anyone on foot this close to an explosion is killed.
	downSeconds     = 4.0  // How long an explosion keeps pedestrians on the ground.
	wreckSeconds    = 45.0 // How long a burnt-out shell stays before it is towed away.
	burningExitMax  = 45.0 // A burning car can be bailed out of at speeds the driver would not normally risk.
	slowestTopSpeed = 0.55 // A badly damaged car's top speed, as a share of the usual.
	// WastedSeconds is how long the player stays dead before the game starts over.
	WastedSeconds = 3.5
)

// Explosion is a car blowing up; the game shows the fireball and shakes the camera.
type Explosion struct{ X, Y float64 }

// Health is how much of the car is left, from MaxHealth down to zero.
func (v Vehicle) Health() float64 { return MaxHealth - min(MaxHealth, v.Damage) }

// Burning reports whether the car is on fire and counting down to an explosion.
func (v Vehicle) Burning() bool { return v.Fire > 0 && !v.Wreck }

// Smoking reports whether the car is damaged enough to trail smoke, or is already burning.
func (v Vehicle) Smoking() bool { return !v.Wreck && v.Health() < smokeBelow }

// BurnLeft is how many seconds a burning car has before it explodes.
func (v Vehicle) BurnLeft() float64 { return max(0, burnSeconds-v.Fire) }

// crashDamage is what hitting something at a speed costs a car.
func crashDamage(speed float64) float64 { return max(0, (speed-crashSafeSpeed)*crashPerSpeed) }

// topSpeed is the fastest a car with this much health can go: full speed while it is in decent shape, falling to a
// crawl when it is badly damaged, as a share of the body style's own top speed.
func topSpeed(model int, health float64) float64 {
	top := carStats[model].TopSpeed
	return top * (slowestTopSpeed + (1-slowestTopSpeed)*clamp(health/(MaxHealth/2), 0, 1))
}

// Explosions returns the cars that blew up during the latest Step. The slice is only valid until the next Step.
func (s *Simulation) Explosions() []Explosion { return s.explosions }

// CarHealth is how much of the player's car is left.
func (s *Simulation) CarHealth() float64 { return MaxHealth - min(MaxHealth, s.carDamage) }

// CarBurning reports whether the player's car is on fire, and how many seconds are left before it explodes.
func (s *Simulation) CarBurning() (secondsLeft float64, burning bool) {
	if s.onFoot || s.carFire == 0 {
		return 0, false
	}
	return max(0, burnSeconds-s.carFire), true
}

// Wasted reports whether the player has been killed, and for how many seconds.
func (s *Simulation) Wasted() (bool, float64) { return s.wasted, s.wastedFor }

// damagePlayerCar wears the player's car down.
func (s *Simulation) damagePlayerCar(amount float64) {
	s.carDamage = min(MaxHealth, s.carDamage+amount)
}

func damage(v *Vehicle, amount float64) { v.Damage = min(MaxHealth, v.Damage+amount) }

// vehicleHitBy returns the parked or traffic car the player's car would drive into by moving from one pose to the
// next, or nil. A car it is already touching only counts if the move would push deeper into it, so a bump never
// traps the player.
func (s *Simulation) vehicleHitBy(from, next Car) *Vehicle {
	now, then := poseOf(from.X, from.Y, from.Angle), poseOf(next.X, next.Y, next.Angle)
	blocked := func(v *Vehicle) bool {
		other := poseOf(v.X, v.Y, v.Angle)
		if !then.overlaps(other) {
			return false
		}
		return !now.overlaps(other) || math.Hypot(next.X-v.X, next.Y-v.Y) < math.Hypot(from.X-v.X, from.Y-v.Y)
	}
	for i := range s.traffic {
		if blocked(&s.traffic[i].Vehicle) {
			return &s.traffic[i].Vehicle
		}
	}
	for i := range s.parked {
		if blocked(&s.parked[i]) {
			return &s.parked[i]
		}
	}
	return nil
}

// burntShell is what is left of a car after it explodes.
func burntShell(v Vehicle) Vehicle {
	v.Damage, v.Fire, v.Wreck, v.WreckAge = MaxHealth, 0, true, 0
	v.DoorOpen, v.IsBraking, v.Empty = false, false, true
	return v
}

// stepDamage runs every fire: it keeps the burning cars burning, blows up the ones whose time is up, clears away old
// wrecks and, last, lets the blasts hurt whoever is nearby.
func (s *Simulation) stepDamage() {
	var blasts []Explosion

	if !s.onFoot && s.carDamage >= MaxHealth && s.repairLeft == 0 { // The fire is held off in the repair bay.
		s.carFire += stepSeconds
		if s.carFire >= burnSeconds {
			shell := burntShell(Vehicle{X: s.car.X, Y: s.car.Y, Angle: s.car.Angle, Color: s.carColour, Model: s.carModel})
			s.parked = append(s.parked, shell)
			blasts = append(blasts, Explosion{X: s.car.X, Y: s.car.Y})
			s.walker = Walker{X: s.car.X, Y: s.car.Y}
			s.onFoot = true
			s.car = Car{X: offMap, Y: offMap}
			s.wasted = true
		}
	}

	var exploded []int
	for i := range s.traffic {
		car := &s.traffic[i]
		if car.Damage < MaxHealth {
			continue
		}
		if car.Fire == 0 {
			// The driver bails out the moment it catches fire.
			if car.Cop {
				s.spawnCop(car.Vehicle)
			} else {
				s.spawnOwner(car.Vehicle)
			}
		}
		car.Fire += stepSeconds
		if car.Fire >= burnSeconds {
			exploded = append(exploded, i)
		}
	}
	for k := len(exploded) - 1; k >= 0; k-- {
		i := exploded[k]
		v := s.traffic[i].Vehicle
		s.traffic = slices.Delete(s.traffic, i, i+1)
		s.parked = append(s.parked, burntShell(v))
		blasts = append(blasts, Explosion{X: v.X, Y: v.Y})
	}
	if len(exploded) > 0 {
		s.rebuildBoxOwners()
		for range exploded {
			s.respawnFresh()
		}
		s.publishTraffic()
	}

	for i := range s.parked {
		v := &s.parked[i]
		switch {
		case v.Wreck:
			v.WreckAge += stepSeconds
		case v.Damage >= MaxHealth:
			v.Fire += stepSeconds
			if v.Fire >= burnSeconds {
				*v = burntShell(*v)
				blasts = append(blasts, Explosion{X: v.X, Y: v.Y})
			}
		}
	}
	s.parked = slices.DeleteFunc(s.parked, func(v Vehicle) bool { return v.Wreck && v.WreckAge > wreckSeconds })

	for _, blast := range blasts {
		s.explode(blast)
	}
}

// explode hurts everything near a blast: cars take damage that fades with distance, pedestrians are thrown down and
// the player is killed if on foot too close.
func (s *Simulation) explode(blast Explosion) {
	s.explosions = append(s.explosions, blast)
	hurt := func(v *Vehicle) {
		if d := math.Hypot(v.X-blast.X, v.Y-blast.Y); !v.Wreck && d < blastRadius {
			damage(v, blastDamage*(1-d/blastRadius))
		}
	}
	for i := range s.traffic {
		hurt(&s.traffic[i].Vehicle)
	}
	for i := range s.parked {
		hurt(&s.parked[i])
	}

	if s.onFoot {
		if math.Hypot(s.walker.X-blast.X, s.walker.Y-blast.Y) < lethalRadius {
			s.wasted = true
		}
	} else if d := math.Hypot(s.car.X-blast.X, s.car.Y-blast.Y); d < blastRadius {
		s.damagePlayerCar(blastDamage * (1 - d/blastRadius))
	}

	for i := range s.peds {
		ped := &s.peds[i]
		if ped.State != PedDown && math.Hypot(ped.X-blast.X, ped.Y-blast.Y) < ShockRadius {
			ped.State, ped.timer = PedDown, downSeconds
			s.spillDrink(ped.X, ped.Y, math.Atan2(ped.Y-blast.Y, ped.X-blast.X))
		}
	}
	for i := range s.cops {
		cop := &s.cops[i]
		if !cop.Down && math.Hypot(cop.X-blast.X, cop.Y-blast.Y) < ShockRadius {
			cop.Down, cop.downFor, cop.Health = true, copDownSeconds, 0
			s.spillDrink(cop.X, cop.Y, math.Atan2(cop.Y-blast.Y, cop.X-blast.X))
		}
	}
}

// respawnFresh puts a new traffic car on the road, out of the player's sight, to replace one that blew up.
func (s *Simulation) respawnFresh() {
	for attempts := 0; attempts < 40; attempts++ {
		if car, ok := s.placeTraffic(respawnAway); ok {
			s.traffic = append(s.traffic, car)
			return
		}
	}
}
