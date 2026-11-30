package game

import (
	"fmt"
	"image/color"
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/sebastianluczak/sta/internal/drive"
)

const (
	popupSeconds = 1.4
	popupRise    = 26.0 // World pixels a popup floats up over its life.
	maxPopups    = 24
	countUpRate  = 0.18 // Share of the gap the shown balance closes each tick.
	flashDecay   = 4.0  // Per second.
)

var coinGold = color.RGBA{R: 255, G: 200, B: 60, A: 255}

// payoutPopup is a "+45" floating up from where the player earned coins.
type payoutPopup struct {
	x, y       float64
	amount     int
	multiplier int
	kind       drive.PayoutKind
	age        float64
	spent      bool // Money going out rather than coming in.
	item       drive.PurchaseItem
	goods      drive.Goods // For a purchase of goods, what was bought.
}

// walletDisplay is what the player sees of their wallet: a balance that counts up towards the real one, a flash when
// money arrives and the popups. The real balance lives in the simulation.
type walletDisplay struct {
	shown  float64
	flash  float64
	popups []payoutPopup
}

// payout notes coins just earned.
func (w *walletDisplay) payout(p drive.Payout) {
	w.popups = append(w.popups, payoutPopup{x: p.X, y: p.Y, amount: p.Amount, multiplier: p.Multiplier, kind: p.Kind})
	if extra := len(w.popups) - maxPopups; extra > 0 {
		w.popups = w.popups[extra:]
	}
	w.flash = 1
}

// spend notes coins just paid, shown as a popup but without the flash of money arriving.
func (w *walletDisplay) spend(p drive.Purchase) {
	w.popups = append(w.popups, payoutPopup{x: p.X, y: p.Y, amount: p.Cost, spent: true, item: p.Item, goods: p.Goods})
	if extra := len(w.popups) - maxPopups; extra > 0 {
		w.popups = w.popups[extra:]
	}
}

// step moves the display on by one tick towards the real balance and ages the popups.
func (w *walletDisplay) step(coins int) {
	const dt = 1.0 / drive.TicksPerSecond
	gap := float64(coins) - w.shown
	if math.Abs(gap) < 0.5 {
		w.shown = float64(coins)
	} else {
		w.shown += gap * countUpRate
	}
	w.flash = math.Max(0, w.flash-flashDecay*dt)

	live := w.popups[:0]
	for _, p := range w.popups {
		if p.age += dt; p.age < popupSeconds {
			live = append(live, p)
		}
	}
	w.popups = live
}

func (w *walletDisplay) reset() { *w = walletDisplay{} }

// balance is the whole number of coins to show.
func (w walletDisplay) balance() int { return int(math.Round(w.shown)) }

// popupAlpha is fully opaque for most of a popup's life, then fades out.
func popupAlpha(age float64) float64 {
	return math.Min(1, math.Max(0, (popupSeconds-age)/(0.35*popupSeconds)))
}

// popupLift is how far, in world pixels, a popup has floated up: quick at first, then slowing.
func popupLift(age float64) float64 {
	t := math.Min(1, age/popupSeconds)
	return popupRise * (1 - (1-t)*(1-t))
}

func purchaseLabel(item drive.PurchaseItem) string {
	switch item {
	case drive.PurchaseRepair:
		return "REPAIR"
	case drive.PurchaseWeapon:
		return "WEAPON"
	case drive.PurchaseAmmo:
		return "AMMO"
	default:
		return ""
	}
}

// purchaseText labels a purchase popup: goods by name, anything else by what kind of purchase it was.
func purchaseText(p payoutPopup) string {
	if p.goods != 0 {
		return p.goods.Name()
	}
	return purchaseLabel(p.item)
}

func payoutLabel(kind drive.PayoutKind) string {
	switch kind {
	case drive.PayoutCrash:
		return "CRASH"
	case drive.PayoutHit:
		return "HIT"
	case drive.PayoutCarjack:
		return "CARJACK"
	case drive.PayoutLoot:
		return "LOOT"
	case drive.PayoutMission:
		return "MISSION"
	case drive.PayoutBank:
		return "BANK"
	default:
		return ""
	}
}

// formatCoins writes a balance with thousands separators.
func formatCoins(n int) string {
	digits := fmt.Sprintf("%d", n)
	negative := strings.HasPrefix(digits, "-")
	digits = strings.TrimPrefix(digits, "-")
	var out []byte
	for i := range len(digits) {
		if i > 0 && (len(digits)-i)%3 == 0 {
			out = append(out, ',')
		}
		out = append(out, digits[i])
	}
	if negative {
		return "-" + string(out)
	}
	return string(out)
}

// drawPopups floats each payout up from where it was earned, with what it was for.
func (g *Game) drawPopups(screen *ebiten.Image, view ebiten.GeoM) {
	b := screen.Bounds()
	u, label, clock, _ := hudSizes(b.Dy())
	for _, p := range g.wallet.popups {
		alpha := popupAlpha(p.age)
		if alpha <= 0 {
			continue
		}
		sx, sy := view.Apply(p.x, p.y-popupLift(p.age))
		amount, name, ink := fmt.Sprintf("+%d", p.amount), payoutLabel(p.kind), coinGold
		if p.multiplier > 1 {
			amount += fmt.Sprintf(" X%d", p.multiplier)
		}
		if p.spent {
			amount, name, ink = fmt.Sprintf("-%d", p.amount), purchaseText(p), menuPink
		}
		width, _ := measureText(amount, g.face(clock))
		x, y := math.Round(sx-width/2), math.Round(sy-clock)
		shadow := float64(u)
		g.drawTextAt(screen, amount, clock, x+shadow, y+shadow, color.NRGBA{A: uint8(200 * alpha)})
		g.drawTextAt(screen, amount, clock, x, y, fade(ink, alpha))

		nameWidth, _ := measureText(name, g.face(label))
		nx, ny := math.Round(sx-nameWidth/2), y+clock+float64(u)
		g.drawTextAt(screen, name, label, nx+shadow, ny+shadow, color.NRGBA{A: uint8(200 * alpha)})
		g.drawTextAt(screen, name, label, nx, ny, fade(hudBright, 0.85*alpha))
	}
}

// coin draws a gold coin with a rim and a highlight.
func (h *hud) coin(cx, cy, radius float64) {
	vector.FillCircle(h.dst, float32(cx), float32(cy), float32(radius), color.RGBA{R: 204, G: 138, B: 28, A: 255}, true)
	vector.FillCircle(h.dst, float32(cx), float32(cy), float32(radius*0.82), coinGold, true)
	vector.FillCircle(h.dst, float32(cx), float32(cy), float32(radius*0.6), color.RGBA{R: 255, G: 218, B: 110, A: 255}, true)
	size := float64(8 * h.u)
	h.text("S", size, cx-size/2, cy-size/2, color.RGBA{R: 150, G: 96, B: 14, A: 255})
}

// walletCard shows the balance with a coin, and the combo while one is running. It returns the card's bottom edge.
func (h *hud) walletCard(top float64) float64 {
	mapH := math.Round(h.h * 0.2)
	cardW := math.Round(mapH*minimapViewW/minimapViewH) + float64(4*h.u)
	y := top + h.gap*0.6
	height := 2*h.pad + h.value + h.gap*0.5 + h.label
	x := h.w - h.margin - cardW
	h.panel(rect(x, y, cardW, height), coinGold, 1)

	w := h.g.wallet
	iconX, iconY := x+h.pad+h.value/2, y+h.pad+h.value/2
	h.coin(iconX, iconY, h.value*0.5)
	balance := formatCoins(w.balance())
	flash := w.flash
	ink := color.RGBA{
		R: uint8(float64(coinGold.R) + (255-float64(coinGold.R))*flash),
		G: uint8(float64(coinGold.G) + (255-float64(coinGold.G))*flash),
		B: uint8(float64(coinGold.B) + (255-float64(coinGold.B))*flash),
		A: 255,
	}
	h.text(balance, h.value, x+h.pad+h.value+h.gap*0.6, y+h.pad, ink)

	rowY := y + h.pad + h.value + h.gap*0.5
	multiplier, left := h.g.sim.Combo()
	if left <= 0 {
		h.text("STACOIN", h.label, x+h.pad, rowY, hudDim)
		return y + height
	}
	comboText := fmt.Sprintf("COMBO X%d", multiplier)
	accent := menuAmber
	if multiplier >= 3 {
		accent = menuPink
	}
	h.text(comboText, h.label, x+h.pad, rowY, accent)
	barX := x + h.pad + h.width(comboText, h.label) + h.gap*0.6
	barW := x + cardW - h.pad - barX
	fill(h.dst, rect(barX, rowY+h.label*0.15, barW, h.label*0.7), fade(hudBright, 0.12))
	fill(h.dst, rect(barX, rowY+h.label*0.15, barW*left/4, h.label*0.7), fade(accent, 1))
	return y + height
}
