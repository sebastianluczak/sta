package drive

import (
	"math"
	"testing"
)

// spillAt reports whether there is a pool within a few pixels of a point.
func spillAt(s *Simulation, x, y float64) (Spill, bool) {
	for _, spill := range s.Spills() {
		if math.Hypot(spill.X-x, spill.Y-y) < 6 {
			return spill, true
		}
	}
	return Spill{}, false
}

func TestRunningSomeoneOverSpillsAPoolAndDrops(t *testing.T) {
	t.Parallel()

	s := New()
	s.car = Car{X: 384, Y: 544, Speed: 60}
	s.peds = []Pedestrian{{X: 392, Y: 544, State: PedWalking}}
	s.Step(Input{Throttle: 1})
	if len(s.Spills()) != 1 || len(s.Splashes()) != 1 {
		t.Fatalf("%d pools and %d splashes, want one of each", len(s.Spills()), len(s.Splashes()))
	}
}

func TestShootingSomeoneSpillsAPoolAlongTheBulletsPath(t *testing.T) {
	t.Parallel()

	s := New()
	armed(s, WeaponPistol, 5, 500, 500, 0)
	s.peds = []Pedestrian{{X: 540, Y: 500, State: PedWalking}}
	spilled := 0
	var splashes int
	for range 30 {
		s.Step(Input{Fire: true})
		splashes += len(s.Splashes())
		spilled = len(s.Spills())
	}
	if s.peds[0].State != PedDown && s.peds[0].State != PedFleeing {
		t.Fatalf("the bystander is %v, want them shot down", s.peds[0].State)
	}
	if spilled != 1 || splashes != 1 {
		t.Fatalf("%d pools and %d splashes from one bystander being shot, want one of each", spilled, splashes)
	}
	pool, ok := spillAt(s, s.peds[0].X, s.peds[0].Y)
	if !ok {
		t.Fatalf("no pool where the bystander went down at (%.0f, %.0f): %+v", s.peds[0].X, s.peds[0].Y, s.Spills())
	}
	if math.Abs(pool.Angle) > 0.4 {
		t.Errorf("pool streaks along %.2f rad, want roughly the direction the bullet flew (east)", pool.Angle)
	}
}

func TestRunningAnOfficerOverSpillsAPool(t *testing.T) {
	t.Parallel()

	s := New()
	emptyStreet(s)
	s.car = Car{X: 600, Y: 544, Speed: 70}
	s.cops = []Cop{{X: 612, Y: 544, Health: copHealth}}
	s.Step(Input{Throttle: 1})
	if len(s.Spills()) != 1 || len(s.Splashes()) != 1 {
		t.Fatalf("%d pools and %d splashes after running over an officer, want one of each", len(s.Spills()), len(s.Splashes()))
	}
	if _, ok := spillAt(s, s.cops[0].X, s.cops[0].Y); !ok {
		t.Error("the pool is not where the officer ended up")
	}
}

func TestShootingAnOfficerDownSpillsOnlyWhenTheyFall(t *testing.T) {
	t.Parallel()

	s := New()
	armed(s, WeaponPistol, 24, 500, 544, 0)
	s.heat = starHeat[0]
	s.cops = []Cop{{X: 560, Y: 544, Health: copHealth}}
	pools := make([]int, 0, 8)
	for tick := range 6 * TicksPerSecond {
		s.Step(Input{Fire: tick%20 == 0})
		if tick%20 == 19 {
			pools = append(pools, len(s.Spills()))
		}
	}
	if !s.cops[0].Down {
		t.Fatal("the officer never went down")
	}
	if got := len(s.Spills()); got != 1 {
		t.Fatalf("%d pools, want exactly one, from the moment the officer fell", got)
	}
	if pools[0] != 0 {
		t.Errorf("a pool appeared after the first round (%d), before the officer went down", pools[0])
	}
	if _, ok := spillAt(s, s.cops[0].X, s.cops[0].Y); !ok {
		t.Error("the pool is not under the officer")
	}
}

func TestExplosionsFloorPeopleAndSpillTheirDrinks(t *testing.T) {
	t.Parallel()

	s := New()
	emptyStreet(s)
	s.standing(3000, 2500)
	s.peds = []Pedestrian{
		{X: 1020, Y: 1000, State: PedWalking},
		{X: 1030, Y: 1000, State: PedDown, timer: 2},
		{X: 1400, Y: 1000, State: PedWalking},
	}
	s.cops = []Cop{{X: 1000, Y: 1025, Health: copHealth}, {X: 1400, Y: 1100, Health: copHealth}}
	s.explode(Explosion{X: 1000, Y: 1000})

	if len(s.Spills()) != 2 {
		t.Fatalf("%d pools, want one for the pedestrian and one for the officer who were thrown down (not the one already down, nor those far away)", len(s.Spills()))
	}
	if !s.cops[0].Down || s.cops[1].Down {
		t.Errorf("officers down: %v and %v, want only the near one", s.cops[0].Down, s.cops[1].Down)
	}
	if _, ok := spillAt(s, 1020, 1000); !ok {
		t.Error("no pool under the pedestrian")
	}
	if _, ok := spillAt(s, 1000, 1025); !ok {
		t.Error("no pool under the officer")
	}
	if len(s.Splashes()) != 2 {
		t.Errorf("%d splashes, want 2", len(s.Splashes()))
	}
}

func TestThePlayerDyingOnFootSpillsOnce(t *testing.T) {
	t.Parallel()

	s := New()
	emptyStreet(s)
	s.standing(500, 544)
	s.heat = starHeat[3]
	s.cops = []Cop{{X: 580, Y: 544, Health: copHealth}, {X: 590, Y: 560, Health: copHealth}, {X: 590, Y: 530, Health: copHealth}}
	for range 90 * TicksPerSecond {
		s.Step(Input{})
		if wasted, _ := s.Wasted(); wasted {
			break
		}
		if busted, _ := s.Busted(); busted {
			t.Skip("the player was arrested before being shot")
		}
	}
	if wasted, _ := s.Wasted(); !wasted {
		t.Skip("the player survived the volley")
	}
	pools := len(s.Spills())
	if _, ok := spillAt(s, s.walker.X, s.walker.Y); !ok || pools != 1 {
		t.Fatalf("%d pools, one expected at the walker (%.0f, %.0f)", pools, s.walker.X, s.walker.Y)
	}
	s.ticks(2)
	if len(s.Spills()) != pools {
		t.Error("the player's drink was spilled again while lying there dead")
	}
	s.Reset()
	if len(s.Spills()) != 0 {
		t.Error("Reset left the pools on the street")
	}
}

func TestBeingBlownUpSpillsADrinkToo(t *testing.T) {
	t.Parallel()

	s := New()
	emptyStreet(s)
	s.peds = nil // Nobody else near enough to be thrown down too.
	s.carDamage = MaxHealth
	s.ticks(burnSeconds + 0.5)
	if wasted, _ := s.Wasted(); !wasted || len(s.Spills()) != 1 {
		t.Errorf("wasted %v with %d pools after the car exploded around the driver, want one", wasted, len(s.Spills()))
	}
}

func TestStealingACarSplashesButLeavesNoPool(t *testing.T) {
	t.Parallel()

	s := New()
	emptyStreet(s)
	s.parked = []Vehicle{{X: 500, Y: 500}}
	x, y := doorSpot(500, 500, 0, -1)
	s.standing(x, y)
	s.Step(Input{Use: true})
	if len(s.Splashes()) != 1 || len(s.Spills()) != 0 {
		t.Errorf("%d splashes and %d pools from a carjacking, want drops only", len(s.Splashes()), len(s.Spills()))
	}
}

func TestPoolsFromEveryCauseLookDifferent(t *testing.T) {
	t.Parallel()

	s := New()
	emptyStreet(s)
	s.standing(3000, 2500)
	for i := range 12 {
		s.peds = []Pedestrian{{X: 1000 + float64(i), Y: 1000, State: PedWalking}}
		s.explode(Explosion{X: 1000, Y: 1000})
	}
	seeds := map[float64]bool{}
	for _, spill := range s.Spills() {
		seeds[spill.Seed] = true
	}
	if len(seeds) != 12 {
		t.Errorf("%d distinct seeds across 12 pools, want every pool its own shape", len(seeds))
	}
}

func TestPoolsStayCappedWhateverMakesThem(t *testing.T) {
	t.Parallel()

	s := New()
	for range 3 * maxSpills {
		s.spillDrink(100, 100, 0)
	}
	if len(s.Spills()) != maxSpills {
		t.Errorf("%d pools, want the cap of %d", len(s.Spills()), maxSpills)
	}
}

func TestShockwaveReachesEveryoneItVisiblyReaches(t *testing.T) {
	t.Parallel()

	if ShockRadius <= blastRadius {
		t.Fatalf("shock radius %v should reach beyond the damage radius %v", ShockRadius, blastRadius)
	}
	s := New()
	emptyStreet(s)
	s.standing(3000, 2500)
	blast := Explosion{X: 1000, Y: 1000}
	s.peds = []Pedestrian{
		{X: 1000 + ShockRadius - 4, Y: 1000, State: PedWalking},
		{X: 1000 + ShockRadius + 6, Y: 1000, State: PedWalking},
	}
	s.cops = []Cop{
		{X: 1000, Y: 1000 - (ShockRadius - 4), Health: copHealth},
		{X: 1000, Y: 1000 - (ShockRadius + 6), Health: copHealth},
	}
	s.explode(blast)
	if s.peds[0].State != PedDown || s.peds[1].State == PedDown {
		t.Errorf("pedestrians %v and %v: only the one inside the shockwave should go down", s.peds[0].State, s.peds[1].State)
	}
	if !s.cops[0].Down || s.cops[1].Down {
		t.Errorf("officers down: %v and %v, want only the one inside the shockwave", s.cops[0].Down, s.cops[1].Down)
	}
	if len(s.Spills()) != 2 {
		t.Errorf("%d pools, want one each for the two thrown down", len(s.Spills()))
	}
}

func TestOfficersStandingAroundABurningPoliceCarAreFloored(t *testing.T) {
	t.Parallel()

	s := New()
	emptyStreet(s)
	s.standing(3000, 2500)
	s.heat = starHeat[1] // The police are out, so they are not stood down and sent away.
	s.parked = []Vehicle{{X: 1000, Y: 1000, Cop: true, Damage: MaxHealth, Fire: burnSeconds - 0.02}}
	s.cops = []Cop{
		{X: 1030, Y: 1000, Health: copHealth},
		{X: 1000, Y: 960, Health: copHealth},
		{X: 1150, Y: 1000, Health: copHealth},
	}
	s.ticks(0.2)
	if !s.cops[0].Down || !s.cops[1].Down {
		t.Errorf("officers 30 and 40 px from the exploding car are down: %v and %v, want both", s.cops[0].Down, s.cops[1].Down)
	}
	if s.cops[2].Down {
		t.Error("an officer 150 px away was floored")
	}
}
