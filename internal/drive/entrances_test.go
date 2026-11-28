package drive

import (
	"image"
	"testing"
)

func TestCityHasReachableEntrances(t *testing.T) {
	t.Parallel()

	city := New().City()
	if len(city.Entrances) == 0 {
		t.Fatal("the city has no building entrances to walk into")
	}
	for _, e := range city.Entrances {
		if e.Building.Empty() {
			t.Errorf("entrance %d has an empty building", e.index)
		}
		if !e.Door.In(e.Building) {
			t.Errorf("entrance %d door %v is not on the building %v", e.index, e.Door, e.Building)
		}
		// The player must be able to stand on the pavement in front of the door.
		if !city.clearFor(float64(e.Stand.X), float64(e.Stand.Y), pedRadius) {
			t.Errorf("entrance %d standing point %v is blocked", e.index, e.Stand)
		}
		if d := entranceDistance(&e, float64(e.Stand.X), float64(e.Stand.Y)); d > 1e-9 {
			t.Errorf("entrance %d distance to its own stand = %v", e.index, d)
		}
	}
}

func TestInteriorNearbyRequiresStandingAtTheDoor(t *testing.T) {
	t.Parallel()

	s := New()
	e := &s.city.Entrances[0]
	if _, ok := s.InteriorNearby(); ok || s.InInterior() {
		t.Fatal("the player starts in the car, not standing at a door")
	}

	s.onFoot = true
	s.walker = Walker{X: float64(e.Stand.X), Y: float64(e.Stand.Y)}
	if near, ok := s.InteriorNearby(); !ok || near != e {
		t.Fatalf("at the door: near=%v ok=%v, want the first entrance", near, ok)
	}

	s.walker.X += entranceReach + 10
	if _, ok := s.InteriorNearby(); ok {
		t.Fatal("too far from the door should not offer an entrance")
	}
}

func TestEnterAndExitRestoresWorldPosition(t *testing.T) {
	t.Parallel()

	s := New()
	e := &s.city.Entrances[0]
	s.onFoot = true
	s.walker = Walker{X: float64(e.Stand.X), Y: float64(e.Stand.Y), Heading: 1}

	if !s.EnterInteriorAt(e) {
		t.Fatal("could not walk in through the door")
	}
	if !s.InInterior() || s.CurrentInterior() == nil {
		t.Fatal("walking through the door did not put the player inside")
	}
	if s.walkable(s.walker.X, s.walker.Y) {
		t.Log("outside walkability at the inside point is incidental; indoor movement uses walkableInInterior")
	}
	inside := s.CurrentInterior()
	if !image.Pt(int(s.walker.X), int(s.walker.Y)).In(inside.Bounds) {
		t.Errorf("player at %v is not inside %v", s.walker, inside.Bounds)
	}
	if !inside.Bounds.Eq(e.Building) {
		t.Errorf("interior bounds %v, want the building rectangle %v", inside.Bounds, e.Building)
	}
	if len(inside.Guards) == 0 {
		t.Error("the bank interior should have guards to see inside")
	}

	// The interior is shared: entering a second time must not replace the rooms.
	if !s.ExitInteriorToWorld() {
		t.Fatal("could not walk back out")
	}
	if s.InInterior() {
		t.Error("still inside after leaving")
	}
	if got := image.Pt(int(s.walker.X), int(s.walker.Y)); got != e.Stand {
		t.Errorf("after leaving the player is at %v, want %v", got, e.Stand)
	}

	// Re-enter: the same interior object is reused, with the same layout and guards.
	s.walker = Walker{X: float64(e.Stand.X), Y: float64(e.Stand.Y)}
	if !s.EnterInteriorAt(e) {
		t.Fatal("could not re-enter")
	}
	if s.CurrentInterior() != inside {
		t.Error("re-entering the building should keep its interior")
	}
}

func TestInteriorMovementStaysInsideRooms(t *testing.T) {
	t.Parallel()

	s := New()
	e := &s.city.Entrances[0]
	s.onFoot = true
	s.walker = Walker{X: float64(e.Stand.X), Y: float64(e.Stand.Y)}
	s.EnterInteriorAt(e)
	interior := s.CurrentInterior()
	start := s.walker

	// Walk north from the entrance; the player must stay in the building footprint.
	for range 2 * TicksPerSecond {
		s.Step(Input{Throttle: 1})
	}
	if got := image.Pt(int(s.walker.X), int(s.walker.Y)); !got.In(interior.Bounds) {
		t.Errorf("walking north left the building: %v outside %v", got, interior.Bounds)
	}
	if s.walker.Y >= start.Y {
		t.Errorf("walking north did not move inside: %v from %v", s.walker, start)
	}
}

func TestCannotEnterWhileDrivingOrDead(t *testing.T) {
	t.Parallel()

	s := New()
	e := &s.city.Entrances[0]
	if s.EnterInteriorAt(e) {
		t.Error("a driver cannot walk through a door")
	}

	s.onFoot = true
	s.walker = Walker{X: float64(e.Stand.X), Y: float64(e.Stand.Y)}
	s.wasted = true
	if s.EnterInteriorAt(e) {
		t.Error("a wasted player cannot walk through a door")
	}
}
