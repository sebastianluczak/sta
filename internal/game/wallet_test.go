package game

import (
	"math"
	"testing"

	"github.com/sabre-internal/personal.sebastian-luczak1-ctr/sta/internal/drive"
)

func TestFormatCoins(t *testing.T) {
	t.Parallel()

	cases := map[int]string{0: "0", 7: "7", 999: "999", 1000: "1,000", 12345: "12,345", 1234567: "1,234,567", -4500: "-4,500"}
	for n, want := range cases {
		if got := formatCoins(n); got != want {
			t.Errorf("formatCoins(%d) = %q, want %q", n, got, want)
		}
	}
}

func TestBalanceCountsUpAndDown(t *testing.T) {
	t.Parallel()

	var w walletDisplay
	previous := 0
	for tick := range 200 {
		w.step(1000)
		if w.balance() < previous {
			t.Fatalf("tick %d: the balance fell from %d to %d while counting up", tick, previous, w.balance())
		}
		previous = w.balance()
	}
	if w.balance() != 1000 {
		t.Fatalf("balance %d after counting up, want 1000", w.balance())
	}
	for range 200 {
		w.step(250)
	}
	if w.balance() != 250 {
		t.Errorf("balance %d after spending down, want 250", w.balance())
	}

	w = walletDisplay{}
	w.step(1000)
	if got := w.balance(); got <= 0 || got >= 1000 {
		t.Errorf("one tick showed %d, want the count to be under way and not jump", got)
	}
}

func TestPayoutsFlashAndFloatThenExpire(t *testing.T) {
	t.Parallel()

	var w walletDisplay
	w.payout(drive.Payout{Kind: drive.PayoutCrash, Amount: 45, Multiplier: 3, X: 10, Y: 20})
	if w.flash != 1 || len(w.popups) != 1 {
		t.Fatalf("flash %v with %d popups after a payout, want a flash and one popup", w.flash, len(w.popups))
	}
	if p := w.popups[0]; p.amount != 45 || p.multiplier != 3 || p.kind != drive.PayoutCrash || p.x != 10 || p.y != 20 {
		t.Errorf("popup %+v does not match the payout", p)
	}

	for range int(popupSeconds*drive.TicksPerSecond) - 2 {
		w.step(45)
	}
	if len(w.popups) != 1 {
		t.Fatal("the popup vanished early")
	}
	for range 5 {
		w.step(45)
	}
	if len(w.popups) != 0 {
		t.Error("the popup outlived its time")
	}
	if w.flash != 0 {
		t.Errorf("flash still %v, want it faded", w.flash)
	}
}

func TestPopupsAreCapped(t *testing.T) {
	t.Parallel()

	var w walletDisplay
	for i := range 3 * maxPopups {
		w.payout(drive.Payout{Amount: i + 1})
	}
	if len(w.popups) != maxPopups {
		t.Fatalf("%d popups, want at most %d", len(w.popups), maxPopups)
	}
	if w.popups[len(w.popups)-1].amount != 3*maxPopups {
		t.Error("the newest popups should be the ones kept")
	}
}

func TestPopupFadesAndFloats(t *testing.T) {
	t.Parallel()

	if popupAlpha(0) != 1 || popupAlpha(popupSeconds*0.5) != 1 {
		t.Error("a popup should be solid for most of its life")
	}
	if popupAlpha(popupSeconds) != 0 || popupAlpha(popupSeconds*2) != 0 {
		t.Error("a popup should be gone at the end of its time")
	}
	previousAlpha, previousLift := 1.0, 0.0
	for age := 0.0; age <= popupSeconds; age += 0.02 {
		if a := popupAlpha(age); a > previousAlpha+1e-12 {
			t.Fatalf("alpha rose at %.2f s", age)
		} else {
			previousAlpha = a
		}
		if l := popupLift(age); l < previousLift-1e-12 || l > popupRise+1e-9 {
			t.Fatalf("lift %.2f at %.2f s should rise steadily to %v at most", l, age, popupRise)
		} else {
			previousLift = l
		}
	}
	if math.Abs(popupLift(popupSeconds)-popupRise) > 1e-9 {
		t.Error("a popup should end its life at the full height")
	}
	if popupLift(popupSeconds*0.35) < popupRise/2 {
		t.Error("a popup should rise quickly at first and then settle")
	}
}

func TestPayoutLabels(t *testing.T) {
	t.Parallel()

	cases := map[drive.PayoutKind]string{drive.PayoutCrash: "CRASH", drive.PayoutHit: "HIT", drive.PayoutCarjack: "CARJACK", 0: ""}
	for kind, want := range cases {
		if got := payoutLabel(kind); got != want {
			t.Errorf("payoutLabel(%d) = %q, want %q", kind, got, want)
		}
	}
}

func TestDyingKeepsTheWalletButANewGameEmptiesIt(t *testing.T) {
	t.Parallel()

	g := &Game{sim: drive.New(), sparks: newSparkShower()}
	car := g.sim.Car()
	ped := &g.sim.Pedestrians()[0]
	for range 60 {
		ped.X, ped.Y, ped.State = car.X+10, car.Y, drive.PedWalking
		g.sim.Step(drive.Input{Throttle: 1})
		car = g.sim.Car()
		if g.sim.Coins() > 0 {
			break
		}
	}
	earned := g.sim.Coins()
	if earned == 0 {
		t.Fatal("could not earn any coins to test with")
	}

	g.startGame(true)
	if g.sim.Coins() != earned || g.wallet.balance() != earned {
		t.Errorf("after dying: wallet %d, display %d; want %d kept", g.sim.Coins(), g.wallet.balance(), earned)
	}
	g.startNewGame()
	if g.sim.Coins() != 0 || g.wallet.balance() != 0 || len(g.wallet.popups) != 0 {
		t.Errorf("after a new game: wallet %d, display %d, popups %d; want it all empty", g.sim.Coins(), g.wallet.balance(), len(g.wallet.popups))
	}
}
