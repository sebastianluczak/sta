package drive

import (
	"image"
	"math"
	"testing"
)

func TestStarsFollowTheHeat(t *testing.T) {
	t.Parallel()

	s := New()
	cases := []struct {
		heat  float64
		stars int
	}{{0, 0}, {9.9, 0}, {10, 1}, {39, 1}, {40, 2}, {90, 3}, {160, 4}, {249, 4}, {250, 5}, {320, 5}}
	for _, tt := range cases {
		s.heat = tt.heat
		if got := s.Wanted().Stars; got != tt.stars {
			t.Errorf("heat %v gives %d stars, want %d", tt.heat, got, tt.stars)
		}
	}
	s.heat = 0
	for range 200 {
		s.commit(CrimeCopDown)
	}
	if s.Wanted().Heat != maxHeat {
		t.Errorf("heat %v, want it capped at %v", s.Wanted().Heat, maxHeat)
	}
}

func TestEarlyCrimesAreMinorAndLaterOnesAreNot(t *testing.T) {
	t.Parallel()

	s := New()
	s.commit(CrimeCrash)
	if s.Wanted().Stars != 0 {
		t.Error("one fender bender should not bring the police")
	}
	s.commit(CrimeHit)
	s.commit(CrimeHit)
	if s.Wanted().Stars != 1 {
		t.Errorf("%d stars after running two people over, want 1", s.Wanted().Stars)
	}
	s.Reset()
	s.commit(CrimeCopDown)
	if s.Wanted().Stars < 2 {
		t.Errorf("downing an officer gave %d stars, want at least 2", s.Wanted().Stars)
	}
}

func TestRealCrimesRaiseTheHeat(t *testing.T) {
	t.Parallel()

	s := New()
	s.car = Car{X: 384, Y: 544, Speed: 60}
	s.peds = []Pedestrian{{X: 392, Y: 544, State: PedWalking}}
	s.Step(Input{Throttle: 1})
	if s.Wanted().Heat < crimeHeat[CrimeHit] || s.Wanted().Stars != 1 {
		t.Errorf("running someone over left heat %.0f and %d stars", s.Wanted().Heat, s.Wanted().Stars)
	}

	s = New()
	emptyStreet(s)
	s.parked = []Vehicle{{X: 500, Y: 500}}
	x, y := doorSpot(500, 500, 0, -1)
	s.standing(x, y)
	s.Step(Input{Use: true})
	if s.Wanted().Heat != crimeHeat[CrimeCarjack] {
		t.Errorf("stealing a car left heat %.0f, want %v", s.Wanted().Heat, crimeHeat[CrimeCarjack])
	}

	s = New()
	target := s.parked[0]
	s.car = Car{X: target.X - 45, Y: target.Y, Speed: 100}
	for range 60 {
		s.Step(Input{Throttle: 1})
	}
	if s.Wanted().Heat < crimeHeat[CrimeCrash] {
		t.Error("crashing into a car should add heat")
	}
}

func TestHeatCoolsOnceThePoliceLoseYou(t *testing.T) {
	t.Parallel()

	s := New()
	emptyStreet(s)
	s.heat = 60
	s.spotted = true // The police found the player once, and then lost them.

	s.ticks(loseSeconds - 1)
	if s.Wanted().Heat != 60 {
		t.Errorf("heat fell to %.1f before the police had lost the player", s.Wanted().Heat)
	}
	s.ticks(8)
	if s.Wanted().Heat >= 60 {
		t.Errorf("heat still %.1f well after the police lost sight", s.Wanted().Heat)
	}
	s.ticks(20)
	if s.Wanted().Stars != 0 {
		t.Errorf("%d stars still, want the heat gone after a long time in hiding", s.Wanted().Stars)
	}
}

func TestHeatHoldsWhileThePoliceAreStillOnTheirWay(t *testing.T) {
	t.Parallel()

	s := New()
	emptyStreet(s)
	s.laneEdges = nil // No police can be sent, so none ever arrive.
	s.heat = 60
	s.ticks(loseSeconds + 10)
	if s.Wanted().Heat != 60 {
		t.Errorf("heat fell to %.1f before the police had even found the player", s.Wanted().Heat)
	}
	s.ticks(firstContactSeconds)
	if s.Wanted().Heat >= 60 {
		t.Errorf("heat still %.1f after the police never turned up", s.Wanted().Heat)
	}
}

func TestSightingTheCriminalStartsTheClock(t *testing.T) {
	t.Parallel()

	s := New()
	emptyStreet(s)
	s.standing(500, 544)
	s.heat = 60
	s.cops = []Cop{{X: 560, Y: 544, Health: copHealth}}
	s.Step(Input{})
	if !s.spotted {
		t.Fatal("an officer in plain view did not find the player")
	}
	s.cops = nil
	s.ticks(loseSeconds + 3)
	if s.Wanted().Heat >= 60 {
		t.Errorf("heat still %.1f after the police lost the player they had found", s.Wanted().Heat)
	}
}

func TestHeatHoldsWhileAnOfficerWatches(t *testing.T) {
	t.Parallel()

	s := New()
	emptyStreet(s)
	s.standing(500, 500)
	s.heat = 60
	s.cops = []Cop{{X: 560, Y: 500, Health: copHealth}}
	s.ticks(loseSeconds + 6)
	if !s.Wanted().Seen {
		t.Fatal("an officer 60 px away in the open does not see the player")
	}
	if s.Wanted().Heat != 60 {
		t.Errorf("heat %.1f, want it to hold while the police can see the player", s.Wanted().Heat)
	}
}

func TestWallsHideThePlayerFromThePolice(t *testing.T) {
	t.Parallel()

	s := New()
	emptyStreet(s)
	wall := s.city.Blocks[repairRow*columns+repairCol].Buildings[0]
	y := float64(wall.Min.Y + wall.Dy()/2)
	s.standing(float64(wall.Max.X)+10, y)
	s.heat = 60
	s.cops = []Cop{{X: float64(wall.Min.X) - 10, Y: y, Health: copHealth}}
	s.Step(Input{})
	if s.Wanted().Seen {
		t.Error("an officer on the far side of a building can see the player")
	}
}

func TestPursuitDistancesRadiateFromThePlayer(t *testing.T) {
	t.Parallel()

	s := New()
	emptyStreet(s)
	s.standing(500, 544)
	s.heat = 60
	s.refreshPursuit()
	if s.copDist == nil {
		t.Fatal("no pursuit map")
	}
	target := s.copTarget
	if s.copDist[target] != 0 {
		t.Errorf("the target intersection is %d streets away from itself", s.copDist[target])
	}
	for node, d := range s.copDist {
		if d < 0 {
			continue
		}
		for _, next := range s.roads.next[node] {
			if next >= 0 && s.copDist[next] >= 0 && math.Abs(float64(s.copDist[next]-d)) > 1 {
				t.Fatalf("neighbouring intersections %d and %d are %d and %d streets from the player", node, next, d, s.copDist[next])
			}
		}
	}
}

func TestPoliceCarsTurnTowardsThePlayer(t *testing.T) {
	t.Parallel()

	s := New()
	emptyStreet(s)
	s.standing(900, 544)
	s.heat = 60
	s.refreshPursuit()

	var far int
	for node, d := range s.copDist {
		if d >= 3 {
			far = node
			break
		}
	}
	car := &trafficCar{Vehicle: Vehicle{Cop: true}}
	for from := range s.roads.next[far] {
		_ = from
	}
	var back int = -1
	for _, n := range s.roads.next[far] {
		if n >= 0 {
			back = n
			break
		}
	}
	next := s.pickNextFor(car, far, back)
	if s.copDist[next] >= s.copDist[far] && s.copDist[far] > 0 {
		// Allowed only if every other way is worse or a dead end: check there is no better exit.
		for _, n := range s.roads.next[far] {
			if n >= 0 && n != back && s.copDist[n] < s.copDist[next] {
				t.Fatalf("a police car at %d (distance %d) turned to %d (%d) though %d is closer", far, s.copDist[far], next, s.copDist[next], n)
			}
		}
	}

	civilian := &trafficCar{}
	if got := s.pickNextFor(civilian, far, back); got < 0 {
		t.Error("a civilian car must still pick a turn")
	}
}

func TestPoliceSpawnOutOfSightAndGrowWithTheStars(t *testing.T) {
	t.Parallel()

	for stars := 1; stars <= 5; stars++ {
		s := New()
		emptyStreet(s)
		s.standing(500, 544)
		s.heat = starHeat[stars-1]
		s.ticks(8)
		got := s.copCarCount()
		if want := copCarsFor[stars]; got != want {
			t.Errorf("%d stars: %d police cars after 8 s, want %d", stars, got, want)
		}
		for _, car := range s.traffic {
			if car.Cop && car.Model != copModel {
				t.Errorf("police car is model %d, want %d", car.Model, copModel)
			}
		}
	}

	s := New()
	emptyStreet(s)
	s.standing(500, 544)
	s.ticks(5)
	if s.copCarCount() != 0 || len(s.cops) != 0 {
		t.Error("police turned up although the player had done nothing")
	}
}

func TestPoliceCarsArriveAndPutOfficersOnTheStreet(t *testing.T) {
	t.Parallel()

	s := New()
	emptyStreet(s)
	s.standing(900, 544)
	s.heat = starHeat[1]
	closest := math.Inf(1)
	for range 90 * TicksPerSecond {
		s.Step(Input{})
		for _, car := range s.traffic {
			if car.Cop {
				closest = math.Min(closest, math.Hypot(car.X-900, car.Y-544))
			}
		}
		if len(s.cops) > 0 {
			break
		}
	}
	if closest > copDismountRange+40 {
		t.Fatalf("the nearest police car got no closer than %.0f px to the player in 90 s", closest)
	}
	if len(s.cops) == 0 {
		t.Fatal("no officer got out of a police car beside the player")
	}
}

func TestOfficersCloseInAndArrestThePlayer(t *testing.T) {
	t.Parallel()

	s := New()
	emptyStreet(s)
	s.standing(500, 544)
	s.coins = 400
	s.owned[WeaponPistol], s.ammo[WeaponPistol], s.weapon = true, 10, WeaponPistol
	s.heat = starHeat[0]
	s.cops = []Cop{{X: 560, Y: 544, Health: copHealth}}

	busted := false
	var progress float64
	for range 20 * TicksPerSecond {
		s.Step(Input{})
		progress = math.Max(progress, s.Arrest())
		if busted, _ = s.Busted(); busted {
			break
		}
	}
	if !busted {
		t.Fatal("an officer standing beside the player never arrested them")
	}
	if progress < 0.99 {
		t.Errorf("arrest progress peaked at %.2f, want it to fill", progress)
	}
	if s.Coins() != 300 {
		t.Errorf("wallet %d after being busted, want a quarter (100) taken from 400", s.Coins())
	}
	if s.Owns(WeaponPistol) || s.Weapon() != WeaponNone || s.Ammo(WeaponPistol) != 0 {
		t.Error("the police should confiscate the weapons")
	}

	for range 30 {
		s.Step(Input{Steer: 1, Throttle: 1, Fire: true, Use: true})
	}
	if w := s.Walker(); math.Abs(w.X-500) > 1e-9 {
		t.Error("an arrested player kept walking")
	}
	if _, seconds := s.Busted(); seconds <= 0 {
		t.Error("the busted timer never ran")
	}
	s.Reset()
	if busted, _ = s.Busted(); busted || s.Arrest() != 0 || s.Wanted().Stars != 0 {
		t.Error("Reset should free the player and clear the wanted level")
	}
	if s.Coins() != 300 {
		t.Error("Reset must not give the confiscated coins back")
	}
}

func TestAFastCarCannotBeArrested(t *testing.T) {
	t.Parallel()

	s := New()
	emptyStreet(s)
	s.car = Car{X: 600, Y: 544, Speed: 80}
	s.heat = starHeat[0]
	s.cops = []Cop{{X: 600, Y: 544, Health: copHealth}}
	for range 3 * TicksPerSecond {
		s.car.Speed = 80
		s.car.X, s.car.Y = 600, 544
		s.Step(Input{})
	}
	if busted, _ := s.Busted(); busted || s.Arrest() > 0 {
		t.Errorf("a car doing 80 px/s was arrested (progress %.2f)", s.Arrest())
	}
}

func TestOnlyArmedOfficersShootAndOnlyWhenTheyCanSee(t *testing.T) {
	t.Parallel()

	shots := func(heat float64) int {
		s := New()
		emptyStreet(s)
		s.standing(500, 544)
		s.heat = heat
		s.cops = []Cop{{X: 620, Y: 544, Health: copHealth}}
		n := 0
		for range 3 * TicksPerSecond {
			s.Step(Input{})
			for _, shot := range s.Shots() {
				if shot.Cop {
					n++
				}
			}
		}
		return n
	}
	if shots(starHeat[0]) != 0 {
		t.Error("police fired at a one star criminal: they should try to arrest")
	}
	if shots(starHeat[1]) == 0 {
		t.Error("police did not shoot at two stars")
	}
	if shots(starHeat[4]) <= shots(starHeat[1]) {
		t.Error("police should shoot more at five stars than at two")
	}

	s := New()
	emptyStreet(s)
	wall := s.city.Blocks[repairRow*columns+repairCol].Buildings[0]
	y := float64(wall.Min.Y + wall.Dy()/2)
	s.standing(float64(wall.Max.X)+10, y)
	s.heat = starHeat[2]
	s.cops = []Cop{{X: float64(wall.Min.X) - 10, Y: y, Health: copHealth}}
	s.ticks(1)
	for _, shot := range s.Shots() {
		if shot.Cop {
			t.Error("an officer shot at someone they could not see")
		}
	}
}

func TestShootingOfficersBringsHeatAndPutsThemDown(t *testing.T) {
	t.Parallel()

	s := New()
	armed(s, WeaponPistol, 24, 500, 544, 0)
	s.heat = starHeat[0]
	s.cops = []Cop{{X: 560, Y: 544, Health: copHealth}}
	var downAt int
	heatBefore := s.Wanted().Heat
	for tick := range 6 * TicksPerSecond {
		s.Step(Input{Fire: tick%20 == 0})
		if len(s.cops) > 0 && s.cops[0].Down && downAt == 0 {
			downAt = tick
		}
	}
	if downAt == 0 {
		t.Fatalf("an officer survived %d pistol rounds fired point-blank", 24-s.Ammo(WeaponPistol))
	}
	if s.Wanted().Heat < heatBefore+crimeHeat[CrimeCopDown] {
		t.Errorf("heat %.0f, want a big jump for putting an officer down", s.Wanted().Heat)
	}
	if s.Wanted().Stars < 3 {
		t.Errorf("%d stars after downing an officer, want at least 3", s.Wanted().Stars)
	}
}

func TestDownedOfficersAreCollected(t *testing.T) {
	t.Parallel()

	s := New()
	emptyStreet(s)
	s.standing(900, 900)
	s.cops = []Cop{{X: 1000, Y: 900, Down: true, downFor: copDownSeconds, Health: 0}}
	s.ticks(copDownSeconds + 1)
	if len(s.cops) != 0 {
		t.Error("a downed officer lay there for ever")
	}
}

func TestPoliceStandDownWhenTheHeatIsOff(t *testing.T) {
	t.Parallel()

	s := New()
	emptyStreet(s)
	s.standing(500, 544)
	s.heat = starHeat[1]
	s.ticks(8)
	if s.copCarCount() == 0 {
		t.Fatal("no police cars to stand down")
	}
	s.cops = append(s.cops, Cop{X: 520, Y: 544, Health: copHealth}, Cop{X: 3000, Y: 2500, Health: copHealth})

	s.heat = 0
	s.ticks(1)
	if len(s.cops) != 1 || s.cops[0].X != 520 {
		t.Errorf("%d officers after the heat dropped, want the far one gone and the near one staying for now", len(s.cops))
	}
	s.ticks(standDownSeconds + 1)
	if len(s.cops) != 0 || s.copCarCount() != 0 {
		t.Errorf("%d officers and %d cars still out long after the heat was off", len(s.cops), s.copCarCount())
	}
}

func TestBurningPoliceCarDropsAnOfficerNotACivilian(t *testing.T) {
	t.Parallel()

	s := New()
	emptyStreet(s)
	s.standing(900, 900)
	s.heat = starHeat[1]
	s.ticks(8)
	var cop *trafficCar
	for i := range s.traffic {
		if s.traffic[i].Cop {
			cop = &s.traffic[i]
			break
		}
	}
	if cop == nil {
		t.Fatal("no police car")
	}
	peds, cops := len(s.peds), len(s.cops)
	cop.Damage = MaxHealth
	s.Step(Input{})
	if len(s.cops) != cops+1 || len(s.peds) != peds {
		t.Errorf("%d new officers and %d new pedestrians from a burning police car, want one officer", len(s.cops)-cops, len(s.peds)-peds)
	}
}

func TestDyingFromPoliceFireIsBeingWasted(t *testing.T) {
	t.Parallel()

	s := New()
	emptyStreet(s)
	s.standing(500, 544)
	s.heat = starHeat[3]
	s.cops = []Cop{{X: 580, Y: 544, Health: copHealth}, {X: 590, Y: 560, Health: copHealth}, {X: 590, Y: 530, Health: copHealth}}
	died := false
	for range 60 * TicksPerSecond {
		s.Step(Input{})
		if wasted, _ := s.Wasted(); wasted {
			died = true
			break
		}
		if busted, _ := s.Busted(); busted {
			break
		}
	}
	if !died && s.HP() >= MaxHP {
		t.Errorf("three armed officers did the player no harm in a minute (HP %.0f)", s.HP())
	}
}

func TestChaseKeepsEveryCarOnTheRoadAndApart(t *testing.T) {
	t.Parallel()

	s := New()
	s.heat = starHeat[3]
	for tick := range 40 * TicksPerSecond {
		s.Step(Input{})
		for i, car := range s.traffic {
			if !s.city.clearFor(car.X, car.Y, 6) {
				t.Fatalf("tick %d: car %d (police %v) left the road at (%.0f, %.0f)", tick, i, car.Cop, car.X, car.Y)
			}
			for j := i + 1; j < len(s.traffic); j++ {
				other := s.traffic[j]
				if poseOf(car.X, car.Y, car.Angle).overlaps(poseOf(other.X, other.Y, other.Angle)) {
					t.Fatalf("tick %d: cars %d and %d collided near (%.0f, %.0f)", tick, i, j, car.X, car.Y)
				}
			}
		}
		for i, owner := range s.boxOwner {
			if owner >= len(s.traffic) || owner >= 0 && (!s.traffic[owner].hasBox || s.traffic[owner].route[1] != i) {
				t.Fatalf("tick %d: intersection %d held by %d, which does not hold it", tick, i, owner)
			}
		}
		if len(s.vehicles) != len(s.traffic) {
			t.Fatalf("tick %d: %d published cars for %d on the road", tick, len(s.vehicles), len(s.traffic))
		}
	}
	if s.copCarCount() == 0 {
		t.Error("no police cars joined the chase")
	}
}

func TestResetClearsThePolice(t *testing.T) {
	t.Parallel()

	s := New()
	s.heat = starHeat[2]
	s.ticks(8)
	s.cops = append(s.cops, Cop{X: 1, Y: 1})
	s.hp = 10
	s.Reset()
	if s.copCarCount() != 0 || len(s.cops) != 0 || len(s.Bullets()) != 0 || s.HP() != MaxHP || s.Wanted().Stars != 0 {
		t.Errorf("Reset left %d police cars, %d officers, %d bullets, HP %.0f, %d stars", s.copCarCount(), len(s.cops), len(s.Bullets()), s.HP(), s.Wanted().Stars)
	}
}

func TestRunningAnOfficerOverFloorsThemAndBringsTheHeat(t *testing.T) {
	t.Parallel()

	s := New()
	emptyStreet(s)
	s.car = Car{X: 600, Y: 544, Speed: 70}
	s.cops = []Cop{{X: 612, Y: 544, Health: copHealth}}
	s.Step(Input{Throttle: 1})

	if !s.cops[0].Down || s.cops[0].Health != 0 {
		t.Fatalf("officer %+v after being hit at 70 px/s, want them down", s.cops[0])
	}
	if s.cops[0].X <= 612 {
		t.Errorf("officer at x=%.1f, want them thrown ahead of the car", s.cops[0].X)
	}
	if got := s.Wanted(); got.Heat < crimeHeat[CrimeRunOverCop] || got.Stars < 3 {
		t.Errorf("wanted %+v after running over an officer, want at least 3 stars", got)
	}
	if s.Coins() != 0 {
		t.Errorf("earned %d coins for running over the police", s.Coins())
	}
}

func TestOfficerHitOnlyOnceAndOnlyByAMovingCar(t *testing.T) {
	t.Parallel()

	s := New()
	emptyStreet(s)
	s.car = Car{X: 600, Y: 544, Speed: 70}
	s.cops = []Cop{{X: 612, Y: 544, Health: copHealth}}
	s.Step(Input{Throttle: 1})
	heat := s.Wanted().Heat
	for range 20 {
		s.car.X, s.car.Y, s.car.Speed = s.cops[0].X, s.cops[0].Y, 70
		s.Step(Input{})
	}
	if got := s.Wanted().Heat; got != heat {
		t.Errorf("heat rose from %.0f to %.0f driving over an officer already on the ground", heat, got)
	}

	s = New()
	emptyStreet(s)
	s.car = Car{X: 600, Y: 544, Speed: pedHitSpeed - 2}
	s.cops = []Cop{{X: 606, Y: 544, Health: copHealth}}
	s.Step(Input{})
	if s.cops[0].Down || s.Wanted().Heat != 0 {
		t.Error("a car creeping at walking pace knocked an officer down")
	}

	s = New()
	emptyStreet(s)
	s.standing(600, 544)
	s.cops = []Cop{{X: 606, Y: 544, Health: copHealth}}
	s.Step(Input{})
	if s.cops[0].Down {
		t.Error("the player on foot ran an officer over")
	}
}

func TestDownedOfficerStopsArrestingAndTheForceCollectsThem(t *testing.T) {
	t.Parallel()

	s := New()
	emptyStreet(s)
	s.car = Car{X: 600, Y: 544, Speed: 70}
	s.cops = []Cop{{X: 612, Y: 544, Health: copHealth}}
	s.Step(Input{Throttle: 1})
	s.car.Speed = 0
	for range 3 * TicksPerSecond {
		s.Step(Input{})
		if busted, _ := s.Busted(); busted {
			t.Fatal("an officer who had been run over arrested the player")
		}
	}
	s.ticks(copDownSeconds)
	if len(s.cops) != 0 {
		t.Errorf("%d officers still on the street after the run-over one was collected", len(s.cops))
	}
}

// TestOfficerRoutesAroundACorner puts an officer and the player on opposite sides of a building, with the player
// tucked round a corner so the straight line is blocked. The officer must walk round the block to reach them rather
// than grinding into the wall.
func TestOfficerRoutesAroundACorner(t *testing.T) {
	t.Parallel()

	s := New()
	emptyStreet(s)
	block := s.city.Blocks[0]
	building := block.Buildings[0]
	// The officer starts south of the block, the player rounds the south-east corner onto the far side.
	s.cops = []Cop{{X: float64(building.Min.X) + 10, Y: float64(building.Max.Y) + 20, Health: copHealth}}
	s.standing(float64(building.Max.X)+20, float64(building.Max.Y)-10)
	s.heat = starHeat[0]

	startX, startY := s.cops[0].X, s.cops[0].Y
	closest := math.Inf(1)
	for range 20 * TicksPerSecond {
		s.Step(Input{})
		if len(s.cops) == 0 {
			break
		}
		closest = math.Min(closest, math.Hypot(s.cops[0].X-s.walker.X, s.cops[0].Y-s.walker.Y))
	}
	if len(s.cops) == 0 {
		t.Fatal("the officer vanished before reaching the player")
	}
	moved := math.Hypot(s.cops[0].X-startX, s.cops[0].Y-startY)
	if moved < 40 {
		t.Errorf("the officer only moved %.0f px round the corner, want it to come round the block", moved)
	}
	if closest > 40 {
		t.Errorf("the officer got no closer than %.0f px round the corner, want it to reach the player", closest)
	}
}

// TestOfficerFollowsThePlayerIntoABuilding sends the player inside a building with the officer out on the street, and
// checks the officer comes through the door after them.
func TestOfficerFollowsThePlayerIntoABuilding(t *testing.T) {
	t.Parallel()

	s := New()
	emptyStreet(s)
	// Find an enterable building with a door and put the player a little way inside it.
	var inside image.Point
	var outside image.Point
	for _, in := range s.city.Interiors {
		for _, opening := range in.Openings {
			if opening.Kind != OpeningDoor {
				continue
			}
			pad := opening.Span.Min.Add(opening.Span.Size().Div(2)).Sub(opening.Inward.Mul(WallThickness + 8))
			if s.landWalkable(float64(pad.X), float64(pad.Y)) {
				inside, outside = in.doorInside(opening), pad
				break
			}
		}
		if inside != (image.Point{}) {
			break
		}
	}
	if inside == (image.Point{}) {
		t.Fatal("found no building door to test with")
	}
	s.standing(float64(inside.X), float64(inside.Y))
	// The officer starts out on the street by the door.
	s.cops = []Cop{{X: float64(outside.X), Y: float64(outside.Y), Health: copHealth}}
	s.heat = starHeat[0]

	reached := false
	for range 20 * TicksPerSecond {
		s.Step(Input{})
		if len(s.cops) == 0 {
			break
		}
		if math.Hypot(s.cops[0].X-float64(inside.X), s.cops[0].Y-float64(inside.Y)) < 20 {
			reached = true
			break
		}
	}
	if !reached {
		t.Fatalf("the officer never followed the player inside (ended at %.0f, %.0f, player at %v)",
			s.cops[0].X, s.cops[0].Y, inside)
	}
}
