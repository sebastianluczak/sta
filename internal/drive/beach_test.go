package drive

import (
	"math"
	"testing"
)

func TestBeachRingsTheIslandBeforeTheSea(t *testing.T) {
	t.Parallel()

	c := newCity()
	b := c.Bounds
	mid := float64(b.Min.Y + b.Dy()/2)
	cases := []struct {
		name      string
		x, y      float64
		sand, sea bool
	}{
		{"on the island", 500, 500, false, false},
		{"just off the road", float64(b.Min.X) - 20, mid, true, false},
		{"mid beach", float64(b.Min.X) - BeachWidth/2, mid, true, false},
		{"just past the waterline", float64(b.Min.X) - BeachWidth - 10, mid, false, true},
		{"far out", float64(b.Min.X) - BeachWidth - 200, mid, false, true},
		{"south beach", float64(b.Min.X + 700), float64(b.Max.Y) + 60, true, false},
		{"south sea", float64(b.Min.X + 700), float64(b.Max.Y) + BeachWidth + 30, false, true},
		{"east beach", float64(b.Max.X) + 60, mid, true, false},
	}
	for _, tt := range cases {
		if got := c.OnSand(tt.x, tt.y); got != tt.sand {
			t.Errorf("%s: OnSand(%.0f, %.0f) = %v, want %v", tt.name, tt.x, tt.y, got, tt.sand)
		}
		if got := c.InSea(tt.x, tt.y); got != tt.sea {
			t.Errorf("%s: InSea(%.0f, %.0f) = %v, want %v", tt.name, tt.x, tt.y, got, tt.sea)
		}
	}
	if !c.Playable.In(c.Playable) || !c.Bounds.Inset(-(BeachWidth + 50)).In(c.Playable) {
		t.Error("the playable area should hold the island, its beach and a stretch of sea")
	}
}

func TestRiverRunsThroughTheBeachToTheSea(t *testing.T) {
	t.Parallel()

	c := newCity()
	river := c.Water[0]
	if river.Min.Y > c.Bounds.Min.Y-BeachWidth || c.Water[len(c.Water)-2].Max.Y < c.Bounds.Max.Y+BeachWidth {
		t.Fatalf("the river does not reach the sea at both ends: %v ... %v", river, c.Water[len(c.Water)-2])
	}
	x := float64(river.Min.X + river.Dx()/2)
	if c.OnSand(x, float64(c.Bounds.Min.Y)-60) {
		t.Error("the river's channel should not count as sand")
	}
	if c.clearFor(x, float64(c.Bounds.Min.Y)-60, carRadius) {
		t.Error("a car could drive through the river's channel across the beach")
	}
	if !c.clearFor(x+float64(river.Dx())/2+40, float64(c.Bounds.Min.Y)-60, carRadius) {
		t.Error("the sand beside the channel should be driveable")
	}
}

func TestTowelsLieOnTheSandInRoom(t *testing.T) {
	t.Parallel()

	c := newCity()
	if len(c.Towels) < 30 {
		t.Fatalf("%d towels, want a beach worth", len(c.Towels))
	}
	umbrellas, colours := 0, map[int]bool{}
	for i, towel := range c.Towels {
		if !c.OnSand(towel.X, towel.Y) {
			t.Errorf("towel %d at (%.0f, %.0f) is not on the sand", i, towel.X, towel.Y)
		}
		if towel.Color < 0 || towel.Color >= TowelColors {
			t.Errorf("towel %d has colour %d", i, towel.Color)
		}
		colours[towel.Color] = true
		if towel.Umbrella {
			umbrellas++
		}
		for j := i + 1; j < len(c.Towels); j++ {
			if math.Hypot(c.Towels[j].X-towel.X, c.Towels[j].Y-towel.Y) < towelClearance {
				t.Fatalf("towels %d and %d are on top of each other", i, j)
			}
		}
	}
	if umbrellas == 0 || umbrellas == len(c.Towels) || len(colours) < 4 {
		t.Errorf("%d umbrellas over %d towels in %d colours, want a mix", umbrellas, len(c.Towels), len(colours))
	}
}

func TestShorePathIsAWalkableRingBrokenByTheRiver(t *testing.T) {
	t.Parallel()

	c := newCity()
	first := 4 * len(c.Blocks)
	if len(c.Nodes) <= first+20 {
		t.Fatalf("%d shore nodes, want a ring all round the island", len(c.Nodes)-first)
	}
	links := 0
	for i := first; i < len(c.Nodes); i++ {
		node := c.Nodes[i]
		if len(node.Links) == 0 {
			continue // A node out in the river's channel, where nobody can walk.
		}
		if !c.OnSand(float64(node.Pos.X), float64(node.Pos.Y)) {
			t.Errorf("shore node %d at %v is not on the sand", i, node.Pos)
		}
		for _, link := range node.Links {
			links++
			if link.To < first {
				t.Fatalf("shore node %d links into the streets", i)
			}
			if !c.walkway(node.Pos, c.Nodes[link.To].Pos) {
				t.Errorf("shore link %d -> %d walks into the river", i, link.To)
			}
			back := false
			for _, l := range c.Nodes[link.To].Links {
				back = back || l.To == i
			}
			if !back {
				t.Errorf("shore link %d -> %d has no way back", i, link.To)
			}
		}
	}
	if ring := len(c.Nodes) - first; links >= 2*ring {
		t.Errorf("%d links over %d nodes: a closed ring would have %d, so the river should have cut it", links, ring, 2*ring)
	}
}

func TestSandSlowsACar(t *testing.T) {
	t.Parallel()

	s := New()
	emptyStreet(s)
	s.car = Car{X: float64(s.city.Bounds.Min.X) - 40, Y: float64(s.city.Bounds.Min.Y + 1200), Angle: math.Pi / 2}
	if !s.onSand() {
		t.Fatal("the test car is not on the sand")
	}
	for range 5 * TicksPerSecond {
		s.Step(Input{Throttle: 1})
		if s.car.Speed > MaxSpeed*sandShare+1e-6 {
			t.Fatalf("a car on sand reached %.1f px/s, want at most %.1f", s.car.Speed, MaxSpeed*sandShare)
		}
	}
	if s.car.Speed < MaxSpeed*sandShare*0.9 {
		t.Errorf("the car only reached %.1f px/s on sand", s.car.Speed)
	}

	road := New()
	emptyStreet(road)
	road.car = Car{X: 300, Y: float64(road.city.StreetsY[2])}
	for range 5 * TicksPerSecond {
		road.Step(Input{Throttle: 1})
	}
	if road.car.Speed <= MaxSpeed*sandShare+5 {
		t.Errorf("a car on the road did only %.1f px/s: sand should be the slow one", road.car.Speed)
	}
}

func TestSandGrabsACarThatLeavesTheRoadAtSpeed(t *testing.T) {
	t.Parallel()

	s := New()
	emptyStreet(s)
	edge := float64(s.city.Bounds.Min.X)
	s.car = Car{X: edge + 6, Y: float64(s.city.StreetsY[2]), Angle: math.Pi, Speed: MaxSpeed}
	for range 10 {
		s.Step(Input{Throttle: 1})
	}
	if s.car.X >= edge {
		if s.car.Speed > MaxSpeed*sandShare+1e-6 {
			t.Errorf("still doing %.1f px/s after hitting the sand", s.car.Speed)
		}
	} else if s.car.Speed > MaxSpeed*sandShare+1e-6 {
		t.Errorf("on the sand at %.1f px/s, want it capped at %.1f", s.car.Speed, MaxSpeed*sandShare)
	}
}

func TestDrivingIntoTheSeaSinksTheCarAndDrownsTheDriver(t *testing.T) {
	t.Parallel()

	s := New()
	emptyStreet(s)
	edge := float64(s.city.Bounds.Min.X) - BeachWidth
	s.car = Car{X: edge + 30, Y: float64(s.city.Bounds.Min.Y + 1200), Angle: math.Pi, Speed: 60}
	var sunkAt float64
	for tick := range 8 * TicksPerSecond {
		s.Step(Input{Throttle: 1})
		if s.PlayerInSea() && s.Speed() > 0 && s.carDamage == 0 && tick > TicksPerSecond && s.car.Speed > 60 {
			t.Fatal("the engine kept pulling the car through the sea")
		}
		if wasted, _ := s.Wasted(); wasted {
			sunkAt = float64(tick) / TicksPerSecond
			break
		}
	}
	if wasted, _ := s.Wasted(); !wasted || s.DeathCause() != DeathDrowned {
		t.Fatalf("wasted %v, cause %v; want the driver drowned", wasted, s.DeathCause())
	}
	if s.Sinking() < 1 {
		t.Errorf("the car had sunk only %.2f when its driver drowned", s.Sinking())
	}
	if sunkAt < 2.5 || sunkAt > 6 {
		t.Errorf("the car went under after %.1f s, want it to take a few seconds so the player can react", sunkAt)
	}
}

func TestSinkingProgressesAndTheCarCanBeSavedInTime(t *testing.T) {
	t.Parallel()

	s := New()
	emptyStreet(s)
	edge := float64(s.city.waterEdge().Min.X) // The water's edge: the sea is to the west of it.
	s.car = Car{X: edge + 40, Y: float64(s.city.Bounds.Min.Y + 1200), Angle: math.Pi / 2}
	if s.Sinking() != 0 {
		t.Fatal("a car on dry sand is sinking")
	}
	s.car.X = edge - 2 // A hair into the sea.
	s.ticks(1)
	if got := s.Sinking(); got < 0.2 || got > 0.4 {
		t.Errorf("after a second in the sea the car has sunk %.2f, want about 0.29", got)
	}
	// Back to the sand: the car comes up again, and the driver lives.
	s.car.X = edge + 60
	s.ticks(1.5)
	if s.Sinking() != 0 {
		t.Errorf("the car is still %.2f under after being pulled out", s.Sinking())
	}
	if wasted, _ := s.Wasted(); wasted {
		t.Error("the driver died although the car was saved")
	}
}

func TestWalkingIntoTheSeaSlowsYouAndEventuallyDrownsYou(t *testing.T) {
	t.Parallel()

	s := New()
	emptyStreet(s)
	edge := float64(s.city.waterEdge().Min.X)
	s.standing(edge-5, float64(s.city.Bounds.Min.Y+1200))
	start := s.walker.X
	s.Step(Input{Steer: -1})
	if moved := start - s.walker.X; math.Abs(moved-walkSpeed*stepSeconds*wadeShare) > 1e-9 {
		t.Errorf("waded %.3f px in a tick, want %.3f: half speed", moved, walkSpeed*stepSeconds*wadeShare)
	}
	if s.Drowning() <= 0 {
		t.Error("the swimmer is not drowning")
	}
	for range 4 * TicksPerSecond {
		s.Step(Input{Steer: -1})
	}
	if wasted, _ := s.Wasted(); !wasted || s.DeathCause() != DeathDrowned {
		t.Fatalf("wasted %v cause %v after wading out for 4 s", wasted, s.DeathCause())
	}
	if len(s.Spills()) != 0 {
		t.Error("a drink was spilled in the middle of the sea")
	}
}

func TestWadingBackOutInTimeSavesYou(t *testing.T) {
	t.Parallel()

	s := New()
	emptyStreet(s)
	edge := float64(s.city.Bounds.Min.X) - BeachWidth + waterEdgeInset
	s.standing(edge-6, float64(s.city.Bounds.Min.Y+1200))
	for range TicksPerSecond / 2 {
		s.Step(Input{Steer: -1})
	}
	if s.Drowning() <= 0 {
		t.Fatal("never went into the water")
	}
	for range 5 * TicksPerSecond {
		s.Step(Input{Steer: 1})
	}
	if wasted, _ := s.Wasted(); wasted || s.Drowning() != 0 {
		t.Errorf("wasted %v, drowning %.2f after walking back to the beach", wasted, s.Drowning())
	}
}

func TestAnAbandonedCarGoesUnderTheWaves(t *testing.T) {
	t.Parallel()

	s := New()
	emptyStreet(s)
	edge := float64(s.city.Bounds.Min.X) - BeachWidth
	s.car = Car{X: edge - 3, Y: float64(s.city.Bounds.Min.Y + 1200), Angle: math.Pi / 2}
	s.ticks(0.5)
	sunk := s.Sinking()
	s.Step(Input{Use: true})
	if !s.OnFoot() {
		t.Fatal("could not get out of the sinking car")
	}
	if got := s.parked[len(s.parked)-1].Sink; math.Abs(got-sunk) > 0.02 {
		t.Errorf("the abandoned car is %.2f under, want it to carry on from %.2f", got, sunk)
	}
	s.walker.X += 60 // Wade ashore.
	s.ticks(sinkSeconds + 1)
	if len(s.Parked()) != 0 {
		t.Errorf("%d cars left in the water, want the abandoned one gone under", len(s.Parked()))
	}
}

func TestOfficersAndPedestriansNeverWadeIn(t *testing.T) {
	t.Parallel()

	s := New()
	emptyStreet(s)
	edge := float64(s.city.Bounds.Min.X) - BeachWidth
	y := float64(s.city.Bounds.Min.Y + 1200)
	s.standing(edge-120, y) // Far out in the sea.
	s.heat = starHeat[1]
	s.cops = []Cop{{X: edge + 100, Y: y, Health: copHealth}}
	for range 12 * TicksPerSecond {
		s.Step(Input{})
		for _, cop := range s.cops {
			if s.city.InSea(cop.X, cop.Y) {
				t.Fatalf("an officer waded into the sea at (%.0f, %.0f)", cop.X, cop.Y)
			}
		}
	}
	if s.cops[0].X < float64(s.city.waterEdge().Min.X)-1 {
		t.Errorf("the officer got to x=%.1f, past the water's edge", s.cops[0].X)
	}
}

func TestBeachCrowdStaysOnTheSand(t *testing.T) {
	t.Parallel()

	s := New()
	for range 40 * TicksPerSecond {
		s.Step(Input{})
	}
	onBeach := 0
	for i, ped := range s.Pedestrians() {
		if s.city.InSea(ped.X, ped.Y) {
			t.Fatalf("pedestrian %d is in the sea at (%.0f, %.0f)", i, ped.X, ped.Y)
		}
		if s.city.OnSand(ped.X, ped.Y) {
			onBeach++
		}
	}
	if onBeach < beachWalkers {
		t.Errorf("%d people on the beach, want at least the %d strollers", onBeach, beachWalkers)
	}
}

func TestSunbathersStayPutUntilFrightened(t *testing.T) {
	t.Parallel()

	s := New()
	var lying []int
	for i, ped := range s.peds {
		if ped.Sunbathing {
			lying = append(lying, i)
		}
	}
	if len(lying) < 10 {
		t.Fatalf("%d sunbathers, want a good few", len(lying))
	}
	start := make([]Pedestrian, len(lying))
	for k, i := range lying {
		start[k] = s.peds[i]
	}
	s.ticks(15)
	for k, i := range lying {
		if s.peds[i].X != start[k].X || s.peds[i].Y != start[k].Y || !s.peds[i].Sunbathing {
			t.Fatalf("sunbather %d got up and left for no reason", i)
		}
	}

	// A gunshot beside one: that sunbather leaps up and runs.
	target := s.peds[lying[0]]
	s.standing(target.X+30, target.Y)
	s.owned[WeaponPistol], s.ammo[WeaponPistol], s.weapon = true, 5, WeaponPistol
	s.walker.Heading = math.Pi / 2
	s.Step(Input{Fire: true})
	s.ticks(1)
	if got := s.peds[lying[0]]; got.Sunbathing || got.X == target.X && got.Y == target.Y {
		t.Error("a gunshot next to a sunbather did not send them running")
	}
}

func TestACarRunningOverASunbatherSpillsAPool(t *testing.T) {
	t.Parallel()

	s := New()
	var victim int = -1
	for i, ped := range s.peds {
		if ped.Sunbathing {
			victim = i
			break
		}
	}
	ped := s.peds[victim]
	s.peds = []Pedestrian{ped}
	s.car = Car{X: ped.X - 6, Y: ped.Y, Speed: 40, Angle: 0}
	s.Step(Input{Throttle: 1})
	if s.peds[0].State != PedDown || len(s.Spills()) != 1 {
		t.Errorf("sunbather %v with %d pools after being run over, want knocked down with a pool", s.peds[0].State, len(s.Spills()))
	}
}

func TestBulletsFlyOverTheSea(t *testing.T) {
	t.Parallel()

	s := New()
	emptyStreet(s)
	edge := float64(s.city.Bounds.Min.X) - BeachWidth
	s.spawnBullet(edge-20, float64(s.city.Bounds.Min.Y+1200), math.Pi, 300, 10, 120, false)
	s.ticks(0.2)
	if len(s.Bullets()) != 1 || s.Bullets()[0].X > edge {
		t.Error("a bullet stopped as it crossed the water's edge")
	}
}
