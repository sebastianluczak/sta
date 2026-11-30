package drive

import (
	"image"
	"testing"
)

// gunShop is the shop's interior, which comes first among the city's: the tests below index it as Interiors[0].
func gunShop(t *testing.T) Interior {
	t.Helper()
	city := newCity()
	if len(city.Interiors) == 0 || city.Interiors[0].Kind != InteriorGunShop {
		t.Fatal("the gun shop should be the city's first interior")
	}
	return city.Interiors[0]
}

func doorsOf(in Interior) []Opening {
	var doors []Opening
	for _, opening := range in.Openings {
		if opening.Kind == OpeningDoor {
			doors = append(doors, opening)
		}
	}
	return doors
}

func centreOf(r image.Rectangle) image.Point { return r.Min.Add(r.Size().Div(2)) }

// reachable floods the pixel grid from a start point, moving a circle of the given radius, and reports which points
// of the grid it can get to.
func reachable(c City, start image.Point, radius float64, area image.Rectangle) map[image.Point]bool {
	seen := map[image.Point]bool{start: true}
	queue := []image.Point{start}
	for len(queue) > 0 {
		at := queue[0]
		queue = queue[1:]
		for _, step := range [...]image.Point{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			next := at.Add(step)
			if seen[next] || !next.In(area) || !c.clearFor(float64(next.X), float64(next.Y), radius) {
				continue
			}
			seen[next] = true
			queue = append(queue, next)
		}
	}
	return seen
}

func TestGunShopHasTwoDoorsOnOppositeWalls(t *testing.T) {
	t.Parallel()

	in := gunShop(t)
	doors := doorsOf(in)
	if len(doors) != 2 {
		t.Fatalf("%d doors, want 2", len(doors))
	}
	if doors[0].Inward != image.Pt(0, 1) || doors[1].Inward != image.Pt(0, -1) {
		t.Errorf("doors face %v and %v, want the front door in the north wall and the back door in the south wall",
			doors[0].Inward, doors[1].Inward)
	}
	for _, opening := range in.Openings {
		if !opening.Span.In(in.Building) || opening.Span.Overlaps(in.Floor) {
			t.Errorf("%v %v must sit in the outer wall, not the room %v", opening.Kind, opening.Span, in.Floor)
		}
	}
}

func TestGunShopFurnitureStaysOnTheFloorAndOffTheLamps(t *testing.T) {
	t.Parallel()

	in := gunShop(t)
	for _, piece := range in.Furniture {
		if !piece.Rect.In(in.Floor) || piece.Height <= 0 || piece.Height >= LampHeight {
			t.Errorf("%+v must stand inside the room and below the lamps", piece)
		}
	}
	for _, lamp := range in.Lamps {
		if !lamp.In(in.Floor) {
			t.Errorf("lamp %v is outside the room", lamp)
		}
		for _, piece := range in.Furniture {
			if lamp.In(piece.Rect) {
				t.Errorf("lamp %v hangs over %+v", lamp, piece)
			}
		}
	}
}

func TestWalkerCanCrossTheShopFromTheFrontDoorToTheBackDoor(t *testing.T) {
	t.Parallel()

	city := newCity()
	in := city.Interiors[0]
	doors := doorsOf(in)
	front := centreOf(doors[0].Span).Add(image.Pt(0, -2*WallThickness))
	back := centreOf(doors[1].Span).Add(image.Pt(0, 2*WallThickness))

	area := in.Building.Inset(-12)
	seen := reachable(city, front, pedRadius, area)
	if !seen[back] {
		t.Fatal("no walkable route from outside the front door to outside the back door")
	}
	for _, p := range [...]image.Point{
		{X: in.Building.Min.X + 72, Y: in.Building.Min.Y + 44},   // The sales floor, between the cases and the counter.
		{X: in.Building.Min.X + 46, Y: in.Building.Min.Y + 104},  // The storeroom.
		{X: in.Building.Min.X + 118, Y: in.Building.Min.Y + 110}, // The back hall.
		{X: in.Building.Min.X + 70, Y: in.Building.Min.Y + 78},   // Behind the counter.
	} {
		if !city.clearFor(float64(p.X), float64(p.Y), pedRadius) {
			t.Errorf("%v is blocked, want open floor", p)
			continue
		}
		if !seen[p] {
			t.Errorf("%v cannot be reached from the front door", p)
		}
	}
}

func TestWalkerCannotWalkThroughWallsOrWindows(t *testing.T) {
	t.Parallel()

	city := newCity()
	in := city.Interiors[0]
	for _, opening := range in.Openings {
		centre := centreOf(opening.Span)
		clear := city.clearFor(float64(centre.X), float64(centre.Y), pedRadius)
		if clear != (opening.Kind == OpeningDoor) {
			t.Errorf("%v at %v is walkable: %v", opening.Kind, centre, clear)
		}
	}
	corner := in.Building.Min.Add(image.Pt(1, 1))
	if city.clearFor(float64(corner.X), float64(corner.Y), pedRadius) {
		t.Error("the building's corner is walkable")
	}
}

func TestCarsCannotDriveThroughTheDoors(t *testing.T) {
	t.Parallel()

	city := newCity()
	in := city.Interiors[0]
	front := centreOf(doorsOf(in)[0].Span).Add(image.Pt(0, -3*WallThickness))
	seen := reachable(city, front, carRadius, in.Building.Inset(-16))
	for p := range seen {
		if p.In(in.Building) {
			t.Fatalf("a car reached %v, inside the shop", p)
		}
	}
}

func TestPlayerIsInsideOnlyOnFootUnderTheRoof(t *testing.T) {
	t.Parallel()

	s := New()
	in := s.City().Interiors[0]
	door := doorsOf(in)[0]
	outside := centreOf(door.Span).Add(image.Pt(0, -10))
	s.standing(float64(outside.X), float64(outside.Y))
	if _, inside := s.Inside(); inside {
		t.Fatal("the player is inside while standing outside the front door")
	}

	for range 3 * TicksPerSecond {
		s.Step(Input{Throttle: -1})
		if _, inside := s.Inside(); inside {
			break
		}
	}
	if index, inside := s.Inside(); !inside || index != 0 {
		t.Fatalf("walking south through the front door left the player at %+v, not inside the shop", s.Walker())
	}

	s.onFoot = false
	if _, inside := s.Inside(); inside {
		t.Error("a driver is never inside")
	}
}

func TestWalkingIntoTheFrontDoorLeadsToTheSalesFloor(t *testing.T) {
	t.Parallel()

	s := New()
	in := s.City().Interiors[0]
	door := centreOf(doorsOf(in)[0].Span)
	s.standing(float64(door.X), float64(door.Y-12))
	for range 4 * TicksPerSecond {
		s.Step(Input{Throttle: -1})
	}
	if !image.Pt(int(s.Walker().X), int(s.Walker().Y)).In(in.Floor) {
		t.Errorf("walker at %+v after four seconds south of the door, want inside the room", s.Walker())
	}
}

func TestOutsideTheShopStaysSolidForEveryoneElse(t *testing.T) {
	t.Parallel()

	city := newCity()
	in := city.Interiors[0]
	if city.sees(float64(in.Building.Min.X-10), float64(centreOf(in.Building).Y), float64(in.Building.Max.X+10), float64(centreOf(in.Building).Y)) {
		t.Error("lines of sight pass through the shop; the building must still block them from outside")
	}
}

func TestRoundsFlyInsideTheShopButStopAtItsWalls(t *testing.T) {
	t.Parallel()

	city := newCity()
	in := city.Interiors[0]
	at := func(x, y int) bool {
		return city.blocksBullet(float64(in.Building.Min.X+x)+0.5, float64(in.Building.Min.Y+y)+0.5)
	}
	for _, tt := range []struct {
		name string
		x, y int
		want bool
	}{
		{"open floor", 72, 44, false},
		{"the front doorway", 72, 2, false},
		{"the back doorway", 110, 122, false},
		{"an outer wall", 2, 60, true},
		{"a window", 30, 2, true},
		{"the counter", 80, 60, true},
		{"the inner wall", 20, 94, true},
	} {
		if got := at(tt.x, tt.y); got != tt.want {
			t.Errorf("%s: blocksBullet = %v, want %v", tt.name, got, tt.want)
		}
	}
}
