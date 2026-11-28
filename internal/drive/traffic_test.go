package drive

import (
	"image"
	"math"
	"testing"
)

func TestRoadGraph(t *testing.T) {
	t.Parallel()

	city := newCity()
	g := newRoadGraph(city)
	edges, crossings := 0, 0
	for a, around := range g.next {
		for k, b := range around {
			if b < 0 {
				continue
			}
			edges++
			if g.next[b][(k+2)%4] != a {
				t.Fatalf("edge %d -> %d has no way back", a, b)
			}
			if k == 0 && g.pos[a].x < float64(city.Water[0].Min.X) && g.pos[b].x > float64(city.Water[0].Max.X) {
				crossings++
			}
		}
	}
	if edges == 0 {
		t.Fatal("no drivable streets")
	}
	if crossings != len(bridgeStreets) {
		t.Errorf("%d eastbound edges cross the river, want one per bridge (%d)", crossings, len(bridgeStreets))
	}
}

func TestBuildPath(t *testing.T) {
	t.Parallel()

	g := newRoadGraph(newCity())
	cols := columns + 1
	a, b := 3*cols+1, 3*cols+2 // Two neighbours on a dry street.
	straight := g.buildPath(a, b, 3*cols+3)
	if got := straight.length(); math.Abs(got-blockPitch) > 1e-9 {
		t.Errorf("straight path length = %v, want one block (%d)", got, blockPitch)
	}
	if math.Abs(straight.enter-(blockPitch-roadWidth)) > 1e-9 {
		t.Errorf("straight path enters the junction at %v, want %d", straight.enter, blockPitch-roadWidth)
	}
	pos, heading := straight.at(10)
	if heading != 0 || pos.y != g.pos[a].y+laneOffset {
		t.Errorf("eastbound car at %v heading %v, want the south lane heading east", pos, heading)
	}

	for _, c := range [...]int{3*cols + 3, 2*cols + 2, 4*cols + 2, a} {
		if g.directionOf(b, c) < 0 {
			continue
		}
		path := g.buildPath(a, b, c)
		if path.at(0); len(path.points) < 3 {
			t.Fatalf("path towards %d has %d points", c, len(path.points))
		}
		end, _ := path.at(path.length())
		for _, d := range g.next[c] {
			if d < 0 || d == b {
				continue
			}
			begin, _ := g.buildPath(b, c, d).at(0)
			if end.sub(begin).length() > 1e-6 {
				t.Errorf("path %d->%d->%d ends at %v but the next begins at %v", a, b, c, end, begin)
			}
		}
	}
}

func TestTrafficSpawnsOnRightHandLanes(t *testing.T) {
	t.Parallel()

	s := New()
	if len(s.Traffic()) < trafficCount*8/10 {
		t.Fatalf("only %d of %d traffic cars spawned", len(s.Traffic()), trafficCount)
	}
	nearest := func(centres []int, v float64) float64 {
		best := math.Inf(1)
		for _, c := range centres {
			if math.Abs(v-float64(c)) < math.Abs(best) {
				best = v - float64(c)
			}
		}
		return best
	}
	for i, car := range s.traffic {
		if !s.city.clearFor(car.X, car.Y, 6) {
			t.Errorf("car %d at (%.0f, %.0f) is off the road", i, car.X, car.Y)
		}
		if math.Hypot(car.X-s.car.X, car.Y-s.car.Y) < spawnClearing {
			t.Errorf("car %d spawned on top of the player", i)
		}
		for j := i + 1; j < len(s.traffic); j++ {
			if poseOf(car.X, car.Y, car.Angle).overlaps(poseOf(s.traffic[j].X, s.traffic[j].Y, s.traffic[j].Angle)) {
				t.Errorf("cars %d and %d overlap at spawn", i, j)
			}
		}
		sin, cos := math.Sincos(car.Angle)
		var got float64
		switch {
		case cos > 0.99:
			got = nearest(s.city.StreetsY, car.Y)
		case cos < -0.99:
			got = -nearest(s.city.StreetsY, car.Y)
		case sin > 0.99:
			got = -nearest(s.city.StreetsX, car.X)
		case sin < -0.99:
			got = nearest(s.city.StreetsX, car.X)
		default:
			continue
		}
		if math.Abs(got-laneOffset) > 1.5 {
			t.Errorf("car %d heading %.2f rad is %.1f px right of its street's centre, want %v", i, car.Angle, got, laneOffset)
		}
	}
}

func TestParkedCarsStandInBays(t *testing.T) {
	t.Parallel()

	s := New()
	if len(s.Parked()) == 0 {
		t.Fatal("no cars are parked")
	}
	for i, car := range s.parked {
		inLot := false
		for _, block := range s.city.Blocks {
			if block.Kind == BlockParking && image2Point(car.X, car.Y).In(block.Lot) {
				inLot = true
			}
		}
		if !inLot {
			t.Errorf("parked car %d at (%.0f, %.0f) is outside every car park", i, car.X, car.Y)
		}
		if !s.city.clearFor(car.X, car.Y, 6) {
			t.Errorf("parked car %d is in a building or water", i)
		}
		for j := i + 1; j < len(s.parked); j++ {
			if poseOf(car.X, car.Y, car.Angle).overlaps(poseOf(s.parked[j].X, s.parked[j].Y, s.parked[j].Angle)) {
				t.Errorf("parked cars %d and %d overlap", i, j)
			}
		}
	}
}

func TestTrafficKeepsToTheRoadAndApart(t *testing.T) {
	t.Parallel()

	s := New()
	start := make([]vec, len(s.traffic))
	for i, car := range s.traffic {
		start[i] = vec{car.X, car.Y}
	}
	travelled := make([]float64, len(s.traffic))
	prev := slicesCopy(start)

	for tick := range 20 * TicksPerSecond {
		s.Step(Input{})
		for i, car := range s.traffic {
			if !s.city.clearFor(car.X, car.Y, 6) {
				t.Fatalf("tick %d: car %d left the road at (%.0f, %.0f)", tick, i, car.X, car.Y)
			}
			travelled[i] += math.Hypot(car.X-prev[i].x, car.Y-prev[i].y)
			prev[i] = vec{car.X, car.Y}
			for j := i + 1; j < len(s.traffic); j++ {
				other := s.traffic[j]
				if poseOf(car.X, car.Y, car.Angle).overlaps(poseOf(other.X, other.Y, other.Angle)) {
					t.Fatalf("tick %d: cars %d and %d collided near (%.0f, %.0f)", tick, i, j, car.X, car.Y)
				}
			}
		}
	}

	moving := 0
	for _, d := range travelled {
		if d > 100 {
			moving++
		}
	}
	if moving < len(travelled)*7/10 {
		t.Errorf("only %d of %d cars covered 100 px in 20 s; traffic is jammed", moving, len(travelled))
	}
}

func TestTrafficStopsForThePlayer(t *testing.T) {
	t.Parallel()

	s := New()
	lead := s.traffic[0]
	sin, cos := math.Sincos(lead.Angle)
	s.car = Car{X: lead.X + 34*cos, Y: lead.Y + 34*sin, Angle: lead.Angle}

	for range 300 {
		s.Step(Input{})
		car := s.traffic[0]
		if poseOf(car.X, car.Y, car.Angle).overlaps(poseOf(s.car.X, s.car.Y, s.car.Angle)) {
			t.Fatalf("traffic car drove into the player at (%.0f, %.0f)", car.X, car.Y)
		}
	}
	if got := s.traffic[0].speed; got > 1 {
		t.Errorf("traffic car still doing %.1f px/s behind a stationary player", got)
	}
}

func TestTrafficStopsForPedestrians(t *testing.T) {
	t.Parallel()

	s := New()
	lead := &s.traffic[0]
	sin, cos := math.Sincos(lead.Angle)
	s.car = Car{X: -500, Y: -500}
	s.peds = append(s.peds[:0], Pedestrian{X: lead.X + 30*cos, Y: lead.Y + 30*sin, State: PedDown, timer: 1e9})
	s.traffic = s.traffic[:1]

	for range 300 {
		s.stepTraffic()
		if math.Hypot(s.traffic[0].X-s.peds[0].X, s.traffic[0].Y-s.peds[0].Y) < pedRadius+vehicleLength/2 {
			t.Fatal("traffic car ran over a pedestrian lying in its lane")
		}
	}
}

func TestPlayerCannotDriveThroughParkedCars(t *testing.T) {
	t.Parallel()

	s := New()
	target := s.parked[0]
	s.car = Car{X: target.X - 40, Y: target.Y}
	for range 240 {
		s.Step(Input{Throttle: 1})
		for _, parked := range s.parked {
			if poseOf(s.car.X, s.car.Y, s.car.Angle).overlaps(poseOf(parked.X, parked.Y, parked.Angle)) {
				t.Fatalf("player drove into a parked car at (%.0f, %.0f)", s.car.X, s.car.Y)
			}
		}
	}
	if s.car.X >= target.X {
		t.Errorf("player ended at x=%.0f, beyond the parked car at x=%.0f", s.car.X, target.X)
	}
}

func TestPlayerCanReverseAwayFromACar(t *testing.T) {
	t.Parallel()

	s := New()
	target := s.parked[0]
	s.car = Car{X: target.X - 40, Y: target.Y}
	for range 120 {
		s.Step(Input{Throttle: 1})
	}
	x := s.car.X
	for range 60 {
		s.Step(Input{Throttle: -1})
	}
	if s.car.X >= x {
		t.Errorf("player stuck after bumping: x %.1f -> %.1f", x, s.car.X)
	}
}

func TestPoseOverlaps(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		a, b pose
		want bool
	}{
		{"end to end overlapping", poseOf(0, 0, 0), poseOf(17, 0, 0), true},
		{"end to end apart", poseOf(0, 0, 0), poseOf(19, 0, 0), false},
		{"side by side overlapping", poseOf(0, 0, 0), poseOf(0, 9, 0), true},
		{"side by side apart", poseOf(0, 0, 0), poseOf(0, 11, 0), false},
		{"crossing", poseOf(0, 0, 0), poseOf(0, 0, math.Pi/2), true},
		{"t-bone apart", poseOf(0, 0, 0), poseOf(0, 16, math.Pi/2), false},
		{"t-bone touching", poseOf(0, 0, 0), poseOf(0, 13, math.Pi/2), true},
		{"far away", poseOf(0, 0, 0), poseOf(100, 100, 1), false},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := tt.a.overlaps(tt.b); got != tt.want || tt.b.overlaps(tt.a) != tt.want {
				t.Fatalf("overlaps = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestTrafficIsDeterministic(t *testing.T) {
	t.Parallel()

	a, b := New(), New()
	for range 200 {
		a.Step(Input{})
		b.Step(Input{})
	}
	for i := range a.traffic {
		if a.traffic[i].Vehicle != b.traffic[i].Vehicle {
			t.Fatalf("car %d differs between identical runs: %+v vs %+v", i, a.traffic[i].Vehicle, b.traffic[i].Vehicle)
		}
	}
}

func image2Point(x, y float64) image.Point { return image.Pt(int(x), int(y)) }

func slicesCopy(in []vec) []vec { return append([]vec(nil), in...) }

func TestBuildPathUTurnEndsInTheOppositeLane(t *testing.T) {
	t.Parallel()

	g := newRoadGraph(newCity())
	cols := columns + 1
	a, b := 3*cols+1, 3*cols+2
	path := g.buildPath(a, b, a)

	end, heading := path.at(path.length())
	want := vec{g.pos[b].x - boxHalf, g.pos[b].y - laneOffset}
	if end.sub(want).length() > 1e-6 {
		t.Errorf("U-turn leaves at %v, want %v", end, want)
	}
	if math.Abs(math.Abs(heading)-math.Pi) > 0.6 {
		t.Errorf("U-turn leaves heading %v, want roughly west", heading)
	}
	for _, p := range path.points {
		if math.Abs(p.x-g.pos[b].x) > boxHalf+1e-9 && p.x > g.pos[b].x {
			t.Errorf("U-turn point %v swings outside the junction", p)
		}
	}
}

func TestVehiclesComeInEveryModelAndColour(t *testing.T) {
	t.Parallel()

	s := New()
	models, colours := map[int]bool{}, map[int]bool{}
	for _, group := range [][]Vehicle{s.Traffic(), s.Parked()} {
		for _, v := range group {
			if v.Model < 0 || v.Model >= VehicleModels || v.Color < 0 || v.Color >= VehicleColors {
				t.Fatalf("vehicle %+v is outside the model and colour ranges", v)
			}
			models[v.Model], colours[v.Color] = true, true
		}
	}
	if len(models) != VehicleModels || len(colours) != VehicleColors {
		t.Errorf("only %d of %d models and %d of %d colours are on the street", len(models), VehicleModels, len(colours), VehicleColors)
	}
}
