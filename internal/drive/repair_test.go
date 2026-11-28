package drive

import (
	"math"
	"testing"
)

// shopBay returns the repair shop's lot and the centre of its bay pad.
func shopBay(t *testing.T, s *Simulation) (lotMinX, lotMinY, lotMaxY int, padX, padY float64) {
	t.Helper()
	shop := s.city.Blocks[repairRow*columns+repairCol]
	if shop.Kind != BlockRepair || s.city.Repair.Empty() {
		t.Fatal("the city has no repair shop")
	}
	pad := s.city.Repair
	return shop.Lot.Min.X, shop.Lot.Min.Y, shop.Lot.Max.Y, float64(pad.Min.X + pad.Dx()/2), float64(pad.Min.Y + pad.Dy()/2)
}

// intoBay puts the player's damaged car in the middle of the bay at a speed, heading south through it.
func intoBay(t *testing.T, s *Simulation, damage, speed float64) {
	t.Helper()
	emptyStreet(s)
	_, _, _, x, y := shopBay(t, s)
	s.car = Car{X: x, Y: y, Angle: math.Pi / 2, Speed: speed}
	s.carDamage = damage
}

func TestRepairBayRunsRightThroughTheBlock(t *testing.T) {
	t.Parallel()

	s := New()
	lotMinX, lotMinY, lotMaxY, padX, _ := shopBay(t, s)
	shop := s.city.Blocks[repairRow*columns+repairCol]

	if len(shop.Buildings) != 2 {
		t.Fatalf("the shop has %d buildings, want a wing either side of the bay", len(shop.Buildings))
	}
	for y := float64(lotMinY - 20); y <= float64(lotMaxY+20); y += 4 {
		if !s.city.fits(padX, y) {
			t.Fatalf("a car cannot drive through the bay at y=%.0f", y)
		}
	}
	for _, wing := range shop.Buildings {
		if int(padX)+carRadius > wing.Min.X && int(padX)-carRadius < wing.Max.X {
			t.Errorf("wing %v blocks the bay", wing)
		}
	}
	if pad := s.city.Repair; !pad.In(shop.Lot) || pad.Min.X < lotMinX+shop.Buildings[0].Max.X-lotMinX {
		t.Errorf("pad %v is not between the wings inside the lot %v", pad, shop.Lot)
	}
	// Both ends of the bay open onto a street.
	if !s.city.fits(padX, float64(lotMinY)-30) || !s.city.fits(padX, float64(lotMaxY)+30) {
		t.Error("the bay does not open onto the streets")
	}
}

func TestDamagedCarIsRepairedForFifty(t *testing.T) {
	t.Parallel()

	s := New()
	intoBay(t, s, 60, 20)
	s.coins = 120

	s.Step(Input{})
	start := s.car // Where it comes to rest in the bay.
	if len(s.Purchases()) != 1 || s.Purchases()[0].Item != PurchaseRepair || s.Purchases()[0].Cost != RepairCost {
		t.Fatalf("purchases %+v, want one repair costing %d", s.Purchases(), RepairCost)
	}
	if s.Coins() != 120-RepairCost {
		t.Errorf("wallet %d, want %d", s.Coins(), 120-RepairCost)
	}
	if progress, active := s.Repairing(); !active || progress > 0.1 {
		t.Errorf("repairing %v at progress %.2f, want the work just under way", active, progress)
	}

	repairs := 0
	for tick := range 3 * TicksPerSecond {
		_, held := s.Repairing()
		s.Step(Input{Throttle: 1, Use: held}) // The controls are dead while the car is on the ramp.
		repairs += len(s.Repairs())
		if _, active := s.Repairing(); active {
			if s.car.X != start.X || s.car.Y != start.Y || s.car.Speed != 0 || s.OnFoot() {
				t.Fatalf("tick %d: the car moved or the driver got out while held in the bay", tick)
			}
		}
		if len(s.Purchases()) != 0 {
			t.Fatal("the shop charged twice")
		}
	}
	if repairs != 1 {
		t.Errorf("%d repairs reported, want 1", repairs)
	}
	if s.CarHealth() != MaxHealth {
		t.Errorf("health %.0f after the repair, want %v", s.CarHealth(), MaxHealth)
	}
	if s.Coins() != 120-RepairCost {
		t.Errorf("wallet %d at the end, want only one charge", s.Coins())
	}
	if s.car.Speed <= 0 {
		t.Error("the controls should work again once the car is out of the bay")
	}
}

func TestRepairTakesAboutAsLongAsAdvertised(t *testing.T) {
	t.Parallel()

	s := New()
	intoBay(t, s, 30, 0)
	s.coins = 50
	done := -1
	for tick := range 4 * TicksPerSecond {
		s.Step(Input{})
		if len(s.Repairs()) > 0 {
			done = tick
		}
	}
	if want := int(repairSeconds * TicksPerSecond); done < want-2 || done > want+2 {
		t.Errorf("repair finished on tick %d, want about %d", done, want)
	}
}

func TestUndamagedCarsPassThroughForFree(t *testing.T) {
	t.Parallel()

	s := New()
	intoBay(t, s, 0, 10)
	s.coins = 100
	for range TicksPerSecond {
		s.Step(Input{})
	}
	if s.Coins() != 100 || len(s.Repairs()) != 0 {
		t.Errorf("a pristine car was charged: wallet %d", s.Coins())
	}
	if s.RepairOffer() != OfferNotNeeded {
		t.Errorf("offer %v, want it to say there is nothing to repair", s.RepairOffer())
	}
}

func TestRepairNeedsTheMoney(t *testing.T) {
	t.Parallel()

	s := New()
	intoBay(t, s, 60, 5)
	s.coins = RepairCost - 1
	s.Step(Input{})
	if s.Coins() != RepairCost-1 || s.CarHealth() == MaxHealth {
		t.Fatal("a car was repaired without the full price being paid")
	}
	if _, active := s.Repairing(); active {
		t.Error("a repair started without payment")
	}
	if s.RepairOffer() != OfferTooPoor {
		t.Errorf("offer %v, want it to say the wallet is short", s.RepairOffer())
	}

	s.coins = RepairCost
	if s.RepairOffer() != OfferReady {
		t.Errorf("offer %v with enough coins, want ready", s.RepairOffer())
	}
	s.Step(Input{})
	if s.Coins() != 0 {
		t.Errorf("wallet %d, want the last %d coins spent", s.Coins(), RepairCost)
	}
}

func TestSpeedingThroughTheBayDoesNothing(t *testing.T) {
	t.Parallel()

	s := New()
	intoBay(t, s, 60, 100)
	s.coins = 100
	s.Step(Input{})
	if s.Coins() != 100 {
		t.Error("a car doing 100 px/s was held and charged")
	}
	if s.RepairOffer() != OfferReady {
		t.Errorf("offer %v, want ready so the driver is told to stop", s.RepairOffer())
	}
}

func TestRepairPutsOutAFireAndHoldsOffTheExplosion(t *testing.T) {
	t.Parallel()

	s := New()
	intoBay(t, s, MaxHealth, 0)
	s.carFire = burnSeconds - 1.0 // A second from exploding: longer than the repair takes only if the fire is held off.
	s.coins = 100
	for range 3 * TicksPerSecond {
		s.Step(Input{})
		if len(s.Explosions()) > 0 {
			t.Fatal("the car blew up in the repair bay")
		}
	}
	if _, burning := s.CarBurning(); burning || s.CarHealth() != MaxHealth {
		t.Errorf("burning %v, health %.0f: the repair should leave a sound, cool car", burning, s.CarHealth())
	}
	if wasted, _ := s.Wasted(); wasted {
		t.Error("the driver died in the repair bay")
	}
}

func TestRepairOfferDependsOnDistanceAndTheDriver(t *testing.T) {
	t.Parallel()

	s := New()
	_, _, _, x, y := shopBay(t, s)
	s.coins = 100
	s.carDamage = 50

	s.car = Car{X: x, Y: y - repairNear - 20}
	if s.RepairOffer() != OfferNone {
		t.Error("an offer far from the shop")
	}
	s.car = Car{X: x, Y: y - repairNear + 20}
	if s.RepairOffer() != OfferReady {
		t.Errorf("offer %v near the shop, want ready", s.RepairOffer())
	}
	s.standing(x, y)
	if s.RepairOffer() != OfferNone {
		t.Error("the shop only serves drivers, not pedestrians")
	}
}

func TestShopEventsAreClearedEachTickAndByReset(t *testing.T) {
	t.Parallel()

	s := New()
	intoBay(t, s, 40, 0)
	s.coins = 60
	s.Step(Input{})
	if len(s.Purchases()) != 1 {
		t.Fatal("no purchase to clear")
	}
	s.Step(Input{})
	if len(s.Purchases()) != 0 {
		t.Error("the purchase lingered into the next tick")
	}
	s.Reset()
	if _, active := s.Repairing(); active || len(s.Purchases()) != 0 || len(s.Repairs()) != 0 {
		t.Error("Reset left a repair running")
	}
}
