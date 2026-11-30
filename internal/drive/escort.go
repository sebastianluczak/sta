package drive

import (
	"image"
	"math"
	"slices"
)

const (
	// mobCars is how many mob cars chase the player once the VIP is aboard. It does not grow.
	mobCars = 3
	// The mob cars start this far from the player's car, so they are on top of them quickly but not out of nowhere.
	mobSpawnMin, mobSpawnMax = 220.0, 380.0
	mobCruiseMin             = 105.0 // Faster than the police, so a car that sits still gets caught.
	mobCruiseMax             = 122.0
	mobShootRange            = 170.0
	mobFireInterval          = 1.15

	vipHealth      = 100.0
	vipBulletShare = 0.9 // A round that hits the player's car does this much of its damage to the VIP too.
	vipCrashShare  = 0.6 // And a crash this share of what it costs the car.
	pickupReach    = 34.0
	pickupMaxSpeed = 25.0
	escortBonusMax = 250 // On top of the base reward, in proportion to the VIP's health on arrival.
	escortReward   = 500
	// The VIP waits this far from the player, and is then taken this far.
	vipFarMin, vipFarMax = 450.0, 1400.0
	escortDriveMin       = 800.0
	escortDriveMax       = 1500.0

	mobModel = 0 // Mob cars are black sedans.
	mobPaint = 0
)

// vipPoint finds somewhere for the VIP to wait: a pavement corner, well away from the player.
func (s *Simulation) vipPoint(px, py float64) (nodeIndex int, ok bool) {
	var options []int
	for i, node := range s.city.Nodes {
		if len(node.Links) == 0 {
			continue
		}
		d := math.Hypot(float64(node.Pos.X)-px, float64(node.Pos.Y)-py)
		if d >= vipFarMin && d <= vipFarMax && s.city.clearFor(float64(node.Pos.X), float64(node.Pos.Y), pedRadius) {
			options = append(options, i)
		}
	}
	if len(options) == 0 {
		return 0, false
	}
	return options[s.missionRng.IntN(len(options))], true
}

// safeHouse picks the intersection the VIP is taken to: a good drive from where they were picked up.
func (s *Simulation) safeHouse(from vec) (image.Point, bool) {
	var options []image.Point
	for i, pos := range s.roads.pos {
		around := s.roads.next[i]
		if around[0] < 0 && around[1] < 0 && around[2] < 0 && around[3] < 0 {
			continue
		}
		if d := pos.sub(from).length(); d >= escortDriveMin && d <= escortDriveMax {
			options = append(options, image.Pt(int(pos.x), int(pos.y)))
		}
	}
	if len(options) == 0 {
		return image.Point{}, false
	}
	return options[s.missionRng.IntN(len(options))], true
}

func (s *Simulation) buildEscortMission() (*Mission, bool) {
	px, py := s.playerPos()
	node, ok := s.vipPoint(px, py)
	if !ok {
		return nil, false
	}
	at := s.city.Nodes[node].Pos
	drop, ok := s.safeHouse(vec{float64(at.X), float64(at.Y)})
	if !ok {
		return nil, false
	}
	s.peds = append(s.peds, Pedestrian{
		X: float64(at.X), Y: float64(at.Y), State: PedWalking, Look: s.missionRng.IntN(PedLooks),
		Escort: true, from: node, to: node, speed: 14,
	})
	return &Mission{
		Kind: MissionEscort, Title: "GET HIM OUT", Reward: escortReward, Left: 420, Escort: true, Health: vipHealth, dropoff: drop,
		Briefing: []string{"A WITNESS NEEDS TO LEAVE TOWN.", "PICK HIM UP. LOSE THE MOB."},
	}, true
}

// waitingVIP finds the pedestrian the player has to pick up, if they have not been yet.
func (s *Simulation) waitingVIP() (Pedestrian, int, bool) {
	i := slices.IndexFunc(s.peds, func(p Pedestrian) bool { return p.Escort })
	if i < 0 {
		return Pedestrian{}, -1, false
	}
	return s.peds[i], i, true
}

// stepEscortMission runs the pickup, the drive and the drop-off.
func (s *Simulation) stepEscortMission(m *Mission) {
	px, py := s.playerPos()
	switch {
	case m.aboard:
		s.stepEscortDrive(m)
	default:
		ped, i, waiting := s.waitingVIP()
		if !waiting {
			s.endMission(false, "THE VIP IS GONE")
			return
		}
		if s.onFoot {
			m.Objective = "GET A CAR AND PICK UP THE VIP"
			return
		}
		m.Objective = "PICK UP THE MARKED VIP"
		if math.Hypot(ped.X-px, ped.Y-py) <= pickupReach && math.Abs(s.car.Speed) <= pickupMaxSpeed {
			s.peds = slices.Delete(s.peds, i, i+1)
			m.aboard = true
			s.refreshPursuit()
			s.spawnMobCars(px, py)
			s.say(px, py, "GO GO GO! THEY ARE BEHIND US!", true)
		}
	}
}

func (s *Simulation) stepEscortDrive(m *Mission) {
	px, py := s.playerPos()
	switch {
	case s.onFoot:
		s.endMission(false, "YOU LEFT THE VIP")
		return
	case m.Health <= 0:
		s.endMission(false, "THE VIP DIED")
		return
	}
	s.refreshPursuit()
	s.driveMobs(px, py)
	m.Objective = "GET THE VIP TO THE SAFE HOUSE"
	if math.Hypot(px-float64(m.dropoff.X), py-float64(m.dropoff.Y)) <= dropRadius && math.Abs(s.car.Speed) <= dropMaxSpeed {
		m.Reward = escortReward + int(math.Round(escortBonusMax*m.Health/vipHealth))
		s.endMission(true, "")
	}
}

// hurtVIP wounds the passenger, if there is one.
func (s *Simulation) hurtVIP(amount float64) {
	if m := s.mission; m != nil && m.Kind == MissionEscort && m.aboard {
		m.Health = math.Max(0, m.Health-amount)
	}
}

// IsMob reports whether a vehicle is one of the mob's cars.
func (v Vehicle) IsMob() bool { return v.Mob }

// placeMob tries once to put a mob car on a street, a short way from the player.
func (s *Simulation) placeMob(px, py, nearest, farthest float64) (trafficCar, bool) {
	edge := s.laneEdges[s.trafficRng.IntN(len(s.laneEdges))]
	car := trafficCar{cruise: mobCruiseMin + (mobCruiseMax-mobCruiseMin)*s.trafficRng.Float64()}
	car.Mob, car.Model, car.Color = true, mobModel, mobPaint
	s.startRoute(&car, edge[0], edge[1], s.pickNextFor(&car, edge[1], edge[0]))
	car.dist = s.trafficRng.Float64() * math.Max(0, car.path.enter-40)
	car.speed = car.cruise
	pos, heading := car.path.at(car.dist)
	car.X, car.Y, car.Angle = pos.x, pos.y, heading
	d := math.Hypot(car.X-px, car.Y-py)
	if d < nearest || d > farthest || s.overlapsTraffic(car.Vehicle, carSpacing*1.5) || s.overlapsParked(car.Vehicle) {
		return car, false
	}
	return car, true
}

// spawnMobCars puts the mob on the road behind the player: three cars, however it goes.
func (s *Simulation) spawnMobCars(px, py float64) {
	if len(s.laneEdges) == 0 {
		return
	}
	for placed, window := 0, 1.0; placed < mobCars; {
		var added bool
		for attempts := 0; attempts < 400 && !added; attempts++ {
			if car, ok := s.placeMob(px, py, mobSpawnMin/window, mobSpawnMax*window); ok {
				s.traffic = append(s.traffic, car)
				added = true
			}
		}
		if added {
			placed++
			continue
		}
		if window *= 1.5; window > 4 {
			break // Nowhere to put another: the player has fewer to deal with.
		}
	}
	s.publishTraffic()
}

// removeMobCars sends the mob home when the job is over.
func (s *Simulation) removeMobCars() {
	before := len(s.traffic)
	s.traffic = slices.DeleteFunc(s.traffic, func(c trafficCar) bool { return c.Mob })
	if len(s.traffic) != before {
		s.rebuildBoxOwners()
		s.publishTraffic()
	}
}

// driveMobs lets the mob cars shoot at the player's car when they are near and can see it.
func (s *Simulation) driveMobs(px, py float64) {
	for i := range s.traffic {
		car := &s.traffic[i]
		if !car.Mob || car.Damage >= MaxHealth {
			continue
		}
		car.fireWait = math.Max(0, car.fireWait-stepSeconds)
		if car.fireWait == 0 && math.Hypot(car.X-px, car.Y-py) < mobShootRange && s.city.sees(car.X, car.Y, px, py) {
			s.copFire(car.X, car.Y, px, py)
			car.fireWait = mobFireInterval
		}
	}
}
