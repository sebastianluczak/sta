package drive

import (
	"image"
	"math"
)

const (
	// PlayerModel and PlayerColour are the body style and paint of the car the player starts in; the game draws a pink
	// sports car for them.
	PlayerModel  = 3
	PlayerColour = 8

	walkSpeed    = 42.0 // Pixels per second on foot.
	exitMaxSpeed = 12.0 // The car must be nearly stopped for the driver to get out.
	doorOffset   = 12.0 // How far from the car's centre the driver's feet land.
	enterReach   = 8.0  // How close to a car's body the walker must be to get in.
	offMap       = -1e6 // Where the player's car sits while the player is on foot: nowhere near anything.
	jamSeconds   = 12.0 // A traffic car stuck this long gives up and appears elsewhere, if the player can't see it.
	jamUnseen    = 350.0
	respawnAway  = 400.0
)

// Walker is the player on foot, in pixels and radians. Stride is the distance walked, for animating steps.
type Walker struct {
	X, Y    float64
	Heading float64
	Stride  float64
}

// Splash is a drink spilled by someone thrown out of their car; the game shows it as a few red drops.
type Splash struct{ X, Y float64 }

// OnFoot reports whether the player is walking instead of driving.
func (s *Simulation) OnFoot() bool { return s.onFoot }

// Walker returns the player's pose on foot. It is only meaningful while OnFoot.
func (s *Simulation) Walker() Walker { return s.walker }

// InInterior reports whether the player is currently inside an interior.
func (s *Simulation) InInterior() bool { return s.inInterior }

// CurrentInterior returns the interior the player is currently in, or nil if in the open world.
func (s *Simulation) CurrentInterior() *Interior { return s.currentInterior }

// Splashes returns the drinks spilled during the latest Step. The slice is only valid until the next Step.
func (s *Simulation) Splashes() []Splash { return s.splashes }

// CarStyle returns the body style and paint of the car the player is driving, or last drove.
func (s *Simulation) CarStyle() (model, colour int) { return s.carModel, s.carColour }

// Viewpoint returns the pose the camera follows: the car when driving, the walker, standing still, when on foot.
func (s *Simulation) Viewpoint() Car {
	if s.onFoot {
		return Car{X: s.walker.X, Y: s.walker.Y, Angle: s.walker.Heading}
	}
	return s.car
}

func (s *Simulation) playerPos() (x, y float64) {
	if s.onFoot {
		return s.walker.X, s.walker.Y
	}
	return s.car.X, s.car.Y
}

// doorSpot is where someone stepping out of a car stands: beside the driver's door (side -1) or the passenger's (+1).
func doorSpot(x, y, angle, side float64) (float64, float64) {
	sin, cos := math.Sincos(angle)
	local := side * doorOffset
	return x + 2*cos - local*sin, y + 2*sin + local*cos
}

// getOut leaves the car where it stands, door open, and puts the player beside it.
func (s *Simulation) getOut() {
	if math.Abs(s.car.Speed) > s.exitSpeedLimit() {
		return
	}
	for _, side := range [...]float64{-1, 1} {
		x, y := doorSpot(s.car.X, s.car.Y, s.car.Angle, side)
		if !s.walkable(x, y) {
			continue
		}
		s.parked = append(s.parked, Vehicle{
			X: s.car.X, Y: s.car.Y, Angle: s.car.Angle,
			Color: s.carColour, Model: s.carModel,
			DoorOpen: true, Empty: true,
			Damage: s.carDamage, Fire: s.carFire, Sink: s.carSink,
		})
		s.walker = Walker{X: x, Y: y, Heading: math.Atan2(y-s.car.Y, x-s.car.X)}
		s.onFoot = true
		s.car = Car{X: offMap, Y: offMap}
		return
	}
}

// exitSpeedLimit is how fast the car may be going for the driver to get out: a burning car is worth the risk.
func (s *Simulation) exitSpeedLimit() float64 {
	if s.carFire > 0 {
		return burningExitMax
	}
	return exitMaxSpeed
}

// nearestCar finds the car the walker could get into: the closest within reach, in the traffic or parked. It returns
// its index in that list, or -1 if there is none.
func (s *Simulation) nearestCar() (index int, fromTraffic bool) {
	index, bestDistance := -1, enterReach
	consider := func(i int, v Vehicle, isTraffic bool) {
		if v.Wreck || v.Fire > 0 {
			return // Nobody gets into a burnt-out shell or a car on fire.
		}
		if d := distanceToCar(s.walker.X, s.walker.Y, v); d <= bestDistance {
			index, bestDistance, fromTraffic = i, d, isTraffic
		}
	}
	for i, car := range s.traffic {
		consider(i, car.Vehicle, true)
	}
	for i, v := range s.parked {
		consider(i, v, false)
	}
	return index, fromTraffic
}

// CarWithinReach reports whether the player on foot is close enough to a car to get into it.
func (s *Simulation) CarWithinReach() bool {
	if !s.onFoot {
		return false
	}
	index, _ := s.nearestCar()
	return index >= 0
}

// CanGetOut reports whether the player is driving slowly enough, and has room beside a door, to step out.
func (s *Simulation) CanGetOut() bool {
	if s.onFoot || math.Abs(s.car.Speed) > s.exitSpeedLimit() {
		return false
	}
	for _, side := range [...]float64{-1, 1} {
		if x, y := doorSpot(s.car.X, s.car.Y, s.car.Angle, side); s.walkable(x, y) {
			return true
		}
	}
	return false
}

// getIn takes the nearest car within reach. Whoever was in it is thrown out beside the door, spilling their drink,
// and left behind.
func (s *Simulation) getIn() {
	best, fromTraffic := s.nearestCar()
	if best < 0 {
		return
	}

	var taken Vehicle
	if fromTraffic {
		taken = s.traffic[best].Vehicle
		s.traffic = append(s.traffic[:best], s.traffic[best+1:]...)
		s.rebuildBoxOwners()
		s.publishTraffic()
	} else {
		taken = s.parked[best]
		s.parked = append(s.parked[:best], s.parked[best+1:]...)
	}

	s.car = Car{X: taken.X, Y: taken.Y, Angle: taken.Angle}
	s.carModel, s.carColour = taken.Model, taken.Color
	s.carDamage, s.carFire, s.carSink = taken.Damage, 0, taken.Sink
	s.onFoot = false
	if !taken.Empty {
		s.throwOutOwner(taken)
		s.award(PayoutCarjack, carjackPayout, taken.X, taken.Y)
		s.commit(CrimeCarjack)
	}
}

// throwOutOwner puts the car's owner on the pavement beside the driver's door, running away from the car, with their
// drink spilled.
func (s *Simulation) throwOutOwner(v Vehicle) {
	x, y := s.spawnOwner(v)
	s.splashes = append(s.splashes, Splash{X: x, Y: y})
}

// spawnOwner puts a car's driver on the pavement beside the driver's door, running away, and says where they landed.
func (s *Simulation) spawnOwner(v Vehicle) (x, y float64) {
	x, y = doorSpot(v.X, v.Y, v.Angle, -1)
	if !s.walkable(x, y) {
		x, y = doorSpot(v.X, v.Y, v.Angle, 1)
	}
	node := s.nearestWalkableNode(x, y)
	s.peds = append(s.peds, Pedestrian{
		X: x, Y: y,
		Heading: math.Atan2(y-v.Y, x-v.X),
		State:   PedFleeing,
		Look:    s.trafficRng.IntN(PedLooks),
		speed:   14 + 12*s.trafficRng.Float64(),
		from:    node,
		to:      node,
		timer:   pedFleeSeconds,
	})
	return x, y
}

func (s *Simulation) nearestWalkableNode(x, y float64) int {
	best, bestDistance := 0, math.Inf(1)
	for i, node := range s.city.Nodes {
		if len(node.Links) == 0 {
			continue
		}
		if d := math.Hypot(float64(node.Pos.X)-x, float64(node.Pos.Y)-y); d < bestDistance {
			best, bestDistance = i, d
		}
	}
	return best
}

// distanceToCar is how far a point is from a car's body: zero on or inside it.
func distanceToCar(x, y float64, v Vehicle) float64 {
	sin, cos := math.Sincos(v.Angle)
	dx, dy := x-v.X, y-v.Y
	along, across := dx*cos+dy*sin, -dx*sin+dy*cos
	return math.Hypot(max(math.Abs(along)-vehicleLength/2, 0), max(math.Abs(across)-vehicleWidth/2, 0))
}

// walkable reports whether a pedestrian can stand at a point: dry, off buildings and not inside a car.
func (s *Simulation) walkable(x, y float64) bool {
	if !s.city.clearFor(x, y, pedRadius) {
		return false
	}
	for _, car := range s.traffic {
		if distanceToCar(x, y, car.Vehicle) < pedRadius {
			return false
		}
	}
	for _, v := range s.parked {
		if distanceToCar(x, y, v) < pedRadius {
			return false
		}
	}
	return true
}

// walkableInInterior reports whether a point is walkable within an interior space.
// The player must stay inside the interior and clear of fixtures and shut doors;
// the entrance is always clear so the player can step away from the doorway.
func (s *Simulation) walkableInInterior(x, y float64, interior *Interior) bool {
	if interior == nil || !image.Pt(int(x), int(y)).In(interior.Bounds) {
		return false
	}
	pos := image.Pt(int(x), int(y))
	if pos.In(interior.Entrance) {
		return true
	}
	room := interior.RoomAtPos(pos)
	if room == nil || room.BlocksAt(pos) {
		return false
	}
	for _, door := range room.Doors {
		if !door.IsPassable() && pos.In(door.Bounds) {
			return false
		}
	}
	return true
}

// stepWalker moves the player on foot. The arrow keys mean north, south, east and west here, not throttle and steering.
func (s *Simulation) stepWalker(input Input) {
	dx, dy := float64(input.Steer), -float64(input.Throttle)
	length := math.Hypot(dx, dy)
	if length == 0 {
		return
	}
	step := walkSpeed * stepSeconds
	inInterior := s.inInterior && s.currentInterior != nil
	if !inInterior && s.city.InSea(s.walker.X, s.walker.Y) {
		step *= wadeShare
	}
	dx, dy = dx/length*step, dy/length*step

	walkableFn := s.walkable
	if inInterior {
		interior := s.currentInterior
		walkableFn = func(x, y float64) bool { return s.walkableInInterior(x, y, interior) }
	}

	// Try each axis on its own so the walker slides along walls and cars instead of sticking to them.
	moved := 0.0
	if walkableFn(s.walker.X+dx, s.walker.Y) {
		s.walker.X += dx
		moved += math.Abs(dx)
	}
	if walkableFn(s.walker.X, s.walker.Y+dy) {
		s.walker.Y += dy
		moved += math.Abs(dy)
	}
	s.walker.Heading = math.Atan2(dy, dx)
	s.walker.Stride += moved
}
