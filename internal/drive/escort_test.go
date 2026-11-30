package drive

import (
	"math"
	"testing"
)

// startEscort gives a driver the escort job, with the witness waiting somewhere in the city.
func startEscort(t *testing.T) *Simulation {
	t.Helper()
	s := New()
	s.mission, _ = s.buildMission(MissionEscort)
	if s.mission == nil {
		t.Fatal("the city offered no escort job")
	}
	return s
}

func witness(t *testing.T, s *Simulation) Pedestrian {
	t.Helper()
	ped, _, ok := s.waitingVIP()
	if !ok {
		t.Fatal("nobody is waiting for a lift")
	}
	return ped
}

// pickUp drives the player's car up beside the witness, nearly stopped, and lets them climb in.
func pickUp(t *testing.T, s *Simulation) {
	t.Helper()
	ped := witness(t, s)
	s.onFoot = false
	s.car = Car{X: ped.X + 14, Y: ped.Y}
	s.Step(Input{})
	if !s.mission.aboard {
		t.Fatalf("the witness did not get in: %+v", s.mission)
	}
}

func mobCarsOf(s *Simulation) []trafficCar {
	var mob []trafficCar
	for _, car := range s.traffic {
		if car.Mob {
			mob = append(mob, car)
		}
	}
	return mob
}

func TestEscortJobPlacesAWaitingWitnessAndASafeHouse(t *testing.T) {
	t.Parallel()

	s := startEscort(t)
	m := s.mission
	if m.Kind != MissionEscort || !m.Escort || m.Health != vipHealth || m.Reward != escortReward || m.Left < 300 {
		t.Fatalf("mission %+v, want an escort job with a full-health witness and the base reward", m)
	}
	waiting := 0
	for _, p := range s.peds {
		if p.Escort {
			waiting++
		}
	}
	if waiting != 1 {
		t.Fatalf("%d witnesses waiting, want 1", waiting)
	}
	ped := witness(t, s)
	px, py := s.playerPos()
	if d := math.Hypot(ped.X-px, ped.Y-py); d < vipFarMin-1 || d > vipFarMax+1 {
		t.Errorf("the witness waits %.0f pixels away, want %v to %v", d, vipFarMin, vipFarMax)
	}
	drop := vec{float64(m.dropoff.X), float64(m.dropoff.Y)}
	if d := drop.sub(vec{ped.X, ped.Y}).length(); d < escortDriveMin-1 || d > escortDriveMax+1 {
		t.Errorf("the safe house is %.0f pixels from the witness, want a drive of %v to %v", d, escortDriveMin, escortDriveMax)
	}
	onRoad := false
	for _, pos := range s.roads.pos {
		onRoad = onRoad || (pos.x == drop.x && pos.y == drop.y)
	}
	if !onRoad {
		t.Errorf("the safe house at %v is not an intersection", drop)
	}
	if len(mobCarsOf(s)) != 0 {
		t.Error("the mob is on the road before the witness is picked up")
	}
	if got := s.Markers(); len(got) != 1 || got[0].Kind != MarkerTarget || got[0].X != ped.X || got[0].Y != ped.Y {
		t.Errorf("markers %+v, want the witness", got)
	}
}

func TestObjectiveSaysToGetACarWhenOnFoot(t *testing.T) {
	t.Parallel()

	s := startEscort(t)
	s.onFoot = true
	s.walker = Walker{X: 100, Y: 100}
	s.Step(Input{})
	if s.mission.Objective != "GET A CAR AND PICK UP THE VIP" {
		t.Errorf("objective on foot %q", s.mission.Objective)
	}
	s.onFoot = false
	s.Step(Input{})
	if s.mission.Objective != "PICK UP THE MARKED VIP" {
		t.Errorf("objective in a car %q", s.mission.Objective)
	}
}

func TestTheWaitingWitnessCannotBeHurt(t *testing.T) {
	t.Parallel()

	s := startEscort(t)
	ped := witness(t, s)
	at := func() Pedestrian { return witness(t, s) }

	// A car at speed over their spot, a gunshot beside them and a round through them change nothing.
	s.onFoot = false
	s.car = Car{X: ped.X, Y: ped.Y, Speed: 120} // Right on top of them, at speed.
	s.stepPedestrians()
	s.alarmPedestrians(ped.X, ped.Y)
	b := Bullet{X: ped.X, Y: ped.Y, damage: 34}
	s.bulletStrikes(&b)
	s.standing(384, 544) // The player walks off, as on foot is normally done.
	seconds(s, 20)
	got := at()
	if got.State != PedWalking || got.X != ped.X || got.Y != ped.Y {
		t.Errorf("the waiting witness is now %+v, want them still standing where they were", got)
	}
}

func TestPickingUpTheWitnessNeedsACarThatIsNearlyStopped(t *testing.T) {
	t.Parallel()

	s := startEscort(t)
	ped := witness(t, s)

	s.onFoot = true
	s.walker = Walker{X: ped.X + 5, Y: ped.Y}
	s.car = Car{X: offMap, Y: offMap}
	s.Step(Input{})
	if s.mission.aboard {
		t.Fatal("someone on foot picked the witness up")
	}

	s.onFoot = false
	s.car = Car{X: ped.X + 14, Y: ped.Y, Speed: pickupMaxSpeed + 30}
	s.Step(Input{Throttle: 1})
	if s.mission.aboard {
		t.Fatal("a car driving past at speed picked the witness up")
	}

	s.car = Car{X: ped.X + pickupReach + 40, Y: ped.Y}
	s.Step(Input{})
	if s.mission.aboard {
		t.Fatal("a car far from the witness picked them up")
	}

	pickUp(t, s)
	if _, _, waiting := s.waitingVIP(); waiting {
		t.Error("the witness is still standing on the pavement after getting in")
	}
	assertSaid(t, s, "GO GO GO! THEY ARE BEHIND US!", true)
}

func TestTheMobComesInThreesAndStaysThree(t *testing.T) {
	t.Parallel()

	s := startEscort(t)
	pickUp(t, s)
	mob := mobCarsOf(s)
	if len(mob) != mobCars {
		t.Fatalf("%d mob cars, want %d", len(mob), mobCars)
	}
	px, py := s.playerPos()
	for i, car := range mob {
		d := math.Hypot(car.X-px, car.Y-py)
		if d > mobSpawnMax*4+50 {
			t.Errorf("mob car %d appeared %.0f pixels away", i, d)
		}
		if car.Model != mobModel || car.Cop || !car.IsMob() {
			t.Errorf("mob car %d is %+v", i, car.Vehicle)
		}
		for _, other := range mob[i+1:] {
			if math.Hypot(car.X-other.X, car.Y-other.Y) < carSpacing {
				t.Errorf("two mob cars are on top of each other at (%.0f, %.0f)", car.X, car.Y)
			}
		}
	}
	seconds(s, 3)
	if got := len(mobCarsOf(s)); got > mobCars {
		t.Errorf("the mob grew to %d cars", got)
	}
	if got := s.Markers(); len(got) != 1 || got[0].Kind != MarkerGoal || got[0].X != float64(s.mission.dropoff.X) {
		t.Errorf("markers %+v, want the safe house", got)
	}
	if s.mission.Objective != "GET THE VIP TO THE SAFE HOUSE" {
		t.Errorf("objective %q", s.mission.Objective)
	}
}

func TestMobCarsCloseInAndOpenFire(t *testing.T) {
	t.Parallel()

	s := startEscort(t)
	pickUp(t, s)
	px, py := s.playerPos()
	start := map[int]float64{}
	for i, car := range mobCarsOf(s) {
		start[i] = math.Hypot(car.X-px, car.Y-py)
	}

	shots := 0
	closest := math.Inf(1)
	for range 25 * TicksPerSecond {
		s.Step(Input{})
		for _, shot := range s.Shots() {
			if shot.Cop {
				shots++
			}
		}
		for _, car := range mobCarsOf(s) {
			closest = math.Min(closest, math.Hypot(car.X-px, car.Y-py))
		}
		if _, active := s.Mission(); !active {
			break
		}
	}
	if shots == 0 {
		t.Error("the mob never fired")
	}
	if closest > mobShootRange {
		t.Errorf("the nearest the mob got was %.0f pixels, never within shooting range of %v", closest, mobShootRange)
	}
	if s.heat != 0 {
		t.Errorf("heat %v: the mob's shooting should not bring the police", s.heat)
	}
	if s.carDamage == 0 && s.mission != nil && s.mission.Health == vipHealth {
		t.Error("a car sat in the open with the mob on it for 25 seconds and neither it nor the witness was hit")
	}
}

func TestMobCarsDriveTowardsThePlayerAtEveryTurn(t *testing.T) {
	t.Parallel()

	s := startEscort(t)
	pickUp(t, s)
	s.refreshPursuit()
	mob := &trafficCar{Vehicle: Vehicle{Mob: true}}
	checked := 0
	for at := range s.roads.pos {
		best, bestDistance := -1, math.MaxInt
		for _, next := range s.roads.next[at] {
			if next >= 0 && s.copDist[next] >= 0 && s.copDist[next] < bestDistance {
				best, bestDistance = next, s.copDist[next]
			}
		}
		if best < 0 {
			continue
		}
		// With no stars the police would pick at random; a mob car always takes the street closest to the player.
		if got := s.pickNextFor(mob, at, -1); s.copDist[got] != bestDistance {
			t.Fatalf("at intersection %d a mob car turned to %d (%d streets from the player), want %d streets", at, got, s.copDist[got], bestDistance)
		}
		if checked++; checked > 40 {
			break
		}
	}
	if checked == 0 {
		t.Fatal("no intersection to check")
	}
}

func TestMobCarsAreNotJamRespawned(t *testing.T) {
	t.Parallel()

	s := startEscort(t)
	pickUp(t, s)
	s.traffic[len(s.traffic)-1].stuck = jamSeconds + 5
	px, py := s.playerPos()
	s.car.X, s.car.Y = px, py
	// Far from the player and jammed: a civilian car would be lifted away, a mob car stays put.
	i := len(s.traffic) - 1
	s.traffic[i].X, s.traffic[i].Y = px+jamUnseen+200, py
	before := s.traffic[i].Mob
	s.stepCar(i)
	if !s.traffic[i].Mob || !before {
		t.Error("a jammed mob car was respawned as an ordinary car")
	}
}

func TestShootingAndRammingTheMobBringsNoHeatAndNoPay(t *testing.T) {
	t.Parallel()

	for _, mob := range []bool{true, false} {
		s := New()
		emptyStreet(s)
		s.onFoot = false
		target := trafficCar{Vehicle: Vehicle{X: 1018, Y: 1000, Mob: mob}}
		s.traffic = []trafficCar{target}

		// A round from the player.
		b := Bullet{X: 1018, Y: 1000, damage: 20}
		if !s.bulletHitsCar(&b, &s.traffic[0].Vehicle) {
			t.Fatalf("mob=%v: a round through the car missed it", mob)
		}
		if s.heat != 0 {
			t.Errorf("mob=%v: shooting a car brought heat %v", mob, s.heat)
		}

		// A crash at speed.
		s.car = Car{X: 1000, Y: 1000, Angle: 0, Speed: 100}
		coins := s.Coins()
		s.driveCar(Input{Throttle: 1})
		if s.traffic[0].Damage == 0 {
			t.Fatalf("mob=%v: the crash did no damage to the other car", mob)
		}
		switch {
		case mob && (s.heat != 0 || s.Coins() != coins || s.Earned() != 0):
			t.Errorf("a crash with a mob car gave heat %v and coins %d->%d, want neither", s.heat, coins, s.Coins())
		case !mob && (s.heat == 0 || s.Coins() == coins):
			t.Errorf("a crash with an ordinary car gave heat %v and coins %d->%d, want both", s.heat, coins, s.Coins())
		}
	}
}

func TestMobBulletsLeaveTheMobAndThePoliceAlone(t *testing.T) {
	t.Parallel()

	s := New()
	round := Bullet{X: 10, Y: 10, Cop: true, damage: 8}
	for name, car := range map[string]Vehicle{"mob": {X: 10, Y: 10, Mob: true}, "police": {X: 10, Y: 10, Cop: true}} {
		if s.bulletHitsCar(&round, &car) {
			t.Errorf("a mob round hit a %s car", name)
		}
	}
	civilian := Vehicle{X: 10, Y: 10}
	if !s.bulletHitsCar(&round, &civilian) || civilian.Damage == 0 {
		t.Error("a mob round passed through a civilian's car")
	}
}

func TestTheWitnessSuffersWhatTheCarSuffers(t *testing.T) {
	t.Parallel()

	s := startEscort(t)
	s.hurtVIP(50)
	if s.mission.Health != vipHealth {
		t.Fatal("the witness was hurt before they were in the car")
	}
	pickUp(t, s)

	s.car = Car{X: 1000, Y: 1000}
	round := Bullet{X: 1000, Y: 1000, Cop: true, damage: 10}
	if !s.copRoundHitsPlayer(&round) {
		t.Fatal("a round through the car missed it")
	}
	if want := vipHealth - 10*vipBulletShare; math.Abs(s.mission.Health-want) > 1e-9 {
		t.Errorf("witness health %v after one round, want %v", s.mission.Health, want)
	}
	if s.carDamage <= 0 {
		t.Error("the car took no damage from the round")
	}

	// A hard crash into a wall hurts the witness by a share of what it costs the car.
	health, wear := s.mission.Health, s.carDamage
	x, y := wallAhead(s)
	s.car = Car{X: x, Y: y, Speed: 110}
	for range 4 * TicksPerSecond {
		s.driveCar(Input{Throttle: 1})
		if s.carDamage > wear {
			break
		}
	}
	if s.carDamage <= wear {
		t.Fatal("setup: the car never hit the wall")
	}
	if got, want := health-s.mission.Health, (s.carDamage-wear)*vipCrashShare; math.Abs(got-want) > 1e-6 {
		t.Errorf("the crash cost the witness %v, want %v (%v of the car's %v)", got, want, vipCrashShare, s.carDamage-wear)
	}
	s.hurtVIP(1000)
	if s.mission.Health != 0 {
		t.Errorf("witness health %v after overwhelming damage, want 0", s.mission.Health)
	}
}

func TestTheWitnessDyingFailsTheJobAndSendsTheMobHome(t *testing.T) {
	t.Parallel()

	s := startEscort(t)
	pickUp(t, s)
	if len(mobCarsOf(s)) == 0 {
		t.Fatal("setup: no mob")
	}
	s.hurtVIP(1000)
	s.Step(Input{})
	if _, active := s.Mission(); active {
		t.Fatal("the job is still on with a dead witness")
	}
	if events := s.MissionEvents(); len(events) != 1 || events[0].Kind != MissionFailed || events[0].Reason != "THE VIP DIED" {
		t.Errorf("events %+v", events)
	}
	if len(mobCarsOf(s)) != 0 {
		t.Error("the mob is still on the road after the job ended")
	}
}

func TestLeavingTheCarLeavesTheWitnessAndFailsTheJob(t *testing.T) {
	t.Parallel()

	s := startEscort(t)
	pickUp(t, s)
	// Pull up on open road, where there is room to step out.
	s.parked = nil
	s.car = Car{X: 384, Y: 544}
	s.Step(Input{Use: true}) // Get out: the job fails on this very step.
	if !s.OnFoot() {
		t.Fatal("setup: the driver could not get out")
	}
	if _, active := s.Mission(); active {
		t.Fatal("the job is still on after the driver got out")
	}
	if events := s.MissionEvents(); len(events) != 1 || events[0].Reason != "YOU LEFT THE VIP" {
		t.Errorf("events %+v", events)
	}
	if len(mobCarsOf(s)) != 0 {
		t.Error("the mob is still about")
	}
}

func TestDeliveringTheWitnessPaysMoreForAHealthierWitness(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		health float64
		reward int
	}{{vipHealth, escortReward + escortBonusMax}, {vipHealth / 2, escortReward + escortBonusMax/2}, {1, escortReward + 3}} {
		s := startEscort(t)
		pickUp(t, s)
		s.mission.Health = tt.health
		drop := s.mission.dropoff
		coins, earned := s.Coins(), s.Earned()

		s.car = Car{X: float64(drop.X), Y: float64(drop.Y), Speed: dropMaxSpeed + 30}
		s.mission.Left = 100
		s.Step(Input{})
		if _, active := s.Mission(); !active {
			t.Fatalf("health %v: driving through the safe house at speed ended the job", tt.health)
		}

		s.car = Car{X: float64(drop.X), Y: float64(drop.Y)}
		s.Step(Input{})
		if _, active := s.Mission(); active {
			t.Fatalf("health %v: the job is still on at the safe house", tt.health)
		}
		if s.Coins() != coins+tt.reward || s.Earned() != earned+tt.reward {
			t.Errorf("health %v: wallet %d earned %d, want %d more", tt.health, s.Coins(), s.Earned(), tt.reward)
		}
		events := s.MissionEvents()
		if len(events) != 1 || events[0].Kind != MissionPassed || events[0].Reward != tt.reward {
			t.Errorf("health %v: events %+v, want a pass paying %d", tt.health, events, tt.reward)
		}
		if len(mobCarsOf(s)) != 0 {
			t.Errorf("health %v: the mob is still on the road", tt.health)
		}
		walking := 0
		for _, p := range s.peds {
			if p.Escort {
				t.Errorf("health %v: someone is still waiting for a lift", tt.health)
			}
			if math.Hypot(p.X-float64(drop.X), p.Y-float64(drop.Y)) < 30 && p.State == PedWalking {
				walking++
			}
		}
		if walking == 0 {
			t.Errorf("health %v: the witness did not get out and walk away", tt.health)
		}
	}
}

func TestEscortTimesOutAndCleansUp(t *testing.T) {
	t.Parallel()

	s := startEscort(t)
	s.mission.Left = stepSeconds / 2
	s.Step(Input{})
	for _, p := range s.peds {
		if p.Escort {
			t.Fatal("a witness is still waiting after the job timed out")
		}
	}
	if events := s.MissionEvents(); len(events) != 1 || events[0].Reason != "OUT OF TIME" {
		t.Errorf("events %+v", events)
	}

	s = startEscort(t)
	pickUp(t, s)
	s.mission.Left = stepSeconds / 2
	s.Step(Input{})
	if len(mobCarsOf(s)) != 0 {
		t.Error("the mob stayed on the road after the job timed out")
	}
}

func TestResettingTheCityRemovesTheMob(t *testing.T) {
	t.Parallel()

	s := startEscort(t)
	pickUp(t, s)
	s.Reset()
	if len(mobCarsOf(s)) != 0 {
		t.Error("a reset left mob cars on the road")
	}
	if _, active := s.Mission(); active {
		t.Error("a reset kept the job")
	}
	for _, p := range s.peds {
		if p.Escort {
			t.Error("a reset left a witness waiting")
		}
	}
}
