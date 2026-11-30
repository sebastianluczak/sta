package drive

import (
	"math"
	"testing"
)

// emptyStreet removes every traffic and parked car, so a test sees only what it sets up.
func emptyStreet(s *Simulation) {
	s.traffic, s.vehicles, s.parked = nil, nil, nil
	s.rebuildBoxOwners()
}

// wallAhead is where to put a car, facing east, so that it runs straight into the wall of a building about 60 px on.
func wallAhead(s *Simulation) (x, y float64) {
	roof := s.city.Blocks[0].Buildings[0]
	return float64(roof.Min.X - 60), float64(roof.Min.Y + roof.Dy()/2)
}

// ticks runs the simulation for the given number of seconds with no input.
func (s *Simulation) ticks(seconds float64) {
	for range int(math.Round(seconds * TicksPerSecond)) {
		s.Step(Input{})
	}
}

func TestCrashDamageGrowsWithSpeed(t *testing.T) {
	t.Parallel()

	if crashDamage(10) != 0 || crashDamage(crashSafeSpeed) != 0 {
		t.Error("a gentle bump should do no damage")
	}
	if got := crashDamage(100); math.Abs(got-36) > 1e-9 {
		t.Errorf("crashDamage(100) = %v, want 36", got)
	}
	if crashDamage(130) <= crashDamage(60) {
		t.Error("harder crashes must hurt more")
	}
	if crashDamage(MaxSpeed) >= MaxHealth {
		t.Error("one crash at top speed must not write a car off by itself")
	}
}

func TestDamagedCarsLoseTopSpeed(t *testing.T) {
	t.Parallel()

	if topSpeed(PlayerModel, MaxHealth) != MaxSpeed || topSpeed(PlayerModel, MaxHealth/2) != MaxSpeed {
		t.Error("a car in decent shape should still reach full speed")
	}
	if got := topSpeed(PlayerModel, 0); math.Abs(got-slowestTopSpeed*MaxSpeed) > 1e-9 {
		t.Errorf("topSpeed(0) = %v, want %v", got, slowestTopSpeed*MaxSpeed)
	}
	if !(topSpeed(PlayerModel, 10) > topSpeed(PlayerModel, 0) && topSpeed(PlayerModel, 10) < topSpeed(PlayerModel, 30)) {
		t.Error("top speed should fall steadily as damage mounts")
	}

	s := New()
	emptyStreet(s)
	s.carDamage = 90
	s.car = Car{X: 400, Y: float64(s.city.StreetsY[2]), Speed: 0}
	for range 6 * TicksPerSecond {
		s.Step(Input{Throttle: 1})
		if s.car.Speed > topSpeed(PlayerModel, 10)+1e-3 {
			t.Fatalf("a car with 10 health reached %.1f px/s, want at most %.1f", s.car.Speed, topSpeed(PlayerModel, 10))
		}
	}
}

func TestVehicleConditionLabels(t *testing.T) {
	t.Parallel()

	if (Vehicle{}).Health() != MaxHealth || (Vehicle{}).Smoking() || (Vehicle{}).Burning() {
		t.Error("a new car is healthy, quiet and cold")
	}
	if !(Vehicle{Damage: 61}).Smoking() || (Vehicle{Damage: 59}).Smoking() {
		t.Errorf("smoking should start when health falls below %v", smokeBelow)
	}
	if (Vehicle{Damage: 100, Wreck: true}).Smoking() || (Vehicle{Fire: 2, Wreck: true}).Burning() {
		t.Error("a burnt-out shell neither smokes nor burns")
	}
	if got := (Vehicle{Fire: 1.5}).BurnLeft(); math.Abs(got-3.5) > 1e-9 {
		t.Errorf("BurnLeft = %v, want 3.5", got)
	}
}

func TestHittingAWallHurtsTheCar(t *testing.T) {
	t.Parallel()

	s := New()
	emptyStreet(s)
	x, y := wallAhead(s)
	s.car = Car{X: x, Y: y, Speed: MaxSpeed}
	for range 90 {
		s.Step(Input{Throttle: 1})
	}
	if got := s.CarHealth(); got > MaxHealth-40 || got < MaxHealth-60 {
		t.Errorf("health %.1f after a 130 px/s crash, want roughly 50 lost", got)
	}

	// Pushing on against the wall at a crawl does nothing more.
	before := s.CarHealth()
	for range 120 {
		s.Step(Input{Throttle: 1})
	}
	if s.CarHealth() != before {
		t.Errorf("health fell from %.1f to %.1f while merely leaning on a wall", before, s.CarHealth())
	}
}

func TestHittingAParkedCarHurtsBothCars(t *testing.T) {
	t.Parallel()

	s := New()
	target := s.parked[0]
	s.car = Car{X: target.X - 45, Y: target.Y, Speed: 100}
	for range 60 {
		s.Step(Input{Throttle: 1})
	}
	if s.CarHealth() >= MaxHealth {
		t.Fatal("the player's car took no damage from a crash")
	}
	if s.parked[0].Damage <= 0 {
		t.Fatal("the car that was hit took no damage")
	}
	if want := (MaxHealth - s.CarHealth()) * victimShare; s.parked[0].Damage > want+1e-9 {
		t.Errorf("victim took %.1f, more than its %.0f%% share (%.1f) of the crash", s.parked[0].Damage, 100*victimShare, want)
	}
}

func TestBrokenCarBurnsForFiveSecondsThenExplodesAndKillsTheDriver(t *testing.T) {
	t.Parallel()

	s := New()
	emptyStreet(s)
	car := s.car
	s.carDamage = MaxHealth

	if _, burning := s.CarBurning(); burning {
		t.Fatal("the car burned before the next tick")
	}
	explodedAt := -1
	for tick := range 8 * TicksPerSecond {
		s.Step(Input{Throttle: 1})
		if s.car.Speed != 0 && !s.OnFoot() {
			t.Fatalf("tick %d: a broken car drove off at %.1f px/s", tick, s.car.Speed)
		}
		if len(s.Explosions()) > 0 {
			if explodedAt >= 0 {
				t.Fatal("the car exploded twice")
			}
			explodedAt = tick
		}
		if tick == TicksPerSecond {
			left, burning := s.CarBurning()
			if !burning || math.Abs(left-(burnSeconds-1)) > 0.1 {
				t.Errorf("after a second: burning %v with %.2f s left, want about 4", burning, left)
			}
		}
	}
	if want := int(burnSeconds * TicksPerSecond); explodedAt < want-2 || explodedAt > want+2 {
		t.Fatalf("exploded on tick %d, want about %d: five seconds after catching fire", explodedAt, want)
	}
	if wasted, _ := s.Wasted(); !wasted {
		t.Error("the driver should not survive their own car exploding")
	}
	shell := s.Parked()[len(s.Parked())-1]
	if !shell.Wreck || shell.X != car.X || shell.Y != car.Y || shell.Burning() {
		t.Errorf("left behind %+v, want a burnt-out wreck where the car stood", shell)
	}
	if _, seconds := s.Wasted(); seconds < 2.5 || seconds > WastedSeconds {
		t.Errorf("dead for %.2f s after three seconds, want just under the %.1f s wait", seconds, WastedSeconds)
	}
}

func TestBailingOutOfABurningCarInTimeSavesTheDriver(t *testing.T) {
	t.Parallel()

	s := New()
	emptyStreet(s)
	s.carDamage = MaxHealth
	s.Step(Input{})
	s.Step(Input{Use: true})
	if !s.OnFoot() {
		t.Fatal("could not get out of a burning car")
	}
	if shell := s.Parked()[len(s.Parked())-1]; !shell.Burning() || shell.Wreck {
		t.Fatalf("the abandoned car %+v should still be burning", shell)
	}

	blasts := 0
	for range 7 * TicksPerSecond {
		s.Step(Input{Steer: 1})
		blasts += len(s.Explosions())
	}
	if blasts != 1 {
		t.Fatalf("%d explosions, want the abandoned car to blow once", blasts)
	}
	if wasted, _ := s.Wasted(); wasted {
		t.Error("the player ran clear and still died")
	}
}

func TestStandingBesideABurningCarIsFatal(t *testing.T) {
	t.Parallel()

	s := New()
	emptyStreet(s)
	s.carDamage = MaxHealth
	s.Step(Input{})
	s.Step(Input{Use: true})
	s.ticks(burnSeconds + 0.5)
	if wasted, _ := s.Wasted(); !wasted {
		t.Error("someone loitering beside a car when it blew up should be killed")
	}
}

func TestBrokenTrafficCarStopsDropsItsDriverAndExplodes(t *testing.T) {
	t.Parallel()

	s := New()
	victim := -1
	for i, car := range s.traffic {
		if math.Hypot(car.X-s.car.X, car.Y-s.car.Y) > 500 {
			victim = i
			break
		}
	}
	if victim < 0 {
		t.Fatal("no traffic far enough from the player")
	}
	count, peds := len(s.traffic), len(s.peds)
	s.traffic[victim].Damage = MaxHealth

	s.Step(Input{})
	if len(s.peds) != peds+1 || s.peds[peds].State != PedFleeing {
		t.Fatal("the driver should bail out of a car that has caught fire")
	}
	s.Step(Input{})
	if len(s.peds) != peds+1 {
		t.Error("the driver bailed out more than once")
	}
	s.ticks(1.5)
	if got := s.traffic[victim].speed; got > 0.5 {
		t.Errorf("a broken-down traffic car is still doing %.1f px/s", got)
	}
	if !s.traffic[victim].Burning() {
		t.Fatal("the broken car is not burning")
	}
	spot := s.traffic[victim].Vehicle // Where it came to rest.

	blasts := 0
	for range 5 * TicksPerSecond {
		s.Step(Input{})
		blasts += len(s.Explosions())
	}
	if blasts != 1 {
		t.Fatalf("%d explosions from one broken car, want 1", blasts)
	}
	if len(s.traffic) != count {
		t.Errorf("%d traffic cars after one blew up, want %d: a replacement should appear", len(s.traffic), count)
	}
	var shell *Vehicle
	for i := range s.parked {
		if s.parked[i].Wreck {
			shell = &s.parked[i]
		}
	}
	if shell == nil || math.Hypot(shell.X-spot.X, shell.Y-spot.Y) > 2 {
		t.Fatal("no wreck where the car blew up")
	}

	parked := len(s.parked)
	s.ticks(wreckSeconds + 1)
	if len(s.parked) != parked-1 {
		t.Errorf("%d parked cars, want %d: the wreck should be towed away", len(s.parked), parked-1)
	}
}

func TestBlastHurtsNeighboursAndFloorsPedestrians(t *testing.T) {
	t.Parallel()

	s := New()
	emptyStreet(s)
	blast := Explosion{X: 1000, Y: 1000}
	s.parked = []Vehicle{
		{X: 1020, Y: 1000},
		{X: 1100, Y: 1000},
		{X: 1010, Y: 1000, Wreck: true, Damage: MaxHealth},
	}
	s.peds = []Pedestrian{{X: 1000, Y: 1030, State: PedWalking}, {X: 1000, Y: 1200, State: PedWalking}}
	s.explode(blast)

	if want := blastDamage * (1 - 20/blastRadius); math.Abs(s.parked[0].Damage-want) > 1e-6 {
		t.Errorf("a car 20 px away took %.1f, want %.1f", s.parked[0].Damage, want)
	}
	if s.parked[1].Damage != 0 {
		t.Error("a car outside the blast radius was hurt")
	}
	if s.peds[0].State != PedDown || s.peds[1].State != PedWalking {
		t.Errorf("pedestrian states %v and %v: only the near one should be thrown down", s.peds[0].State, s.peds[1].State)
	}
	if len(s.Explosions()) != 1 {
		t.Error("the explosion was not reported")
	}

	s.standing(1000+lethalRadius-1, 1000)
	s.explode(blast)
	if wasted, _ := s.Wasted(); !wasted {
		t.Error("someone inside the lethal radius survived")
	}
	s.Reset()
	s.standing(1000+lethalRadius+5, 1000)
	s.explode(blast)
	if wasted, _ := s.Wasted(); wasted {
		t.Error("someone outside the lethal radius was killed")
	}
}

func TestNearbyExplosionsCanSetOffOthers(t *testing.T) {
	t.Parallel()

	s := New()
	emptyStreet(s)
	s.parked = []Vehicle{{X: 1000, Y: 1000, Damage: MaxHealth, Fire: burnSeconds - 0.01}, {X: 1018, Y: 1000, Damage: 50}}
	s.ticks(0.2)
	if !s.parked[0].Wreck {
		t.Fatal("the burning car did not explode")
	}
	if s.parked[1].Damage <= 50 {
		t.Errorf("the neighbour took no blast damage: %.1f", s.parked[1].Damage)
	}
	if s.parked[1].Damage < MaxHealth {
		t.Skipf("neighbour survived the blast with %.1f damage", s.parked[1].Damage)
	}
	if !s.parked[1].Burning() {
		t.Error("a car broken by the blast should catch fire")
	}
}

func TestWrecksAndBurningCarsCannotBeEntered(t *testing.T) {
	t.Parallel()

	s := New()
	emptyStreet(s)
	s.parked = []Vehicle{{X: 500, Y: 500, Wreck: true, Damage: MaxHealth}, {X: 600, Y: 500, Damage: MaxHealth, Fire: 2}, {X: 700, Y: 500}}
	for i, want := range []bool{false, false, true} {
		x, y := doorSpot(s.parked[i].X, s.parked[i].Y, 0, -1)
		s.standing(x, y)
		if got := s.CarWithinReach(); got != want {
			t.Errorf("car %d: CarWithinReach = %v, want %v", i, got, want)
		}
		s.Step(Input{Use: true})
		if s.OnFoot() == want {
			t.Errorf("car %d: Use gave OnFoot=%v, want %v", i, s.OnFoot(), !want)
		}
		if !s.OnFoot() {
			s.onFoot = true
			s.car = Car{X: offMap, Y: offMap}
		}
	}
}

func TestDamageTravelsWithTheCar(t *testing.T) {
	t.Parallel()

	s := New()
	emptyStreet(s)
	s.parked = []Vehicle{{X: 500, Y: 500, Damage: 55}}
	x, y := doorSpot(500, 500, 0, -1)
	s.standing(x, y)
	s.Step(Input{Use: true})
	if got := s.CarHealth(); math.Abs(got-45) > 1e-9 {
		t.Fatalf("health %.1f after taking a car with 55 damage, want 45", got)
	}
	s.Step(Input{Use: true})
	if got := s.parked[len(s.parked)-1].Damage; math.Abs(got-55) > 1e-9 {
		t.Errorf("the car left behind has %.1f damage, want the same 55", got)
	}
}

func TestResetRepairsAndRevives(t *testing.T) {
	t.Parallel()

	s := New()
	s.carDamage, s.carFire, s.wasted, s.wastedFor = MaxHealth, 3, true, 2
	s.Reset()
	if s.CarHealth() != MaxHealth || s.carFire != 0 {
		t.Error("Reset left the car damaged or burning")
	}
	if wasted, seconds := s.Wasted(); wasted || seconds != 0 {
		t.Error("Reset left the player dead")
	}
	if len(s.Explosions()) != 0 {
		t.Error("stale explosions after Reset")
	}
}

func TestWastedPlayerCannotAct(t *testing.T) {
	t.Parallel()

	s := New()
	emptyStreet(s)
	s.standing(500, 500)
	s.wasted = true
	for range 30 {
		s.Step(Input{Steer: 1, Throttle: 1, Use: true})
	}
	if w := s.Walker(); w.X != 500 || w.Y != 500 {
		t.Errorf("a dead player walked to (%.1f, %.1f)", w.X, w.Y)
	}
}

func TestDamageSimulationStaysSane(t *testing.T) {
	t.Parallel()

	s := New()
	for i := 0; i < len(s.traffic); i += 6 {
		s.traffic[i].Damage = MaxHealth - float64(i%5)*10
	}
	for tick := range 40 * TicksPerSecond {
		s.Step(Input{})
		for i, car := range s.traffic {
			if !s.city.clearFor(car.X, car.Y, 6) {
				t.Fatalf("tick %d: traffic car %d left the road at (%.0f, %.0f)", tick, i, car.X, car.Y)
			}
		}
		for i, owner := range s.boxOwner {
			if owner >= len(s.traffic) || owner >= 0 && (!s.traffic[owner].hasBox || s.traffic[owner].route[1] != i) {
				t.Fatalf("tick %d: intersection %d held by %d, which does not hold it", tick, i, owner)
			}
		}
		if len(s.vehicles) != len(s.traffic) {
			t.Fatalf("tick %d: %d published cars for %d in traffic", tick, len(s.vehicles), len(s.traffic))
		}
	}
	if len(s.Traffic()) < trafficCount*9/10 {
		t.Errorf("%d cars left on the road after the fires, want replacements to keep it near %d", len(s.Traffic()), trafficCount)
	}
}
