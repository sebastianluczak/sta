package drive

import (
	"image"
	"math"
	"testing"
)

func warehouses(s *Simulation) []int {
	var found []int
	for i, in := range s.city.Interiors {
		if in.Kind == InteriorWarehouse {
			found = append(found, i)
		}
	}
	return found
}

func guardsIn(crowd []Occupant) []Occupant {
	var guards []Occupant
	for _, o := range crowd {
		if o.Role == RoleGuard {
			guards = append(guards, o)
		}
	}
	return guards
}

// enterWarehouse puts the player just inside a warehouse's front door and returns its index.
func enterWarehouse(t *testing.T, s *Simulation, n int) (int, Interior) {
	t.Helper()
	index := warehouses(s)[n]
	in := s.city.Interiors[index]
	door := in.frontDoorInside()
	stepInside(s, float64(door.X), float64(door.Y))
	return index, in
}

func TestWarehousesAreLaidOutForLootingAndPatrolling(t *testing.T) {
	t.Parallel()

	s := New()
	kinds := map[Loot]int{}
	for _, index := range warehouses(s) {
		in := s.city.Interiors[index]
		if in.Style != FloorConcrete || len(in.Patrol) < 4 {
			t.Errorf("warehouse %d: floor %v with %d patrol points", index, in.Style, len(in.Patrol))
		}
		pallets := 0
		for _, f := range in.Furniture {
			if f.Kind == FurnitureLootCrate {
				pallets++
				if !f.Loot.valid() || f.Loot.Value() <= 0 {
					t.Errorf("warehouse %d: a pallet holds %v", index, f.Loot)
				}
				kinds[f.Loot]++
			} else if f.Loot != 0 {
				t.Errorf("warehouse %d: %v holds loot", index, f.Kind)
			}
		}
		if pallets < minPallets {
			t.Errorf("warehouse %d has only %d pallets worth taking", index, pallets)
		}
		front := in.frontDoorInside()
		guards := guardsIn(in.Occupants)
		night := 0
		for _, g := range guards {
			if g.Uniform != UniformGuard || g.health <= 0 || g.Mood != MoodCalm {
				t.Errorf("warehouse %d: guard %+v is not a healthy guard on patrol", index, g)
			}
			if math.Hypot(g.X-float64(front.X), g.Y-float64(front.Y)) < guardClearOfDoor-1 {
				t.Errorf("warehouse %d: a guard starts at the front door", index)
			}
			if g.night {
				night++
			}
		}
		if len(guards) != dayGuards || night != nightGuards {
			t.Errorf("warehouse %d has %d guards, %d of them on at night; want %d and %d", index, len(guards), night, dayGuards, nightGuards)
		}
		for _, o := range in.Occupants {
			if o.Role != RoleGuard {
				t.Errorf("warehouse %d has a %v", index, o.Role)
			}
		}
	}
	for l := LootElectronics; l < lootKinds; l++ {
		if kinds[l] == 0 {
			t.Errorf("no warehouse has %s on a pallet", l.Name())
		}
	}
	if kinds[LootElectronics] <= kinds[LootArt] {
		t.Errorf("electronics (%d) should be commoner than artwork (%d)", kinds[LootElectronics], kinds[LootArt])
	}
}

func TestLootRollsFollowTheWeights(t *testing.T) {
	t.Parallel()

	for roll, want := range map[float64]Loot{0: LootElectronics, 0.39: LootElectronics, 0.4: LootWhiskey, 0.69: LootWhiskey, 0.7: LootWatches, 0.89: LootWatches, 0.9: LootArt, 0.999: LootArt} {
		if got := lootFor(roll); got != want {
			t.Errorf("lootFor(%v) = %v, want %v", roll, got.Name(), want.Name())
		}
	}
	total := 0
	for l := LootElectronics; l < lootKinds; l++ {
		total += lootSpecs[l].weight
	}
	if total != 100 {
		t.Errorf("loot weights add up to %d, want 100", total)
	}
	if LootArt.Value() <= LootWatches.Value() || LootWatches.Value() <= LootElectronics.Value() || LootElectronics.Value() <= LootWhiskey.Value() {
		t.Error("rarer loot should be worth more")
	}
}

func TestFourGuardsByDayAndTwoAtNight(t *testing.T) {
	t.Parallel()

	for _, day := range []bool{true, false} {
		s := New()
		s.SetDaytime(day)
		index, _ := enterWarehouse(t, s, 0)
		want := dayGuards
		if !day {
			want = nightGuards
		}
		guards := guardsIn(s.Occupants(index))
		if len(guards) != want {
			t.Fatalf("daytime=%v: %d guards, want %d", day, len(guards), want)
		}
		for _, g := range guards {
			if !day && !g.night {
				t.Errorf("a day-shift guard is still on at night: %+v", g)
			}
		}
	}
}

func TestGuardsWalkTheirRoundsOnTheFloor(t *testing.T) {
	t.Parallel()

	s := New()
	index, in := enterWarehouse(t, s, 3)
	s.wasted = true // Nobody can be seen: the guards just patrol.
	start := map[int]image.Point{}
	for i, g := range s.Occupants(index) {
		start[i] = image.Pt(int(g.X), int(g.Y))
	}
	stops := map[int]map[image.Point]bool{}
	for range 120 * TicksPerSecond {
		s.Step(Input{})
		for i, g := range s.Occupants(index) {
			if g.Mood != MoodCalm {
				t.Fatalf("guard %d turned %v with nobody to see", i, g.Mood)
			}
			if in.blocks(g.X, g.Y, pedRadius-0.5) {
				t.Fatalf("guard %d at (%.1f, %.1f) walked through a rack", i, g.X, g.Y)
			}
			if g.pause > 0.5 && len(g.path) == 0 {
				if stops[i] == nil {
					stops[i] = map[image.Point]bool{}
				}
				stops[i][image.Pt(int(g.X), int(g.Y))] = true
			}
		}
	}
	moved := 0
	for i, g := range s.Occupants(index) {
		if image.Pt(int(g.X), int(g.Y)) != start[i] {
			moved++
		}
		if len(stops[i]) < 2 {
			t.Errorf("guard %d stopped at %d places in two minutes, want rounds", i, len(stops[i]))
		}
	}
	if moved == 0 {
		t.Fatal("no guard moved")
	}
}

// guardAndPlayer sets up one guard and the player in the open floor of a warehouse, a given distance apart in clear
// view, with the guard facing the given way relative to the player. Everybody else is sent home.
func guardAndPlayer(t *testing.T, s *Simulation, distance, away float64) (int, Interior) {
	t.Helper()
	index, in := enterWarehouse(t, s, 1)
	grid := in.grid
	for _, a := range in.Patrol {
		for turn := range 16 {
			sin, cos := math.Sincos(float64(turn) * math.Pi / 8)
			b := image.Pt(a.X+int(math.Round(cos*distance)), a.Y+int(math.Round(sin*distance)))
			if !b.In(in.Floor) || !grid.isFree(grid.cell(b)) || !grid.isFree(grid.cell(a)) || !in.sees(float64(a.X), float64(a.Y), float64(b.X), float64(b.Y)) {
				continue
			}
			s.standing(float64(b.X), float64(b.Y))
			guard := guardsIn(s.Occupants(index))[0]
			guard.X, guard.Y = float64(a.X), float64(a.Y)
			guard.Heading = math.Atan2(float64(b.Y-a.Y), float64(b.X-a.X)) + away
			guard.pause, guard.path, guard.Mood = 100, nil, MoodCalm
			s.crowds[index] = []Occupant{guard}
			return index, in
		}
	}
	t.Fatalf("no clear line %v long in the warehouse", distance)
	return 0, in
}

func TestGuardsSeeWhatIsInFrontAndMissWhatIsBehind(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name     string
		distance float64
		away     float64
		alert    bool
	}{
		{"in front, in the open", 90, 0, true},
		{"in front but at the edge of the cone", 90, guardCone - 0.15, true},
		{"just outside the cone", 90, guardCone + 0.25, false},
		{"behind them, far off", 90, math.Pi, false},
		{"behind them but right on their shoulder", 16, math.Pi, true},
	}
	for _, tt := range cases {
		s := New()
		index, _ := guardAndPlayer(t, s, tt.distance, tt.away)
		seconds(s, guardSuspicion+0.7)
		got := s.Occupants(index)[0].Mood == MoodAlert
		if got != tt.alert {
			t.Errorf("%s: guard alert = %v, want %v", tt.name, got, tt.alert)
		}
	}
}

func TestRacksHideThePlayerFromGuards(t *testing.T) {
	t.Parallel()

	s := New()
	index, in := enterWarehouse(t, s, 2)
	grid := in.grid
	for _, a := range in.Patrol {
		for _, b := range in.Patrol {
			if d := math.Hypot(float64(a.X-b.X), float64(a.Y-b.Y)); d < 40 || d > 120 || in.sees(float64(a.X), float64(a.Y), float64(b.X), float64(b.Y)) || !grid.isFree(grid.cell(a)) {
				continue
			}
			s.standing(float64(b.X), float64(b.Y))
			guard := guardsIn(s.Occupants(index))[0]
			guard.X, guard.Y, guard.Mood, guard.pause, guard.path = float64(a.X), float64(a.Y), MoodCalm, 100, nil
			guard.Heading = math.Atan2(float64(b.Y-a.Y), float64(b.X-a.X))
			s.crowds[index] = []Occupant{guard}
			seconds(s, 1)
			if s.Occupants(index)[0].Mood != MoodCalm {
				t.Fatal("a guard saw the player through a rack")
			}
			return
		}
	}
	t.Skip("this warehouse has no pair of points hidden from one another")
}

func TestGuardsHuntShootAndRadioTheOthers(t *testing.T) {
	t.Parallel()

	s := New()
	index, _ := enterWarehouse(t, s, 4)
	guards := guardsIn(s.Occupants(index))
	// One guard has the player in plain view; the rest are elsewhere on their rounds.
	player := image.Pt(int(s.walker.X), int(s.walker.Y))
	closest := 0
	for i, g := range guards {
		if math.Hypot(g.X-s.walker.X, g.Y-s.walker.Y) < math.Hypot(guards[closest].X-s.walker.X, guards[closest].Y-s.walker.Y) {
			closest = i
		}
	}
	crowd := s.crowds[index]
	for i := range crowd {
		if crowd[i].Role == RoleGuard && crowd[i].X == guards[closest].X {
			crowd[i].Heading = math.Atan2(s.walker.Y-crowd[i].Y, s.walker.X-crowd[i].X)
			crowd[i].X, crowd[i].Y = float64(player.X)+30, float64(player.Y)
			crowd[i].Heading = math.Pi
		}
	}
	s.heat, s.hp = 0, MaxHP
	seconds(s, guardSuspicion+0.7)
	assertSaid(t, s, "HEY! STOP RIGHT THERE!", true)
	if s.heat < crimeHeat[CrimeTrespass] {
		t.Errorf("heat %v after being caught by a guard, want at least %v", s.heat, crimeHeat[CrimeTrespass])
	}
	alerted := 0
	for _, g := range guardsIn(s.Occupants(index)) {
		if g.Mood == MoodAlert {
			alerted++
		}
	}
	if alerted != len(guards) {
		t.Errorf("%d of %d guards are hunting after one saw the player and radioed", alerted, len(guards))
	}

	s.heat = 0
	sawBullet := false
	for range 6 * TicksPerSecond {
		s.Step(Input{})
		for _, b := range s.Bullets() {
			sawBullet = sawBullet || b.Cop
		}
	}
	if !sawBullet {
		t.Error("the guards never fired")
	}
	if s.hp >= MaxHP {
		t.Error("the player stood in the open in front of an alerted guard for six seconds and was not hit")
	}
	if s.heat > crimeHeat[CrimeTrespass] {
		t.Errorf("heat %v: the trespass alarm should be raised once per visit", s.heat)
	}
}

func TestGuardsLoseInterestWhenTheyLoseThePlayer(t *testing.T) {
	t.Parallel()

	s := New()
	index, in := enterWarehouse(t, s, 5)
	grid := in.grid
	for _, a := range in.Patrol {
		for _, b := range in.Patrol {
			if d := math.Hypot(float64(a.X-b.X), float64(a.Y-b.Y)); d < 50 || d > 130 || in.sees(float64(a.X), float64(a.Y), float64(b.X), float64(b.Y)) || !grid.isFree(grid.cell(a)) {
				continue
			}
			s.standing(float64(b.X), float64(b.Y))
			guard := guardsIn(s.Occupants(index))[0]
			guard.X, guard.Y = float64(a.X), float64(a.Y)
			guard.Mood, guard.lastSeen, guard.lost = MoodAlert, image.Pt(a.X, a.Y), 0
			s.crowds[index] = []Occupant{guard}
			s.said = nil
			seconds(s, guardLoseSeconds+1)
			if got := s.Occupants(index)[0].Mood; got != MoodCalm {
				t.Fatalf("the guard is still %v after %v seconds without seeing the player", got, guardLoseSeconds+1)
			}
			return
		}
	}
	t.Skip("no hidden pair of points")
}

func TestShootingGuardsDownsThemForGood(t *testing.T) {
	t.Parallel()

	s := New()
	index, _ := enterWarehouse(t, s, 6)
	guard := &s.crowds[index][0]
	s.heat = 0
	// A pistol round does 34: two kill a guard of 60.
	b := Bullet{X: guard.X, Y: guard.Y, damage: 34}
	if !s.guardRoundHits(&b) || guard.health != guardHealth-34 || guard.Mood != MoodAlert {
		t.Fatalf("first hit: health %v mood %v, want a wounded guard hunting the player", guard.health, guard.Mood)
	}
	if hits := s.BulletHits(); len(hits) != 1 || hits[0].Surface != SurfacePerson {
		t.Errorf("hits %+v, want one on a person", hits)
	}
	heat := s.heat
	b2 := Bullet{X: guard.X, Y: guard.Y, damage: 34}
	s.guardRoundHits(&b2)
	if guard.Mood != MoodDown {
		t.Fatalf("a guard with %v health is %v, want down", guard.health, guard.Mood)
	}
	if s.heat < heat+crimeHeat[CrimeGuardDown] {
		t.Errorf("heat %v after killing a guard, want %v more", s.heat, crimeHeat[CrimeGuardDown])
	}
	if len(s.Spills()) == 0 {
		t.Error("a downed guard spilled no drink")
	}

	x, y := guard.X, guard.Y
	seconds(s, 10)
	if g := s.crowds[index][0]; g.X != x || g.Y != y || g.Mood != MoodDown {
		t.Errorf("a downed guard moved or got up: %+v", g)
	}
	if s.guardSees(s.city.Interiors[index], &s.crowds[index][0]) {
		t.Log("a downed guard still counts as seeing; stepGuard must ignore them")
	}
	if s.occupantBlocks(x, y) {
		t.Error("a body blocks the way")
	}
	before := len(s.Bullets())
	seconds(s, 2)
	if len(s.Bullets()) > before {
		t.Error("a downed guard is still shooting")
	}
}

func TestPlayerRoundsReachGuardsThroughTheNormalBulletPath(t *testing.T) {
	t.Parallel()

	s := New()
	index, _ := guardAndPlayer(t, s, 50, 0)
	arm(s)
	s.hp = 1000
	s.walker.Heading = math.Atan2(s.crowds[index][0].Y-s.walker.Y, s.crowds[index][0].X-s.walker.X)
	for range 8 {
		s.Step(Input{Fire: true})
		for range 25 {
			s.Step(Input{})
		}
		if s.crowds[index][0].Mood == MoodDown {
			return
		}
	}
	t.Errorf("eight pistol shots at a guard fifty pixels away left them %v with %v health", s.crowds[index][0].Mood, s.crowds[index][0].health)
}

// besideLoot stands the player next to the nth pallet of a warehouse with nobody around.
func besideLoot(t *testing.T, s *Simulation, n int) (index, piece int) {
	t.Helper()
	index, in := enterWarehouse(t, s, 0)
	s.wasted = false
	s.said = nil
	count := 0
	for i, f := range in.Furniture {
		if f.Kind != FurnitureLootCrate {
			continue
		}
		if count++; count-1 != n {
			continue
		}
		for _, p := range [...]image.Point{{f.Rect.Min.X - 5, (f.Rect.Min.Y + f.Rect.Max.Y) / 2}, {f.Rect.Max.X + 5, (f.Rect.Min.Y + f.Rect.Max.Y) / 2}, {(f.Rect.Min.X + f.Rect.Max.X) / 2, f.Rect.Min.Y - 5}, {(f.Rect.Min.X + f.Rect.Max.X) / 2, f.Rect.Max.Y + 5}} {
			if !in.blocks(float64(p.X), float64(p.Y), pedRadius) && p.In(in.Floor) {
				s.standing(float64(p.X)+0.5, float64(p.Y)+0.5)
				s.crowds[index] = nil
				return index, i
			}
		}
	}
	t.Fatalf("no reachable side of pallet %d", n)
	return 0, 0
}

func TestTakingLootFromAPallet(t *testing.T) {
	t.Parallel()

	s := New()
	index, piece := besideLoot(t, s, 0)
	want := s.city.Interiors[index].Furniture[piece].Loot
	act, ok := s.Interaction()
	if !ok || act.Kind != InteractLoot || act.Loot != want || act.Price != want.Value() || act.Where != piece {
		t.Fatalf("interaction %+v beside a %v pallet", act, want.Name())
	}

	s.Step(Input{Use: true})
	if got := s.Carrying(); len(got) != 1 || got[0] != want || s.CarriedValue() != want.Value() {
		t.Fatalf("carrying %v worth %d, want just the %v", got, s.CarriedValue(), want.Name())
	}
	if !s.Looted(index, piece) {
		t.Error("the pallet is not marked as emptied")
	}
	if len(s.Said()) == 0 || s.Said()[0].Bad {
		t.Errorf("said %+v, want a note of what was taken", s.Said())
	}
	if act, ok := s.Interaction(); ok && act.Kind == InteractLoot && act.Where == piece {
		t.Error("an emptied pallet can be looted again")
	}
	s.Step(Input{Use: true})
	if len(s.Carrying()) != 1 {
		t.Errorf("a second press took %d things", len(s.Carrying()))
	}
}

func TestTheBagHoldsFourThings(t *testing.T) {
	t.Parallel()

	s := New()
	index, in := enterWarehouse(t, s, 0)
	s.wasted = false
	s.crowds[index] = nil
	var pallets []int
	for i, f := range in.Furniture {
		if f.Kind == FurnitureLootCrate {
			pallets = append(pallets, i)
		}
	}
	if len(pallets) <= LootCapacity {
		t.Skip("this warehouse has too few pallets to overfill a bag")
	}
	for n, piece := range pallets {
		f := in.Furniture[piece]
		s.standing(float64(f.Rect.Min.X-5)+0.5, float64(f.Rect.Min.Y+f.Rect.Max.Y)/2)
		if in.blocks(s.walker.X, s.walker.Y, pedRadius) {
			continue
		}
		s.said = nil
		s.Step(Input{Use: true})
		if n >= LootCapacity {
			assertSaid(t, s, "YOU CANNOT CARRY ANY MORE", true)
		}
	}
	if len(s.Carrying()) > LootCapacity {
		t.Errorf("carrying %d things, want at most %d", len(s.Carrying()), LootCapacity)
	}
}

// atFence stands the player across the counter from the fence, carrying the given loot.
func atFence(t *testing.T, s *Simulation, loot ...Loot) (int, Occupant) {
	t.Helper()
	index, in := interiorOfKind(t, s, InteriorFence)
	keeper := keeperOf(t, in)
	var counter image.Rectangle
	for _, f := range in.Furniture {
		if f.Kind == FurnitureCounter {
			counter = f.Rect
		}
	}
	stepInside(s, keeper.X, float64(counter.Min.Y+counter.Max.Y)-keeper.Y)
	s.loot = append([]Loot{}, loot...)
	return index, keeper
}

func TestSellingLootToTheFence(t *testing.T) {
	t.Parallel()

	s := New()
	atFence(t, s, LootWatches, LootArt, LootWhiskey)
	total := LootWatches.Value() + LootArt.Value() + LootWhiskey.Value()
	act, ok := s.Interaction()
	if !ok || act.Kind != InteractSell || act.Price != total {
		t.Fatalf("interaction %+v, want to sell everything for %d", act, total)
	}
	coins := s.Coins()
	s.Step(Input{Use: true})
	if s.Coins() != coins+total || len(s.Carrying()) != 0 || s.CarriedValue() != 0 {
		t.Errorf("wallet %d (was %d), carrying %v: want %d more coins and an empty bag", s.Coins(), coins, s.Carrying(), total)
	}
	if p := s.Payouts(); len(p) != 1 || p[0].Kind != PayoutLoot || p[0].Amount != total || p[0].Multiplier != 1 {
		t.Errorf("payouts %+v, want one loot payment of %d with no combo", p, total)
	}
	if len(s.Said()) == 0 || !contains(fenceDeal, s.Said()[0].Text) {
		t.Errorf("said %+v, want the fence to close the deal", s.Said())
	}
	if combo, _ := s.Combo(); combo != 1 {
		t.Error("selling loot started a combo")
	}
}

func TestTheFenceDoesNotCareWhoIsWantedOrArmed(t *testing.T) {
	t.Parallel()

	s := New()
	index, _ := atFence(t, s, LootArt)
	arm(s)
	s.heat = starHeat[3]
	seconds(s, 2)
	if keeperIn(s, index).Mood != MoodCalm {
		t.Fatal("the fence is frightened by a gun in their shop")
	}
	if act, ok := s.Interaction(); !ok || act.Kind != InteractSell {
		t.Fatalf("interaction %+v, want to sell even while wanted and armed", act)
	}
	s.Step(Input{Fire: true})
	seconds(s, 1)
	if keeperIn(s, index).Mood == MoodCalm {
		t.Error("the fence did not react to a gunshot")
	}
}

func TestTheFenceTalksToThoseWithNothingToSell(t *testing.T) {
	t.Parallel()

	s := New()
	index, keeper := atFence(t, s)
	act, ok := s.Interaction()
	if !ok || act.Kind != InteractTalk || s.Occupants(index)[act.Who].Role != RoleKeeper {
		t.Fatalf("interaction %+v with an empty bag, want to talk to the fence", act)
	}
	s.Step(Input{Use: true})
	if len(s.Said()) != 1 || !contains(fenceChatter, s.Said()[0].Text) {
		t.Errorf("said %+v, want the fence's own chatter", s.Said())
	}
	if _, ok := s.ShopNearby(); ok {
		t.Error("the fence runs a shop with a menu")
	}
	_ = keeper
}

func TestOnlyOneBuildingIsTheFence(t *testing.T) {
	t.Parallel()

	s := New()
	fences := 0
	for _, in := range s.city.Interiors {
		if in.Kind == InteriorFence {
			fences++
			if keeperOf(t, in).Uniform != UniformFence {
				t.Error("the fence's keeper is not dressed as the fence")
			}
		}
	}
	if fences != 1 {
		t.Errorf("%d fences", fences)
	}
	block := s.city.Blocks[fenceRow*columns+fenceCol]
	if block.Kind != BlockDowntown || block.interiorIndex(0) < 0 || s.city.Interiors[block.interiorIndex(0)].Kind != InteriorFence {
		t.Error("the fence is not in the building the city says it is")
	}
}

func TestWarehousesRestockOnlyAfterALongTime(t *testing.T) {
	t.Parallel()

	s := New()
	index, piece := besideLoot(t, s, 0)
	s.Step(Input{Use: true})
	in := s.city.Interiors[index]
	if !s.Looted(index, piece) {
		t.Fatal("setup: nothing was taken")
	}
	// Deal with a guard for good.
	s.crowds[index] = append(s.crowds[index], in.Occupants[0])
	s.crowds[index][len(s.crowds[index])-1].Mood = MoodDown

	outside := image.Pt(in.frontDoorInside().X, in.Building.Min.Y-25)
	s.standing(float64(outside.X), float64(outside.Y))
	seconds(s, warehouseRestock/2)
	s.standing(float64(in.frontDoorInside().X), float64(in.frontDoorInside().Y))
	s.Step(Input{})
	if !s.Looted(index, piece) {
		t.Error("the pallet came back after half the restock time")
	}
	if got := s.crowds[index]; len(got) == 0 || got[len(got)-1].Mood != MoodDown {
		t.Error("the dead guard got up after half the restock time")
	}

	s.standing(float64(outside.X), float64(outside.Y))
	seconds(s, warehouseRestock+5)
	s.standing(float64(in.frontDoorInside().X), float64(in.frontDoorInside().Y))
	s.Step(Input{})
	if s.Looted(index, piece) {
		t.Error("the warehouse was not restocked after a long time away")
	}
	if got := guardsIn(s.Occupants(index)); len(got) != dayGuards {
		t.Errorf("%d guards after the restock, want %d", len(got), dayGuards)
	}
}

func TestDyingOrStartingOverLosesTheLoot(t *testing.T) {
	t.Parallel()

	s := New()
	besideLoot(t, s, 0)
	s.Step(Input{Use: true})
	if len(s.Carrying()) == 0 {
		t.Fatal("setup: nothing taken")
	}
	s.Reset()
	if len(s.Carrying()) != 0 || len(s.looted) != 0 {
		t.Error("a reset keeps the loot or leaves the pallets empty")
	}
}

func TestSightBlockersAreRacksAndNotPallets(t *testing.T) {
	t.Parallel()

	s := New()
	in := s.city.Interiors[warehouses(s)[0]]
	racks, hiders := 0, len(in.sight)
	for _, f := range in.Furniture {
		if f.Kind == FurnitureShelf {
			racks++
		}
		if f.Kind == FurnitureLootCrate && f.Height >= tallEnoughToHide {
			t.Error("a pallet hides a guard from the player")
		}
	}
	if racks == 0 || hiders < racks {
		t.Errorf("%d racks but only %d things block the view", racks, hiders)
	}
}

func TestGuardsHesitateBeforeRaisingTheAlarm(t *testing.T) {
	t.Parallel()

	s := New()
	index, _ := guardAndPlayer(t, s, 90, 0)
	s.said = nil
	seconds(s, guardSuspectAt+0.2)
	guard := s.Occupants(index)[0]
	if guard.Mood != MoodCalm || !guard.suspect {
		t.Fatalf("after %.1f seconds in view the guard is %v, suspect=%v; want suspicious but not yet alarmed", guardSuspectAt+0.2, guard.Mood, guard.suspect)
	}
	assertSaid(t, s, "HM?", false)
	if want := math.Atan2(s.walker.Y-guard.Y, s.walker.X-guard.X); math.Abs(math.Remainder(guard.Heading-want, 2*math.Pi)) > 1e-6 {
		t.Errorf("the suspicious guard faces %v, want the player at %v", guard.Heading, want)
	}
	x, y := guard.X, guard.Y
	seconds(s, 0.1)
	if g := s.Occupants(index)[0]; g.X != x || g.Y != y {
		t.Error("a guard who has noticed something keeps walking their rounds")
	}

	// Out of sight, the suspicion fades and the guard goes back to their rounds.
	s.wasted = true
	seconds(s, 2)
	if g := s.Occupants(index)[0]; g.suspicion != 0 || g.suspect || g.Mood != MoodCalm {
		t.Errorf("guard %+v is still suspicious after the player was out of sight for two seconds", g)
	}
	s.wasted = false

	// Staying in view long enough raises the alarm.
	seconds(s, guardSuspicion+0.5)
	if s.Occupants(index)[0].Mood != MoodAlert {
		t.Error("a guard who watched the player for the whole suspicion time did not raise the alarm")
	}
}

func TestStandingRightBesideAGuardIsNoticedAtOnce(t *testing.T) {
	t.Parallel()

	s := New()
	index, _ := guardAndPlayer(t, s, 16, math.Pi)
	seconds(s, guardSuspicion/guardNoticeRate+0.15)
	if s.Occupants(index)[0].Mood != MoodAlert {
		t.Error("a guard did not notice someone standing at their shoulder")
	}
}

func TestGuardsSeeLessFarAtNight(t *testing.T) {
	t.Parallel()

	for _, day := range []bool{true, false} {
		s := New()
		s.SetDaytime(day)
		index, _ := guardAndPlayer(t, s, 100, 0)
		seconds(s, guardSuspicion+1)
		alert := s.Occupants(index)[0].Mood == MoodAlert
		if alert != day {
			t.Errorf("daytime=%v: a guard 100 pixels away in plain view alert = %v, want %v", day, alert, day)
		}
	}
	if guardNightSight >= guardSight {
		t.Error("guards should see less at night")
	}
}
