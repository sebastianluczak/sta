package drive

import (
	"image"
	"math"
	"testing"
)

// interiorOfKind returns the index and interior of the first building of a kind.
func interiorOfKind(t *testing.T, s *Simulation, kind InteriorKind) (int, Interior) {
	t.Helper()
	for i, in := range s.city.Interiors {
		if in.Kind == kind {
			return i, in
		}
	}
	t.Fatalf("no interior of kind %v", kind)
	return 0, Interior{}
}

// indexOf is where an interior is in the city's list.
func indexOf(t *testing.T, s *Simulation, in Interior) int {
	t.Helper()
	for i, candidate := range s.city.Interiors {
		if candidate.Building == in.Building {
			return i
		}
	}
	t.Fatalf("interior %v is not in the city", in.Building)
	return -1
}

// stepInside puts the player on foot at a point and runs a tick so the building's people are started.
func stepInside(s *Simulation, x, y float64) {
	emptyStreet(s)
	s.standing(x, y)
	s.Step(Input{})
}

// withoutOccupants clears the people from the building the player is in.
func withoutOccupants(t *testing.T, s *Simulation, keep func(Occupant) bool) {
	t.Helper()
	index, ok := s.Inside()
	if !ok {
		t.Fatal("the player is not inside")
	}
	var kept []Occupant
	for _, o := range s.crowds[index] {
		if keep != nil && keep(o) {
			kept = append(kept, o)
		}
	}
	s.crowds[index] = kept
}

func TestEveryShopHasOneKeeperBehindItsCounter(t *testing.T) {
	t.Parallel()

	city := newCity()
	shops := 0
	for i, in := range city.Interiors {
		_, isShop := in.Shop()
		isShop = isShop || in.Kind == InteriorFence // The dealer stands behind a counter too.
		keepers := 0
		for _, o := range in.Occupants {
			if o.Role != RoleKeeper {
				continue
			}
			keepers++
			var counter image.Rectangle
			for _, f := range in.Furniture {
				if f.Kind == FurnitureCounter {
					counter = f.Rect
					break
				}
			}
			if o.X < float64(counter.Min.X) || o.X > float64(counter.Max.X) || math.Abs(o.Y-float64(counter.Min.Y+counter.Max.Y)/2) < 6 || math.Abs(o.Y-float64(counter.Min.Y+counter.Max.Y)/2) > 12 {
				t.Errorf("interior %d: keeper at (%v, %v) is not beside the counter %v", i, o.X, o.Y, counter)
			}
			if in.blocks(o.X, o.Y, pedRadius) || o.Seated || o.Uniform == UniformNone {
				t.Errorf("interior %d: keeper %+v must stand on open floor in uniform", i, o)
			}
			if wantHeading := math.Pi / 2; o.Y < float64(counter.Min.Y) && o.Heading != wantHeading {
				t.Errorf("interior %d: keeper behind the north side faces %v, want the counter (%v)", i, o.Heading, wantHeading)
			}
			// The keeper takes the side farther from the front door unless the wall leaves no room there.
			front := in.frontDoorInside()
			mirrored := float64(counter.Min.Y+counter.Max.Y) - o.Y
			roomThere := image.Pt(int(o.X), int(mirrored)).In(in.Floor) && !in.blocks(o.X, mirrored, pedRadius+1)
			ahead := math.Hypot(o.X-float64(front.X), o.Y-float64(front.Y))
			otherSide := math.Hypot(o.X-float64(front.X), mirrored-float64(front.Y))
			if roomThere && ahead < otherSide {
				t.Errorf("interior %d: the keeper stands on the door side of the counter", i)
			}
		}
		switch {
		case isShop && keepers != 1:
			t.Errorf("interior %d (%v) has %d keepers, want 1", i, in.Kind, keepers)
		case !isShop && keepers != 0:
			t.Errorf("interior %d (%v) has a keeper but no shop", i, in.Kind)
		}
		if isShop {
			shops++
		}
	}
	if shops < 60 {
		t.Errorf("only %d shops", shops)
	}
}

func TestOccupantsStandWhereTheyShould(t *testing.T) {
	t.Parallel()

	city := newCity()
	roles := map[Role]int{}
	for i, in := range city.Interiors {
		for a, o := range in.Occupants {
			roles[o.Role]++
			if !image.Pt(int(o.X), int(o.Y)).In(in.Floor) {
				t.Errorf("interior %d: %+v is outside the room", i, o)
			}
			if o.Look < 0 || o.Look >= PedLooks || o.Uniform < 0 || o.Uniform >= UniformKinds {
				t.Errorf("interior %d: %+v has an outfit that does not exist", i, o)
			}
			if o.Seated {
				if o.Role != RolePatron && o.Role != RoleWorker {
					t.Errorf("interior %d: a seated %v", i, o.Role)
				}
				onFurniture := false
				for _, f := range in.Furniture {
					if image.Pt(int(o.X), int(o.Y)).In(f.Rect) {
						onFurniture = true
					}
				}
				if !onFurniture {
					t.Errorf("interior %d: seated %+v is not on a chair or sofa", i, o)
				}
			} else if in.blocks(o.X, o.Y, pedRadius) {
				t.Errorf("interior %d: standing %+v is inside furniture or a wall", i, o)
			}
			for _, other := range in.Occupants[a+1:] {
				if math.Hypot(o.X-other.X, o.Y-other.Y) < 3 {
					t.Errorf("interior %d: two people on the same spot (%v, %v)", i, o.X, o.Y)
				}
			}
		}
		for _, spot := range in.Browse {
			if in.blocks(float64(spot.At.X), float64(spot.At.Y), pedRadius) || !spot.At.In(in.Floor) {
				t.Errorf("interior %d: browse spot %v is not open floor", i, spot.At)
			}
		}
	}
	for _, role := range []Role{RoleKeeper, RoleBrowser, RolePatron, RoleWorker} {
		if roles[role] < 20 {
			t.Errorf("only %d people with role %v across the city", roles[role], role)
		}
	}
}

func TestOfficesHaveWorkersAtTheirDesksAndNoShop(t *testing.T) {
	t.Parallel()

	s := New()
	_, office := interiorOfKind(t, s, InteriorOffice)
	if _, ok := office.Shop(); ok {
		t.Error("an office is not a shop")
	}
	for _, in := range s.city.Interiors {
		if in.Kind != InteriorOffice {
			continue
		}
		for _, o := range in.Occupants {
			if o.Role == RoleWorker && o.Uniform != UniformOffice {
				t.Errorf("worker %+v is not in office clothes", o)
			}
			if o.Role == RolePatron || o.Role == RoleKeeper {
				t.Errorf("office has a %v", o.Role)
			}
		}
	}
}

func TestShelvesHoldGoodsThatSuitTheShop(t *testing.T) {
	t.Parallel()

	allowed := map[InteriorKind][]Goods{
		InteriorGunShop:   {GoodsAmmo},
		InteriorStore:     {GoodsSnack, GoodsSoda, GoodsMedkit},
		InteriorCafe:      {GoodsCoffee, GoodsCake},
		InteriorLounge:    {GoodsBeer, GoodsSnack},
		InteriorOffice:    {0},
		InteriorWarehouse: {GoodsCargo},
		InteriorFence:     {0},
	}
	shelves := map[InteriorKind]int{}
	for i, in := range newCity().Interiors {
		for _, f := range in.Furniture {
			if f.Kind != FurnitureShelf {
				if f.Goods != 0 {
					t.Errorf("interior %d: %v holds goods", i, f.Kind)
				}
				continue
			}
			shelves[in.Kind]++
			ok := false
			for _, g := range allowed[in.Kind] {
				ok = ok || f.Goods == g
			}
			if !ok {
				t.Errorf("interior %d (%v): a shelf holds %v", i, in.Kind, f.Goods.Name())
			}
		}
	}
	for _, kind := range []InteriorKind{InteriorGunShop, InteriorStore} {
		if shelves[kind] == 0 {
			t.Errorf("no shelves in %v", kind)
		}
	}
}

func TestShopsServeOnlyAtTheCounter(t *testing.T) {
	t.Parallel()

	s := New()
	_, store := interiorOfKind(t, s, InteriorStore)
	keeper := keeperOf(t, store)

	stepInside(s, keeper.X, keeper.Y-17)
	if kind, ok := s.ShopNearby(); !ok || kind != ShopStore {
		t.Fatalf("across the counter from the keeper: %v, %v; want the corner store", kind, ok)
	}
	if act, ok := s.Interaction(); !ok || act.Kind != InteractShop || act.Shop != ShopStore {
		t.Errorf("interaction %+v, want the shop menu", act)
	}

	door := store.frontDoorInside()
	stepInside(s, float64(door.X), float64(door.Y))
	if _, ok := s.ShopNearby(); ok {
		t.Error("the shop serves people standing by the front door")
	}
	if s.Buy(0) != BuyNotHere {
		t.Error("buying away from the counter should not work")
	}

	s.standing(keeper.X, keeper.Y-17)
	s.onFoot = false
	if _, ok := s.ShopNearby(); ok {
		t.Error("a driver cannot shop")
	}
}

func TestEachShopSellsItsOwnGoods(t *testing.T) {
	t.Parallel()

	cases := []struct {
		kind  InteriorKind
		shop  ShopKind
		goods []Goods
	}{
		{InteriorStore, ShopStore, []Goods{GoodsSnack, GoodsSoda, GoodsMedkit}},
		{InteriorCafe, ShopCafe, []Goods{GoodsCoffee, GoodsCake, GoodsSoda}},
		{InteriorLounge, ShopBar, []Goods{GoodsBeer, GoodsSoda, GoodsSnack}},
	}
	for _, tt := range cases {
		s := New()
		_, in := interiorOfKind(t, s, tt.kind)
		keeper := keeperOf(t, in)
		stepInside(s, keeper.X, keeper.Y-17)
		kind, ok := s.ShopNearby()
		if !ok || kind != tt.shop {
			t.Fatalf("%v: at the counter but ShopNearby = %v, %v", tt.kind, kind, ok)
		}
		stock := s.Stock()
		if len(stock) != len(tt.goods) {
			t.Fatalf("%v sells %d things, want %d", tt.kind, len(stock), len(tt.goods))
		}
		for i, item := range stock {
			if item.Kind != ItemGoods || item.Goods != tt.goods[i] || item.Price != tt.goods[i].Price() || item.Price <= 0 {
				t.Errorf("%v line %d is %+v, want %v", tt.kind, i, item, tt.goods[i].Name())
			}
		}
	}
}

func TestBuyingGoodsFromAShopkeeper(t *testing.T) {
	t.Parallel()

	s := New()
	_, store := interiorOfKind(t, s, InteriorStore)
	keeper := keeperOf(t, store)
	stepInside(s, keeper.X, keeper.Y-17)
	s.coins, s.hp = 100, 30

	if got := s.Buy(2); got != BuyOK {
		t.Fatalf("buying a medkit: %v", got)
	}
	if s.hp != 30+GoodsMedkit.Heal() || s.Coins() != 100-GoodsMedkit.Price() {
		t.Errorf("health %v and wallet %d after a medkit, want %v and %d", s.hp, s.Coins(), 30+GoodsMedkit.Heal(), 100-GoodsMedkit.Price())
	}
	purchases := s.Purchases()
	if len(purchases) != 1 || purchases[0].Item != PurchaseGoods || purchases[0].Goods != GoodsMedkit || purchases[0].Cost != GoodsMedkit.Price() {
		t.Errorf("purchases %+v, want one medkit", purchases)
	}
	if heals := s.Heals(); len(heals) != 1 || heals[0].Amount != GoodsMedkit.Heal() {
		t.Errorf("heals %+v, want one of %v", heals, GoodsMedkit.Heal())
	}

	s.hp = 95
	s.coins = 100
	if got := s.Buy(2); got != BuyOK || s.hp != MaxHP {
		t.Errorf("a medkit at 95 health: %v, health %v, want it capped at %v", got, s.hp, MaxHP)
	}
	if heals := s.Heals(); len(heals) != 2 || heals[1].Amount != MaxHP-95 {
		t.Errorf("heals %+v, want the second to record only the %v actually healed", heals, MaxHP-95)
	}

	s.hp, s.coins = MaxHP, 100
	if got := s.Buy(0); got != BuyHealthy || s.Coins() != 100 {
		t.Errorf("a snack when unhurt: %v, wallet %d; want a refusal that keeps the money", got, s.Coins())
	}
	s.hp, s.coins = 40, 2
	if got := s.Buy(0); got != BuyTooPoor || s.hp != 40 {
		t.Errorf("a snack with 2 coins: %v, health %v", got, s.hp)
	}
	s.coins, s.heat = 100, starHeat[0]
	if got := s.Buy(0); got != BuyWanted || s.Coins() != 100 {
		t.Errorf("with the police after the player: %v", got)
	}
}

func TestTheStoreSellsAmmunitionForTheWeaponInHand(t *testing.T) {
	t.Parallel()

	s := New()
	_, store := interiorOfKind(t, s, InteriorStore)
	keeper := keeperOf(t, store)
	stepInside(s, keeper.X, keeper.Y-17)
	if stock := s.Stock(); len(stock) != 3 {
		t.Fatalf("an unarmed player is offered %d things, want only the goods", len(stock))
	}
	s.owned[WeaponSMG], s.weapon, s.ammo[WeaponSMG], s.coins = true, WeaponSMG, 10, 500
	stock := s.Stock()
	if len(stock) != 4 || stock[3].Kind != ItemAmmo || stock[3].Weapon != WeaponSMG {
		t.Fatalf("stock %+v, want ammunition for the SMG last", stock)
	}
	if got := s.Buy(3); got != BuyOK || s.Ammo(WeaponSMG) != 10+WeaponSMG.AmmoPack() || s.Coins() != 500-WeaponSMG.AmmoPrice() {
		t.Errorf("buying SMG ammunition: %v, %d rounds, %d coins", got, s.Ammo(WeaponSMG), s.Coins())
	}
}

func TestTheGunSmithSellsGuns(t *testing.T) {
	t.Parallel()

	s := New()
	atGunShop(t, s, 500)
	s.Step(Input{})
	if act, ok := s.Interaction(); !ok || act.Kind != InteractShop || act.Shop != ShopGuns {
		t.Fatalf("interaction %+v at the gun counter", act)
	}
	if keeper := keeperOf(t, s.city.Interiors[0]); keeper.Uniform != UniformGunsmith {
		t.Errorf("the keeper wears %v, want the gunsmith's clothes", keeper.Uniform)
	}
}

// besideShelf puts the player next to a shelf with the given goods in the given interior, away from everyone else.
func besideShelf(t *testing.T, s *Simulation, kind InteriorKind, goods Goods) {
	t.Helper()
	_, in := interiorOfKind(t, s, kind)
	for _, spot := range in.Browse {
		for _, f := range in.Furniture {
			if f.Kind == FurnitureShelf && f.Goods == goods && rectGap(float64(spot.At.X), float64(spot.At.Y), f.Rect) <= 6 {
				stepInside(s, float64(spot.At.X)+0.5, float64(spot.At.Y)+0.5)
				withoutOccupants(t, s, nil)
				return
			}
		}
	}
	t.Fatalf("no spot beside a %v shelf in %v", goods.Name(), kind)
}

func TestBuyingStraightFromAShelf(t *testing.T) {
	t.Parallel()

	s := New()
	besideShelf(t, s, InteriorStore, GoodsSnack)
	s.coins, s.hp = 50, 60
	act, ok := s.Interaction()
	if !ok || act.Kind != InteractShelf || act.Goods != GoodsSnack || act.Price != GoodsSnack.Price() {
		t.Fatalf("interaction %+v beside a snack shelf", act)
	}

	s.Step(Input{Use: true})
	if s.hp != 60+GoodsSnack.Heal() || s.Coins() != 50-GoodsSnack.Price() {
		t.Errorf("health %v wallet %d after taking a snack, want %v and %d", s.hp, s.Coins(), 60+GoodsSnack.Heal(), 50-GoodsSnack.Price())
	}
	if p := s.Purchases(); len(p) != 1 || p[0].Goods != GoodsSnack || p[0].Item != PurchaseGoods {
		t.Errorf("purchases %+v", p)
	}
	if len(s.Heals()) != 1 {
		t.Errorf("%d heals, want one", len(s.Heals()))
	}
	s.Step(Input{})
	if len(s.Purchases()) != 0 || len(s.Heals()) != 0 {
		t.Error("purchases and heals should be cleared each step")
	}
}

func TestShelfRefusalsAreSaidAloud(t *testing.T) {
	t.Parallel()

	s := New()
	besideShelf(t, s, InteriorStore, GoodsSnack)

	s.coins, s.hp = 50, MaxHP
	s.Step(Input{Use: true})
	assertSaid(t, s, "YOU ARE NOT HURT", true)
	if s.Coins() != 50 {
		t.Errorf("wallet %d, want it untouched", s.Coins())
	}

	s.said = nil
	s.coins, s.hp = 1, 30
	s.Step(Input{Use: true})
	assertSaid(t, s, "NOT ENOUGH COINS", true)

	s.said = nil
	s.coins, s.heat = 50, starHeat[0]
	s.Step(Input{Use: true})
	assertSaid(t, s, "NOT TO YOU. THE COPS ARE AFTER YOU", true)
	if s.hp != 30 || s.Coins() != 50 {
		t.Errorf("health %v wallet %d: a wanted player should not be served", s.hp, s.Coins())
	}
}

func assertSaid(t *testing.T, s *Simulation, text string, bad bool) {
	t.Helper()
	for _, line := range s.Said() {
		if line.Text == text && line.Bad == bad {
			return
		}
	}
	t.Errorf("said %+v, want %q", s.Said(), text)
}

func TestShelfAmmunitionNeedsAWeapon(t *testing.T) {
	t.Parallel()

	s := New()
	besideShelf(t, s, InteriorGunShop, GoodsAmmo)
	s.coins = 500
	if act, ok := s.Interaction(); !ok || act.Kind != InteractShelf || act.Goods != GoodsAmmo || act.Price != 0 {
		t.Fatalf("interaction %+v: unarmed ammunition should be free of price for now", act)
	}
	s.Step(Input{Use: true})
	assertSaid(t, s, "YOU HAVE NO WEAPON", true)

	s.said = nil
	s.owned[WeaponPistol], s.weapon, s.ammo[WeaponPistol] = true, WeaponPistol, 5
	s.Step(Input{Use: true})
	if s.Ammo(WeaponPistol) != 5+WeaponPistol.AmmoPack() || s.Coins() != 500-WeaponPistol.AmmoPrice() {
		t.Errorf("%d rounds and %d coins after taking a pack from the shelf", s.Ammo(WeaponPistol), s.Coins())
	}
	if p := s.Purchases(); len(p) != 1 || p[0].Item != PurchaseAmmo {
		t.Errorf("purchases %+v, want one ammunition", p)
	}
}

func TestTalkingToPeople(t *testing.T) {
	t.Parallel()

	s := New()
	_, cafe := interiorOfKind(t, s, InteriorCafe)
	var patron Occupant
	for _, o := range cafe.Occupants {
		if o.Role == RolePatron {
			patron = o
			break
		}
	}
	if patron.Role == 0 {
		t.Skip("this café has no patron")
	}
	stepInside(s, patron.X, patron.Y+8)
	withoutOccupants(t, s, func(o Occupant) bool { return o.X == patron.X && o.Y == patron.Y })
	act, ok := s.Interaction()
	if !ok || act.Kind != InteractTalk {
		t.Fatalf("interaction %+v beside a patron", act)
	}

	s.Step(Input{Use: true})
	if len(s.Said()) != 1 || s.Said()[0].Bad || s.Said()[0].Text == "" {
		t.Fatalf("said %+v, want one line of chat", s.Said())
	}
	first := s.Said()[0].Text
	index, _ := s.Inside()
	if got := s.crowds[index][0].Heading; math.Abs(got-math.Pi/2) > 0.3 {
		t.Errorf("the patron turned to %v, want to face the player below them", got)
	}
	s.Step(Input{Use: true})
	if last := s.Said()[len(s.Said())-1].Text; last == first {
		t.Errorf("the patron says %q twice running", last)
	}

	s.heat = starHeat[0]
	s.Step(Input{Use: true})
	if last := s.Said()[len(s.Said())-1].Text; last == first {
		t.Errorf("a wanted player hears %q, want the nervous chatter", last)
	}
}

func TestSpeechExpires(t *testing.T) {
	t.Parallel()

	s := New()
	emptyStreet(s)
	s.standing(500, 500)
	s.say(500, 500, "HELLO", false)
	for range int(saidSeconds*TicksPerSecond) - 2 {
		s.Step(Input{})
	}
	if len(s.Said()) != 1 {
		t.Fatal("the line vanished too soon")
	}
	for range 4 {
		s.Step(Input{})
	}
	if len(s.Said()) != 0 {
		t.Error("the line never goes away")
	}
	for range 10 {
		s.say(1, 1, "X", false)
	}
	if len(s.Said()) != maxSaid {
		t.Errorf("%d lines up at once, want at most %d", len(s.Said()), maxSaid)
	}
}

func TestBrowsersWanderBetweenShelvesAndStayOnTheFloor(t *testing.T) {
	t.Parallel()

	s := New()
	_, store := interiorOfKind(t, s, InteriorStore)
	for _, candidate := range s.city.Interiors {
		browsers := 0
		for _, o := range candidate.Occupants {
			if o.Role == RoleBrowser {
				browsers++
			}
		}
		if candidate.Kind == InteriorStore && browsers > 0 && len(candidate.Browse) >= 3 {
			store = candidate
			break
		}
	}
	index := indexOf(t, s, store)
	door := store.frontDoorInside()
	stepInside(s, float64(door.X), float64(door.Y))
	start := map[int]image.Point{}
	for i, o := range s.crowds[index] {
		start[i] = image.Pt(int(o.X), int(o.Y))
	}

	moved, stops := 0, map[image.Point]bool{}
	for range 90 * TicksPerSecond {
		s.Step(Input{})
		for i, o := range s.crowds[index] {
			if o.Role != RoleBrowser {
				continue
			}
			if store.blocks(o.X, o.Y, pedRadius-0.5) {
				t.Fatalf("browser at (%.1f, %.1f) is walking through furniture", o.X, o.Y)
			}
			if !image.Pt(int(o.X), int(o.Y)).In(store.Floor) {
				t.Fatalf("browser at (%.1f, %.1f) left the room", o.X, o.Y)
			}
			if p := image.Pt(int(o.X), int(o.Y)); p != start[i] {
				moved++
			}
			if o.pause > 1 && len(o.path) == 0 {
				stops[image.Pt(int(o.X), int(o.Y))] = true
			}
		}
	}
	if moved == 0 {
		t.Fatal("the browsers never moved")
	}
	if len(stops) < 2 {
		t.Errorf("browsers stopped at %d places in 90 seconds, want several", len(stops))
	}
	for _, o := range s.crowds[index] {
		if o.Role == RoleKeeper && (math.Abs(o.X-keeperOf(t, store).X) > 1e-9 || math.Abs(o.Y-keeperOf(t, store).Y) > 1e-9) {
			t.Error("the keeper left the counter")
		}
		if o.Seated {
			t.Error("a seated person got up")
		}
	}
}

func TestBrowsersKeepAwayFromTheKeeperAndPlayer(t *testing.T) {
	t.Parallel()

	s := New()
	_, store := interiorOfKind(t, s, InteriorStore)
	index := indexOf(t, s, store)
	keeper := keeperOf(t, store)
	door := store.frontDoorInside()
	stepInside(s, float64(door.X), float64(door.Y))
	for range 60 * TicksPerSecond {
		s.Step(Input{})
		for _, o := range s.crowds[index] {
			if o.Role == RoleBrowser && math.Hypot(o.X-keeper.X, o.Y-keeper.Y) < 2*pedRadius-1 {
				t.Fatalf("a browser walked into the keeper at (%.1f, %.1f)", o.X, o.Y)
			}
		}
	}
}

func TestNobodyWalksThroughAStandingPerson(t *testing.T) {
	t.Parallel()

	s := New()
	_, store := interiorOfKind(t, s, InteriorStore)
	keeper := keeperOf(t, store)
	stepInside(s, keeper.X, keeper.Y)
	if s.walkable(keeper.X, keeper.Y) {
		t.Error("the player can stand in the keeper")
	}
	if s.walkable(keeper.X+2, keeper.Y) {
		t.Error("the player can stand inside the keeper's space")
	}
	if !s.walkable(keeper.X+8, keeper.Y) {
		t.Error("the keeper's space is bigger than a person")
	}
	if !s.walkable(5, 5) && s.city.clearFor(5, 5, pedRadius) {
		t.Error("people outside are blocked by something")
	}
}

func TestOnlyBuildingsThePlayerHasBeenInAreSimulated(t *testing.T) {
	t.Parallel()

	s := New()
	if len(s.crowds) != 0 {
		t.Fatal("people are simulated before the player goes in anywhere")
	}
	_, store := interiorOfKind(t, s, InteriorStore)
	door := store.frontDoorInside()
	stepInside(s, float64(door.X), float64(door.Y))
	if len(s.crowds) != 1 {
		t.Errorf("%d buildings simulated, want just the one the player is in", len(s.crowds))
	}
	s.Reset()
	if len(s.crowds) != 0 || len(s.said) != 0 || s.talks != 0 {
		t.Error("a reset leaves people from the last game")
	}
	for i := range s.city.Interiors {
		if got := s.Occupants(i); len(got) != len(s.city.Interiors[i].Occupants) {
			t.Fatalf("interior %d: %d occupants before entering, want the starting %d", i, len(got), len(s.city.Interiors[i].Occupants))
		}
	}
}

func TestWalkGridRoutes(t *testing.T) {
	t.Parallel()

	s := New()
	_, in := interiorOfKind(t, s, InteriorStore)
	grid := newWalkGrid(in)
	front := in.frontDoorInside()
	var door2 image.Point
	for _, o := range in.Openings {
		if o.Kind == OpeningDoor {
			door2 = in.doorInside(o)
		}
	}
	route := grid.path(front, door2, nil)
	if len(route) == 0 || route[len(route)-1] != door2 {
		t.Fatalf("no route from the front door to the back door: %v", route)
	}
	for _, p := range route {
		if in.blocks(float64(p.X), float64(p.Y), pedRadius-0.5) {
			t.Fatalf("route passes through a solid at %v", p)
		}
	}
	if blocked := grid.path(front, image.Pt(in.Building.Min.X+1, in.Building.Min.Y+1), nil); blocked != nil {
		t.Errorf("a route into the wall: %v", blocked)
	}
	// A person standing across the only way through makes the route go round, or fail, but never through them.
	middle := route[len(route)/2]
	detour := grid.path(front, door2, []image.Point{middle})
	for _, p := range detour {
		if distanceSquared(p, middle) < avoidReach*avoidReach-4 {
			t.Fatalf("detour passes %v, too close to the person at %v", p, middle)
		}
	}
}

func TestBuyResultMessages(t *testing.T) {
	t.Parallel()

	for _, r := range []BuyResult{BuyOK, BuyTooPoor, BuyWanted, BuyFull, BuyNotHere, BuyNoSuchItem, BuyHealthy, BuyNoWeapon} {
		if text, _ := r.Message(); text == "" {
			t.Errorf("result %d has no message", r)
		}
	}
	if _, ok := BuyOK.Message(); !ok {
		t.Error("a sale should read as a success")
	}
	if _, ok := BuyTooPoor.Message(); ok {
		t.Error("being too poor should read as a refusal")
	}
}

func TestGoodsPricesAndHealing(t *testing.T) {
	t.Parallel()

	for g := GoodsSnack; g < goodsKinds; g++ {
		if g.Name() == "" {
			t.Errorf("goods %d has no name", g)
		}
		if g == GoodsAmmo {
			if g.Price() != 0 || g.Heal() != 0 {
				t.Error("ammunition is priced by the weapon, and heals nothing")
			}
			continue
		}
		if g.Price() <= 0 || g.Heal() <= 0 || g.Heal() > MaxHP || g.Blurb() == "" {
			t.Errorf("goods %v: price %d heal %v blurb %q", g.Name(), g.Price(), g.Heal(), g.Blurb())
		}
	}
	if GoodsMedkit.Heal() <= GoodsSnack.Heal() || GoodsMedkit.Price() <= GoodsSnack.Price() {
		t.Error("a medkit should heal more than a snack, and cost more")
	}
	s := New()
	s.weapon = WeaponShotgun
	if s.PriceOf(GoodsAmmo) != WeaponShotgun.AmmoPrice() || s.PriceOf(GoodsSoda) != GoodsSoda.Price() {
		t.Error("PriceOf mixes up ammunition and goods")
	}
	if Goods(0).Name() != "" || Goods(99).Heal() != 0 {
		t.Error("goods that do not exist have properties")
	}
}
