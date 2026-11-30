package drive

import (
	"image"
	"math"
	"testing"
)

// arm gives the player a loaded pistol in hand.
func arm(s *Simulation) {
	s.owned[WeaponPistol], s.weapon, s.ammo[WeaponPistol] = true, WeaponPistol, 60
}

func civilians(in Interior) []Occupant {
	var people []Occupant
	for _, o := range in.Occupants {
		if o.Role != RoleKeeper {
			people = append(people, o)
		}
	}
	return people
}

// crowded finds an interior of a kind with at least n people besides the keeper.
func crowded(t *testing.T, s *Simulation, kind InteriorKind, n int) (int, Interior) {
	t.Helper()
	for i, in := range s.city.Interiors {
		if in.Kind == kind && len(civilians(in)) >= n {
			return i, in
		}
	}
	t.Fatalf("no %v with %d people", kind, n)
	return 0, Interior{}
}

func seconds(s *Simulation, d float64) {
	for range int(d * TicksPerSecond) {
		s.Step(Input{})
	}
}

func keeperIn(s *Simulation, index int) Occupant {
	for _, o := range s.Occupants(index) {
		if o.Role == RoleKeeper {
			return o
		}
	}
	return Occupant{}
}

func TestFurnitureBlocksSightOnlyWhenTall(t *testing.T) {
	t.Parallel()

	in := newCity().Interiors[0]
	at := func(x, y int) (float64, float64) {
		return float64(in.Building.Min.X+x) + 0.5, float64(in.Building.Min.Y+y) + 0.5
	}
	look := func(x0, y0, x1, y1 int) bool {
		ax, ay := at(x0, y0)
		bx, by := at(x1, y1)
		return in.sees(ax, ay, bx, by)
	}
	if !look(80, 50, 80, 70) {
		t.Error("a counter, which stands 12 pixels high, hides someone from across it")
	}
	if look(80, 79, 80, 100) {
		t.Error("someone can see through a shelf 18 pixels high")
	}
	if !look(20, 40, 120, 40) {
		t.Error("nothing is in the way along the sales floor, but the view is blocked")
	}
}

func TestAGunInHandMakesTheKeeperPutTheirHandsUpAndStopServing(t *testing.T) {
	t.Parallel()

	s := New()
	index, store := interiorOfKind(t, s, InteriorStore)
	keeper := keeperOf(t, store)
	stepInside(s, keeper.X, keeper.Y-17)
	if _, ok := s.ShopNearby(); !ok {
		t.Fatal("the shop is not serving before the gun comes out")
	}
	arm(s)
	seconds(s, 2)

	got := keeperIn(s, index)
	if got.Mood != MoodHandsUp {
		t.Fatalf("keeper mood %v after the gun came out, want hands up", got.Mood)
	}
	if got.X != keeper.X || got.Y != keeper.Y {
		t.Error("the keeper left their post")
	}
	if wanted := math.Atan2(s.walker.Y-got.Y, s.walker.X-got.X); math.Abs(got.Heading-wanted) > 1e-6 {
		t.Errorf("the keeper faces %v, want the player at %v", got.Heading, wanted)
	}
	if _, ok := s.ShopNearby(); ok {
		t.Error("a frightened keeper still serves")
	}
	if s.Buy(0) != BuyNotHere {
		t.Error("buying works across the counter from a keeper with their hands up")
	}
	act, ok := s.Interaction()
	if !ok || act.Kind != InteractTalk || s.Occupants(index)[act.Who].Role != RoleKeeper {
		t.Fatalf("interaction %+v, want to talk to the keeper", act)
	}
	s.said = nil
	s.Step(Input{Use: true})
	if len(s.Said()) != 1 || s.Said()[0].Text == "" {
		t.Fatalf("said %+v, want the keeper to plead", s.Said())
	}
	if text := s.Said()[0].Text; !contains(keeperBegs, text) {
		t.Errorf("the keeper says %q, want one of their pleas", text)
	}
}

func contains(lines []string, line string) bool {
	for _, l := range lines {
		if l == line {
			return true
		}
	}
	return false
}

func TestTheKeeperSettlesDownOnceTheGunIsAway(t *testing.T) {
	t.Parallel()

	s := New()
	index, store := interiorOfKind(t, s, InteriorStore)
	keeper := keeperOf(t, store)
	stepInside(s, keeper.X, keeper.Y-17)
	arm(s)
	seconds(s, 2)
	if keeperIn(s, index).Mood != MoodHandsUp {
		t.Fatal("the keeper is not frightened to begin with")
	}

	s.weapon = WeaponNone
	seconds(s, calmAfter-1)
	if keeperIn(s, index).Mood != MoodHandsUp {
		t.Error("the keeper calmed down at once")
	}
	seconds(s, 2)
	if keeperIn(s, index).Mood != MoodCalm {
		t.Fatal("the keeper is still frightened with the gun long gone")
	}
	if _, ok := s.ShopNearby(); !ok {
		t.Error("the shop does not serve again")
	}
	assertSaid(t, s, "OKAY. HOW CAN I HELP YOU?", false)
}

func TestPeopleRunForTheDoorAndOutIntoTheStreet(t *testing.T) {
	t.Parallel()

	s := New()
	index, cafe := crowded(t, s, InteriorCafe, 3)
	people := civilians(cafe)
	door := cafe.frontDoorInside()
	stepInside(s, float64(door.X), float64(door.Y))
	hidden := 0
	for _, o := range people {
		if !cafe.sees(o.X, o.Y, s.walker.X, s.walker.Y) {
			hidden++
		}
	}
	pedsBefore := len(s.peds)
	arm(s)
	seats := 0
	for _, o := range people {
		if o.Seated {
			seats++
		}
	}

	checked := pedsBefore
	for range 12 * TicksPerSecond {
		s.Step(Input{})
		for _, o := range s.Occupants(index) {
			if o.Mood == MoodFleeing {
				if o.Seated {
					t.Fatal("someone is running while still sitting down")
				}
				if cafe.blocksPoint(image.Pt(int(math.Floor(o.X)), int(math.Floor(o.Y)))) && !hasSeatNear(cafe, o) {
					t.Fatalf("a runner at (%.1f, %.1f) is going through furniture", o.X, o.Y)
				}
			}
		}
		// Whoever has just come out of the door is a frightened pedestrian, right at it.
		for ; checked < len(s.peds); checked++ {
			ped := s.peds[checked]
			if ped.State != PedFleeing || ped.Look < 0 || ped.Look >= PedLooks {
				t.Errorf("fled pedestrian %+v should be a frightened member of the crowd", ped)
			}
			if !image.Pt(int(ped.X), int(ped.Y)).In(cafe.Building.Inset(-16)) {
				t.Errorf("a pedestrian who fled the café appears at (%.0f, %.0f), away from its door", ped.X, ped.Y)
			}
		}
	}

	var gone, frozen int
	remaining := s.Occupants(index)
	for _, o := range remaining {
		if o.Role != RoleKeeper && o.Mood == MoodHandsUp {
			frozen++
		}
	}
	gone = len(people) - (len(remaining) - 1) // The keeper is among the remaining.
	if gone < 1 {
		t.Fatalf("nobody ran out of a café with %d people when a gun came out (%d, %d hidden)", len(people), hidden, seats)
	}
	if gone+frozen < len(people)-hidden {
		t.Errorf("%d fled and %d froze of %d people, %d of whom could not see the gun", gone, frozen, len(people), hidden)
	}
	if got := len(s.peds) - pedsBefore; got != gone {
		t.Fatalf("%d new pedestrians, want one for each of the %d who fled", got, gone)
	}
}

// hasSeatNear reports whether someone is still stepping out of a chair, which sits inside the furniture's footprint.
func hasSeatNear(in Interior, o Occupant) bool {
	for _, f := range in.Furniture {
		if f.Kind == FurnitureTable || f.Kind == FurnitureDesk || f.Kind == FurnitureSofa {
			if rectGap(o.X, o.Y, f.Rect) == 0 {
				return true
			}
		}
	}
	return false
}

func TestSittingPeopleStandUpToRun(t *testing.T) {
	t.Parallel()

	s := New()
	index, cafe := crowded(t, s, InteriorCafe, 3)
	door := cafe.frontDoorInside()
	stepInside(s, float64(door.X), float64(door.Y))
	arm(s)
	seconds(s, 1.5)
	stood := 0
	for _, o := range s.Occupants(index) {
		if o.Role == RolePatron && o.Mood == MoodFleeing && !o.Seated {
			stood++
		}
	}
	if stood == 0 {
		t.Error("no seated patron stood up and ran in the first second and a half")
	}
}

func TestAGunShopIgnoresAGunInHandButNotGunfire(t *testing.T) {
	t.Parallel()

	s := New()
	atGunShop(t, s, 100)
	arm(s)
	seconds(s, 4)
	for _, o := range s.Occupants(0) {
		if o.Mood != MoodCalm {
			t.Fatalf("%+v is frightened by a gun in a gun shop", o)
		}
	}
	if _, ok := s.ShopNearby(); !ok {
		t.Error("the gunsmith will not serve a customer holding a gun")
	}

	s.Step(Input{Fire: true})
	seconds(s, 1)
	if keeperIn(s, 0).Mood == MoodCalm {
		t.Error("the gunsmith did not react to a shot fired in the shop")
	}
}

func TestShotsAlarmEveryoneAndTheKeeperCallsThePoliceOnce(t *testing.T) {
	t.Parallel()

	s := New()
	index, store := interiorOfKind(t, s, InteriorStore)
	keeper := keeperOf(t, store)
	stepInside(s, keeper.X, keeper.Y-17)
	arm(s)
	s.weapon = WeaponNone // Nobody can see a gun; they only hear it.
	heat := s.heat
	s.weapon = WeaponPistol
	s.Step(Input{Fire: true})
	if s.heat <= heat+crimeHeat[CrimeShot] {
		t.Fatalf("heat %v after shooting in a shop, want the alarm on top of the shot", s.heat)
	}
	assertSaid(t, s, "I AM CALLING THE POLICE!", true)
	afterFirst := s.heat
	s.Step(Input{})
	s.Step(Input{Fire: true})
	s.Step(Input{})
	s.Step(Input{Fire: true})
	if s.heat > afterFirst+3*crimeHeat[CrimeShot]+0.001 {
		t.Errorf("heat %v rose by more than the shots alone after the police had been called", s.heat-afterFirst)
	}
	for _, o := range s.Occupants(index) {
		if o.Mood == MoodCalm {
			t.Errorf("%+v is calm after shots in the shop", o)
		}
	}
}

func TestShotsAreHeardByPeopleWhoCannotSeeTheGun(t *testing.T) {
	t.Parallel()

	s := New()
	index, lounge := crowded(t, s, InteriorLounge, 2)
	door := lounge.frontDoorInside()
	stepInside(s, float64(door.X), float64(door.Y))
	seconds(s, 0.2)
	s.owned[WeaponPistol], s.ammo[WeaponPistol] = true, 10
	s.weapon = WeaponPistol
	s.Step(Input{Fire: true})
	s.weapon = WeaponNone
	seconds(s, 1.5)
	moved := 0
	for _, o := range s.Occupants(index) {
		if o.Mood != MoodCalm {
			moved++
		}
	}
	if moved == 0 && len(s.Occupants(index)) == len(lounge.Occupants) {
		t.Error("nobody reacted to a gunshot")
	}
}

func TestShelvesWillNotSellWhileTheKeeperIsFrightened(t *testing.T) {
	t.Parallel()

	s := New()
	besideShelf(t, s, InteriorStore, GoodsSnack)
	_, store := interiorOfKind(t, s, InteriorStore)
	index, _ := s.Inside()
	// Put the keeper back, hands up, as if the player had just threatened them.
	s.crowds[index] = append(s.crowds[index], Occupant{Role: RoleKeeper, Mood: MoodHandsUp, X: 1, Y: 1})
	s.coins, s.hp = 50, 40
	s.Step(Input{Use: true})
	assertSaid(t, s, "PUT THE GUN AWAY FIRST", true)
	if s.hp != 40 || s.Coins() != 50 {
		t.Errorf("health %v wallet %d: the shelf sold anyway", s.hp, s.Coins())
	}
	_ = store
}

func TestFrightenedPeopleDoNotComeBackUntilTheBuildingRefills(t *testing.T) {
	t.Parallel()

	s := New()
	index, cafe := crowded(t, s, InteriorCafe, 3)
	door := cafe.frontDoorInside()
	stepInside(s, float64(door.X), float64(door.Y))
	arm(s)
	seconds(s, 10)
	emptied := len(s.Occupants(index))
	if emptied >= len(cafe.Occupants) {
		t.Fatal("nobody left the café")
	}

	outside := image.Pt(door.X, cafe.Building.Min.Y-20)
	s.weapon = WeaponNone
	s.standing(float64(outside.X), float64(outside.Y))
	seconds(s, repopulateSeconds/2)
	s.standing(float64(door.X), float64(door.Y))
	s.Step(Input{})
	if got := len(s.Occupants(index)); got != emptied {
		t.Errorf("%d people after a short walk outside, want the same %d: the frightened ones are still away", got, emptied)
	}

	s.standing(float64(outside.X), float64(outside.Y))
	seconds(s, repopulateSeconds+2)
	s.standing(float64(door.X), float64(door.Y))
	s.Step(Input{})
	if got := len(s.Occupants(index)); got != len(cafe.Occupants) {
		t.Errorf("%d people after a long time away, want the %d it started with", got, len(cafe.Occupants))
	}
	for _, o := range s.Occupants(index) {
		if o.Mood != MoodCalm {
			t.Errorf("%+v is still frightened in a refilled building", o)
		}
	}
}

func TestEveryoneInTheCityHasAWayOut(t *testing.T) {
	t.Parallel()

	for i, in := range newCity().Interiors {
		front := in.frontDoorInside()
		for _, o := range civilians(in) {
			path := in.fleePath(image.Pt(int(o.X), int(o.Y)), front)
			if path == nil {
				t.Errorf("interior %d: nobody at (%.0f, %.0f) can get out", i, o.X, o.Y)
				continue
			}
			end := path[len(path)-1]
			if in.Building.Inset(2).Overlaps(image.Rectangle{Min: end, Max: end.Add(image.Pt(1, 1))}) {
				t.Errorf("interior %d: a flight ends at %v, still inside %v", i, end, in.Building)
			}
		}
	}
}

func TestPlayersWeaponAlonePanicsNobodyOutdoors(t *testing.T) {
	t.Parallel()

	s := New()
	emptyStreet(s)
	s.standing(500, 500)
	arm(s)
	before := len(s.peds)
	seconds(s, 2)
	if len(s.crowds) != 0 || len(s.peds) != before {
		t.Error("holding a gun on the street changes something indoors")
	}
}
