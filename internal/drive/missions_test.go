package drive

import (
	"image"
	"math"
	"math/rand/v2"
	"testing"
)

// nearBooth stands the player on foot a little way from a booth, on an empty street, and returns the booth's index.
func nearBooth(s *Simulation, index int, dx, dy float64) {
	emptyStreet(s)
	x, y := s.city.Booths[index].Centre()
	s.standing(x+dx, y+dy)
}

func TestBoothsStandByTheStreetAndAreSolid(t *testing.T) {
	t.Parallel()

	city := newCity()
	if n := len(city.Booths); n < 15 || n > 60 {
		t.Fatalf("%d booths in the city, want a few dozen", n)
	}
	for i, booth := range city.Booths {
		var lot image.Rectangle
		var kind BlockKind
		for _, block := range city.Blocks {
			if booth.Rect.In(block.Lot) {
				lot, kind = block.Lot, block.Kind
				for _, building := range block.Buildings {
					if booth.Rect.Overlaps(building) {
						t.Errorf("booth %d at %v stands inside a building %v", i, booth.Rect, building)
					}
				}
			}
		}
		if lot.Empty() {
			t.Fatalf("booth %d at %v is not on any lot", i, booth.Rect)
		}
		if kind != BlockDowntown && kind != BlockWarehouse && kind != BlockParking {
			t.Errorf("booth %d stands on a %v lot", i, kind)
		}
		if booth.Rect.Dx() != boothSize || booth.Rect.Dy() != boothSize {
			t.Errorf("booth %d is %v, want %d by %d", i, booth.Rect.Size(), boothSize, boothSize)
		}
		for _, other := range city.Booths[i+1:] {
			if booth.Rect.Overlaps(other.Rect) {
				t.Errorf("two booths overlap at %v", booth.Rect)
			}
		}
		x, y := booth.Centre()
		if !city.boothBlocks(x, y, pedRadius) || !city.boothBlocks(x, y, carRadius) {
			t.Errorf("booth %d is not solid", i)
		}
		if city.boothBlocks(x, y+boothSize+carRadius+1, carRadius) {
			t.Errorf("booth %d blocks a car well clear of it", i)
		}
	}
}

func TestPlayerCannotWalkOrDriveThroughABooth(t *testing.T) {
	t.Parallel()

	s := New()
	x, y := s.city.Booths[0].Centre()
	emptyStreet(s)
	s.standing(x, y)
	if s.walkable(x, y) {
		t.Error("a walker can stand in a telephone booth")
	}
	s.standing(x, y-boothSize-pedRadius-2)
	for range TicksPerSecond {
		s.Step(Input{Throttle: -1}) // Walk south into the booth.
	}
	if s.walker.Y > y-boothSize/2.0 {
		t.Errorf("the walker got to y %.1f, past the booth's north face at %.1f", s.walker.Y, y-boothSize/2.0)
	}

	s.onFoot = false
	s.car = Car{X: x, Y: y - 40, Angle: math.Pi / 2, Speed: 60}
	for range 2 * TicksPerSecond {
		s.Step(Input{Throttle: 1})
	}
	if s.car.Y > y-boothSize/2.0-carRadius+1 {
		t.Errorf("the car drove to y %.1f, into the booth at %.1f", s.car.Y, y)
	}
}

func TestPhonesRingNearThePlayerAndStopIfNobodyAnswers(t *testing.T) {
	t.Parallel()

	s := New()
	nearBooth(s, 3, 0, 200)
	s.nextRing = 0.05
	seconds(s, 0.2)
	booth, ringing := s.Ringing()
	if !ringing {
		t.Fatal("no phone rang when one was due")
	}
	bx, by := s.city.Booths[booth].Centre()
	if d := math.Hypot(bx-s.walker.X, by-s.walker.Y); d < ringNearMin || d > ringNearMax {
		t.Errorf("the booth that rang is %.0f pixels away, want between %v and %v", d, ringNearMin, ringNearMax)
	}

	seconds(s, ringSeconds-1)
	if _, ok := s.Ringing(); !ok {
		t.Error("the phone stopped ringing early")
	}
	seconds(s, 2)
	if _, ok := s.Ringing(); ok {
		t.Fatal("the phone rings forever")
	}
	if s.nextRing < ringGapMin-1 || s.nextRing > ringGapMax {
		t.Errorf("next call in %v seconds, want between %v and %v", s.nextRing, ringGapMin, ringGapMax)
	}
	if _, active := s.Mission(); active {
		t.Error("a mission began without anyone picking up")
	}
}

func TestNoPhoneRingsWhenNoBoothIsNear(t *testing.T) {
	t.Parallel()

	s := New()
	emptyStreet(s)
	s.standing(-900, -900)
	s.nextRing = 0.05
	seconds(s, 0.3)
	if _, ok := s.Ringing(); ok {
		t.Error("a phone rang with nobody near enough to hear it")
	}
	if s.nextRing <= 0 || s.nextRing > ringRetry {
		t.Errorf("next try in %v seconds, want a short wait of up to %v", s.nextRing, ringRetry)
	}
}

func TestNothingRingsDuringAMission(t *testing.T) {
	t.Parallel()

	s := New()
	nearBooth(s, 3, 0, 200)
	s.mission, _ = s.buildMission(MissionWarehouse)
	s.nextRing = 0
	seconds(s, 2)
	if _, ok := s.Ringing(); ok {
		t.Error("a phone rang while the player was already on a job")
	}
}

func TestAnsweringAPhone(t *testing.T) {
	t.Parallel()

	s := New()
	nearBooth(s, 4, 0, boothSize/2.0+pedRadius+3)
	if _, ok := s.Interaction(); ok {
		t.Error("a silent phone offers to be answered")
	}
	s.ringBooth, s.ringLeft = 4, 10
	act, ok := s.Interaction()
	if !ok || act.Kind != InteractAnswer {
		t.Fatalf("interaction %+v beside a ringing booth, want to answer", act)
	}

	s.Step(Input{Use: true})
	m, active := s.Mission()
	if !active || m.Title == "" || len(m.Briefing) < 2 || m.Reward <= 0 || m.Left <= 0 {
		t.Fatalf("after answering the mission is %+v (active=%v), want a briefed job with a reward and a clock", m, active)
	}
	if _, ok := s.Ringing(); ok {
		t.Error("the phone is still ringing after it was answered")
	}
	if said := s.Said(); len(said) != len(m.Briefing) || said[0].Text != m.Briefing[1] || said[1].Text != m.Briefing[0] {
		t.Errorf("said %+v, want the briefing %v with the last line spoken first so it stacks below the first", said, m.Briefing)
	}
	if events := s.MissionEvents(); len(events) != 1 || events[0].Kind != MissionStarted || events[0].Title != m.Title {
		t.Errorf("events %+v, want the mission starting", events)
	}

	s.ringBooth = 4
	nearBooth(s, 4, 0, 60)
	if _, ok := s.Interaction(); ok {
		t.Error("a phone can be answered from across the street")
	}
}

func TestWalkingFromTheBoothIsAllowedAndPhonesCannotBeAnsweredInACar(t *testing.T) {
	t.Parallel()

	s := New()
	nearBooth(s, 4, 0, boothSize/2.0+pedRadius+3)
	s.ringBooth, s.ringLeft = 4, 10
	s.onFoot = false
	if _, ok := s.Interaction(); ok {
		t.Error("a driver can answer a phone from the seat")
	}
}

func TestEveryKindOfMissionGetsOffered(t *testing.T) {
	t.Parallel()

	kinds := map[MissionKind]bool{}
	for seed := range uint64(40) {
		s := New()
		s.missionRng = rand.New(rand.NewPCG(seed, seed))
		x, y := s.city.Booths[4].Centre() // Not emptyStreet: the parked cars are what a car job is about.
		s.standing(x, y+boothSize/2.0+pedRadius+3)
		s.ringBooth, s.ringLeft = 4, 10
		s.Step(Input{Use: true})
		if m, ok := s.Mission(); ok {
			kinds[m.Kind] = true
		}
	}
	for k := MissionWarehouse; k < missionKinds; k++ {
		if !kinds[k] {
			t.Errorf("mission kind %v was never offered", k)
		}
	}
}

func TestWarehouseJobPaysWhenEnoughLootIsSold(t *testing.T) {
	t.Parallel()

	s := New()
	emptyStreet(s)
	s.mission, _ = s.buildMission(MissionWarehouse)
	m := s.mission
	if m.Goal < 200 || m.Reward <= m.Goal {
		t.Fatalf("job wants %d for a reward of %d: the reward should beat the goods", m.Goal, m.Reward)
	}
	s.Step(Input{})
	if _, ok := s.Markers()[0], true; !ok {
		t.Fatal("no marker")
	}
	warehouse, _ := s.city.nearestWarehouseDoor(vec{s.walker.X, s.walker.Y})
	if got := s.Markers(); len(got) != 1 || got[0].Kind != MarkerGoal || got[0].X != warehouse.x || got[0].Y != warehouse.y {
		t.Fatalf("markers %+v, want the nearest warehouse door at %v", got, warehouse)
	}

	// Carrying enough: the fence is the goal.
	for s.CarriedValue() < m.Goal {
		s.loot = append(s.loot, LootArt)
	}
	s.Step(Input{})
	fence, _ := s.city.doorOutside(InteriorFence)
	if got := s.Markers(); len(got) != 1 || got[0].X != fence.x || got[0].Y != fence.y {
		t.Fatalf("markers %+v after looting enough, want the fence at %v", got, fence)
	}
	if s.mission.Objective != "SELL THE GOODS TO THE FENCE" {
		t.Errorf("objective %q", s.mission.Objective)
	}

	coins, earned := s.Coins(), s.Earned()
	value := s.CarriedValue()
	s.sellLoot(0, 0)
	s.Step(Input{})
	if _, active := s.Mission(); active {
		t.Fatal("the job is still on after the goods were sold")
	}
	if s.Coins() != coins+value+m.Reward || s.Earned() != earned+value+m.Reward {
		t.Errorf("wallet %d earned %d, want %d and %d: the loot and the reward", s.Coins(), s.Earned(), coins+value+m.Reward, earned+value+m.Reward)
	}
	events := s.MissionEvents()
	if len(events) != 1 || events[0].Kind != MissionPassed || events[0].Reward != m.Reward {
		t.Errorf("events %+v, want the mission passed", events)
	}
	paid := false
	for _, p := range s.Payouts() {
		paid = paid || (p.Kind == PayoutMission && p.Amount == m.Reward)
	}
	if !paid || s.MissionsPassed() != 1 {
		t.Errorf("paid=%v passed=%d, want a mission payout and one mission passed", paid, s.MissionsPassed())
	}
	if s.nextRing < ringGapMin-1 {
		t.Errorf("next call in %v seconds, want a wait of at least %v", s.nextRing, ringGapMin)
	}
}

func TestWarehouseJobCountsOnlyGoodsSoldDuringTheJob(t *testing.T) {
	t.Parallel()

	s := New()
	s.loot = []Loot{LootArt}
	s.sellLoot(0, 0) // Before the job: it must not count.
	s.mission, _ = s.buildMission(MissionWarehouse)
	if s.mission.Progress != 0 {
		t.Fatalf("a job began with %d already done", s.mission.Progress)
	}
	s.loot = []Loot{LootWhiskey}
	s.sellLoot(0, 0)
	if s.mission.Progress != LootWhiskey.Value() {
		t.Errorf("progress %d, want %d", s.mission.Progress, LootWhiskey.Value())
	}
}

func TestMissionsFailOnTimeDeathAndArrest(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name   string
		cause  func(s *Simulation)
		reason string
	}{
		{"timeout", func(s *Simulation) { s.mission.Left = stepSeconds / 2 }, "OUT OF TIME"},
		{"death", func(s *Simulation) { s.wasted = true }, "YOU DIED"},
		{"arrest", func(s *Simulation) { s.busted = true }, "YOU WERE ARRESTED"},
	} {
		s := New()
		emptyStreet(s)
		s.mission, _ = s.buildMission(MissionWarehouse)
		coins := s.Coins()
		tt.cause(s)
		s.Step(Input{})
		if _, active := s.Mission(); active {
			t.Errorf("%s: the mission is still on", tt.name)
		}
		events := s.MissionEvents()
		if len(events) != 1 || events[0].Kind != MissionFailed || events[0].Reason != tt.reason {
			t.Errorf("%s: events %+v, want a failure: %s", tt.name, events, tt.reason)
		}
		if s.Coins() != coins || s.MissionsPassed() != 0 {
			t.Errorf("%s: a failed mission paid out", tt.name)
		}
		if s.nextRing <= 0 {
			t.Errorf("%s: no wait before the next call", tt.name)
		}
	}
}

func TestTargetJobMarksOnePersonAndPassesWhenTheyGoDown(t *testing.T) {
	t.Parallel()

	s := New()
	s.standing(384, 544)
	s.mission, _ = s.buildMission(MissionTarget)
	if s.mission == nil {
		t.Fatal("no target could be found among the crowd")
	}
	targets := 0
	var target Pedestrian
	for _, p := range s.peds {
		if p.Target {
			targets++
			target = p
		}
	}
	if targets != 1 || target.Sunbathing || target.State != PedWalking {
		t.Fatalf("%d targets, %+v; want exactly one walking person", targets, target)
	}
	if d := math.Hypot(target.X-s.walker.X, target.Y-s.walker.Y); d < 340 || d > 910 {
		t.Errorf("the target is %.0f pixels away, want a walk of 350 to 900", d)
	}
	s.Step(Input{})
	markers := s.Markers()
	if len(markers) != 1 || markers[0].Kind != MarkerTarget {
		t.Fatalf("markers %+v, want one on the target", markers)
	}
	for i := range s.peds {
		if s.peds[i].Target && (math.Abs(markers[0].X-s.peds[i].X) > 1 || math.Abs(markers[0].Y-s.peds[i].Y) > 1) {
			t.Error("the marker is not on the target")
		}
	}

	for i := range s.peds {
		if s.peds[i].Target {
			s.peds[i].State, s.peds[i].timer = PedDown, pedDownSeconds
		}
	}
	s.Step(Input{})
	if _, active := s.Mission(); active {
		t.Fatal("the job is still on after the target went down")
	}
	events := s.MissionEvents()
	if len(events) != 1 || events[0].Kind != MissionPassed {
		t.Errorf("events %+v, want the mission passed", events)
	}
	for _, p := range s.peds {
		if p.Target {
			t.Error("a pedestrian is still marked after the job ended")
		}
	}
}

func TestTargetJobFailsIfTheTimeRunsOut(t *testing.T) {
	t.Parallel()

	s := New()
	s.standing(384, 544)
	s.mission, _ = s.buildMission(MissionTarget)
	s.mission.Left = stepSeconds / 2
	s.Step(Input{})
	for _, p := range s.peds {
		if p.Target {
			t.Fatal("a failed job left someone marked")
		}
	}
	if events := s.MissionEvents(); len(events) != 1 || events[0].Reason != "OUT OF TIME" {
		t.Errorf("events %+v", events)
	}
}

func TestCarJobFlagsAParkedCarAndAFarDropoff(t *testing.T) {
	t.Parallel()

	s := New()
	s.standing(384, 544)
	s.mission, _ = s.buildMission(MissionCar)
	if s.mission == nil {
		t.Fatal("no car could be found to steal")
	}
	car, ok := s.missionCar()
	if !ok || car.Wreck || car.Empty {
		t.Fatalf("mission car %+v found=%v, want an ordinary parked car", car, ok)
	}
	flagged := 0
	for _, v := range s.parked {
		if v.Mission {
			flagged++
		}
	}
	if flagged != 1 {
		t.Fatalf("%d cars flagged, want 1", flagged)
	}
	drop := s.mission.dropoff
	if !s.city.fits(float64(drop.X), float64(drop.Y)) {
		t.Errorf("the drop-off at %v is somewhere a car cannot go", drop)
	}
	if d := math.Hypot(car.X-float64(drop.X), car.Y-float64(drop.Y)); d < 690 {
		t.Errorf("the drop-off is only %.0f pixels from the car", d)
	}
	if markers := s.Markers(); len(markers) != 1 || markers[0].Kind != MarkerTarget || markers[0].X != car.X || markers[0].Y != car.Y {
		t.Errorf("markers %+v, want the car", markers)
	}
	s.Step(Input{})
	if s.mission.Objective != "STEAL THE MARKED CAR" {
		t.Errorf("objective %q", s.mission.Objective)
	}
}

func TestCarJobPassesWhenTheStolenCarIsDelivered(t *testing.T) {
	t.Parallel()

	s := New()
	s.standing(384, 544)
	s.mission, _ = s.buildMission(MissionCar)
	car, _ := s.missionCar()
	drop := s.mission.dropoff

	// Get into the marked car.
	s.standing(car.X, car.Y+vehicleWidth)
	s.Step(Input{Use: true})
	if s.OnFoot() || !s.driveMission {
		t.Fatalf("onFoot=%v driveMission=%v after getting into the marked car", s.OnFoot(), s.driveMission)
	}
	if _, ok := s.missionCar(); ok {
		t.Error("the car is still standing in its bay while the player drives it")
	}
	markers := s.Markers()
	if len(markers) != 1 || markers[0].Kind != MarkerGoal || markers[0].X != float64(drop.X) {
		t.Fatalf("markers %+v, want the drop-off", markers)
	}
	s.Step(Input{})
	if s.mission.Objective != "TAKE THE CAR TO THE CHOP SHOP" {
		t.Errorf("objective %q", s.mission.Objective)
	}

	// Hurrying through the drop-off does not count: the car has to be almost stopped.
	s.car = Car{X: float64(drop.X), Y: float64(drop.Y), Speed: dropMaxSpeed + 30}
	s.Step(Input{Throttle: 1})
	if _, active := s.Mission(); !active {
		t.Fatal("the job ended with the car driving through at speed")
	}
	s.car = Car{X: float64(drop.X), Y: float64(drop.Y), Speed: 0}
	coins := s.Coins()
	s.Step(Input{})
	if _, active := s.Mission(); active {
		t.Fatal("the job is still on with the car at the drop-off")
	}
	if s.Coins() != coins+400 || s.driveMission {
		t.Errorf("wallet %d (was %d), driveMission=%v; want the reward and the flag cleared", s.Coins(), coins, s.driveMission)
	}
}

func TestLeavingTheStolenCarKeepsItMarked(t *testing.T) {
	t.Parallel()

	s := New()
	s.standing(384, 544)
	s.mission, _ = s.buildMission(MissionCar)
	car, _ := s.missionCar()
	s.standing(car.X, car.Y+vehicleWidth)
	s.Step(Input{Use: true})
	if s.OnFoot() {
		t.Fatal("setup: did not get in")
	}
	s.car.Speed = 0
	s.Step(Input{Use: true}) // Get out again.
	if !s.OnFoot() {
		t.Fatal("setup: did not get out")
	}
	left, ok := s.missionCar()
	if !ok || !left.Empty {
		t.Fatalf("after getting out the marked car is %+v found=%v, want it parked and marked", left, ok)
	}
	if markers := s.Markers(); len(markers) != 1 || markers[0].Kind != MarkerTarget {
		t.Errorf("markers %+v, want the car again", markers)
	}
}

func TestCarJobFailsIfTheCarIsDestroyedOrSunk(t *testing.T) {
	t.Parallel()

	s := New()
	s.standing(384, 544)
	s.mission, _ = s.buildMission(MissionCar)
	for i := range s.parked {
		if s.parked[i].Mission {
			s.parked[i].Wreck = true
		}
	}
	s.Step(Input{})
	if events := s.MissionEvents(); len(events) != 1 || events[0].Reason != "THE CAR IS GONE" {
		t.Errorf("events %+v, want the car gone", events)
	}

	s = New()
	s.standing(384, 544)
	s.mission, _ = s.buildMission(MissionCar)
	car, _ := s.missionCar()
	s.standing(car.X, car.Y+vehicleWidth)
	s.Step(Input{Use: true})
	s.carSink = 1
	s.stepMissions() // The sea would reset the sink by the next Step: judge the mission at once.
	if events := s.MissionEvents(); len(events) != 1 || events[0].Reason != "THE CAR SANK" {
		t.Errorf("events %+v, want the car sunk", events)
	}
}

func TestOtherCarsAreNotMissionCars(t *testing.T) {
	t.Parallel()

	s := New()
	s.standing(384, 544)
	s.mission, _ = s.buildMission(MissionCar)
	// Any other parked car: taking it must not count as the job.
	for i, v := range s.parked {
		if !v.Mission && !v.Empty {
			s.standing(v.X, v.Y+vehicleWidth)
			s.Step(Input{Use: true})
			if !s.OnFoot() && s.driveMission {
				t.Errorf("car %d counted as the mission car", i)
			}
			return
		}
	}
	t.Skip("no other parked car")
}

func TestResettingTheCityEndsTheJobAndTheCall(t *testing.T) {
	t.Parallel()

	s := New()
	s.standing(384, 544)
	s.mission, _ = s.buildMission(MissionTarget)
	s.ringBooth = 2
	s.driveMission = true
	s.Reset()
	if _, active := s.Mission(); active {
		t.Error("a reset kept the mission")
	}
	if _, ok := s.Ringing(); ok || s.driveMission {
		t.Error("a reset left a phone ringing or a car flagged")
	}
	if s.nextRing < firstRingMin || s.nextRing > firstRingMax {
		t.Errorf("first call in %v seconds, want between %v and %v", s.nextRing, firstRingMin, firstRingMax)
	}
	for _, p := range s.peds {
		if p.Target {
			t.Error("a pedestrian is still marked after a reset")
		}
	}
}

func TestTheFirstCallComesOnItsOwnWhenSomeoneIsNearABooth(t *testing.T) {
	t.Parallel()

	s := New()
	nearBooth(s, 3, 0, 200)
	for range int((firstRingMax + 5) * TicksPerSecond) {
		s.Step(Input{})
		if _, ok := s.Ringing(); ok {
			return
		}
	}
	t.Errorf("no phone rang within %v seconds of the start", firstRingMax+5)
}

func TestARingingPhoneIsAMarkerUntilItIsAnswered(t *testing.T) {
	t.Parallel()

	s := New()
	if got := s.Markers(); len(got) != 0 {
		t.Fatalf("markers %+v with nothing happening", got)
	}
	s.ringBooth, s.ringLeft = 6, 5
	x, y := s.city.Booths[6].Centre()
	if got := s.Markers(); len(got) != 1 || got[0].Kind != MarkerPhone || got[0].X != x || got[0].Y != y {
		t.Errorf("markers %+v, want the ringing booth at (%v, %v)", got, x, y)
	}
	s.ringBooth = -1
	if got := s.Markers(); len(got) != 0 {
		t.Errorf("markers %+v after the ringing stopped", got)
	}
}

// TestWarehouseJobPlaysThroughWithTheRealMechanics answers the phone, takes loot from a pallet, sells it to the fence and
// is paid, using only the keys a player has.
func TestWarehouseJobPlaysThroughWithTheRealMechanics(t *testing.T) {
	t.Parallel()

	s := New()
	nearBooth(s, 4, 0, boothSize/2.0+pedRadius+3)
	s.ringBooth, s.ringLeft = 4, 10
	s.missionRng = rand.New(rand.NewPCG(1, 1))
	// Answer until the phone offers the warehouse job, as it will for some caller.
	for seed := uint64(0); ; seed++ {
		if seed > 50 {
			t.Fatal("the phone never offered a warehouse job")
		}
		s.missionRng = rand.New(rand.NewPCG(seed, seed))
		s.ringBooth, s.ringLeft, s.mission = 4, 10, nil
		s.Step(Input{Use: true})
		if m, ok := s.Mission(); ok && m.Kind == MissionWarehouse {
			break
		}
	}
	s.mission.Goal = 40 // Keep the job short: one pallet will do.

	index, piece := besideLoot(t, s, 0)
	value := s.city.Interiors[index].Furniture[piece].Loot.Value()
	if value < s.mission.Goal {
		t.Skipf("this pallet is worth %d, less than the %d wanted", value, s.mission.Goal)
	}
	s.Step(Input{Use: true})
	if len(s.Carrying()) != 1 {
		t.Fatalf("carrying %v after taking loot", s.Carrying())
	}
	seconds(s, 0.1)
	if got := s.Markers(); len(got) != 1 {
		t.Fatalf("markers %+v while carrying enough", got)
	}
	if m, _ := s.Mission(); m.Objective != "SELL THE GOODS TO THE FENCE" {
		t.Errorf("objective %q once the goods are in the bag", m.Objective)
	}

	atFence(t, s, s.Carrying()...)
	coins := s.Coins()
	s.Step(Input{Use: true})
	s.Step(Input{})
	if _, active := s.Mission(); active {
		t.Fatal("the job did not end after the goods were sold to the fence")
	}
	if s.Coins() < coins+value+100 {
		t.Errorf("wallet %d (was %d), want the loot's %d and the job's reward on top", s.Coins(), coins, value)
	}
	if s.MissionsPassed() != 1 {
		t.Errorf("%d missions passed", s.MissionsPassed())
	}
}
