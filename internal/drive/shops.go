package drive

import "math"

// ItemKind is what a shop item is: a weapon, ammunition for one the player owns, or goods that heal.
type ItemKind int

const (
	ItemWeapon ItemKind = iota + 1
	ItemAmmo
	ItemGoods
)

// ShopItem is one thing for sale.
type ShopItem struct {
	Kind   ItemKind
	Weapon Weapon
	Goods  Goods
	Price  int
	Rounds int // For ammunition, how many rounds the pack holds.
}

// BuyResult is how an attempt to buy something went.
type BuyResult int

const (
	BuyOK BuyResult = iota + 1
	BuyTooPoor
	BuyWanted // The shop will not serve someone the police are after.
	BuyFull   // Carrying all the ammunition allowed.
	BuyNotHere
	BuyNoSuchItem
	BuyHealthy  // Nothing to heal.
	BuyNoWeapon // Ammunition for a weapon the player does not hold.
	BuyArmed    // The shopkeeper will not serve someone pointing a gun.
)

// keeperReach is how far from a shopkeeper the player can be, across the counter, and still be served.
const keeperReach = 20.0

// ShopNearby reports whether the player is standing at a shopkeeper's counter, and which kind of shop it is.
func (s *Simulation) ShopNearby() (ShopKind, bool) {
	if !s.onFoot || s.wasted || s.busted {
		return 0, false
	}
	index, ok := s.Inside()
	if !ok {
		return 0, false
	}
	kind, ok := s.city.Interiors[index].Shop()
	if !ok {
		return 0, false
	}
	for _, o := range s.Occupants(index) {
		if o.Role == RoleKeeper && o.Mood == MoodCalm && math.Hypot(o.X-s.walker.X, o.Y-s.walker.Y) <= keeperReach {
			return kind, true
		}
	}
	return 0, false
}

// Stock lists what the shopkeeper the player is talking to sells. The gun shop offers each weapon the player does not
// own yet and ammunition for each they do; the other shops sell goods.
func (s *Simulation) Stock() []ShopItem {
	kind, ok := s.ShopNearby()
	if !ok {
		return nil
	}
	if kind == ShopGuns {
		items := make([]ShopItem, 0, len(Weapons))
		for _, w := range Weapons {
			if s.owned[w] {
				items = append(items, ShopItem{Kind: ItemAmmo, Weapon: w, Price: w.AmmoPrice(), Rounds: w.AmmoPack()})
			} else {
				items = append(items, ShopItem{Kind: ItemWeapon, Weapon: w, Price: w.Price(), Rounds: w.AmmoPack()})
			}
		}
		return items
	}
	var items []ShopItem
	for _, g := range shopGoods[kind] {
		items = append(items, ShopItem{Kind: ItemGoods, Goods: g, Price: g.Price()})
	}
	if kind == ShopStore && s.weapon != WeaponNone && s.owned[s.weapon] {
		items = append(items, ShopItem{Kind: ItemAmmo, Weapon: s.weapon, Price: s.weapon.AmmoPrice(), Rounds: s.weapon.AmmoPack()})
	}
	return items
}

// shopGoods is what each kind of shop sells besides weapons and ammunition.
var shopGoods = map[ShopKind][]Goods{
	ShopStore: {GoodsSnack, GoodsSoda, GoodsMedkit},
	ShopCafe:  {GoodsCoffee, GoodsCake, GoodsSoda},
	ShopBar:   {GoodsBeer, GoodsSoda, GoodsSnack},
}

// Buy buys the item at an index in Stock, if the player is at a counter and can pay.
func (s *Simulation) Buy(index int) BuyResult {
	if _, ok := s.ShopNearby(); !ok {
		return BuyNotHere
	}
	stock := s.Stock()
	if index < 0 || index >= len(stock) {
		return BuyNoSuchItem
	}
	item := stock[index]
	switch {
	case s.stars() > 0:
		return BuyWanted
	case item.Kind == ItemAmmo && s.ammo[item.Weapon] >= maxAmmo:
		return BuyFull
	}
	if item.Kind == ItemGoods {
		return s.sellGoods(item.Goods)
	}
	purchase := PurchaseAmmo
	if item.Kind == ItemWeapon {
		purchase = PurchaseWeapon
	}
	if !s.charge(purchase, item.Price, s.walker.X, s.walker.Y) {
		return BuyTooPoor
	}
	if item.Kind == ItemWeapon {
		s.owned[item.Weapon] = true
		s.weapon = item.Weapon
	}
	s.ammo[item.Weapon] = min(maxAmmo, s.ammo[item.Weapon]+item.Rounds)
	return BuyOK
}

// Shop reports which kind of shop an interior holds, if it holds one.
func (in Interior) Shop() (ShopKind, bool) {
	switch in.Kind {
	case InteriorGunShop:
		return ShopGuns, true
	case InteriorStore:
		return ShopStore, true
	case InteriorCafe:
		return ShopCafe, true
	case InteriorLounge:
		return ShopBar, true
	}
	return 0, false
}
