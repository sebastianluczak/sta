package drive

import "image"

// ItemKind is what a shop item is: a weapon, or ammunition for one the player owns.
type ItemKind int

const (
	ItemWeapon ItemKind = iota + 1
	ItemAmmo
)

// ShopItem is one thing for sale.
type ShopItem struct {
	Kind   ItemKind
	Weapon Weapon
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
)

// ShopNearby reports whether the player is standing at the door of a shop, and which kind.
func (s *Simulation) ShopNearby() (ShopKind, bool) {
	if !s.onFoot || s.wasted || s.busted {
		return 0, false
	}
	at := image.Pt(int(s.walker.X), int(s.walker.Y))
	for _, shop := range s.city.Shops {
		if at.In(shop.Door) {
			return shop.Kind, true
		}
	}
	return 0, false
}

// Stock lists what the gun shop sells: each weapon the player does not own yet and ammunition for each they do.
func (s *Simulation) Stock() []ShopItem {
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

// Buy buys the item at an index in Stock, if the player is at the shop's door and can pay.
func (s *Simulation) Buy(index int) BuyResult {
	if kind, ok := s.ShopNearby(); !ok || kind != ShopGuns {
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
