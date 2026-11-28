package drive

import (
	"math"
	"slices"
	"testing"
)

// sidewalkEdge returns the first sidewalk link that follows a lot edge rather than crossing a street.
func sidewalkEdge(t *testing.T, city City) (from, to int) {
	t.Helper()
	for i, node := range city.Nodes {
		for _, link := range node.Links {
			if !link.IsCrossing {
				return i, link.To
			}
		}
	}
	t.Fatal("city has no sidewalk")
	return 0, 0
}

// withPedestrianAt leaves a single pedestrian at (x, y) walking the first sidewalk edge.
func withPedestrianAt(t *testing.T, s *Simulation, x, y float64) {
	t.Helper()
	from, to := sidewalkEdge(t, s.city)
	s.peds = []Pedestrian{{X: x, Y: y, State: PedWalking, speed: 20, from: from, to: to}}
}

func TestSimulation_PedestriansWalkTheSidewalk(t *testing.T) {
	t.Parallel()

	s := New()
	start := slices.Clone(s.Pedestrians())
	sunbathers := 0
	for _, ped := range start {
		if ped.Sunbathing {
			sunbathers++
		}
	}
	if want := pedCount + beachWalkers + sunbathers; len(start) != want || sunbathers == 0 {
		t.Fatalf("expected %d pedestrians (the crowd, the beach walkers and %d sunbathers), got %d", want, sunbathers, len(start))
	}
	for range 30 * TicksPerSecond {
		s.Step(Input{})
	}
	walked := 0.0
	for i, ped := range s.Pedestrians() {
		walked += math.Hypot(ped.X-start[i].X, ped.Y-start[i].Y)
		if !s.city.clearFor(ped.X, ped.Y, pedRadius) {
			t.Fatalf("pedestrian %d left the sidewalk for (%.1f, %.1f)", i, ped.X, ped.Y)
		}
		if ped.State != PedWalking {
			t.Fatalf("pedestrian %d is %d with no car about", i, ped.State)
		}
	}
	if walked == 0 {
		t.Fatal("nobody moved")
	}
}

func TestSimulation_CarKnocksPedestriansDown(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name       string
		carSpeed   float64
		throttle   int
		pedX       float64
		wantState  PedState
		wantStruck int
	}{
		{name: "fast car hits", carSpeed: 100, throttle: 1, pedX: 490, wantState: PedDown, wantStruck: 1},
		{name: "crawling car does not", carSpeed: 5, throttle: 0, pedX: 490, wantState: PedWalking, wantStruck: 0},
		{name: "near miss scares", carSpeed: 100, throttle: 1, pedX: 540, wantState: PedFleeing, wantStruck: 0},
		{name: "far away is ignored", carSpeed: 100, throttle: 1, pedX: 700, wantState: PedWalking, wantStruck: 0},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			s := New()
			withPedestrianAt(t, s, tt.pedX, 544)
			s.car = Car{X: 480, Y: 544, Speed: tt.carSpeed}
			s.Step(Input{Throttle: tt.throttle})
			if ped := s.Pedestrians()[0]; ped.State != tt.wantState || s.Struck() != tt.wantStruck {
				t.Fatalf("state %d, struck %d; want state %d, struck %d", ped.State, s.Struck(), tt.wantState, tt.wantStruck)
			}
		})
	}
}

func TestSimulation_KnockedDownPedestrianGetsUpAndRuns(t *testing.T) {
	t.Parallel()

	s := New()
	withPedestrianAt(t, s, 490, 544)
	s.car = Car{X: 480, Y: 544, Speed: 100}
	s.Step(Input{Throttle: 1})
	if s.Pedestrians()[0].State != PedDown {
		t.Fatal("pedestrian was not knocked down")
	}
	for range int(pedDownSeconds*TicksPerSecond) + 1 {
		s.Step(Input{})
	}
	if ped := s.Pedestrians()[0]; ped.State != PedFleeing {
		t.Fatalf("pedestrian should get up running, got state %d", ped.State)
	}
	for range int(pedFleeSeconds*TicksPerSecond) + 1 {
		s.Step(Input{})
	}
	if ped := s.Pedestrians()[0]; ped.State != PedWalking {
		t.Fatalf("pedestrian should calm down, got state %d", ped.State)
	}
}

func TestSimulation_ScaredPedestrianTurnsAwayFromCar(t *testing.T) {
	t.Parallel()

	s := New()
	from, to := sidewalkEdge(t, s.city)
	start, end := s.city.Nodes[from].Pos, s.city.Nodes[to].Pos
	withPedestrianAt(t, s, float64(start.X)+0.8*float64(end.X-start.X), float64(start.Y)+0.8*float64(end.Y-start.Y))
	s.car = Car{X: float64(end.X), Y: float64(end.Y), Speed: 30}
	s.Step(Input{})
	if ped := s.Pedestrians()[0]; ped.State != PedFleeing || ped.to != from {
		t.Fatalf("a pedestrian heading toward a speeding car should turn back: %+v", ped)
	}
}

func TestSimulation_Reset_RepopulatesPedestrians(t *testing.T) {
	t.Parallel()

	s := New()
	fresh := slices.Clone(s.Pedestrians())
	withPedestrianAt(t, s, 490, 544)
	s.car = Car{X: 480, Y: 544, Speed: 100}
	s.Step(Input{Throttle: 1})
	if s.Struck() != 1 {
		t.Fatal("expected a hit before resetting")
	}
	s.Reset()
	if s.Struck() != 0 || !slices.Equal(s.Pedestrians(), fresh) {
		t.Fatalf("reset should restore the sidewalks and clear the count: struck %d", s.Struck())
	}
}

func TestKnockedDownPedestrianSpillsADrink(t *testing.T) {
	t.Parallel()

	s := New()
	if len(s.Spills()) != 0 {
		t.Fatal("pools before anyone was hit")
	}
	s.car = Car{X: 384, Y: 544, Speed: 60}
	s.peds = []Pedestrian{{X: 392, Y: 544, State: PedWalking}}
	s.Step(Input{Throttle: 1})

	if s.Struck() != 1 || len(s.Spills()) != 1 {
		t.Fatalf("struck %d, %d pools; want a pool for the one pedestrian hit", s.Struck(), len(s.Spills()))
	}
	spill := s.Spills()[0]
	if math.Abs(spill.X-s.peds[0].X) > 1e-9 || math.Abs(spill.Y-s.peds[0].Y) > 1e-9 {
		t.Errorf("pool at (%.1f, %.1f) but the pedestrian landed at (%.1f, %.1f)", spill.X, spill.Y, s.peds[0].X, s.peds[0].Y)
	}
	if math.Abs(spill.Angle) > 0.2 {
		t.Errorf("pool streaks along %.2f rad, want roughly east like the car", spill.Angle)
	}

	for range TicksPerSecond {
		s.Step(Input{})
	}
	if age := s.Spills()[0].Age; math.Abs(age-1) > 0.05 {
		t.Errorf("pool is %.2f s old after a second, want 1", age)
	}

	s.Reset()
	if len(s.Spills()) != 0 {
		t.Error("Reset left pools on the street")
	}
}

func TestSpillsAreCappedAndDistinct(t *testing.T) {
	t.Parallel()

	s := New()
	for i := range 2 * maxSpills {
		s.struck++
		s.knockDown(&Pedestrian{X: 384 + float64(i), Y: 544})
	}
	if len(s.Spills()) != maxSpills {
		t.Fatalf("%d pools, want the cap of %d", len(s.Spills()), maxSpills)
	}
	seeds := map[float64]bool{}
	for _, spill := range s.Spills() {
		seeds[spill.Seed] = true
	}
	if len(seeds) != maxSpills {
		t.Errorf("only %d distinct seeds among %d pools; pools would look alike", len(seeds), maxSpills)
	}
}
