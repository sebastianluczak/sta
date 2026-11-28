package drive

import (
	"image"
	"math"
	"testing"
)

// standing puts the player on foot at (x, y), as if they had just got out somewhere.
func (s *Simulation) standing(x, y float64) {
	s.onFoot = true
	s.walker = Walker{X: x, Y: y}
	s.car = Car{X: offMap, Y: offMap}
}

func TestGetOutLeavesTheCarBehindWithTheDoorOpen(t *testing.T) {
	t.Parallel()

	s := New()
	car := s.car
	parked := len(s.Parked())
	s.Step(Input{Use: true})

	if !s.OnFoot() {
		t.Fatal("the player is still driving after getting out")
	}
	if len(s.Parked()) != parked+1 {
		t.Fatalf("%d parked cars, want %d: the car should be left behind", len(s.Parked()), parked+1)
	}
	left := s.Parked()[parked]
	if left.X != car.X || left.Y != car.Y || left.Angle != car.Angle || !left.DoorOpen || !left.Empty {
		t.Errorf("abandoned car %+v should sit where the car was, door open and empty", left)
	}
	if left.Model != PlayerModel || left.Color != PlayerColour {
		t.Errorf("abandoned car is model %d colour %d, want the player's pink sports car", left.Model, left.Color)
	}
	if d := math.Hypot(s.Walker().X-car.X, s.Walker().Y-car.Y); d < 10 || d > 14 {
		t.Errorf("walker stands %.1f px from the car's centre, want beside the door", d)
	}
	if view := s.Viewpoint(); view.X != s.Walker().X || view.Y != s.Walker().Y {
		t.Errorf("camera follows %+v, want the walker", view)
	}
	if far := s.Car(); far.X > -1e5 {
		t.Errorf("the empty car's controls are still at (%v, %v)", far.X, far.Y)
	}
}

func TestCannotGetOutOfAMovingCar(t *testing.T) {
	t.Parallel()

	s := New()
	s.car.Speed = 60
	s.Step(Input{Use: true})
	if s.OnFoot() {
		t.Fatal("the player jumped out of a car doing 60 px/s")
	}
}

func TestWalkingFollowsTheKeysAndAnimatesTheStride(t *testing.T) {
	t.Parallel()

	s := New()
	s.standing(384, 540)
	for range TicksPerSecond {
		s.Step(Input{Steer: 1})
	}
	w := s.Walker()
	if math.Abs(w.X-(384+walkSpeed)) > 0.5 || w.Y != 540 {
		t.Errorf("walker at (%.1f, %.1f) after a second heading east, want x about %.0f", w.X, w.Y, 384+walkSpeed)
	}
	if math.Abs(w.Heading) > 1e-9 || math.Abs(w.Stride-walkSpeed) > 0.5 {
		t.Errorf("heading %.2f stride %.1f, want facing east having walked %.0f", w.Heading, w.Stride, walkSpeed)
	}

	s.standing(384, 540)
	s.Step(Input{Throttle: 1})
	if s.Walker().Y >= 540 {
		t.Error("the up key should walk north (decreasing y)")
	}
	s.standing(384, 540)
	for range TicksPerSecond {
		s.Step(Input{Steer: 1, Throttle: 1})
	}
	if diagonal := math.Hypot(s.Walker().X-384, s.Walker().Y-540); math.Abs(diagonal-walkSpeed) > 1 {
		t.Errorf("walking diagonally covered %.1f px in a second, want %.0f: no speeding up", diagonal, walkSpeed)
	}
}

func TestWalkerIsStoppedBySolidBuildingsAndSlidesAlongThem(t *testing.T) {
	t.Parallel()

	s := New()
	var wall = s.city.Blocks[0].Buildings
	for _, block := range s.city.Blocks {
		if len(block.Buildings) > 0 {
			wall = block.Buildings
			break
		}
	}
	building := wall[0]
	startX, startY := float64(building.Min.X)-6, float64(building.Min.Y+building.Dy()/2)
	s.standing(startX, startY)
	// A second of walking north-east is well short of the building's far end, so the walker stays alongside it.
	for range TicksPerSecond {
		s.Step(Input{Steer: 1, Throttle: 1})
		if !s.city.clearFor(s.walker.X, s.walker.Y, pedRadius) {
			t.Fatalf("walker is inside a building at (%.1f, %.1f)", s.walker.X, s.walker.Y)
		}
	}
	if s.Walker().X > float64(building.Min.X) {
		t.Errorf("walker got through the wall: x=%.1f, wall at %d", s.Walker().X, building.Min.X)
	}
	if s.Walker().Y > startY-20 {
		t.Errorf("walker did not slide north along the wall: y %.1f -> %.1f", startY, s.Walker().Y)
	}
}

func TestWalkerCannotWalkThroughCars(t *testing.T) {
	t.Parallel()

	s := New()
	target := s.parked[0]
	s.standing(target.X-30, target.Y)
	for range 4 * TicksPerSecond {
		s.Step(Input{Steer: 1})
		if distanceToCar(s.walker.X, s.walker.Y, target) < pedRadius-1e-9 {
			t.Fatalf("walker is inside the parked car at (%.1f, %.1f)", s.walker.X, s.walker.Y)
		}
	}
}

func TestGettingInTakesAParkedCarAndThrowsOutItsOwner(t *testing.T) {
	t.Parallel()

	s := New()
	taken := s.parked[0]
	parked, peds := len(s.Parked()), len(s.Pedestrians())
	x, y := doorSpot(taken.X, taken.Y, taken.Angle, -1)
	s.standing(x, y)
	s.Step(Input{Use: true})

	if s.OnFoot() {
		t.Fatal("still on foot after getting in")
	}
	if car := s.Car(); car.X != taken.X || car.Y != taken.Y || car.Angle != taken.Angle || car.Speed != 0 {
		t.Errorf("driving %+v, want the car that was taken, standing still", car)
	}
	if model, colour := s.CarStyle(); model != taken.Model || colour != taken.Color {
		t.Errorf("driving model %d colour %d, want the taken car's %d and %d", model, colour, taken.Model, taken.Color)
	}
	if len(s.Parked()) != parked-1 {
		t.Errorf("%d parked cars, want %d: the taken car is no longer parked", len(s.Parked()), parked-1)
	}

	if len(s.Pedestrians()) != peds+1 {
		t.Fatalf("%d pedestrians, want %d: the owner should be left behind", len(s.Pedestrians()), peds+1)
	}
	owner := s.Pedestrians()[peds]
	if owner.State != PedFleeing || math.Hypot(owner.X-taken.X, owner.Y-taken.Y) > 16 {
		t.Errorf("owner %+v should be running, beside the car", owner)
	}
	if len(s.Spills()) != 0 {
		t.Errorf("%d pools: a spilled drink here is only a splash, not a puddle", len(s.Spills()))
	}
	if splashes := s.Splashes(); len(splashes) != 1 || math.Hypot(splashes[0].X-owner.X, splashes[0].Y-owner.Y) > 3 {
		t.Errorf("splashes %v, want one where the owner landed (give or take a step)", splashes)
	}
	s.Step(Input{})
	if len(s.Splashes()) != 0 {
		t.Error("the splash lingered into the next tick")
	}

	start := owner
	for range 3 * TicksPerSecond {
		s.Step(Input{})
	}
	moved := s.Pedestrians()[peds]
	if math.Hypot(moved.X-start.X, moved.Y-start.Y) < 10 {
		t.Error("the owner stood next to the stolen car instead of walking away")
	}
}

func TestGettingBackIntoYourOwnCarThrowsNobodyOut(t *testing.T) {
	t.Parallel()

	s := New()
	parked, peds := len(s.Parked()), len(s.Pedestrians())
	s.Step(Input{Use: true})
	s.Step(Input{Use: true})

	if s.OnFoot() {
		t.Fatal("could not get back into the car just left")
	}
	if len(s.Parked()) != parked || len(s.Pedestrians()) != peds || len(s.Splashes()) != 0 {
		t.Errorf("parked %d (want %d), pedestrians %d (want %d), splashes %d: nobody should be thrown out of an empty car",
			len(s.Parked()), parked, len(s.Pedestrians()), peds, len(s.Splashes()))
	}
	if model, colour := s.CarStyle(); model != PlayerModel || colour != PlayerColour {
		t.Errorf("back in model %d colour %d, want the original car", model, colour)
	}
}

func TestStealingACarOffTheRoad(t *testing.T) {
	t.Parallel()

	s := New()
	count := len(s.Traffic())
	taken := s.traffic[0].Vehicle
	x, y := doorSpot(taken.X, taken.Y, taken.Angle, -1)
	s.standing(x, y)
	s.Step(Input{Use: true})

	if s.OnFoot() || len(s.Traffic()) != count-1 {
		t.Fatalf("on foot %v, %d traffic cars; want driving with %d left on the road", s.OnFoot(), len(s.Traffic()), count-1)
	}
	if model, colour := s.CarStyle(); model != taken.Model || colour != taken.Color {
		t.Errorf("driving model %d colour %d, want the stolen car's", model, colour)
	}
	for box, owner := range s.boxOwner {
		if owner >= len(s.traffic) || owner >= 0 && (!s.traffic[owner].hasBox || s.traffic[owner].route[1] != box) {
			t.Fatalf("intersection %d is held by car %d, which does not hold it", box, owner)
		}
	}
	for range 10 * TicksPerSecond {
		s.Step(Input{})
	}
}

func TestUseFarFromAnyCarDoesNothing(t *testing.T) {
	t.Parallel()

	s := New()
	s.standing(float64(s.city.Bounds.Max.X)-100, float64(s.city.Bounds.Max.Y)-100)
	peds := len(s.Pedestrians())
	s.parked, s.traffic, s.vehicles = nil, nil, nil
	s.Step(Input{Use: true})
	if !s.OnFoot() || len(s.Pedestrians()) != peds {
		t.Error("got into a car that was not there")
	}
}

func TestTrafficStopsForThePlayerOnFoot(t *testing.T) {
	t.Parallel()

	s := New()
	lead := s.traffic[0]
	sin, cos := math.Sincos(lead.Angle)
	s.standing(lead.X+34*cos, lead.Y+34*sin)
	for range 300 {
		s.Step(Input{})
		if distanceToCar(s.walker.X, s.walker.Y, s.traffic[0].Vehicle) < pedRadius {
			t.Fatal("traffic ran over the player on foot")
		}
	}
	if got := s.traffic[0].speed; got > 1 {
		t.Errorf("traffic car still doing %.1f px/s towards someone standing in its lane", got)
	}
}

func TestAbandonedCarBlocksItsLaneUntilTheJamClears(t *testing.T) {
	t.Parallel()

	s := New()
	victim := -1
	for i, car := range s.traffic {
		if math.Hypot(car.X-s.car.X, car.Y-s.car.Y) > 600 {
			victim = i
			break
		}
	}
	if victim < 0 {
		t.Fatal("no traffic far from the player to jam")
	}
	car := s.traffic[victim]
	sin, cos := math.Sincos(car.Angle)
	blocker := Vehicle{X: car.X + 36*cos, Y: car.Y + 36*sin, Angle: car.Angle, Empty: true, DoorOpen: true}
	s.parked = append(s.parked, blocker)

	for tick := range 8 * TicksPerSecond {
		s.Step(Input{})
		now := s.traffic[victim]
		if poseOf(now.X, now.Y, now.Angle).overlaps(poseOf(blocker.X, blocker.Y, blocker.Angle)) {
			t.Fatalf("tick %d: traffic drove through a car left in the road", tick)
		}
	}
	if s.traffic[victim].speed > 1 {
		t.Fatal("the car should be waiting behind the abandoned one")
	}

	for range 10 * TicksPerSecond {
		s.Step(Input{})
	}
	now := s.traffic[victim]
	if math.Hypot(now.X-car.X, now.Y-car.Y) < 100 {
		t.Errorf("the jammed car is still near (%.0f, %.0f) after the jam timeout, want it re-placed elsewhere", now.X, now.Y)
	}
}

func TestOnFootSimulationStaysSane(t *testing.T) {
	t.Parallel()

	s := New()
	s.Step(Input{Use: true})
	for tick := range 20 * TicksPerSecond {
		s.Step(Input{Steer: 1, Throttle: tick / 300 % 2})
		if !s.city.clearFor(s.walker.X, s.walker.Y, pedRadius) {
			t.Fatalf("tick %d: walker left the walkable world at (%.1f, %.1f)", tick, s.walker.X, s.walker.Y)
		}
		for i, car := range s.traffic {
			if !s.city.clearFor(car.X, car.Y, 6) {
				t.Fatalf("tick %d: traffic car %d left the road", tick, i)
			}
		}
	}
	s.Reset()
	if s.OnFoot() || len(s.Splashes()) != 0 {
		t.Error("Reset must put the player back in the car")
	}
	if model, colour := s.CarStyle(); model != PlayerModel || colour != PlayerColour {
		t.Error("Reset must restore the player's own car")
	}
}

func TestWalkingInsideAnInterior(t *testing.T) {
	t.Parallel()

	interior := DetailedBank(image.Rect(0, 0, 400, 400))
	s := New()
	s.EnterInterior(interior)
	start := s.Walker()

	// Walking north (the game's W key) from the entrance must work on the first tick.
	s.Step(Input{Throttle: 1})
	if got := s.Walker(); got.Y >= start.Y {
		t.Errorf("walker did not move into the interior: start %+v, got %+v", start, got)
	}

	// A closed, impassable door still blocks the way back out.
	closed := image.Rect(10, 100, 40, 140)
	interior.Rooms[0].Doors[0].Bounds = closed
	interior.Rooms[0].Doors[0].State = DoorClosed
	s.walker = Walker{X: 25, Y: 120}
	s.Step(Input{Steer: -1})
	if got := s.Walker().X; got < 25 {
		t.Errorf("walker passed through a closed door: x = %.1f", got)
	}
}

func TestPromptsAgreeWithWhatUseWouldDo(t *testing.T) {
	t.Parallel()

	s := New()
	if s.CarWithinReach() {
		t.Error("CarWithinReach is only meaningful on foot")
	}
	if !s.CanGetOut() {
		t.Fatal("a stopped car on an open street should let the driver out")
	}
	s.car.Speed = 60
	if s.CanGetOut() {
		t.Error("you cannot get out of a car doing 60 px/s")
	}

	s = New()
	s.Step(Input{Use: true})
	if s.CanGetOut() {
		t.Error("CanGetOut while already on foot")
	}
	if !s.CarWithinReach() {
		t.Fatal("the car just left is right beside the player")
	}
	s.standing(float64(s.city.Bounds.Max.X)-100, float64(s.city.Bounds.Max.Y)-100)
	s.parked, s.traffic, s.vehicles = nil, nil, nil
	if s.CarWithinReach() {
		t.Error("a car is in reach in the middle of nowhere")
	}

	s = New()
	taken := s.parked[0]
	x, y := doorSpot(taken.X, taken.Y, taken.Angle, -1)
	s.standing(x, y)
	if !s.CarWithinReach() {
		t.Fatal("a parked car beside the walker should be in reach")
	}
	s.Step(Input{Use: true})
	if s.OnFoot() {
		t.Error("the prompt promised a car but Use did not get in")
	}
}
