package drive

import (
	"math"
	"testing"
)

func TestSimulation_RoamAndReset(t *testing.T) {
	t.Parallel()

	s := New()
	spawn := s.Car()
	s.Step(Input{Steer: 1})
	if s.Car() != spawn {
		t.Fatal("steering while stopped moved the car")
	}
	for range 12 * TicksPerSecond {
		s.Step(Input{Throttle: 1})
	}
	if car := s.Car(); car.X-spawn.X < 3*Width || car.Y != spawn.Y || car.Speed <= 0 {
		t.Fatalf("expected to keep driving across several viewports: %+v", car)
	}
	s.Reset()
	if s.Car() != spawn {
		t.Fatalf("reset did not return to spawn: %+v", s.Car())
	}
}

func TestSimulation_CollisionAndReverse(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name     string
		start    func(City) Car
		barrierX func(City) float64
	}{
		{
			name: "river bank",
			start: func(c City) Car {
				return Car{X: float64(c.Water[0].Min.X - 32), Y: float64(c.StreetsY[1])}
			},
			barrierX: func(c City) float64 { return float64(c.Water[0].Min.X) },
		},
		{
			name: "building",
			start: func(c City) Car {
				roof := c.Blocks[0].Buildings[0]
				return Car{X: 32, Y: float64(roof.Min.Y + roof.Dy()/2)}
			},
			barrierX: func(c City) float64 { return float64(c.Blocks[0].Buildings[0].Min.X) },
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			s := New()
			s.car = tt.start(s.City())
			for range 2 * TicksPerSecond {
				s.Step(Input{Throttle: 1})
			}
			stopped := s.Car()
			gap := tt.barrierX(s.City()) - stopped.X
			if stopped.Speed != 0 || gap < carRadius || gap > carRadius+3 {
				t.Fatalf("car did not stop at the obstacle: %+v, gap %.2f", stopped, gap)
			}
			for range TicksPerSecond / 2 {
				s.Step(Input{Throttle: -1})
			}
			if car := s.Car(); car.X >= stopped.X || car.Speed >= 0 {
				t.Fatalf("car could not reverse away from the obstacle: %+v", car)
			}
		})
	}
}

func TestSimulation_CrossRiverOnlyOnBridges(t *testing.T) {
	t.Parallel()

	const (
		riverMinX = riverCol*blockPitch + roadWidth
		riverMaxX = (riverCol + 1) * blockPitch
	)
	cases := []struct {
		name   string
		street int
		onDeck bool
	}{
		{name: "bridge street", street: 2, onDeck: true},
		{name: "street ending at the shore", street: 3, onDeck: false},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			s := New()
			s.car = Car{X: riverMinX - 200, Y: float64(s.City().StreetsY[tt.street])}
			for range 6 * TicksPerSecond {
				s.Step(Input{Throttle: 1})
			}
			car := s.Car()
			if tt.onDeck {
				if car.X <= riverMaxX {
					t.Fatalf("car did not cross the bridge: %+v", car)
				}
				return
			}
			if gap := riverMinX - car.X; car.Speed != 0 || gap < carRadius || gap > carRadius+3 {
				t.Fatalf("car did not stop at the shore: %+v, gap %.2f", car, gap)
			}
		})
	}
}

func TestSimulation_BrakeBeforeReversing(t *testing.T) {
	t.Parallel()

	s := New()
	s.car = Car{X: float64(s.City().StreetsX[3]), Y: 120, Angle: math.Pi / 2}
	for range 5 * TicksPerSecond {
		s.Step(Input{Throttle: 1})
	}
	moving := s.Car()
	if moving.Y < 120+2*Height {
		t.Fatalf("expected to drive several blocks south: %+v", moving)
	}
	s.Step(Input{Throttle: -1})
	if car := s.Car(); !car.IsBraking || car.Speed <= 0 || car.Speed >= moving.Speed {
		t.Fatalf("opposite throttle should brake before reversing: %+v", car)
	}
	for range TicksPerSecond {
		s.Step(Input{Throttle: -1})
	}
	if car := s.Car(); car.IsBraking || car.Speed >= 0 {
		t.Fatalf("brake lights should go out once reversing: %+v", car)
	}
}

func TestImpactsReportWallAndCarCollisions(t *testing.T) {
	t.Parallel()

	s := New()
	if len(s.Impacts()) != 0 {
		t.Fatal("impacts before the first step")
	}

	// Drive east into the wall of a building at speed, with no other cars in the way.
	parked := s.parked
	s.traffic, s.vehicles, s.parked = nil, nil, nil
	wallX, wallY := wallAhead(s)
	s.car = Car{X: wallX, Y: wallY, Speed: MaxSpeed}
	var hit []Impact
	for range 120 {
		s.Step(Input{Throttle: 1})
		hit = append(hit, s.Impacts()...)
	}
	if len(hit) != 1 {
		t.Fatalf("driving into a wall produced %d impacts, want exactly one", len(hit))
	}
	if hit[0].DirX < 0.99 || hit[0].Speed < impactMinSpeed || hit[0].X < s.car.X {
		t.Errorf("impact %+v should be at the bumper, heading east, at speed", hit[0])
	}

	// Pressing on against the obstacle must not keep firing impacts.
	for range 60 {
		s.Step(Input{Throttle: 1})
		if len(s.Impacts()) != 0 {
			t.Fatal("a car pushing against a wall at a crawl kept producing impacts")
		}
	}

	// Reversing into a parked car is an impact at the rear.
	s.parked = parked
	target := s.parked[0]
	s.car = Car{X: target.X + 40, Y: target.Y, Speed: -50}
	for range 120 {
		s.Step(Input{Throttle: -1})
		if len(s.Impacts()) > 0 {
			if s.Impacts()[0].DirX > 0 {
				t.Errorf("reversing impact heads %v, want west", s.Impacts()[0].DirX)
			}
			return
		}
	}
	t.Fatal("reversing into a parked car produced no impact")
}
