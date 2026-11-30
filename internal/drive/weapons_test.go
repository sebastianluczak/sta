package drive

import (
	"image"
	"math"
	"testing"
)

// armed gives the player a weapon with ammunition, standing at (x, y) facing a direction on an empty street.
func armed(s *Simulation, w Weapon, rounds int, x, y, heading float64) {
	emptyStreet(s)
	s.owned[w] = true
	s.ammo[w] = rounds
	s.weapon = w
	s.standing(x, y)
	s.walker.Heading = heading
}

func TestWeaponCatalogue(t *testing.T) {
	t.Parallel()

	if !(WeaponPistol.Price() < WeaponSMG.Price() && WeaponSMG.Price() < WeaponShotgun.Price()) {
		t.Error("weapons should get dearer from pistol to shotgun")
	}
	for _, w := range Weapons {
		if w.Name() == "" || w.AmmoPack() <= 0 || w.AmmoPrice() <= 0 || w.Price() <= 0 {
			t.Errorf("weapon %d is missing a name, price or ammunition", w)
		}
	}
	if WeaponNone.Name() != "FISTS" || WeaponNone.Price() != 0 {
		t.Error("fists are free and unarmed")
	}
	if Weapon(99).Name() != "" || Weapon(99).Price() != 0 || Weapon(-1).AmmoPack() != 0 {
		t.Error("unknown weapons should read as nothing")
	}
}

func TestPistolIsSemiAutomaticAndSMGIsNot(t *testing.T) {
	t.Parallel()

	s := New()
	armed(s, WeaponPistol, 24, 500, 500, 0)
	shots := 0
	for range 2 * TicksPerSecond {
		s.Step(Input{Fire: true}) // The trigger is held, but a pistol fires once per pull.
		shots += len(s.Shots())
	}
	if shots != 1 || s.Ammo(WeaponPistol) != 23 {
		t.Fatalf("%d shots, %d rounds left; want a held pistol trigger to fire once", shots, s.Ammo(WeaponPistol))
	}
	s.Step(Input{})
	for range 30 {
		s.Step(Input{})
	}
	s.Step(Input{Fire: true})
	if len(s.Shots()) != 1 {
		t.Error("a fresh pull of the trigger should fire again once the weapon has cooled")
	}

	s = New()
	armed(s, WeaponSMG, 60, 500, 500, 0)
	shots = 0
	for range TicksPerSecond {
		s.Step(Input{Fire: true})
		shots += len(s.Shots())
	}
	if want := int(1 / weaponSpecs[WeaponSMG].interval); shots < want-2 || shots > want+2 {
		t.Errorf("an SMG fired %d times in a second, want about %d", shots, want)
	}
}

func TestShotgunFiresAFanOfPellets(t *testing.T) {
	t.Parallel()

	s := New()
	armed(s, WeaponShotgun, 12, 500, 500, 0)
	s.Step(Input{Fire: true})
	if len(s.Bullets()) != weaponSpecs[WeaponShotgun].pellets || s.Ammo(WeaponShotgun) != 11 {
		t.Fatalf("%d pellets and %d shells left; want %d pellets from one shell", len(s.Bullets()), s.Ammo(WeaponShotgun), weaponSpecs[WeaponShotgun].pellets)
	}
	angles := map[int]bool{}
	for _, b := range s.Bullets() {
		angles[int(math.Atan2(b.VY, b.VX)*1000)] = true
		if math.Abs(math.Atan2(b.VY, b.VX)) > weaponSpecs[WeaponShotgun].spread+1e-9 {
			t.Errorf("a pellet strayed beyond the spread: %v", math.Atan2(b.VY, b.VX))
		}
	}
	if len(angles) < 4 {
		t.Errorf("only %d different pellet angles: they should scatter", len(angles))
	}
}

func TestWeaponsNeedAmmunitionHandsAndAnOpenTrigger(t *testing.T) {
	t.Parallel()

	s := New()
	armed(s, WeaponPistol, 0, 500, 500, 0)
	s.Step(Input{Fire: true})
	if len(s.Shots()) != 0 || len(s.Bullets()) != 0 {
		t.Error("an empty pistol fired")
	}

	s = New()
	armed(s, WeaponPistol, 5, 500, 500, 0)
	s.weapon = WeaponNone
	s.Step(Input{Fire: true})
	if len(s.Shots()) != 0 {
		t.Error("bare fists fired a shot")
	}

	s = New()
	emptyStreet(s)
	s.owned[WeaponPistol], s.ammo[WeaponPistol], s.weapon = true, 5, WeaponPistol
	s.Step(Input{Fire: true})
	if len(s.Shots()) != 0 {
		t.Error("a driver fired a weapon from the car")
	}
}

func TestSelectingAndCyclingWeapons(t *testing.T) {
	t.Parallel()

	s := New()
	armed(s, WeaponPistol, 5, 500, 500, 0)
	s.owned[WeaponShotgun], s.ammo[WeaponShotgun] = true, 5

	s.Step(Input{Select: WeaponSMG})
	if s.Weapon() != WeaponPistol {
		t.Error("selected a weapon that is not owned")
	}
	s.Step(Input{Select: WeaponShotgun})
	if s.Weapon() != WeaponShotgun {
		t.Errorf("holding %v, want the shotgun", s.Weapon())
	}
	var order []Weapon
	for range 3 {
		s.Step(Input{NextWeapon: true})
		order = append(order, s.Weapon())
	}
	if want := []Weapon{WeaponNone, WeaponPistol, WeaponShotgun}; order[0] != want[0] || order[1] != want[1] || order[2] != want[2] {
		t.Errorf("cycling gave %v, want %v: fists then each weapon owned", order, want)
	}
}

func TestGunfireSendsPedestriansRunningAndIsACrime(t *testing.T) {
	t.Parallel()

	s := New()
	armed(s, WeaponPistol, 5, 500, 500, 0)
	s.peds = []Pedestrian{{X: 540, Y: 500, State: PedWalking}, {X: 900, Y: 500, State: PedWalking}}
	s.Step(Input{Fire: true})
	if s.peds[0].State != PedFleeing || s.peds[1].State != PedWalking {
		t.Errorf("near pedestrian %v, far pedestrian %v: only the near one should run", s.peds[0].State, s.peds[1].State)
	}
	if got := s.Wanted().Heat; math.Abs(got-crimeHeat[CrimeShot]) > 1e-9 {
		t.Errorf("heat %v after one shot, want %v", got, crimeHeat[CrimeShot])
	}
}

func TestClearInventory(t *testing.T) {
	t.Parallel()

	s := New()
	armed(s, WeaponShotgun, 9, 500, 500, 0)
	s.ClearInventory()
	if s.Owns(WeaponShotgun) || s.Ammo(WeaponShotgun) != 0 || s.Weapon() != WeaponNone {
		t.Error("a new game should start unarmed")
	}
	if !s.Owns(WeaponNone) {
		t.Error("the player always has their fists")
	}
}

// atGunShop puts the player on foot at the gun shop's counter, across it from the gunsmith, with some coins.
func atGunShop(t *testing.T, s *Simulation, coins int) {
	t.Helper()
	emptyStreet(s)
	in := s.city.Interiors[0]
	if in.Kind != InteriorGunShop {
		t.Fatal("the city has no gun shop")
	}
	keeper := keeperOf(t, in)
	var counter image.Rectangle
	for _, f := range in.Furniture {
		if f.Kind == FurnitureCounter {
			counter = f.Rect
			break
		}
	}
	mirrored := float64(counter.Min.Y+counter.Max.Y) - keeper.Y
	s.standing(keeper.X, mirrored)
	s.coins = coins
}

// keeperOf finds the shopkeeper in an interior.
func keeperOf(t *testing.T, in Interior) Occupant {
	t.Helper()
	for _, o := range in.Occupants {
		if o.Role == RoleKeeper {
			return o
		}
	}
	t.Fatalf("interior %v has no shopkeeper", in.Kind)
	return Occupant{}
}

func TestBuyingAWeaponAndThenAmmunition(t *testing.T) {
	t.Parallel()

	s := New()
	atGunShop(t, s, 500)
	if kind, ok := s.ShopNearby(); !ok || kind != ShopGuns {
		t.Fatal("standing across the counter from the gunsmith should be at the gun shop")
	}
	stock := s.Stock()
	if len(stock) != len(Weapons) || stock[0].Kind != ItemWeapon || stock[0].Weapon != WeaponPistol {
		t.Fatalf("stock %+v, want each weapon on sale to begin with", stock)
	}

	if got := s.Buy(0); got != BuyOK {
		t.Fatalf("buying a pistol: %v", got)
	}
	if !s.Owns(WeaponPistol) || s.Weapon() != WeaponPistol || s.Ammo(WeaponPistol) != WeaponPistol.AmmoPack() {
		t.Errorf("owns %v holding %v with %d rounds; want the pistol, in hand, loaded", s.Owns(WeaponPistol), s.Weapon(), s.Ammo(WeaponPistol))
	}
	if s.Coins() != 500-WeaponPistol.Price() {
		t.Errorf("wallet %d, want %d", s.Coins(), 500-WeaponPistol.Price())
	}
	if len(s.Purchases()) != 1 || s.Purchases()[0].Item != PurchaseWeapon {
		t.Errorf("purchases %+v, want one weapon", s.Purchases())
	}

	if stock = s.Stock(); stock[0].Kind != ItemAmmo || stock[0].Price != WeaponPistol.AmmoPrice() {
		t.Fatalf("after buying, the pistol line is %+v, want ammunition", stock[0])
	}
	before := s.Ammo(WeaponPistol)
	if got := s.Buy(0); got != BuyOK || s.Ammo(WeaponPistol) != before+WeaponPistol.AmmoPack() {
		t.Errorf("buying ammunition: %v, %d rounds (was %d)", got, s.Ammo(WeaponPistol), before)
	}
	if s.Purchases()[len(s.Purchases())-1].Item != PurchaseAmmo {
		t.Error("the second purchase should be ammunition")
	}
}

func TestBuyingIsRefusedWhenItShould(t *testing.T) {
	t.Parallel()

	s := New()
	atGunShop(t, s, 10)
	if got := s.Buy(0); got != BuyTooPoor || s.Coins() != 10 || s.Owns(WeaponPistol) {
		t.Errorf("with 10 coins: %v, wallet %d", got, s.Coins())
	}
	if got := s.Buy(7); got != BuyNoSuchItem {
		t.Errorf("a stock number that does not exist: %v", got)
	}

	s.coins = 500
	s.heat = starHeat[0]
	if got := s.Buy(0); got != BuyWanted || s.Coins() != 500 {
		t.Errorf("with the police after the player: %v, wallet %d; want the shop to refuse", got, s.Coins())
	}

	s = New()
	atGunShop(t, s, 5000)
	s.owned[WeaponPistol], s.ammo[WeaponPistol] = true, maxAmmo
	if got := s.Buy(0); got != BuyFull || s.Coins() != 5000 {
		t.Errorf("with the maximum ammunition: %v, wallet %d", got, s.Coins())
	}

	s = New()
	emptyStreet(s)
	s.standing(500, 500)
	s.coins = 500
	if _, ok := s.ShopNearby(); ok || s.Buy(0) != BuyNotHere {
		t.Error("buying away from the counter should not work")
	}
}

func TestAmmunitionIsCapped(t *testing.T) {
	t.Parallel()

	s := New()
	atGunShop(t, s, 5000)
	s.owned[WeaponSMG], s.ammo[WeaponSMG] = true, maxAmmo-10
	if got := s.Buy(1); got != BuyOK || s.Ammo(WeaponSMG) != maxAmmo {
		t.Errorf("topping up: %v with %d rounds, want the cap of %d", got, s.Ammo(WeaponSMG), maxAmmo)
	}
}

func TestGunShopGeometry(t *testing.T) {
	t.Parallel()

	s := New()
	shop := s.city.Blocks[gunRow*columns+gunCol]
	if shop.Kind != BlockGunShop || len(shop.Buildings) != 1 || len(s.city.Shops) != 1 {
		t.Fatalf("the gun shop block is %v with %d buildings and %d shops registered", shop.Kind, len(shop.Buildings), len(s.city.Shops))
	}
	door := s.city.Shops[0].Door
	if !door.In(shop.Lot) || door.Overlaps(shop.Buildings[0]) {
		t.Errorf("door %v should be on the pavement in front of the building %v", door, shop.Buildings[0])
	}
	centre := door.Min.Add(door.Size().Div(2))
	if !s.city.clearFor(float64(centre.X), float64(centre.Y), pedRadius) {
		t.Error("a pedestrian cannot stand at the shop door")
	}
}

func TestWeaponBlurbs(t *testing.T) {
	t.Parallel()

	if WeaponPistol.Blurb() != "SEMI-AUTO" || WeaponSMG.Blurb() != "FULL AUTO" || WeaponShotgun.Blurb() != "6 PELLETS" {
		t.Errorf("blurbs: %q %q %q", WeaponPistol.Blurb(), WeaponSMG.Blurb(), WeaponShotgun.Blurb())
	}
	if WeaponNone.Blurb() != "" || Weapon(42).Blurb() != "" {
		t.Error("fists and unknown weapons have nothing to describe")
	}
}
