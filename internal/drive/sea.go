package drive

import "math"

const (
	sinkSeconds   = 3.5   // From the car's wheels leaving the sand to its roof going under.
	drownSeconds  = 2.2   // How long someone on foot can last in deep water.
	sandShare     = 0.6   // A car's top speed on sand, as a share of its usual.
	sandDrag      = 70.0  // Extra slowing, in pixels per second squared, when a car lifts off the throttle on sand.
	seaDrag       = 120.0 // The sea's grip on a car, in pixels per second squared.
	wadeShare     = 0.5   // Walking speed in the sea, as a share of the usual.
	beachWalkers  = 40    // Extra people strolling along the beach, on top of the crowd.
	sunbatherOdds = 0.6   // The chance that any towel has someone lying on it.
)

// DeathCause says how the player died.
type DeathCause int

const (
	DeathOther   DeathCause = iota // Shot, burnt, blown up.
	DeathDrowned                   // Driven or walked into the sea.
)

// DeathCause says what killed the player, once they are dead.
func (s *Simulation) DeathCause() DeathCause { return s.deathCause }

// Sinking is how far the player's car has sunk, from 0 (afloat on the sand) to 1 (gone under).
func (s *Simulation) Sinking() float64 {
	if s.onFoot {
		return 0
	}
	return s.carSink
}

// Drowning is how close the player on foot is to drowning, from 0 to 1.
func (s *Simulation) Drowning() float64 {
	if !s.onFoot {
		return 0
	}
	return s.drownFor
}

// PlayerInSea reports whether the player, in their car or on foot, is out in the sea.
func (s *Simulation) PlayerInSea() bool {
	x, y := s.playerPos()
	return s.city.InSea(x, y)
}

// onSand reports whether the player's car is on the beach.
func (s *Simulation) onSand() bool { return s.city.OnSand(s.car.X, s.car.Y) }

// landWalkable is where a pedestrian or officer may step: anywhere dry that is not in the sea. Only the player wades.
func (s *Simulation) landWalkable(x, y float64) bool {
	return s.walkable(x, y) && !s.city.InSea(x, y)
}

// drown kills the player in the water.
func (s *Simulation) drown() {
	if !s.wasted {
		s.wasted = true
		s.deathCause = DeathDrowned
	}
}

// stepSea sinks a car in the sea, drowns someone who stays in it and lets abandoned cars go under.
func (s *Simulation) stepSea() {
	if !s.wasted {
		if s.onFoot {
			x, y := s.walker.X, s.walker.Y
			if s.city.InSea(x, y) {
				s.drownFor = math.Min(1, s.drownFor+stepSeconds/drownSeconds)
			} else {
				s.drownFor = math.Max(0, s.drownFor-2*stepSeconds/drownSeconds)
			}
			if s.drownFor >= 1 {
				s.drown()
			}
		} else {
			if s.city.InSea(s.car.X, s.car.Y) {
				s.carSink = math.Min(1, s.carSink+stepSeconds/sinkSeconds)
			} else {
				s.carSink = math.Max(0, s.carSink-stepSeconds/sinkSeconds)
			}
			if s.carSink >= 1 {
				s.drown()
			}
		}
	}

	live := s.parked[:0]
	for _, v := range s.parked {
		if s.city.InSea(v.X, v.Y) {
			v.Sink = math.Min(1, v.Sink+stepSeconds/sinkSeconds)
		}
		if v.Sink < 1 {
			live = append(live, v)
		}
	}
	s.parked = live
}

// Speed is the signed speed of the player's car.
func (s *Simulation) Speed() float64 { return s.car.Speed }
