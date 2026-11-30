package drive

import (
	"math"
	"slices"
	"testing"
)

func TestCrashingIntoACarPaysByHowHardYouHit(t *testing.T) {
	t.Parallel()

	s := New()
	target := s.parked[0]
	s.car = Car{X: target.X - 45, Y: target.Y, Speed: 100}
	var payouts []Payout
	var impact Impact
	for range 60 {
		s.Step(Input{Throttle: 1})
		payouts = append(payouts, s.Payouts()...)
		if len(s.Impacts()) > 0 {
			impact = s.Impacts()[0]
		}
	}
	if len(payouts) != 1 {
		t.Fatalf("%d payouts for one crash, want 1", len(payouts))
	}
	want := crashPayout(impact.Speed)
	if payouts[0].Kind != PayoutCrash || payouts[0].Amount != want || s.Coins() != want {
		t.Errorf("payout %+v, wallet %d; want a crash paying %d", payouts[0], s.Coins(), want)
	}
	if math.Hypot(payouts[0].X-impact.X, payouts[0].Y-impact.Y) > 1e-9 {
		t.Errorf("payout at (%.1f, %.1f), want it where the bumper met the car (%.1f, %.1f)", payouts[0].X, payouts[0].Y, impact.X, impact.Y)
	}
	if want < 20 {
		t.Errorf("a crash at %.0f px/s paid only %d", impact.Speed, want)
	}
}

func TestHarderCrashesPayMore(t *testing.T) {
	t.Parallel()

	if crashPayout(40) >= crashPayout(120) {
		t.Error("a faster crash should pay more")
	}
	if crashPayout(impactMinSpeed) < crashPayoutMin {
		t.Errorf("even the gentlest crash that counts should pay at least %d", crashPayoutMin)
	}
}

func TestWallsAndGentleBumpsPayNothing(t *testing.T) {
	t.Parallel()

	s := New()
	emptyStreet(s)
	x, y := wallAhead(s)
	s.car = Car{X: x, Y: y, Speed: MaxSpeed}
	for range 90 {
		s.Step(Input{Throttle: 1})
	}
	if s.Coins() != 0 {
		t.Errorf("crashing into a wall earned %d coins: only other cars pay", s.Coins())
	}

	s = New()
	target := s.parked[0]
	s.car = Car{X: target.X - 14, Y: target.Y, Speed: 12}
	for range 60 {
		s.Step(Input{})
	}
	if s.Coins() != 0 {
		t.Errorf("nudging a car at a crawl earned %d coins", s.Coins())
	}
}

func TestKnockingDownAPedestrianPays(t *testing.T) {
	t.Parallel()

	s := New()
	s.car = Car{X: 384, Y: 544, Speed: 60}
	s.peds = []Pedestrian{{X: 392, Y: 544, State: PedWalking}}
	s.Step(Input{Throttle: 1})

	if s.Coins() != hitPayout || len(s.Payouts()) != 1 || s.Payouts()[0].Kind != PayoutHit {
		t.Fatalf("wallet %d, payouts %+v; want one hit worth %d", s.Coins(), s.Payouts(), hitPayout)
	}
	if p := s.Payouts()[0]; math.Abs(p.X-s.peds[0].X) > 1e-9 || math.Abs(p.Y-s.peds[0].Y) > 1e-9 {
		t.Errorf("payout at (%.1f, %.1f) but the pedestrian landed at (%.1f, %.1f)", p.X, p.Y, s.peds[0].X, s.peds[0].Y)
	}
	s.Step(Input{})
	if len(s.Payouts()) != 0 {
		t.Error("the payout lingered into the next tick")
	}
}

func TestStealingAnOccupiedCarPaysButYourOwnDoesNot(t *testing.T) {
	t.Parallel()

	s := New()
	emptyStreet(s)
	s.parked = []Vehicle{{X: 500, Y: 500}, {X: 700, Y: 500, Empty: true}}

	x, y := doorSpot(500, 500, 0, -1)
	s.standing(x, y)
	s.Step(Input{Use: true})
	if s.Coins() != carjackPayout || len(s.Payouts()) != 1 || s.Payouts()[0].Kind != PayoutCarjack {
		t.Fatalf("wallet %d, payouts %+v; want one carjack worth %d", s.Coins(), s.Payouts(), carjackPayout)
	}

	coins := s.Coins()
	s.Reset()
	s.parked = []Vehicle{{X: 700, Y: 500, Empty: true}}
	x, y = doorSpot(700, 500, 0, -1)
	s.standing(x, y)
	s.Step(Input{Use: true})
	if s.OnFoot() || s.Coins() != coins {
		t.Errorf("taking an empty car left on foot=%v with %d coins, want driving and still %d", s.OnFoot(), s.Coins(), coins)
	}
}

func TestComboBuildsAMultiplierThatLapses(t *testing.T) {
	t.Parallel()

	s := New()
	var got []int
	for range 7 {
		before := s.Coins()
		s.award(PayoutHit, 10, 0, 0)
		got = append(got, s.Coins()-before)
	}
	if want := []int{10, 10, 20, 20, 30, 30, 40}; !slices.Equal(got, want) {
		t.Fatalf("payouts %v, want %v: the multiplier grows every second earning up to x%d", got, want, maxMultiplier)
	}
	if multiplier, left := s.Combo(); multiplier != maxMultiplier || math.Abs(left-comboSeconds) > 1e-9 {
		t.Errorf("combo reads x%d with %.2f s left, want x%d with %.0f", multiplier, left, maxMultiplier, comboSeconds)
	}

	s.ticks(comboSeconds - 0.5)
	if multiplier, left := s.Combo(); multiplier != maxMultiplier || left <= 0 || left > 0.6 {
		t.Errorf("after %.1f s the combo reads x%d with %.2f s left, want it nearly out", comboSeconds-0.5, multiplier, left)
	}
	before := s.Coins()
	s.award(PayoutHit, 10, 0, 0)
	if s.Coins()-before != 40 {
		t.Error("earning inside the window should have kept the combo going")
	}

	s.ticks(comboSeconds + 0.5)
	if multiplier, left := s.Combo(); multiplier != 1 || left != 0 {
		t.Errorf("combo reads x%d with %v s left after it lapsed, want x1 and 0", multiplier, left)
	}
	before = s.Coins()
	s.award(PayoutHit, 10, 0, 0)
	if s.Coins()-before != 10 {
		t.Error("the first earning after a lapse should pay face value again")
	}
}

func TestPayoutReportsTheMultiplier(t *testing.T) {
	t.Parallel()

	s := New()
	for range 3 {
		s.award(PayoutCrash, 5, 1, 2)
	}
	last := s.Payouts()[len(s.Payouts())-1]
	if last.Multiplier != 2 || last.Amount != 10 || last.X != 1 || last.Y != 2 {
		t.Errorf("third payout %+v, want x2 worth 10 at (1, 2)", last)
	}
}

func TestSpendingCoins(t *testing.T) {
	t.Parallel()

	s := New()
	s.coins = 100
	if !s.SpendCoins(30) || s.Coins() != 70 {
		t.Fatalf("spending 30 of 100 left %d", s.Coins())
	}
	if s.SpendCoins(71) || s.Coins() != 70 {
		t.Errorf("spending more than the wallet holds took money: %d left", s.Coins())
	}
	if s.SpendCoins(-5) || s.Coins() != 70 {
		t.Error("a negative price must not pay the player")
	}
	if !s.SpendCoins(70) || s.Coins() != 0 {
		t.Error("spending the exact balance should empty the wallet")
	}
	if !s.SpendCoins(0) {
		t.Error("something free should always be affordable")
	}
}

func TestWalletSurvivesResetButNotANewGame(t *testing.T) {
	t.Parallel()

	s := New()
	s.award(PayoutHit, 10, 0, 0)
	s.award(PayoutHit, 10, 0, 0)
	s.Reset()
	if s.Coins() != 20 {
		t.Errorf("Reset left %d coins, want the wallet kept", s.Coins())
	}
	if multiplier, left := s.Combo(); multiplier != 1 || left != 0 || len(s.Payouts()) != 0 {
		t.Error("Reset should end the combo and clear pending payouts")
	}

	s.award(PayoutHit, 10, 0, 0)
	s.ClearWallet()
	if s.Coins() != 0 {
		t.Errorf("ClearWallet left %d coins", s.Coins())
	}
	if _, left := s.Combo(); left != 0 {
		t.Error("a new game should not inherit a combo")
	}
}

func TestEarnedCountsEverythingMadeEvenOnceSpent(t *testing.T) {
	t.Parallel()

	s := New()
	s.award(PayoutCrash, 40, 0, 0)
	s.award(PayoutHit, 10, 0, 0) // The combo doubles this.
	earned := s.Earned()
	if earned != s.Coins() || earned < 50 {
		t.Fatalf("earned %d with %d in the wallet after two awards, want them equal and at least 50", earned, s.Coins())
	}
	if !s.SpendCoins(30) {
		t.Fatal("could not spend 30")
	}
	if s.Earned() != earned || s.Coins() != earned-30 {
		t.Errorf("spending changed what was earned: earned %d, wallet %d", s.Earned(), s.Coins())
	}
	s.loot = []Loot{LootWatches}
	s.sellLoot(0, 0)
	if s.Earned() != earned+LootWatches.Value() {
		t.Errorf("earned %d after selling loot worth %d, want %d", s.Earned(), LootWatches.Value(), earned+LootWatches.Value())
	}
}

func TestALifeStartsAfresh(t *testing.T) {
	t.Parallel()

	s := New()
	s.award(PayoutCrash, 40, 0, 0)
	coins := s.Coins()
	s.StartLife()
	if s.Earned() != 0 || s.Coins() != coins {
		t.Errorf("a new life left earned %d and wallet %d, want 0 and the wallet kept at %d", s.Earned(), s.Coins(), coins)
	}
	s.Reset()
	s.award(PayoutCrash, 5, 0, 0)
	s.Reset()
	if s.Earned() == 0 {
		t.Error("resetting the city wiped what this life has earned")
	}
	s.ClearWallet()
	if s.Earned() != 0 || s.Coins() != 0 {
		t.Errorf("a brand new game left earned %d and wallet %d", s.Earned(), s.Coins())
	}
}
