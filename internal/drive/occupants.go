package drive

import (
	"image"
	"math"
	"math/rand/v2"
	"slices"
)

// Role is what someone inside a building is doing there.
type Role int

const (
	RoleKeeper  Role = iota + 1 // Stands behind the counter and sells things.
	RoleBrowser                 // Wanders about, stopping to look at the shelves.
	RolePatron                  // Sits at a table or on a sofa.
	RoleWorker                  // Sits at a desk.
	RoleGuard                   // Patrols a warehouse, and shoots at intruders.
)

// Uniform is the clothes a member of staff wears; the game paints each one.
type Uniform int

const (
	UniformNone Uniform = iota
	UniformApron
	UniformGunsmith
	UniformBartender
	UniformOffice
	UniformGuard
	UniformFence
	UniformKinds
)

// Mood is how someone inside a building is taking the player's presence.
type Mood int

const (
	MoodCalm     Mood = iota
	MoodStartled      // Has seen the gun or heard a shot, and is about to react.
	MoodHandsUp       // Frozen with their hands in the air.
	MoodFleeing       // Running for a door.
	MoodAlert         // A guard who has seen an intruder, and is hunting them.
	MoodDown          // A guard who has been shot and lies on the floor.
)

// Occupant is a person inside a building. Heading is in radians and Stride is how far they have walked, for animating
// their steps.
type Occupant struct {
	Role     Role
	Uniform  Uniform
	Look     int // Outfit from the crowd's, 0 to PedLooks-1, for those without a uniform.
	Seated   bool
	Mood     Mood
	StoryTag StoryTag // Set for someone the story is about; StoryNone for everyone else.
	X, Y     float64
	Heading  float64
	Stride   float64
	Weapon   Weapon // The weapon carried by a guard.

	path  []image.Point
	pause float64
	spot  int
	delay float64 // Seconds before a startled person reacts.
	gone  bool    // Has left the building.

	health   float64     // Of a guard.
	fireWait float64     // Seconds until a guard may fire again.
	lost     float64     // Seconds since a hunting guard last saw the player.
	repath   float64     // Seconds until a hunting guard works out a new route.
	lastSeen image.Point // Where a hunting guard last saw the player.
	night    bool        // A guard who stays on through the night.

	suspicion float64 // How long a guard on patrol has been watching the player, less what they have forgotten.
	suspect   bool    // The guard has said so.
}

// BrowseSpot is somewhere a browser stops to look at a shelf: a point on the floor and the way the shelf lies.
type BrowseSpot struct {
	At     image.Point
	Facing float64
}

const (
	browserSpeed = 14.0 // Pixels per second.
	talkReach    = 14.0
	shelfReach   = 8.0
	// avoidReach is how close a browser will walk to the player or the shopkeeper before going round.
	avoidReach = 7.0

	// sightReach is how far someone can see a gun in the player's hand, if nothing tall is in the way.
	sightReach = 160.0
	// calmAfter is how long, with the gun put away and no shots, before a frightened room settles down.
	calmAfter = 4.0
	// fleeSpeed is how fast frightened people run out of a building, in pixels per second.
	fleeSpeed = 36.0
	// fleeOutside is how far past the door they run before they become ordinary frightened pedestrians.
	fleeOutside = 10
	// repopulateSeconds is how long the player must stay away for a building to fill up again.
	repopulateSeconds = 60.0
	// gaspBudget is how many people speak up when a room is startled, so a crowd does not bury the screen in bubbles.
	gaspBudget = 2
)

// walkGrid samples a floor every few pixels: which points a person can stand on. One grid covers a single building's
// floor; a larger one can cover the whole city. It is built once and used to check a layout and to route people about.
type walkGrid struct {
	origin  image.Point
	columns int
	rows    int
	free    []bool
}

// newWalkGrid grids a building's floor from its walls and furniture.
func newWalkGrid(in Interior) *walkGrid {
	g := &walkGrid{
		origin:  in.Building.Min,
		columns: in.Building.Dx()/gridStep + 1,
		rows:    in.Building.Dy()/gridStep + 1,
	}
	g.free = make([]bool, g.columns*g.rows)
	for row := range g.rows {
		for column := range g.columns {
			p := g.point(image.Pt(column, row))
			g.free[row*g.columns+column] = !in.blocks(float64(p.X), float64(p.Y), pedRadius)
		}
	}
	return g
}

func (g *walkGrid) point(cell image.Point) image.Point {
	return g.origin.Add(cell.Mul(gridStep))
}

func (g *walkGrid) cell(p image.Point) image.Point {
	rel := p.Sub(g.origin)
	return image.Pt((rel.X+gridStep/2)/gridStep, (rel.Y+gridStep/2)/gridStep)
}

func (g *walkGrid) inside(c image.Point) bool {
	return c.X >= 0 && c.Y >= 0 && c.X < g.columns && c.Y < g.rows
}

func (g *walkGrid) isFree(c image.Point) bool { return g.inside(c) && g.free[c.Y*g.columns+c.X] }

var neighbours = [...]image.Point{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}

// flood marks every cell a walker can reach from a start point.
func (g *walkGrid) flood(start image.Point) []bool {
	seen := make([]bool, len(g.free))
	first := g.cell(start)
	if !g.isFree(first) {
		return seen
	}
	seen[first.Y*g.columns+first.X] = true
	queue := []image.Point{first}
	for len(queue) > 0 {
		cell := queue[0]
		queue = queue[1:]
		for _, step := range neighbours {
			next := cell.Add(step)
			if g.isFree(next) && !seen[next.Y*g.columns+next.X] {
				seen[next.Y*g.columns+next.X] = true
				queue = append(queue, next)
			}
		}
	}
	return seen
}

// reaches reports whether a flood got to within a cell of a point.
func (g *walkGrid) reaches(seen []bool, p image.Point) bool {
	cell := g.cell(p)
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			if c := cell.Add(image.Pt(dx, dy)); g.inside(c) && seen[c.Y*g.columns+c.X] {
				return true
			}
		}
	}
	return false
}

// path finds the shortest route between two points over free cells, keeping avoidReach clear of the points to avoid.
// It returns the points to walk through, ending at the destination, or nil if there is no way.
func (g *walkGrid) path(from, to image.Point, avoid []image.Point) []image.Point {
	start, goal := g.cell(from), g.cell(to)
	open := func(c image.Point) bool {
		if !g.isFree(c) {
			return false
		}
		p := g.point(c)
		for _, a := range avoid {
			if distanceSquared(p, a) < avoidReach*avoidReach {
				return false
			}
		}
		return true
	}
	if !g.isFree(start) || !g.isFree(goal) {
		return nil
	}
	parent := make([]int32, len(g.free))
	for i := range parent {
		parent[i] = -2
	}
	index := func(c image.Point) int { return c.Y*g.columns + c.X }
	parent[index(start)] = -1
	queue := []image.Point{start}
	for len(queue) > 0 {
		cell := queue[0]
		queue = queue[1:]
		if cell == goal {
			var route []image.Point
			for at := index(cell); parent[at] != -1; at = int(parent[at]) {
				route = append(route, g.point(image.Pt(at%g.columns, at/g.columns)))
			}
			slices.Reverse(route)
			if len(route) > 0 {
				route[len(route)-1] = to
			}
			return route
		}
		for _, step := range neighbours {
			next := cell.Add(step)
			if g.inside(next) && parent[index(next)] == -2 && (open(next) || next == goal) {
				parent[index(next)] = int32(index(cell))
				queue = append(queue, next)
			}
		}
	}
	return nil
}

// nearestFree is the free cell centre closest to a point, which for someone sitting in a chair is a step away.
func (g *walkGrid) nearestFree(p image.Point) (image.Point, bool) {
	around := g.cell(p)
	best, bestDistance, found := image.Point{}, math.MaxInt, false
	for dy := -6; dy <= 6; dy++ {
		for dx := -6; dx <= 6; dx++ {
			c := around.Add(image.Pt(dx, dy))
			if !g.isFree(c) {
				continue
			}
			if d := distanceSquared(g.point(c), p); d < bestDistance {
				best, bestDistance, found = g.point(c), d, true
			}
		}
	}
	return best, found
}

// sees reports whether nothing tall stands between two points in the room.
func (in Interior) sees(ax, ay, bx, by float64) bool {
	dx, dy := bx-ax, by-ay
	distance := math.Hypot(dx, dy)
	if distance == 0 {
		return true
	}
	return castRay(in.sight, ax, ay, dx/distance, dy/distance, distance) >= distance
}

// fleePath is a way out of the room for someone at a point: to the door farthest from the player that can be reached,
// and a few steps beyond it. It is nil if no door can be reached.
func (in Interior) fleePath(from, player image.Point) []image.Point {
	grid := in.walkable()
	start, ok := grid.nearestFree(from)
	if !ok {
		return nil
	}
	var doors []Opening
	for _, opening := range in.Openings {
		if opening.Kind == OpeningDoor {
			doors = append(doors, opening)
		}
	}
	middle := func(o Opening) image.Point { return o.Span.Min.Add(o.Span.Size().Div(2)) }
	slices.SortFunc(doors, func(a, b Opening) int {
		return distanceSquared(middle(b), player) - distanceSquared(middle(a), player)
	})
	for _, door := range doors {
		route := grid.path(start, in.doorInside(door), nil)
		if route == nil {
			continue
		}
		outside := middle(door).Sub(door.Inward.Mul(WallThickness + fleeOutside))
		var path []image.Point
		if start != from {
			path = append(path, start)
		}
		return append(append(path, route...), outside)
	}
	return nil
}

// frontDoorInside is a floor point just inside the first door.
func (in Interior) frontDoorInside() image.Point {
	for _, opening := range in.Openings {
		if opening.Kind == OpeningDoor {
			return in.doorInside(opening)
		}
	}
	return in.Floor.Min.Add(in.Floor.Size().Div(2))
}

func (in Interior) doorInside(opening Opening) image.Point {
	middle := opening.Span.Min.Add(opening.Span.Size().Div(2))
	return middle.Add(opening.Inward.Mul(WallThickness))
}

func (in *Interior) walkable() *walkGrid {
	if in.grid == nil {
		in.grid = newWalkGrid(*in)
	}
	return in.grid
}

// seat is somewhere to sit and the way a person sitting there faces.
type seat struct {
	x, y    float64
	heading float64
	kind    FurnitureKind
}

// seats lists every place to sit in the room: a chair on each side of a table, the chair at each desk and three
// cushions on each sofa.
func (in Interior) seats() []seat {
	var seats []seat
	for _, f := range in.Furniture {
		r := f.Rect
		cx, cy := float64(r.Min.X+r.Max.X)/2, float64(r.Min.Y+r.Max.Y)/2
		switch f.Kind {
		case FurnitureTable:
			seats = append(seats,
				seat{float64(r.Min.X) + 2, cy, 0, f.Kind},
				seat{float64(r.Max.X) - 2, cy, math.Pi, f.Kind},
				seat{cx, float64(r.Min.Y) + 2, math.Pi / 2, f.Kind},
				seat{cx, float64(r.Max.Y) - 2, -math.Pi / 2, f.Kind})
		case FurnitureDesk:
			seats = append(seats, seat{cx, float64(r.Max.Y) - 3.8, -math.Pi / 2, f.Kind})
		case FurnitureSofa:
			seats = append(seats, in.sofaSeats(r)...)
		}
	}
	return seats
}

// sofaSeats are the three cushions of a sofa, whose back is against the wall nearest it.
func (in Interior) sofaSeats(r image.Rectangle) []seat {
	cx, cy := float64(r.Min.X+r.Max.X)/2, float64(r.Min.Y+r.Max.Y)/2
	var seats []seat
	for k := range 3 {
		if r.Dx() >= r.Dy() {
			x := float64(r.Min.X) + 2.2 + (float64(k)+0.5)*(float64(r.Dx())-4.4)/3
			if float64(in.Floor.Max.Y)-cy < cy-float64(in.Floor.Min.Y) {
				seats = append(seats, seat{x, float64(r.Max.Y) - 6.5, -math.Pi / 2, FurnitureSofa}) // Back to the south wall.
			} else {
				seats = append(seats, seat{x, float64(r.Min.Y) + 6.5, math.Pi / 2, FurnitureSofa})
			}
			continue
		}
		y := float64(r.Min.Y) + 2.2 + (float64(k)+0.5)*(float64(r.Dy())-4.4)/3
		if float64(in.Floor.Max.X)-cx < cx-float64(in.Floor.Min.X) {
			seats = append(seats, seat{float64(r.Max.X) - 6.5, y, math.Pi, FurnitureSofa})
		} else {
			seats = append(seats, seat{float64(r.Min.X) + 6.5, y, 0, FurnitureSofa})
		}
	}
	return seats
}

// keeperPost finds where the shopkeeper stands: behind the first counter, on the side farther from the front door.
func (in Interior) keeperPost(front image.Point) (x, y, heading float64, ok bool) {
	for _, f := range in.Furniture {
		if f.Kind != FurnitureCounter {
			continue
		}
		r := f.Rect
		cx := float64(r.Min.X+r.Max.X) / 2
		best := -1.0
		for _, side := range [...]struct{ y, heading float64 }{
			{float64(r.Min.Y) - 4.5, math.Pi / 2},
			{float64(r.Max.Y) + 4.5, -math.Pi / 2},
		} {
			if !image.Pt(int(cx), int(side.y)).In(in.Floor) || in.blocks(cx, side.y, pedRadius+1) {
				continue
			}
			if d := math.Hypot(cx-float64(front.X), side.y-float64(front.Y)); d > best {
				best, x, y, heading, ok = d, cx, side.y, side.heading, true
			}
		}
		return x, y, heading, ok
	}
	return 0, 0, 0, false
}

// browseSpots lists the places beside the shelves where someone could stand to look at them, that can be reached from
// the front door and are not crowding a shopkeeper.
func (in Interior) browseSpots(front image.Point, keepers []image.Point) []BrowseSpot {
	grid := in.grid
	seen := grid.flood(front)
	var spots []BrowseSpot
	for _, f := range in.Furniture {
		if f.Kind != FurnitureShelf {
			continue
		}
		r := f.Rect
		cx, cy := (r.Min.X+r.Max.X)/2, (r.Min.Y+r.Max.Y)/2
		for _, c := range [...]BrowseSpot{
			{image.Pt(cx, r.Min.Y-5), math.Pi / 2},
			{image.Pt(cx, r.Max.Y+5), -math.Pi / 2},
			{image.Pt(r.Min.X-5, cy), 0},
			{image.Pt(r.Max.X+5, cy), math.Pi},
		} {
			if c.At.In(in.Floor) && !in.blocks(float64(c.At.X), float64(c.At.Y), pedRadius+1) && grid.reaches(seen, c.At) &&
				!slices.ContainsFunc(keepers, func(k image.Point) bool { return distanceSquared(c.At, k) < 3*avoidReach*avoidReach }) &&
				!slices.ContainsFunc(spots, func(o BrowseSpot) bool { return o.At == c.At }) {
				spots = append(spots, c)
			}
		}
	}
	return spots
}

// staffFor is the uniform the person behind the counter wears.
func staffFor(kind InteriorKind) Uniform {
	switch kind {
	case InteriorGunShop:
		return UniformGunsmith
	case InteriorLounge:
		return UniformBartender
	case InteriorFence:
		return UniformFence
	}
	return UniformApron
}

// populate puts people in the building: the shopkeeper at the counter, patrons in the seats, workers at the desks and
// browsers who will wander between the shelves. It reports false if a shop has nowhere for its keeper to stand.
func (in *Interior) populate(rng *rand.Rand) bool {
	in.Occupants, in.Browse = nil, nil
	front := in.frontDoorInside()
	in.walkable()
	look := func() int { return rng.IntN(PedLooks) }

	if _, isShop := in.Shop(); isShop || in.Kind == InteriorFence {
		x, y, heading, ok := in.keeperPost(front)
		if !ok {
			return false
		}
		in.Occupants = append(in.Occupants, Occupant{Role: RoleKeeper, Uniform: staffFor(in.Kind), Look: look(), X: x, Y: y, Heading: heading})
	}

	// A chair walled in by furniture and the wall behind it stays empty: nobody in it could ever leave.
	grid := in.walkable()
	reachable := grid.flood(front)
	seats := slices.DeleteFunc(in.seats(), func(s seat) bool {
		step, ok := grid.nearestFree(image.Pt(int(s.x), int(s.y)))
		return !ok || !grid.reaches(reachable, step)
	})
	rng.Shuffle(len(seats), func(i, j int) { seats[i], seats[j] = seats[j], seats[i] })
	var wanted int
	switch in.Kind {
	case InteriorCafe, InteriorLounge:
		wanted = 1 + rng.IntN(3)
	}
	for _, s := range seats {
		role, uniform := RolePatron, UniformNone
		switch {
		case in.Kind == InteriorOffice && s.kind == FurnitureDesk && rng.IntN(4) > 0:
			role, uniform = RoleWorker, UniformOffice
		case in.Kind == InteriorOffice, wanted <= 0, s.kind == FurnitureDesk:
			continue
		default:
			wanted--
		}
		in.Occupants = append(in.Occupants, Occupant{Role: role, Uniform: uniform, Look: look(), Seated: true, X: s.x, Y: s.y, Heading: s.heading})
	}

	var keepers []image.Point
	for _, o := range in.Occupants {
		if o.Role == RoleKeeper {
			keepers = append(keepers, image.Pt(int(o.X), int(o.Y)))
		}
	}
	in.Browse = in.browseSpots(front, keepers)
	browsers := 0
	switch in.Kind {
	case InteriorStore:
		browsers = 1 + rng.IntN(2)
	case InteriorGunShop:
		browsers = 1
	case InteriorWarehouse, InteriorFence, InteriorBank:
		browsers = 0
	default:
		browsers = rng.IntN(2)
	}
	order := rng.Perm(len(in.Browse))
	for _, spot := range order[:min(browsers, len(order))] {
		at := in.Browse[spot]
		in.Occupants = append(in.Occupants, Occupant{
			Role: RoleBrowser, Look: look(), spot: spot,
			X: float64(at.At.X) + 0.5, Y: float64(at.At.Y) + 0.5, Heading: at.Facing, pause: 1 + 3*rng.Float64(),
		})
	}
	if in.Kind == InteriorWarehouse || in.Kind == InteriorBank {
		return in.postGuards(front, rng)
	}
	return true
}

// patrolPoints lists open floor in a big room that guards can walk between, spread out and all reachable.
func (in Interior) patrolPoints(front image.Point, rng *rand.Rand) []image.Point {
	grid := in.grid
	seen := grid.flood(front)
	var candidates []image.Point
	for y := in.Floor.Min.Y + 6; y < in.Floor.Max.Y-6; y += 14 {
		for x := in.Floor.Min.X + 6; x < in.Floor.Max.X-6; x += 14 {
			p := image.Pt(x, y)
			if !in.blocks(float64(x), float64(y), pedRadius+2) && grid.reaches(seen, p) {
				candidates = append(candidates, p)
			}
		}
	}
	if len(candidates) == 0 {
		return nil
	}
	chosen := []image.Point{candidates[rng.IntN(len(candidates))]}
	for len(chosen) < patrolPoints {
		best, bestGap := image.Point{}, 0
		for _, p := range candidates {
			nearest := math.MaxInt
			for _, other := range chosen {
				nearest = min(nearest, distanceSquared(p, other))
			}
			if nearest > bestGap {
				best, bestGap = p, nearest
			}
		}
		if bestGap < 22*22 {
			break
		}
		chosen = append(chosen, best)
	}
	return chosen
}

// postGuards sets the patrol and puts the guards of the day shift on it, away from the front door. A warehouse has
// four by day and two overnight; a bank has a single guard, on day and night. It reports false if the room has no room
// to patrol.
func (in *Interior) postGuards(front image.Point, rng *rand.Rand) bool {
	in.Patrol = in.patrolPoints(front, rng)
	if len(in.Patrol) < 4 {
		return false
	}
	var starts []image.Point
	for _, i := range rng.Perm(len(in.Patrol)) {
		if distanceSquared(in.Patrol[i], front) >= guardClearOfDoor*guardClearOfDoor {
			starts = append(starts, in.Patrol[i])
		}
	}
	day, night := dayGuards, nightGuards
	weapon := WeaponPistol
	if in.Kind == InteriorBank {
		day, night, weapon = bankGuards, bankGuards, WeaponSMG
	}
	if len(starts) < day {
		return false
	}
	for i, at := range starts[:day] {
		in.Occupants = append(in.Occupants, Occupant{
			Role: RoleGuard, Uniform: UniformGuard, Look: rng.IntN(PedLooks),
			Weapon: weapon,
			X:      float64(at.X) + 0.5, Y: float64(at.Y) + 0.5, Heading: rng.Float64() * 2 * math.Pi,
			health: guardHealth, night: i < night, pause: 2 * rng.Float64(),
		})
	}
	return true
}

// Occupants returns the people in an interior as they are now. Before the player has been inside they are where they
// started. The slice is only valid until the next Step.
func (s *Simulation) Occupants(index int) []Occupant {
	if crowd, ok := s.crowds[index]; ok {
		return crowd
	}
	return s.city.Interiors[index].Occupants
}

// ensureCrowd starts the simulation of the people in the building the player has walked into. A building the player has
// been away from for a minute fills up again, with whoever was frightened out of it replaced.
func (s *Simulation) ensureCrowd() (index int, ok bool) {
	index, ok = s.Inside()
	if !ok {
		return 0, false
	}
	in := s.city.Interiors[index]
	if left, away := s.leftAt[index]; away {
		limit := repopulateSeconds
		if in.Kind == InteriorWarehouse || in.Kind == InteriorBank {
			limit = warehouseRestock
		}
		if s.clock-left > limit {
			delete(s.crowds, index)
			delete(s.bankOffShift, index)
			delete(s.alarms, index)
			delete(s.looted, index)
		}
		delete(s.leftAt, index)
	}
	if _, started := s.crowds[index]; !started {
		if s.crowds == nil {
			s.crowds = map[int][]Occupant{}
			s.alarms = map[int]*alarm{}
		}
		s.crowds[index] = slices.DeleteFunc(slices.Clone(in.Occupants), func(o Occupant) bool {
			return in.Kind != InteriorBank && o.Role == RoleGuard && !s.daytime && !o.night
		})
		s.alarms[index] = &alarm{quiet: calmAfter}
	}
	if in.Kind == InteriorBank {
		s.changeBankShift(index)
	}
	return index, true
}

func (s *Simulation) changeBankShift(index int) {
	if s.daytime {
		if off := s.bankOffShift[index]; len(off) > 0 {
			s.crowds[index] = append(s.crowds[index], off...)
			delete(s.bankOffShift, index)
		}
		return
	}
	if s.bankOffShift == nil {
		s.bankOffShift = map[int][]Occupant{}
	}
	s.crowds[index] = slices.DeleteFunc(s.crowds[index], func(o Occupant) bool {
		if o.Role == RoleGuard && !o.night {
			s.bankOffShift[index] = append(s.bankOffShift[index], o)
			return true
		}
		return false
	})
}

// alarm is how frightened the people in one building are.
type alarm struct {
	quiet   float64 // Seconds since anyone was threatened.
	policed bool    // Somebody has called the police about shots fired.
	raised  bool    // The guards have been alerted to an intruder.
	gasps   int     // How many more people may speak up in this scare.
}

// stepOccupants moves the people in the building the player is in: browsers wander, and anyone who sees a gun or hears a
// shot reacts. Nobody is simulated in buildings the player is not in.
func (s *Simulation) stepOccupants() {
	s.clock += stepSeconds
	index, ok := s.ensureCrowd()
	if s.lastInside >= 0 && (!ok || index != s.lastInside) {
		s.leftAt[s.lastInside] = s.clock
	}
	if !ok {
		s.lastInside = -1
		return
	}
	s.lastInside = index
	in := s.city.Interiors[index]
	crowd := s.crowds[index]
	state := s.alarms[index]

	var keepers []image.Point
	for _, o := range crowd {
		if o.Role == RoleKeeper {
			keepers = append(keepers, image.Pt(int(o.X), int(o.Y)))
		}
	}
	armed := s.onFoot && s.weapon != WeaponNone && !s.wasted && !s.busted && in.Kind != InteriorGunShop && in.Kind != InteriorFence
	fired := slices.ContainsFunc(s.shots, func(shot Shot) bool { return !shot.Cop })
	var sawGun bool
	for i := range crowd {
		o := &crowd[i]
		if o.Role == RoleGuard {
			s.stepGuard(in, crowd, o, state, fired)
			continue
		}
		switch o.Mood {
		case MoodCalm, MoodHandsUp:
			sees := armed && math.Hypot(o.X-s.walker.X, o.Y-s.walker.Y) < sightReach && in.sees(o.X, o.Y, s.walker.X, s.walker.Y)
			sawGun = sawGun || sees
			switch {
			case o.Mood == MoodCalm && (sees || fired):
				if state.quiet >= calmAfter {
					state.gasps = gaspBudget
				}
				o.Mood, o.delay = MoodStartled, 0.15+0.55*s.npcRng.Float64()
			case o.Mood == MoodHandsUp:
				o.Heading = math.Atan2(s.walker.Y-o.Y, s.walker.X-o.X)
			}
		case MoodStartled:
			if o.delay -= stepSeconds; o.delay <= 0 {
				s.react(in, state, o, fired)
			}
		case MoodFleeing:
			if walkPath(o, fleeSpeed) {
				s.spawnFled(*o)
				o.gone = true
			}
		}
		if o.Mood == MoodCalm && o.Role == RoleBrowser {
			s.stepBrowser(in, o, keepers)
		}
	}

	if sawGun || fired {
		state.quiet = 0
	} else {
		state.quiet += stepSeconds
	}
	if fired && !state.policed {
		s.callPolice(crowd, state)
	}
	if state.quiet >= calmAfter {
		for i := range crowd {
			if crowd[i].Mood == MoodHandsUp {
				crowd[i].Mood, crowd[i].pause = MoodCalm, 2
				if crowd[i].Role == RoleKeeper {
					s.say(crowd[i].X, crowd[i].Y, "OKAY. HOW CAN I HELP YOU?", false)
				}
			}
		}
	}
	s.crowds[index] = slices.DeleteFunc(crowd, func(o Occupant) bool { return o.gone })
}

// react is what a startled person does: the keeper puts their hands up; everyone else mostly runs for the door,
// standing up first if they were sitting, and the rest freeze.
func (s *Simulation) react(in Interior, state *alarm, o *Occupant, fired bool) {
	o.Heading = math.Atan2(s.walker.Y-o.Y, s.walker.X-o.X)
	flee := o.Role != RoleKeeper && s.npcRng.IntN(10) < 7
	if flee {
		if path := in.fleePath(image.Pt(int(o.X), int(o.Y)), image.Pt(int(s.walker.X), int(s.walker.Y))); path != nil {
			o.Mood, o.Seated, o.path = MoodFleeing, false, path
		} else {
			flee = false
		}
	}
	if !flee {
		o.Mood = MoodHandsUp
	}
	if state.gasps > 0 {
		state.gasps--
		s.say(o.X, o.Y, gasp(o.Role, fired, s.talks+state.gasps), true)
		s.talks++
	}
}

// gasp is what someone cries out on seeing a gun or hearing a shot.
func gasp(role Role, fired bool, n int) string {
	lines := gunGasps
	switch {
	case role == RoleKeeper && !fired:
		lines = keeperGasps
	case fired:
		lines = shotGasps
	}
	return lines[n%len(lines)]
}

var (
	gunGasps    = []string{"GUN!", "HE HAS A GUN!", "OH NO. OH NO.", "NOPE. NOPE. NOPE."}
	shotGasps   = []string{"SHOTS FIRED!", "RUN!", "CALL THE POLICE!", "GET DOWN!"}
	keeperGasps = []string{"WHOA. EASY NOW.", "PLEASE. NO TROUBLE.", "PUT THAT AWAY. PLEASE."}
)

// callPolice has someone in the building ring the police about the shooting: the shopkeeper if there is one.
func (s *Simulation) callPolice(crowd []Occupant, state *alarm) {
	speaker := -1
	for i, o := range crowd {
		if !o.gone && o.Mood != MoodDown && (speaker < 0 || o.Role == RoleKeeper) {
			speaker = i
		}
	}
	if speaker < 0 {
		return
	}
	state.policed = true
	s.commit(CrimeShopAlarm)
	s.say(crowd[speaker].X, crowd[speaker].Y, "I AM CALLING THE POLICE!", true)
}

// spawnFled turns someone who has run out of a door into a frightened pedestrian on the street.
func (s *Simulation) spawnFled(o Occupant) {
	node := s.nearestWalkableNode(o.X, o.Y)
	s.peds = append(s.peds, Pedestrian{
		X: o.X, Y: o.Y, Heading: o.Heading, State: PedFleeing, Look: o.Look,
		speed: 16 + 10*s.npcRng.Float64(), from: node, to: node, timer: 3 * pedFleeSeconds,
	})
}

// walkPath moves someone along their path at a speed and reports whether they have got to the end of it.
func walkPath(o *Occupant, speed float64) bool {
	target := o.path[0]
	tx, ty := float64(target.X)+0.5, float64(target.Y)+0.5
	dx, dy := tx-o.X, ty-o.Y
	distance := math.Hypot(dx, dy)
	step := speed * stepSeconds
	if distance <= step {
		o.X, o.Y = tx, ty
		o.path = o.path[1:]
		return len(o.path) == 0
	}
	o.X += dx / distance * step
	o.Y += dy / distance * step
	o.Heading = math.Atan2(dy, dx)
	o.Stride += step
	return false
}

func (s *Simulation) stepBrowser(in Interior, o *Occupant, keepers []image.Point) {
	if o.pause > 0 {
		o.pause -= stepSeconds
		return
	}
	if len(o.path) == 0 {
		if len(in.Browse) < 2 {
			o.pause = 4
			return
		}
		spot := s.npcRng.IntN(len(in.Browse))
		if spot == o.spot {
			spot = (spot + 1) % len(in.Browse)
		}
		if path := in.grid.path(image.Pt(int(o.X), int(o.Y)), in.Browse[spot].At, keepers); path != nil {
			o.path, o.spot = path, spot
		} else {
			o.pause = 2
		}
		return
	}
	target := o.path[0]
	if s.onFoot && math.Hypot(float64(target.X)+0.5-s.walker.X, float64(target.Y)+0.5-s.walker.Y) < avoidReach {
		return // Wait for the player to get out of the way.
	}
	if walkPath(o, browserSpeed) {
		o.Heading = in.Browse[o.spot].Facing
		o.pause = 3 + 4*s.npcRng.Float64()
	}
}

// occupantBlocks reports whether a standing person is in the way of someone at (x, y).
func (s *Simulation) occupantBlocks(x, y float64) bool {
	if len(s.crowds) == 0 {
		return false
	}
	index, ok := s.city.InteriorAt(x, y)
	if !ok {
		return false
	}
	for _, o := range s.crowds[index] {
		if !o.Seated && o.Mood != MoodDown && math.Hypot(o.X-x, o.Y-y) < 2*pedRadius {
			return true
		}
	}
	return false
}

// InteractionKind is what pressing the use key would do.
type InteractionKind int

const (
	InteractShop   InteractionKind = iota + 1 // Open the shopkeeper's menu.
	InteractShelf                             // Buy what is on the shelf.
	InteractTalk                              // Say something to someone.
	InteractLoot                              // Take what is on a pallet.
	InteractSell                              // Sell the loot to the fence.
	InteractAnswer                            // Pick up a ringing telephone.
	InteractVault                             // Empty a bank vault.
)

// Interaction describes what the use key would do for the player where they stand.
type Interaction struct {
	Kind  InteractionKind
	Shop  ShopKind // For InteractShop.
	Goods Goods    // For InteractShelf: what is on the shelf.
	Price int      // For InteractShelf and InteractLoot: what it costs, or what the fence pays; for InteractSell the total.
	Who   int      // For InteractTalk: the index in Occupants.
	Ped   bool     // For InteractTalk: the person is a pedestrian on the street, not an occupant.
	Where int      // For InteractShelf and InteractLoot: the index in the interior's Furniture.
	Loot  Loot     // For InteractLoot: what is on the pallet.
}

// Interaction reports what the use key would do right now: serve the player at a counter, sell them what is on the
// shelf beside them, or start a chat with whoever is near.
func (s *Simulation) Interaction() (Interaction, bool) {
	if !s.onFoot || s.wasted || s.busted {
		return Interaction{}, false
	}
	if s.ringBooth >= 0 {
		bx, by := s.city.Booths[s.ringBooth].Centre()
		if math.Hypot(bx-s.walker.X, by-s.walker.Y) <= boothReach {
			return Interaction{Kind: InteractAnswer}, true
		}
	}
	index, ok := s.Inside()
	if !ok {
		// Out on the street, the only person worth talking to is one the story is about.
		if i := s.storyPedNearby(); i >= 0 {
			return Interaction{Kind: InteractTalk, Who: i, Ped: true}, true
		}
		return Interaction{}, false
	}
	if kind, ok := s.ShopNearby(); ok {
		return Interaction{Kind: InteractShop, Shop: kind}, true
	}
	in := s.city.Interiors[index]
	var best Interaction
	nearest := math.Inf(1)
	for i, o := range s.Occupants(index) {
		reach := talkReach
		if o.Role == RoleKeeper {
			reach = keeperReach // Across the counter.
		}
		d := math.Hypot(o.X-s.walker.X, o.Y-s.walker.Y)
		if o.Role == RoleKeeper && o.Mood == MoodCalm && in.Kind == InteriorFence && d <= reach && len(s.loot) > 0 {
			return Interaction{Kind: InteractSell, Price: s.CarriedValue(), Who: i}, true
		}
		talkable := o.Role != RoleGuard && (o.Role != RoleKeeper || o.Mood != MoodCalm || in.Kind == InteriorFence)
		if talkable && d <= reach {
			// Someone the story is about is always the one you mean, even if another is a step nearer.
			rank := d
			if o.StoryTag != StoryNone {
				rank = 0
			}
			if rank < nearest {
				best, nearest = Interaction{Kind: InteractTalk, Who: i}, rank
			}
		}
	}
	for i, f := range in.Furniture {
		d := rectGap(s.walker.X, s.walker.Y, f.Rect)
		switch {
		case f.Kind == FurnitureShelf && f.Goods.valid() && d <= shelfReach && d < nearest:
			best, nearest = Interaction{Kind: InteractShelf, Goods: f.Goods, Price: s.PriceOf(f.Goods), Where: i}, d
		case f.Kind == FurnitureLootCrate && f.Loot.valid() && !s.looted[index][i] && d <= lootReach && d < nearest:
			best, nearest = Interaction{Kind: InteractLoot, Loot: f.Loot, Price: f.Loot.Value(), Where: i}, d
		case f.Kind == FurnitureVault && !s.looted[index][i] && d <= lootReach && d < nearest:
			best, nearest = Interaction{Kind: InteractVault, Price: bankPayout, Where: i}, d
		}
	}
	return best, nearest < math.Inf(1)
}

// interact does what the use key does for anything but opening a shop, which the game does itself.
func (s *Simulation) interact(act Interaction) {
	index, _ := s.Inside()
	switch act.Kind {
	case InteractAnswer:
		s.answerPhone()
	case InteractShelf:
		result := BuyWanted
		switch {
		case s.keeperAlarmed(index):
			result = BuyArmed
		case s.stars() == 0:
			result = s.sellGoods(act.Goods)
		}
		if text, ok := result.Message(); !ok {
			s.say(s.walker.X, s.walker.Y, text, true)
		}
	case InteractLoot:
		s.takeLoot(index, act.Where, act.Loot)
	case InteractVault:
		s.robVault(index, act.Where)
	case InteractSell:
		o := s.crowds[index][act.Who]
		s.sellLoot(o.X, o.Y)
	case InteractTalk:
		if act.Ped {
			if act.Who >= 0 && act.Who < len(s.peds) && s.peds[act.Who].StoryTag != StoryNone && s.storySaid(s.peds[act.Who].StoryTag) {
				s.peds[act.Who].Heading = math.Atan2(s.walker.Y-s.peds[act.Who].Y, s.walker.X-s.peds[act.Who].X)
				s.talks++
			}
			return
		}
		crowd := s.crowds[index]
		if act.Who >= len(crowd) {
			return
		}
		o := &crowd[act.Who]
		o.Heading = math.Atan2(s.walker.Y-o.Y, s.walker.X-o.X)
		if o.StoryTag != StoryNone && s.storySaid(o.StoryTag) {
			s.talks++
			return
		}
		s.say(o.X, o.Y, s.lineFor(*o, s.city.Interiors[index].Kind), false)
		s.talks++
	}
}

// keeperAlarmed reports whether the shopkeeper of an interior is frightened and so not serving anyone.
func (s *Simulation) keeperAlarmed(index int) bool {
	return slices.ContainsFunc(s.Occupants(index), func(o Occupant) bool { return o.Role == RoleKeeper && o.Mood != MoodCalm })
}

// lineFor is what someone says when spoken to, which changes each time anyone is.
func (s *Simulation) lineFor(o Occupant, kind InteriorKind) string {
	lines := chatter[o.Role]
	switch {
	case o.Role == RoleKeeper && o.Mood != MoodCalm:
		lines = keeperBegs
	case o.Role == RoleKeeper && kind == InteriorFence:
		lines = fenceChatter
	case o.Mood == MoodHandsUp:
		lines = frozenBegs
	case s.stars() > 0:
		lines = fugitiveChatter
	case o.Role == RolePatron && kind == InteriorLounge:
		lines = loungeChatter
	}
	return lines[(s.talks+o.Look)%len(lines)]
}

var chatter = map[Role][]string{
	RoleBrowser: {"JUST LOOKING.", "EVERYTHING IS SO EXPENSIVE.", "ARE THE SNACKS FRESH? ASKING FOR ME.", "I CAME IN FOR ONE THING."},
	RolePatron:  {"THE COFFEE IS TERRIBLE. I LOVE IT.", "THIS CAKE IS WORTH THE TRIP.", "SHH. I AM PEOPLE WATCHING.", "NICE DAY FOR IT."},
	RoleWorker:  {"I AM ON A DEADLINE.", "THIS COULD HAVE BEEN AN EMAIL.", "DO YOU HAVE AN APPOINTMENT?", "THE PRINTER HATES ME."},
	RoleKeeper:  {"WELCOME IN."},
}

var loungeChatter = []string{"THIS SOFA HAS SEEN THINGS.", "IT IS FIVE OCLOCK SOMEWHERE.", "I DID NOT SEE ANYTHING.", "KEEP IT DOWN. WE ARE RELAXING."}

var keeperBegs = []string{"PLEASE. PUT THE GUN AWAY.", "TAKE WHATEVER YOU WANT. JUST GO.", "I HAVE A FAMILY. AND A MORTGAGE.", "NO TROUBLE. NO TROUBLE."}

var frozenBegs = []string{"PLEASE DO NOT SHOOT.", "I AM JUST HERE FOR THE COFFEE.", "I DID NOTHING. I SWEAR.", "OKAY. OKAY. OKAY."}

var fugitiveChatter = []string{"COPS? I NEVER SAW YOU.", "PLEASE DO NOT SHOOT ANYONE IN HERE.", "I AM JUST HERE FOR THE COFFEE.", "HIDE. QUICK. OR DO NOT. I DO NOT CARE."}
