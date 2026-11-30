package drive

import (
	"fmt"
	"math"
)

// Weapon is something the player can carry and fire. The zero value is bare fists, which do not shoot.
type Weapon int

const (
	WeaponNone Weapon = iota
	WeaponPistol
	WeaponSMG
	WeaponShotgun
	weaponKinds
)

// Weapons lists the weapons a shop sells, cheapest first.
var Weapons = [...]Weapon{WeaponPistol, WeaponSMG, WeaponShotgun}

type weaponSpec struct {
	name      string
	price     int     // To buy the weapon, with a first magazine.
	ammoPack  int     // Rounds in a pack of ammunition.
	ammoPrice int     // What a pack costs.
	interval  float64 // Seconds between shots.
	damage    float64 // Per round.
	pellets   int     // Rounds fired at once.
	spread    float64 // Radians the rounds are scattered over, either side of where the weapon points.
	speed     float64 // Round speed in pixels per second.
	reach     float64 // How far a round flies before it drops, in pixels.
	auto      bool    // Keeps firing while the trigger is held.
}

var weaponSpecs = [weaponKinds]weaponSpec{
	WeaponNone:    {name: "FISTS"},
	WeaponPistol:  {name: "PISTOL", price: 150, ammoPack: 24, ammoPrice: 30, interval: 0.28, damage: 34, pellets: 1, spread: 0.03, speed: 430, reach: 280},
	WeaponSMG:     {name: "SMG", price: 400, ammoPack: 60, ammoPrice: 60, interval: 0.09, damage: 15, pellets: 1, spread: 0.09, speed: 460, reach: 260, auto: true},
	WeaponShotgun: {name: "SHOTGUN", price: 600, ammoPack: 12, ammoPrice: 60, interval: 0.8, damage: 14, pellets: 6, spread: 0.24, speed: 380, reach: 150},
}

const (
	maxAmmo = 240
	// muzzleReach is how far in front of the walker a round starts.
	muzzleReach = 6.0
	// gunfireAlarm is how far a gunshot frightens pedestrians.
	gunfireAlarm = 110.0
)

func (w Weapon) valid() bool { return w >= 0 && w < weaponKinds }

// Name is the weapon's name as the HUD shows it.
func (w Weapon) Name() string {
	if !w.valid() {
		return ""
	}
	return weaponSpecs[w].name
}

// Price is what the shop charges for the weapon.
func (w Weapon) Price() int {
	if !w.valid() {
		return 0
	}
	return weaponSpecs[w].price
}

// AmmoPack is how many rounds a pack of ammunition for the weapon holds.
func (w Weapon) AmmoPack() int {
	if !w.valid() {
		return 0
	}
	return weaponSpecs[w].ammoPack
}

// AmmoPrice is what a pack of ammunition for the weapon costs.
func (w Weapon) AmmoPrice() int {
	if !w.valid() {
		return 0
	}
	return weaponSpecs[w].ammoPrice
}

// Blurb is a short description of how the weapon fires, for the shop.
func (w Weapon) Blurb() string {
	if !w.valid() || w == WeaponNone {
		return ""
	}
	spec := weaponSpecs[w]
	switch {
	case spec.pellets > 1:
		return fmt.Sprintf("%d PELLETS", spec.pellets)
	case spec.auto:
		return "FULL AUTO"
	default:
		return "SEMI-AUTO"
	}
}

// Shot is a weapon being fired: where the muzzle flash is and which way the weapon points.
type Shot struct {
	X, Y, Angle float64
	Cop         bool
	Weapon      Weapon
}

// Weapon returns what the player is holding.
func (s *Simulation) Weapon() Weapon { return s.weapon }

// Owns reports whether the player has bought a weapon.
func (s *Simulation) Owns(w Weapon) bool { return w.valid() && (w == WeaponNone || s.owned[w]) }

// Ammo returns the rounds the player has for a weapon.
func (s *Simulation) Ammo(w Weapon) int {
	if !w.valid() {
		return 0
	}
	return s.ammo[w]
}

// Shots returns the weapons fired during the latest Step. The slice is only valid until the next Step.
func (s *Simulation) Shots() []Shot { return s.shots }

// ClearInventory takes away every weapon and every round, for a brand new game.
func (s *Simulation) ClearInventory() {
	s.owned = [weaponKinds]bool{}
	s.ammo = [weaponKinds]int{}
	s.weapon = WeaponNone
}

// cycleWeapon moves to the next (or previous) weapon the player owns, with fists in the rotation.
func (s *Simulation) cycleWeapon(direction int) {
	for step := 1; step <= int(weaponKinds); step++ {
		next := Weapon(((int(s.weapon)+direction*step)%int(weaponKinds) + int(weaponKinds)) % int(weaponKinds))
		if s.Owns(next) {
			s.weapon = next
			return
		}
	}
}

// stepWeapons applies the weapon keys and fires when the trigger is pulled. Weapons are only used on foot.
func (s *Simulation) stepWeapons(input Input) {
	if input.Select != WeaponNone && s.Owns(input.Select) {
		s.weapon = input.Select
	}
	if input.NextWeapon {
		s.cycleWeapon(1)
	}
	s.cooldown = math.Max(0, s.cooldown-stepSeconds)
	pulled := input.Fire && !s.triggerHeld
	s.triggerHeld = input.Fire

	if !s.onFoot || s.weapon == WeaponNone || s.cooldown > 0 || s.ammo[s.weapon] <= 0 {
		return
	}
	spec := weaponSpecs[s.weapon]
	if !pulled && !(spec.auto && input.Fire) {
		return
	}
	s.fire(spec)
}

// fire sends a weapon's rounds from the walker's hands in the direction they face.
func (s *Simulation) fire(spec weaponSpec) {
	s.ammo[s.weapon]--
	s.cooldown = spec.interval
	sin, cos := math.Sincos(s.walker.Heading)
	x, y := s.walker.X+cos*muzzleReach, s.walker.Y+sin*muzzleReach
	for range spec.pellets {
		angle := s.walker.Heading + (s.combatRng.Float64()*2-1)*spec.spread
		s.spawnBullet(x, y, angle, spec.speed, spec.damage, spec.reach, false)
	}
	s.shots = append(s.shots, Shot{X: x, Y: y, Angle: s.walker.Heading})
	s.alarmPedestrians(x, y)
	s.commit(CrimeShot)
}

// alarmPedestrians sends everyone near a gunshot running.
func (s *Simulation) alarmPedestrians(x, y float64) {
	for i := range s.peds {
		ped := &s.peds[i]
		if ped.State == PedWalking && !ped.Escort && math.Hypot(ped.X-x, ped.Y-y) < gunfireAlarm {
			ped.State, ped.timer = PedFleeing, pedFleeSeconds
		}
	}
}
