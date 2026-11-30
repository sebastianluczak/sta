package drive

import (
	"math"
	"math/rand/v2"
)

const (
	// VehicleColors is the number of paint jobs a traffic or parked car can have.
	VehicleColors = 13
	// VehicleModels is the number of body styles: the game draws a different silhouette for each.
	VehicleModels = 7

	vehicleLength = 18.0
	vehicleWidth  = 10.0

	laneOffset = 16.0 // Lane centres sit this far either side of a street's centreline.
	boxHalf    = roadWidth / 2

	trafficCount  = 130
	trafficSeed   = 2077
	parkedChance  = 0.55
	cruiseMin     = 42.0 // Cruising speeds, in pixels per second.
	cruiseMax     = 68.0
	curveSpeed    = 24.0
	trafficAccel  = 70.0
	trafficBrake  = 180.0
	followGap     = 5.0 // Bumper-to-bumper distance a car settles at behind whatever it follows.
	followGain    = 2.2
	stopLineSlack = 14.0 // Within this distance of the intersection a car asks to enter it.
	exitClearance = 24.0 // A car waits at the intersection while the lane it is heading for is blocked this close to the exit.
	spawnClearing = 70.0 // No traffic spawns this close to the player.
	carSpacing    = 28.0
	maxTurnRate   = 5.0 // Radians per second a car may swing its nose.
)

// Vehicle is the pose of a traffic or parked car, in pixels and radians.
type Vehicle struct {
	X, Y, Angle float64
	Color       int // Paint job, from 0 to VehicleColors-1.
	Model       int // Body style, from 0 to VehicleModels-1.
	IsBraking   bool
	DoorOpen    bool    // The driver's door is standing open.
	Damage      float64 // Wear from crashes and blasts, from 0 (new) up to MaxHealth (broken down).
	Fire        float64 // Seconds the car has been burning, or 0 if it is not on fire.
	Wreck       bool    // Exploded: a burnt-out shell that is only in the way.
	WreckAge    float64 // Seconds since it exploded.
	Empty       bool    // Nobody is in it: a car the player left behind.
	Cop         bool    // A police car.
	Sink        float64 // How far under the sea it has gone, from 0 to 1.
	Mission     bool    // The car a job is about.
	Mob         bool    // One of the mob's cars, which chase the player and shoot.
}

type vec struct{ x, y float64 }

func (a vec) add(b vec) vec             { return vec{a.x + b.x, a.y + b.y} }
func (a vec) sub(b vec) vec             { return vec{a.x - b.x, a.y - b.y} }
func (a vec) mul(k float64) vec         { return vec{a.x * k, a.y * k} }
func (a vec) dot(b vec) float64         { return a.x*b.x + a.y*b.y }
func (a vec) length() float64           { return math.Hypot(a.x, a.y) }
func (a vec) lerp(b vec, t float64) vec { return a.add(b.sub(a).mul(t)) }

// The four ways along a street, in clockwise order on screen, so the direction to the right of k is (k+1)%4.
var directions = [4]vec{{1, 0}, {0, 1}, {-1, 0}, {0, -1}}

func direction(k int) vec { return directions[k%4] }

// roadGraph joins the street intersections that can be driven between.
type roadGraph struct {
	pos  []vec    // Intersection centres.
	next [][4]int // The intersection reached by driving off in each direction, or -1.
}

func newRoadGraph(city City) roadGraph {
	cols, rows := len(city.StreetsX), len(city.StreetsY)
	g := roadGraph{pos: make([]vec, cols*rows), next: make([][4]int, cols*rows)}
	valid := make([]bool, cols*rows)
	for j, y := range city.StreetsY {
		for i, x := range city.StreetsX {
			node := j*cols + i
			g.pos[node] = vec{float64(x), float64(y)}
			g.next[node] = [4]int{-1, -1, -1, -1}
			valid[node] = city.driveable(g.pos[node], vec{1, 0}) && city.driveable(g.pos[node], vec{0, 1})
		}
	}
	link := func(a, b, k int) {
		if !valid[a] || !valid[b] || !city.laneClear(g.pos[a], g.pos[b]) {
			return
		}
		g.next[a][k] = b
		g.next[b][(k+2)%4] = a
	}
	for j := range rows {
		for i := range cols {
			node := j*cols + i
			if i+1 < cols {
				link(node, node+1, 0)
			}
			if j+1 < rows {
				link(node, node+cols, 1)
			}
		}
	}
	return g
}

// driveable reports whether both lanes of a street are clear at a point on its centreline.
func (c City) driveable(at, along vec) bool {
	side := vec{-along.y, along.x}
	for _, lane := range [...]float64{-laneOffset, laneOffset} {
		p := at.add(side.mul(lane))
		if !c.fits(p.x, p.y) {
			return false
		}
	}
	return true
}

// laneClear reports whether the street between two intersections is dry and open along its whole length.
func (c City) laneClear(from, to vec) bool {
	span := to.sub(from)
	length := span.length()
	along := span.mul(1 / length)
	for d := 0.0; d <= length; d += 16 {
		if !c.driveable(from.add(along.mul(d)), along) {
			return false
		}
	}
	return true
}

func (g roadGraph) directionOf(from, to int) int {
	for k, node := range g.next[from] {
		if node == to {
			return k
		}
	}
	panic("drive: intersections are not adjacent")
}

// trafficPath is the route a car follows along one street and then through the intersection at its end.
type trafficPath struct {
	points []vec
	cum    []float64 // Distance travelled along the path at each point.
	enter  float64   // Distance at which the car reaches the intersection.
}

func (p trafficPath) length() float64 { return p.cum[len(p.cum)-1] }

// at returns the position and heading after travelling d along the path.
func (p trafficPath) at(d float64) (vec, float64) {
	d = clamp(d, 0, p.length())
	i := 1
	for i < len(p.cum)-1 && p.cum[i] < d {
		i++
	}
	from, to := p.points[i-1], p.points[i]
	span := p.cum[i] - p.cum[i-1]
	t := 0.0
	if span > 0 {
		t = (d - p.cum[i-1]) / span
	}
	heading := to.sub(from)
	return from.lerp(to, t), math.Atan2(heading.y, heading.x)
}

// buildPath routes a car along street a->b in its right-hand lane and through intersection b towards c.
// Heading back to a means a U-turn, which only happens at a dead end.
func (g roadGraph) buildPath(a, b, c int) trafficPath {
	k1, k2 := g.directionOf(a, b), g.directionOf(b, c)
	d1, r1 := direction(k1), direction(k1+1)
	d2, r2 := direction(k2), direction(k2+1)
	start := g.pos[a].add(d1.mul(boxHalf)).add(r1.mul(laneOffset))
	entry := g.pos[b].sub(d1.mul(boxHalf)).add(r1.mul(laneOffset))
	exit := g.pos[b].add(d2.mul(boxHalf)).add(r2.mul(laneOffset))

	points := []vec{start, entry}
	const samples = 10
	switch (k2 - k1 + 4) % 4 {
	case 2:
		c1, c2 := entry.add(d1.mul(26)), exit.add(d1.mul(26))
		for i := 1; i < samples; i++ {
			t := float64(i) / samples
			u := 1 - t
			points = append(points, entry.mul(u*u*u).add(c1.mul(3*u*u*t)).add(c2.mul(3*u*t*t)).add(exit.mul(t*t*t)))
		}
	case 1, 3:
		control := entry.add(d1.mul(exit.sub(entry).dot(d1)))
		for i := 1; i < samples; i++ {
			t := float64(i) / samples
			u := 1 - t
			points = append(points, entry.mul(u*u).add(control.mul(2*u*t)).add(exit.mul(t*t)))
		}
	}
	points = append(points, exit)

	cum := make([]float64, len(points))
	for i := 1; i < len(points); i++ {
		cum[i] = cum[i-1] + points[i].sub(points[i-1]).length()
	}
	return trafficPath{points: points, cum: cum, enter: cum[1]}
}

type trafficCar struct {
	Vehicle
	route         [3]int // Intersections the car is driving from and to, and the one it will turn towards next.
	path          trafficPath
	dist          float64
	speed, cruise float64
	hasBox        bool // Holds the intersection it is approaching.
	turnSpeed     float64
	stuck         float64 // Seconds spent barely moving.
	dismountWait  float64 // Seconds before a police car may put out another officer.
	fireWait      float64 // Seconds before a police car may shoot again.
}

// Traffic returns the moving cars. The slice is only valid until the next Step and is read-only.
func (s *Simulation) Traffic() []Vehicle { return s.vehicles }

// Parked returns the cars standing in the car park bays. They never move.
func (s *Simulation) Parked() []Vehicle { return s.parked }

func (s *Simulation) pickNext(at, from int) int {
	options := make([]int, 0, 3)
	for _, node := range s.roads.next[at] {
		if node >= 0 && node != from {
			options = append(options, node)
		}
	}
	if len(options) == 0 {
		return from
	}
	return options[s.trafficRng.IntN(len(options))]
}

func (s *Simulation) startRoute(car *trafficCar, a, b, c int) {
	car.route = [3]int{a, b, c}
	car.path = s.roads.buildPath(a, b, c)
	car.turnSpeed = car.cruise
	if (s.roads.directionOf(b, c)-s.roads.directionOf(a, b)+4)%4 != 0 {
		car.turnSpeed = min(car.cruise, curveSpeed)
	}
}

// placeTraffic tries once to put a new car on a random lane, at least minPlayerDistance from the player and clear of
// every other car. It reports whether the spot was free.
func (s *Simulation) placeTraffic(minPlayerDistance float64) (trafficCar, bool) {
	edge := s.laneEdges[s.trafficRng.IntN(len(s.laneEdges))]
	car := trafficCar{cruise: cruiseMin + (cruiseMax-cruiseMin)*s.trafficRng.Float64()}
	car.Color = s.trafficRng.IntN(VehicleColors)
	car.Model = s.trafficRng.IntN(VehicleModels)
	s.startRoute(&car, edge[0], edge[1], s.pickNext(edge[1], edge[0]))
	car.dist = s.trafficRng.Float64() * math.Max(0, car.path.enter-40)
	car.speed = car.cruise
	pos, heading := car.path.at(car.dist)
	car.X, car.Y, car.Angle = pos.x, pos.y, heading

	px, py := s.playerPos()
	if math.Hypot(car.X-px, car.Y-py) < minPlayerDistance || s.overlapsTraffic(car.Vehicle, carSpacing) || s.overlapsParked(car.Vehicle) {
		return car, false
	}
	return car, true
}

// spawnTraffic puts cars on random lanes, keeping them apart from each other and from the player.
func (s *Simulation) spawnTraffic() {
	s.traffic = s.traffic[:0]
	if len(s.laneEdges) > 0 {
		for attempts := 0; attempts < 40*trafficCount && len(s.traffic) < trafficCount; attempts++ {
			if car, ok := s.placeTraffic(spawnClearing); ok {
				s.traffic = append(s.traffic, car)
			}
		}
	}
	s.publishTraffic()
}

// respawn lifts car i out of a jam and sets it down somewhere the player is not looking.
func (s *Simulation) respawn(i int) {
	for attempts := 0; attempts < 40; attempts++ {
		if car, ok := s.placeTraffic(respawnAway); ok {
			s.traffic[i] = car
			s.rebuildBoxOwners()
			return
		}
	}
}

// rebuildBoxOwners recomputes which car holds which intersection, after cars have been added, moved or removed.
func (s *Simulation) rebuildBoxOwners() {
	for i := range s.boxOwner {
		s.boxOwner[i] = -1
	}
	for i, car := range s.traffic {
		if car.hasBox {
			s.boxOwner[car.route[1]] = i
		}
	}
}

func (s *Simulation) overlapsParked(v Vehicle) bool {
	for _, other := range s.parked {
		if math.Hypot(other.X-v.X, other.Y-v.Y) < carSpacing {
			return true
		}
	}
	return false
}

func (s *Simulation) overlapsTraffic(v Vehicle, spacing float64) bool {
	for _, other := range s.traffic {
		if math.Hypot(other.X-v.X, other.Y-v.Y) < spacing {
			return true
		}
	}
	return false
}

func (s *Simulation) publishTraffic() {
	s.vehicles = s.vehicles[:0]
	for _, car := range s.traffic {
		s.vehicles = append(s.vehicles, car.Vehicle)
	}
}

// parkCars fills a share of the bays in every car park, nose in or backed in.
func (s *Simulation) parkCars(rng *rand.Rand) {
	s.parked = s.parked[:0]
	for _, block := range s.city.Blocks {
		if block.Kind != BlockParking {
			continue
		}
		for _, bay := range stallCentres(block.Lot) {
			if rng.Float64() >= parkedChance {
				continue
			}
			angle := math.Pi / 2
			if rng.IntN(2) == 0 {
				angle = -math.Pi / 2
			}
			s.parked = append(s.parked, Vehicle{
				X:     float64(bay.X) + rng.Float64()*2 - 1,
				Y:     float64(bay.Y) + rng.Float64()*2 - 1,
				Angle: angle + (rng.Float64()-0.5)*0.08,
				Color: rng.IntN(VehicleColors),
				Model: rng.IntN(VehicleModels),
			})
		}
	}
}

func (s *Simulation) stepTraffic() {
	for i := range s.traffic {
		s.stepCar(i)
	}
	s.publishTraffic()
}

func (s *Simulation) stepCar(i int) {
	car := &s.traffic[i]
	limit := car.cruise
	if car.dist >= car.path.enter-12 {
		limit = min(limit, car.turnSpeed)
	}

	box := car.route[1]
	if !car.hasBox {
		if car.dist >= car.path.enter-stopLineSlack && s.tryEnter(i) {
			car.hasBox = true
		} else {
			// Hold short of the intersection: never go faster than can still stop at the line.
			gap := car.path.enter - car.dist - vehicleLength/2 - 1
			limit = min(limit, math.Sqrt(2*trafficBrake*0.7*math.Max(gap, 0)))
		}
	}
	if gap, ok := s.gapAhead(i); ok {
		limit = min(limit, math.Max(0, (gap-followGap)*followGain))
	}
	if car.Damage >= MaxHealth {
		limit = 0 // Broken down.
	}

	switch {
	case car.speed < limit:
		car.speed = min(limit, car.speed+trafficAccel*stepSeconds)
	default:
		car.speed = max(limit, car.speed-trafficBrake*stepSeconds)
	}
	car.IsBraking = car.speed > limit+2

	if car.speed < 1 {
		car.stuck += stepSeconds
	} else {
		car.stuck = 0
	}
	if px, py := s.playerPos(); car.stuck > jamSeconds && car.Damage < MaxHealth && !car.Cop && !car.Mob && math.Hypot(car.X-px, car.Y-py) > jamUnseen {
		s.respawn(i)
		return
	}

	car.dist += car.speed * stepSeconds
	for car.dist >= car.path.length() {
		car.dist -= car.path.length()
		if car.hasBox {
			s.boxOwner[box] = -1
			car.hasBox = false
		}
		a, b := car.route[1], car.route[2]
		s.startRoute(car, a, b, s.pickNextFor(car, b, a))
		box = car.route[1]
	}

	pos, heading := car.path.at(car.dist)
	car.X, car.Y = pos.x, pos.y
	swing := math.Remainder(heading-car.Angle, 2*math.Pi)
	car.Angle += clamp(swing, -maxTurnRate*stepSeconds, maxTurnRate*stepSeconds)
}

// tryEnter claims the intersection for car i if nobody else is in it and the road beyond has room.
func (s *Simulation) tryEnter(i int) bool {
	car := &s.traffic[i]
	box := car.route[1]
	if s.boxOwner[box] != -1 {
		return false
	}
	centre := s.roads.pos[box]
	if px, py := s.playerPos(); math.Abs(px-centre.x) < boxHalf+10 && math.Abs(py-centre.y) < boxHalf+10 {
		return false
	}
	exit := car.path.points[len(car.path.points)-1]
	for j, other := range s.traffic {
		if j != i && math.Hypot(other.X-exit.x, other.Y-exit.y) < exitClearance {
			return false
		}
	}
	s.boxOwner[box] = i
	return true
}

// gapAhead measures the clear distance from car i's nose to the nearest car, pedestrian or the player in its lane.
func (s *Simulation) gapAhead(i int) (float64, bool) {
	car := &s.traffic[i]
	sin, cos := math.Sincos(car.Angle)
	look := 24 + car.speed*0.6
	nearest, found := math.Inf(1), false
	consider := func(x, y, halfLength, halfWidth float64) {
		dx, dy := x-car.X, y-car.Y
		ahead := dx*cos + dy*sin
		if ahead <= 0 || ahead > look+halfLength {
			return
		}
		if math.Abs(-dx*sin+dy*cos) > vehicleWidth/2+halfWidth+2 {
			return
		}
		nearest, found = min(nearest, ahead-vehicleLength/2-halfLength), true
	}
	for j := range s.traffic {
		if j != i {
			consider(s.traffic[j].X, s.traffic[j].Y, vehicleLength/2, vehicleWidth/2)
		}
	}
	if s.onFoot {
		consider(s.walker.X, s.walker.Y, pedRadius, pedRadius)
	} else {
		consider(s.car.X, s.car.Y, vehicleLength/2, vehicleWidth/2)
	}
	for _, v := range s.parked {
		if math.Abs(v.X-car.X) < look+vehicleLength && math.Abs(v.Y-car.Y) < look+vehicleLength {
			consider(v.X, v.Y, vehicleLength/2, vehicleWidth/2)
		}
	}
	for _, ped := range s.peds {
		consider(ped.X, ped.Y, pedRadius, pedRadius)
	}
	for _, cop := range s.cops {
		consider(cop.X, cop.Y, pedRadius, pedRadius)
	}
	return nearest, found
}

// pose is a car's oriented rectangle on the ground.
type pose struct{ x, y, cos, sin float64 }

func poseOf(x, y, angle float64) pose {
	sin, cos := math.Sincos(angle)
	return pose{x, y, cos, sin}
}

// overlaps reports whether two cars' bodies touch, using the separating axis test on their rectangles.
func (a pose) overlaps(b pose) bool {
	dx, dy := b.x-a.x, b.y-a.y
	if dx*dx+dy*dy > vehicleLength*vehicleLength {
		return false
	}
	const halfLength, halfWidth = vehicleLength / 2, vehicleWidth / 2
	for _, axis := range [...]vec{{a.cos, a.sin}, {-a.sin, a.cos}, {b.cos, b.sin}, {-b.sin, b.cos}} {
		reach := func(p pose) float64 {
			return halfLength*math.Abs(axis.x*p.cos+axis.y*p.sin) + halfWidth*math.Abs(-axis.x*p.sin+axis.y*p.cos)
		}
		if math.Abs(dx*axis.x+dy*axis.y) > reach(a)+reach(b) {
			return false
		}
	}
	return true
}
