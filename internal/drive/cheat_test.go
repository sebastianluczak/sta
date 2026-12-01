package drive

import "testing"

func TestGodModeStopsGunfire(t *testing.T) {
	t.Parallel()

	s := New()
	s.onFoot = true
	s.walker = Walker{X: 100, Y: 100}
	s.hp = MaxHP
	s.SetGod(true)
	if !s.God() {
		t.Fatal("god mode did not turn on")
	}
	// A police round that would hit the player.
	b := &Bullet{X: 100, Y: 100, damage: 50, Cop: true}
	s.copRoundHitsPlayer(b)
	if s.hp != MaxHP {
		t.Errorf("hp fell to %v under god mode, want %v", s.hp, MaxHP)
	}
	if s.wasted {
		t.Error("the player died under god mode")
	}
}

func TestWithoutGodModeGunfireHurts(t *testing.T) {
	t.Parallel()

	s := New()
	s.onFoot = true
	s.walker = Walker{X: 100, Y: 100}
	s.hp = MaxHP
	s.copRoundHitsPlayer(&Bullet{X: 100, Y: 100, damage: 30, Cop: true})
	if s.hp != MaxHP-30 {
		t.Errorf("hp is %v, want %v", s.hp, MaxHP-30)
	}
}

func TestGiveArsenalArmsThePlayer(t *testing.T) {
	t.Parallel()

	s := New()
	s.GiveArsenal()
	for _, w := range Weapons {
		if !s.Owns(w) {
			t.Errorf("does not own %v after IDKFA", w)
		}
		if s.Ammo(w) != maxAmmo {
			t.Errorf("%v has %d rounds, want %d", w, s.Ammo(w), maxAmmo)
		}
	}
	if s.Weapon() != WeaponShotgun {
		t.Errorf("holding %v, want the shotgun", s.Weapon())
	}
}

func TestGodModeClearsOnReset(t *testing.T) {
	t.Parallel()

	s := New()
	s.SetGod(true)
	s.Reset()
	if s.God() {
		t.Error("god mode survived a reset")
	}
}