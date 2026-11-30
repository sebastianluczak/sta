package drive

import (
	"math"
)

const (
	copModel = 0 // Police cars are sedans.

	copSpeed        = 46.0
	copHealth       = 100.0
	copDownSeconds  = 6.0 // How long a downed officer lies there before the force collects them.
	copShootRange   = 170.0
	copCloseIn      = 60.0 // An officer with a gun stops this far off and shoots instead of closing in.
	copFireInterval = 1.1
	copDamage       = 8.0
	copBulletSpeed  = 360.0
	copBulletReach  = 260.0
	copSpread       = 0.09

	arrestReach       = 11.0 // An officer this close can arrest the player.
	arrestSeconds     = 1.4
	arrestMaxCarSpeed = 20.0 // A car this slow can be stopped and its driver arrested.
	// BustedSeconds is how long the player stays arrested before the game starts over.
	BustedSeconds = 3.5

	copCruiseMin     = 85.0
	copCruiseMax     = 100.0
	copSpawnAway     = 380.0
	copMinStreets    = 3 // Police start between this many and...
	copMaxStreets    = 6 // ...this many streets from the player.
	copDismountRange = 110.0
	copDismountEvery = 7.0
	standDownSeconds = 25.0  // With the heat off, the police pack up after this long...
	standDownFar     = 420.0 // ...or as soon as they are this far from the player.
	// MaxHP is the player's health on foot.
	MaxHP = 100.0
)

// copCarsFor is how many police cars hunt the player at each number of stars.
var copCarsFor = [6]int{0, 1, 2, 2, 3, 4}

// Cop is a police officer on foot, in pixels and radians.
type Cop struct {
	X, Y    float64
	Heading float64
	Stride  float64 // Distance walked, for animating steps.
	Down    bool    // Knocked out and lying on the ground.
	Health  float64

	fireWait, downFor float64
}

// Cops returns the officers on foot. The slice is only valid until the next Step and is read-only.
func (s *Simulation) Cops() []Cop { return s.cops }

// HP is the player's health on foot, from MaxHP down to zero.
func (s *Simulation) HP() float64 { return s.hp }

// Busted reports whether the player has been arrested, and for how many seconds.
func (s *Simulation) Busted() (bool, float64) { return s.busted, s.bustedFor }

// Arrest is how far an arrest has got, from 0 to 1: an officer is holding the player.
func (s *Simulation) Arrest() float64 { return math.Min(1, s.arrest/arrestSeconds) }

// IsPoliceCar reports whether a vehicle is a police car.
func (v Vehicle) IsPoliceCar() bool { return v.Cop }

// nearestRoadNode is the intersection closest to a point that has a street to drive away along.
func (s *Simulation) nearestRoadNode(x, y float64) int {
	best, bestDistance := -1, math.Inf(1)
	for i, around := range s.roads.next {
		connected := around[0] >= 0 || around[1] >= 0 || around[2] >= 0 || around[3] >= 0
		if !connected {
			continue
		}
		if d := math.Hypot(s.roads.pos[i].x-x, s.roads.pos[i].y-y); d < bestDistance {
			best, bestDistance = i, d
		}
	}
	return best
}

// refreshPursuit works out, from every intersection, how many streets lie between it and the player, so police
// cars know which way to turn.
func (s *Simulation) refreshPursuit() {
	px, py := s.playerPos()
	target := s.nearestRoadNode(px, py)
	if target < 0 || (target == s.copTarget && s.copDist != nil) {
		return
	}
	s.copTarget = target
	dist := make([]int, len(s.roads.pos))
	for i := range dist {
		dist[i] = -1
	}
	dist[target] = 0
	queue := []int{target}
	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]
		for _, next := range s.roads.next[node] {
			if next >= 0 && dist[next] < 0 {
				dist[next] = dist[node] + 1
				queue = append(queue, next)
			}
		}
	}
	s.copDist = dist
}

// pickNextFor chooses where a car turns at the end of a street: a police car in pursuit, or a mob car, takes the street
// that leads closest to the player, anyone else picks at random.
func (s *Simulation) pickNextFor(car *trafficCar, at, from int) int {
	chasing := car.Mob || car.Cop && s.stars() > 0
	if !chasing || s.copDist == nil {
		return s.pickNext(at, from)
	}
	best, bestDistance := -1, math.MaxInt
	for _, node := range s.roads.next[at] {
		if node < 0 || node == from || s.copDist[node] < 0 {
			continue
		}
		if s.copDist[node] < bestDistance {
			best, bestDistance = node, s.copDist[node]
		}
	}
	if best < 0 {
		return s.pickNext(at, from)
	}
	return best
}

// placeCop tries once to put a police car on a random street, well away from the player.
func (s *Simulation) placeCop() (trafficCar, bool) {
	edge := s.laneEdges[s.trafficRng.IntN(len(s.laneEdges))]
	car := trafficCar{cruise: copCruiseMin + (copCruiseMax-copCruiseMin)*s.trafficRng.Float64()}
	car.Cop, car.Model = true, copModel
	s.startRoute(&car, edge[0], edge[1], s.pickNextFor(&car, edge[1], edge[0]))
	car.dist = s.trafficRng.Float64() * math.Max(0, car.path.enter-40)
	car.speed = car.cruise
	pos, heading := car.path.at(car.dist)
	car.X, car.Y, car.Angle = pos.x, pos.y, heading

	px, py := s.playerPos()
	if math.Hypot(car.X-px, car.Y-py) < copSpawnAway || s.overlapsTraffic(car.Vehicle, carSpacing) || s.overlapsParked(car.Vehicle) {
		return car, false
	}
	// Start a handful of streets away, so the police arrive in good time but not out of nowhere.
	if s.copDist != nil {
		if d := s.copDist[edge[1]]; d < copMinStreets || d > copMaxStreets {
			return car, false
		}
	}
	return car, true
}

func (s *Simulation) copCarCount() int {
	n := 0
	for _, car := range s.traffic {
		if car.Cop {
			n++
		}
	}
	return n
}

// spawnCop puts an officer on the pavement beside a car's driver door.
func (s *Simulation) spawnCop(v Vehicle) {
	x, y := doorSpot(v.X, v.Y, v.Angle, -1)
	if !s.walkable(x, y) {
		x, y = doorSpot(v.X, v.Y, v.Angle, 1)
	}
	s.cops = append(s.cops, Cop{X: x, Y: y, Heading: math.Atan2(y-v.Y, x-v.X), Health: copHealth})
}

// carHitsCop reports whether the player's moving car is on top of an officer.
func (s *Simulation) carHitsCop(cop Cop) bool {
	if cop.Down || s.onFoot || s.wasted || s.busted {
		return false
	}
	return math.Abs(s.car.Speed) > pedHitSpeed && math.Hypot(cop.X-s.car.X, cop.Y-s.car.Y) < carRadius+pedRadius
}

// knockDownCop throws an officer ahead of the car and leaves them on the ground, which the police take very badly.
func (s *Simulation) knockDownCop(cop *Cop) {
	cop.Down, cop.downFor, cop.Health = true, copDownSeconds, 0
	sin, cos := math.Sincos(s.car.Angle)
	direction := math.Copysign(1, s.car.Speed)
	for range int(math.Abs(s.car.Speed) * pedKnockback) {
		x, y := cop.X+cos*direction, cop.Y+sin*direction
		if !s.walkable(x, y) {
			break
		}
		cop.X, cop.Y = x, y
	}
	s.spillDrink(cop.X, cop.Y, math.Atan2(sin*direction, cos*direction))
	s.commit(CrimeRunOverCop)
}

// hurtCop damages an officer; one that runs out of health goes down.
func (s *Simulation) hurtCop(cop *Cop, amount, angle float64) {
	cop.Health -= amount
	s.commit(CrimeShootCop)
	if cop.Health <= 0 && !cop.Down {
		cop.Down, cop.downFor = true, copDownSeconds
		s.spillDrink(cop.X, cop.Y, angle)
		s.commit(CrimeCopDown)
	}
}

// stepPolice sends the police after a wanted player and stands them down when the heat is off.
func (s *Simulation) stepPolice() {
	stars := s.stars()
	px, py := s.playerPos()

	s.copsSee = false
	for _, car := range s.traffic {
		if car.Cop && car.Damage < MaxHealth && math.Hypot(car.X-px, car.Y-py) < copSight && s.city.sees(car.X, car.Y, px, py) {
			s.copsSee = true
		}
	}
	for _, cop := range s.cops {
		if !cop.Down && math.Hypot(cop.X-px, cop.Y-py) < copSight && s.city.sees(cop.X, cop.Y, px, py) {
			s.copsSee = true
		}
	}

	if stars == 0 {
		s.standDown(px, py)
	} else {
		s.standDownFor = 0
		s.refreshPursuit()
		s.dispatch(stars)
		s.driveCops(stars, px, py)
	}
	s.walkCops(stars, px, py)
	s.arrestPlayer(px, py)
}

// dispatch keeps as many police cars on the road as the wanted level calls for, one more every second at most.
func (s *Simulation) dispatch(stars int) {
	s.dispatchTick++
	if s.dispatchTick%TicksPerSecond != 0 || s.copCarCount() >= copCarsFor[stars] || len(s.laneEdges) == 0 {
		return
	}
	for attempts := 0; attempts < 30; attempts++ {
		if car, ok := s.placeCop(); ok {
			s.traffic = append(s.traffic, car)
			s.publishTraffic()
			return
		}
	}
}

// driveCops lets police cars near the player put officers out on the pavement, and shoot when the level is high.
func (s *Simulation) driveCops(stars int, px, py float64) {
	onFoot := 0
	for _, cop := range s.cops {
		if !cop.Down {
			onFoot++
		}
	}
	for i := range s.traffic {
		car := &s.traffic[i]
		if !car.Cop || car.Damage >= MaxHealth {
			continue
		}
		car.dismountWait = math.Max(0, car.dismountWait-stepSeconds)
		car.fireWait = math.Max(0, car.fireWait-stepSeconds)
		distance := math.Hypot(car.X-px, car.Y-py)

		if distance < copDismountRange && math.Abs(car.speed) < 30 && car.dismountWait == 0 && onFoot < stars*2 {
			s.spawnCop(car.Vehicle)
			onFoot++
			car.dismountWait = copDismountEvery
		}
		if stars >= 3 && car.fireWait == 0 && distance < copShootRange+30 && s.city.sees(car.X, car.Y, px, py) {
			s.copFire(car.X, car.Y, px, py)
			car.fireWait = copFireInterval * 1.4
		}
	}
}

// copFire sends a police round from (x, y) at a target, a little off line.
func (s *Simulation) copFire(x, y, tx, ty float64) {
	angle := math.Atan2(ty-y, tx-x) + (s.combatRng.Float64()*2-1)*copSpread
	sin, cos := math.Sincos(angle)
	s.spawnBullet(x+cos*muzzleReach, y+sin*muzzleReach, angle, copBulletSpeed, copDamage, copBulletReach, true)
	s.shots = append(s.shots, Shot{X: x + cos*muzzleReach, Y: y + sin*muzzleReach, Angle: angle, Cop: true})
}

// walkCops moves every officer on foot: towards the player, shooting once the level is high enough and they have a
// clear line.
func (s *Simulation) walkCops(stars int, px, py float64) {
	live := s.cops[:0]
	for _, cop := range s.cops {
		if s.carHitsCop(cop) {
			s.knockDownCop(&cop)
		}
		if cop.Down {
			if cop.downFor -= stepSeconds; cop.downFor <= 0 {
				continue
			}
			live = append(live, cop)
			continue
		}
		cop.fireWait = math.Max(0, cop.fireWait-stepSeconds)
		dx, dy := px-cop.X, py-cop.Y
		distance := math.Hypot(dx, dy)
		sees := distance < copShootRange && s.city.sees(cop.X, cop.Y, px, py)
		armed := stars >= 2

		if armed && sees && cop.fireWait == 0 {
			s.copFire(cop.X, cop.Y, px, py)
			cop.fireWait = copFireInterval
			if stars >= 4 {
				cop.fireWait = copFireInterval * 0.65
			}
		}
		holdBack := armed && sees && distance < copCloseIn+10
		if stars > 0 && distance > 1 && !(armed && sees && distance <= copCloseIn+30) && !holdBack {
			step := copSpeed * stepSeconds
			nx, ny := dx/distance*step, dy/distance*step
			moved := 0.0
			if s.landWalkable(cop.X+nx, cop.Y) {
				cop.X += nx
				moved += math.Abs(nx)
			}
			if s.landWalkable(cop.X, cop.Y+ny) {
				cop.Y += ny
				moved += math.Abs(ny)
			}
			cop.Stride += moved
		}
		if distance > 1 {
			cop.Heading = math.Atan2(dy, dx)
		}
		live = append(live, cop)
	}
	s.cops = live
}

// arrestPlayer builds up an arrest while an officer is holding the player, and busts them when it completes.
func (s *Simulation) arrestPlayer(px, py float64) {
	holding := false
	if s.stars() > 0 && !s.wasted && !s.busted && (s.onFoot || math.Abs(s.car.Speed) <= arrestMaxCarSpeed) {
		for _, cop := range s.cops {
			if !cop.Down && math.Hypot(cop.X-px, cop.Y-py) < arrestReach {
				holding = true
			}
		}
	}
	if !holding {
		s.arrest = math.Max(0, s.arrest-2*stepSeconds)
		return
	}
	if s.arrest += stepSeconds; s.arrest >= arrestSeconds {
		s.busted = true
		s.bustedFor = 0
		s.coins -= s.coins / 4
		s.ClearInventory()
	}
}

// standDown packs the police away once the heat is off: out of sight, or after a while.
func (s *Simulation) standDown(px, py float64) {
	if len(s.cops) == 0 && s.copCarCount() == 0 {
		s.standDownFor = 0
		return
	}
	s.standDownFor += stepSeconds
	timedOut := s.standDownFor > standDownSeconds

	cops := s.cops[:0]
	for _, cop := range s.cops {
		if timedOut || math.Hypot(cop.X-px, cop.Y-py) > standDownFar {
			continue
		}
		cops = append(cops, cop)
	}
	s.cops = cops

	removed := false
	for i := len(s.traffic) - 1; i >= 0; i-- {
		car := s.traffic[i]
		if car.Cop && (timedOut || math.Hypot(car.X-px, car.Y-py) > standDownFar) {
			s.traffic = append(s.traffic[:i], s.traffic[i+1:]...)
			removed = true
		}
	}
	if removed {
		s.rebuildBoxOwners()
		s.publishTraffic()
	}
}
