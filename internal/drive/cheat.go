package drive

// god is set by the IDDQD cheat: the player cannot be hurt by gunfire.
// It is a debug aid, cleared on a new game.

// SetGod turns god mode on or off.
func (s *Simulation) SetGod(on bool) { s.god = on }

// God reports whether god mode is on.
func (s *Simulation) God() bool { return s.god }

// GiveArsenal is the IDKFA cheat: every weapon, a full load of ammunition, and
// the heaviest gun in hand.
func (s *Simulation) GiveArsenal() {
	for _, w := range Weapons {
		s.owned[w] = true
		s.ammo[w] = maxAmmo
	}
	s.weapon = WeaponShotgun
	s.cooldown = 0
}
