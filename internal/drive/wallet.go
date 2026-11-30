package drive

import "math"

const (
	crashPayoutPerSpeed = 0.35 // Coins per pixel/second of speed for crashing into another car.
	crashPayoutMin      = 5
	hitPayout           = 10 // For knocking down a pedestrian.
	carjackPayout       = 25 // For taking a car with someone in it.
	comboSeconds        = 4.0
	maxMultiplier       = 4
)

// PayoutKind says what the player did to earn coins.
type PayoutKind int

const (
	PayoutCrash PayoutKind = iota + 1
	PayoutHit
	PayoutCarjack
	PayoutLoot    // Selling stolen goods to the fence.
	PayoutMission // Finishing a job for the phone.
	PayoutBank
)

// Payout is coins the player has just earned, and where, for the game to show.
type Payout struct {
	Kind       PayoutKind
	Amount     int // What was paid, after the combo multiplier.
	Multiplier int
	X, Y       float64
}

// Coins is the player's wallet, in STAcoin.
func (s *Simulation) Coins() int { return s.coins }

// Payouts returns the coins earned during the latest Step. The slice is only valid until the next Step.
func (s *Simulation) Payouts() []Payout { return s.payouts }

// Combo reports the multiplier the next earning would get and how many seconds are left to earn again and keep the
// combo going. With no combo running it is 1 and 0.
func (s *Simulation) Combo() (multiplier int, secondsLeft float64) {
	if s.comboLeft <= 0 {
		return 1, 0
	}
	return comboMultiplier(s.chain), s.comboLeft
}

// Earned is how many coins the player has earned in this life, whatever they have spent since. A life runs from a new
// game or a death to the next death: see StartLife.
func (s *Simulation) Earned() int { return s.earned }

// StartLife begins counting what the player earns afresh. The wallet itself is not touched: it carries on past a death.
func (s *Simulation) StartLife() { s.earned = 0 }

// SpendCoins takes coins out of the wallet and reports whether there were enough; nothing is taken if not. It is how
// shops and repairs will charge the player.
func (s *Simulation) SpendCoins(amount int) bool {
	if amount < 0 || amount > s.coins {
		return false
	}
	s.coins -= amount
	return true
}

// ClearWallet empties the wallet, for a brand new game. Resetting the city keeps it.
func (s *Simulation) ClearWallet() {
	s.coins, s.earned = 0, 0
	s.endCombo()
}

// comboMultiplier is what an earning is multiplied by after a number of earnings in the same combo.
func comboMultiplier(chain int) int { return min(maxMultiplier, 1+chain/2) }

func crashPayout(speed float64) int {
	return max(crashPayoutMin, int(speed*crashPayoutPerSpeed))
}

// award pays the player for something they did, scaled up if they are on a roll, and keeps the combo alive.
func (s *Simulation) award(kind PayoutKind, base int, x, y float64) {
	multiplier := 1
	if s.comboLeft > 0 {
		multiplier = comboMultiplier(s.chain)
		s.chain++
	} else {
		s.chain = 1
	}
	s.comboLeft = comboSeconds
	amount := base * multiplier
	s.coins += amount
	s.earned += amount
	s.payouts = append(s.payouts, Payout{Kind: kind, Amount: amount, Multiplier: multiplier, X: x, Y: y})
}

func (s *Simulation) endCombo() {
	s.chain, s.comboLeft = 0, 0
}

// stepCombo runs the combo's clock down.
func (s *Simulation) stepCombo() {
	if s.comboLeft <= 0 {
		return
	}
	if s.comboLeft = math.Max(0, s.comboLeft-stepSeconds); s.comboLeft == 0 {
		s.endCombo()
	}
}
