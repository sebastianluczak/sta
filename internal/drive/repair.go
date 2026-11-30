package drive

import (
	"image"
	"math"
)

const (
	// RepairCost is what the repair shop charges, in STAcoin.
	RepairCost = 50

	repairSeconds  = 1.6  // How long the car is held in the bay.
	repairMaxSpeed = 35.0 // The car must be rolling slower than this in the bay to be repaired.
	repairNear     = 130.0
)

// PurchaseItem is something the player has paid for.
type PurchaseItem int

const (
	PurchaseRepair PurchaseItem = iota + 1
	PurchaseWeapon
	PurchaseAmmo
	PurchaseGoods
)

// Purchase is a charge the player has just paid, and where, for the game to show.
type Purchase struct {
	Item  PurchaseItem
	Goods Goods // For PurchaseGoods, what was bought.
	Cost  int
	X, Y  float64
}

// Repair is a car that has just come out of the repair bay as good as new.
type Repair struct{ X, Y float64 }

// RepairOffer is what the repair shop has to say to a driver nearby.
type RepairOffer int

const (
	OfferNone      RepairOffer = iota // Nowhere near the shop.
	OfferReady                        // Damaged and affordable: stop in the bay.
	OfferNotNeeded                    // Nothing to repair.
	OfferTooPoor                      // Needs repairs but the wallet is short.
	OfferWorking                      // The car is in the bay being repaired.
)

// Purchases returns what the player paid for during the latest Step. The slice is only valid until the next Step.
func (s *Simulation) Purchases() []Purchase { return s.purchases }

// Repairs returns the cars repaired during the latest Step. The slice is only valid until the next Step.
func (s *Simulation) Repairs() []Repair { return s.repairs }

// charge takes a price out of the wallet, if the player can afford it, and reports the purchase.
func (s *Simulation) charge(item PurchaseItem, cost int, x, y float64) bool {
	if !s.SpendCoins(cost) {
		return false
	}
	s.purchases = append(s.purchases, Purchase{Item: item, Cost: cost, X: x, Y: y})
	return true
}

// Repairing reports whether the car is being repaired, and how far along the work is, from 0 to 1.
func (s *Simulation) Repairing() (progress float64, active bool) {
	if s.repairLeft <= 0 {
		return 0, false
	}
	return 1 - s.repairLeft/repairSeconds, true
}

func (s *Simulation) needsRepair() bool { return s.carDamage > 0 || s.carFire > 0 }

// RepairOffer says what the repair shop offers a driver who is near it.
func (s *Simulation) RepairOffer() RepairOffer {
	if s.onFoot || s.wasted || s.city.Repair.Empty() {
		return OfferNone
	}
	pad := s.city.Repair
	centreX, centreY := float64(pad.Min.X+pad.Dx()/2), float64(pad.Min.Y+pad.Dy()/2)
	if math.Hypot(s.car.X-centreX, s.car.Y-centreY) > repairNear {
		return OfferNone
	}
	switch {
	case s.repairLeft > 0:
		return OfferWorking
	case !s.needsRepair():
		return OfferNotNeeded
	case s.coins < RepairCost:
		return OfferTooPoor
	default:
		return OfferReady
	}
}

// stepRepair holds the car in the bay while it is being repaired, and starts a repair for a damaged car that has
// rolled into the bay slowly enough, if the player can pay.
func (s *Simulation) stepRepair() {
	if s.repairLeft > 0 {
		s.car.Speed = 0
		if s.repairLeft -= stepSeconds; s.repairLeft <= 0 {
			s.repairLeft = 0
			s.carDamage, s.carFire = 0, 0
			s.repairs = append(s.repairs, Repair{X: s.car.X, Y: s.car.Y})
		}
		return
	}
	if s.onFoot || s.wasted || s.city.Repair.Empty() || !s.needsRepair() {
		return
	}
	inBay := image.Pt(int(math.Round(s.car.X)), int(math.Round(s.car.Y))).In(s.city.Repair)
	if inBay && math.Abs(s.car.Speed) <= repairMaxSpeed && s.charge(PurchaseRepair, RepairCost, s.car.X, s.car.Y) {
		s.repairLeft = repairSeconds
	}
}
