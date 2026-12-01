package drive

import (
	"image"
	"math"
	"testing"
)

func enterBank(t *testing.T, s *Simulation) (int, Interior) {
	t.Helper()
	for i, in := range s.city.Interiors {
		if in.Kind == InteriorBank {
			door := in.frontDoorInside()
			stepInside(s, float64(door.X), float64(door.Y))
			return i, in
		}
	}
	t.Fatal("no bank in the city")
	return 0, Interior{}
}

func TestBanksHaveReachableVaultsAndArmedShifts(t *testing.T) {
	t.Parallel()

	s := New()
	found := 0
	for _, in := range s.city.Interiors {
		if in.Kind != InteriorBank {
			continue
		}
		found++
		if countKind(in.Furniture, FurnitureVault) != 1 || !in.wellFormed() {
			t.Fatalf("bank %v has no reachable vault or floor", in.Building)
		}
		seen := in.grid.flood(in.frontDoorInside())
		for _, f := range in.Furniture {
			if f.Kind != FurnitureVault {
				continue
			}
			reachable := false
			for y := in.Floor.Min.Y; y < in.Floor.Max.Y; y += gridStep {
				for x := in.Floor.Min.X; x < in.Floor.Max.X; x += gridStep {
					p := image.Pt(x, y)
					if rectGap(float64(x), float64(y), f.Rect) <= lootReach &&
						!in.blocks(float64(x), float64(y), pedRadius) && in.grid.reaches(seen, p) {
						reachable = true
					}
				}
			}
			if !reachable {
				t.Errorf("bank %v vault cannot be reached", in.Building)
			}
		}
		guards := guardsIn(in.Occupants)
		if len(guards) != bankGuards {
			t.Fatalf("bank %v has %d guards", in.Building, len(guards))
		}
		for _, guard := range guards {
			if guard.Weapon != WeaponSMG {
				t.Errorf("bank guard has weapon %v", guard.Weapon)
			}
		}
	}
	if found != len(banks) {
		t.Fatalf("found %d banks, want %d", found, len(banks))
	}

	index, in := enterBank(t, s)
	if len(guardsIn(s.Occupants(index))) != bankGuards {
		t.Fatal("wrong day shift")
	}
	// Put the day shift's guard down: a bank's only guard is on day and night, a warehouse's day guards are not.
	for i := range s.crowds[index] {
		guard := &s.crowds[index][i]
		if guard.Role != RoleGuard {
			continue
		}
		if in.Kind == InteriorBank || !guard.night {
			guard.Mood = MoodDown
			break
		}
	}
	s.SetDaytime(false)
	s.ensureCrowd()
	if got := len(guardsIn(s.Occupants(index))); got != bankGuards {
		t.Fatalf("night shift has %d guards", got)
	}
	s.SetDaytime(true)
	s.ensureCrowd()
	down := 0
	for _, guard := range guardsIn(s.Occupants(index)) {
		if guard.Mood == MoodDown {
			down++
		}
	}
	if len(guardsIn(s.Occupants(index))) != bankGuards || down != 1 {
		t.Fatal("day shift did not return with its previous state")
	}
	s.SetDaytime(false)
	s.ensureCrowd()
	s.Reset()
	s.SetDaytime(true)
	index, _ = enterBank(t, s)
	if got := len(guardsIn(s.Occupants(index))); got != bankGuards {
		t.Fatalf("after reset, day shift has %d guards", got)
	}
	s.Reset()
	s.SetDaytime(false)
	index, _ = enterBank(t, s)
	if got := len(guardsIn(s.Occupants(index))); got != bankGuards {
		t.Fatalf("entering at night found %d guards", got)
	}
	s.SetDaytime(true)
	s.ensureCrowd()
	if got := len(guardsIn(s.Occupants(index))); got != bankGuards {
		t.Fatalf("day shift after entering at night has %d guards", got)
	}
}

func TestBankVaultPaysOnceAndRestocks(t *testing.T) {
	t.Parallel()

	s := New()
	index, in := enterBank(t, s)
	piece := -1
	for i, f := range in.Furniture {
		if f.Kind != FurnitureVault {
			continue
		}
		piece = i
		for _, p := range []image.Point{
			{X: f.Rect.Min.X - 5, Y: (f.Rect.Min.Y + f.Rect.Max.Y) / 2},
			{X: f.Rect.Max.X + 5, Y: (f.Rect.Min.Y + f.Rect.Max.Y) / 2},
			{X: (f.Rect.Min.X + f.Rect.Max.X) / 2, Y: f.Rect.Min.Y - 5},
			{X: (f.Rect.Min.X + f.Rect.Max.X) / 2, Y: f.Rect.Max.Y + 5},
		} {
			if p.In(in.Floor) && !in.blocks(float64(p.X), float64(p.Y), pedRadius) &&
				in.grid.reaches(in.grid.flood(in.frontDoorInside()), p) {
				s.standing(float64(p.X), float64(p.Y))
				break
			}
		}
	}
	act, ok := s.Interaction()
	if piece < 0 || !ok || act.Kind != InteractVault || act.Where != piece {
		t.Fatalf("vault interaction: %+v, %v", act, ok)
	}
	s.Step(Input{Use: true})
	if !s.Looted(index, piece) || s.Coins() != bankPayout || s.Earned() != bankPayout {
		t.Fatalf("vault payout: looted=%v coins=%d earned=%d", s.Looted(index, piece), s.Coins(), s.Earned())
	}
	if s.Wanted().Heat < crimeHeat[CrimeBankRobbery] || len(s.Payouts()) != 1 || s.Payouts()[0].Kind != PayoutBank {
		t.Fatal("robbery did not raise heat and report its payout")
	}
	for _, guard := range guardsIn(s.Occupants(index)) {
		if guard.Mood != MoodAlert {
			t.Fatal("vault alarm did not alert guards")
		}
	}
	s.Step(Input{Use: true})
	if s.Coins() != bankPayout {
		t.Fatal("empty vault paid twice")
	}
	s.leftAt[index] = s.clock - warehouseRestock - 1
	s.ensureCrowd()
	if s.Looted(index, piece) || len(guardsIn(s.Occupants(index))) != bankGuards {
		t.Fatal("bank did not restock and replace its guards")
	}
}

func TestBankGuardFiresSMGRounds(t *testing.T) {
	t.Parallel()

	s := New()
	index, _ := enterBank(t, s)
	guard := &s.crowds[index][0]
	s.guardFires(guard)
	if len(s.Shots()) != 1 || s.Shots()[0].Weapon != WeaponSMG || !s.Shots()[0].Cop {
		t.Fatalf("guard shot: %+v", s.Shots())
	}
	if len(s.Bullets()) != 1 || s.Bullets()[0].damage != weaponSpecs[WeaponSMG].damage ||
		math.Abs(guard.fireWait-weaponSpecs[WeaponSMG].interval) > 1e-9 {
		t.Fatal("guard did not use SMG damage and firing rate")
	}
}
