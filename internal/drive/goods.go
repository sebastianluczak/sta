package drive

import (
	"fmt"
	"math"
)

// Goods is something on a shelf or a menu that the player can buy and use on the spot. Everything but ammunition
// heals; ammunition fills the weapon in hand.
type Goods int

const (
	GoodsSnack Goods = iota + 1
	GoodsSoda
	GoodsMedkit
	GoodsCoffee
	GoodsCake
	GoodsBeer
	GoodsAmmo
	goodsKinds
)

type goodsSpec struct {
	name  string
	price int
	heal  float64 // Health restored, out of MaxHP.
}

var goodsSpecs = [goodsKinds]goodsSpec{
	GoodsSnack:  {name: "SNACK", price: 6, heal: 12},
	GoodsSoda:   {name: "SODA", price: 4, heal: 8},
	GoodsMedkit: {name: "MEDKIT", price: 35, heal: 60},
	GoodsCoffee: {name: "COFFEE", price: 5, heal: 10},
	GoodsCake:   {name: "CAKE", price: 9, heal: 20},
	GoodsBeer:   {name: "BEER", price: 8, heal: 6},
	GoodsAmmo:   {name: "AMMO"},
}

func (g Goods) valid() bool { return g > 0 && g < goodsKinds }

// Name is what the goods are called on a shelf label, a menu and a purchase popup.
func (g Goods) Name() string {
	if !g.valid() {
		return ""
	}
	return goodsSpecs[g].name
}

// Heal is how much health the goods restore.
func (g Goods) Heal() float64 {
	if !g.valid() {
		return 0
	}
	return goodsSpecs[g].heal
}

// Price is what the goods cost. Ammunition costs whatever a pack for the weapon in hand does: see Simulation.PriceOf.
func (g Goods) Price() int {
	if !g.valid() {
		return 0
	}
	return goodsSpecs[g].price
}

// Blurb is a short description for a menu.
func (g Goods) Blurb() string {
	if heal := g.Heal(); heal > 0 {
		return fmt.Sprintf("+%d HEALTH", int(heal))
	}
	return ""
}

// PriceOf is what a shelf or a menu charges for the goods right now: ammunition is priced by the weapon in hand.
func (s *Simulation) PriceOf(g Goods) int {
	if g == GoodsAmmo {
		return s.weapon.AmmoPrice()
	}
	return g.Price()
}

// GoodsCargo is what is stacked on a warehouse's racks: not for sale, only there to look at.
const GoodsCargo Goods = 100

// Heal is health the player has just got back, and where, for the game to show.
type Heal struct {
	X, Y   float64
	Amount float64
}

// Heals returns the health restored during the latest Step. The slice is only valid until the next Step.
func (s *Simulation) Heals() []Heal { return s.heals }

// Said is something spoken, or a shop's refusal, shown over a head for a few seconds.
type Said struct {
	X, Y float64
	Text string
	Bad  bool // A refusal rather than chat.
	Left float64
}

const (
	saidSeconds = 2.6
	maxSaid     = 3
)

// Said returns what is being said right now, oldest first. The slice is only valid until the next Step.
func (s *Simulation) Said() []Said { return s.said }

// say shows a line over a head, replacing the oldest if too many are up.
func (s *Simulation) say(x, y float64, text string, bad bool) {
	s.said = append(s.said, Said{X: x, Y: y, Text: text, Bad: bad, Left: saidSeconds})
	if extra := len(s.said) - maxSaid; extra > 0 {
		s.said = s.said[extra:]
	}
}

func (s *Simulation) stepSaid() {
	live := s.said[:0]
	for _, line := range s.said {
		if line.Left -= stepSeconds; line.Left > 0 {
			live = append(live, line)
		}
	}
	s.said = live
}

// Message is what a shopkeeper says about a sale, and whether it went through.
func (r BuyResult) Message() (text string, ok bool) {
	switch r {
	case BuyOK:
		return "SOLD!", true
	case BuyTooPoor:
		return "NOT ENOUGH COINS", false
	case BuyWanted:
		return "NOT TO YOU. THE COPS ARE AFTER YOU", false
	case BuyFull:
		return "YOU CANNOT CARRY ANY MORE", false
	case BuyHealthy:
		return "YOU ARE NOT HURT", false
	case BuyNoWeapon:
		return "YOU HAVE NO WEAPON", false
	case BuyArmed:
		return "PUT THE GUN AWAY FIRST", false
	default:
		return "COME BACK TO THE COUNTER", false
	}
}

// sellGoods charges for goods and puts them to use: healing the player, or filling the weapon in hand.
func (s *Simulation) sellGoods(g Goods) BuyResult {
	x, y := s.walker.X, s.walker.Y
	if g == GoodsAmmo {
		weapon := s.weapon
		switch {
		case weapon == WeaponNone || !s.owned[weapon]:
			return BuyNoWeapon
		case s.ammo[weapon] >= maxAmmo:
			return BuyFull
		case !s.charge(PurchaseAmmo, weapon.AmmoPrice(), x, y):
			return BuyTooPoor
		}
		s.ammo[weapon] = min(maxAmmo, s.ammo[weapon]+weapon.AmmoPack())
		return BuyOK
	}
	if !g.valid() {
		return BuyNoSuchItem
	}
	if s.hp >= MaxHP {
		return BuyHealthy
	}
	if !s.charge(PurchaseGoods, g.Price(), x, y) {
		return BuyTooPoor
	}
	s.purchases[len(s.purchases)-1].Goods = g
	before := s.hp
	s.hp = min(MaxHP, s.hp+g.Heal())
	s.heals = append(s.heals, Heal{X: x, Y: y, Amount: s.hp - before})
	s.say(x, y, fmt.Sprintf("+%d HEALTH", int(math.Round(s.hp-before))), false)
	return BuyOK
}
