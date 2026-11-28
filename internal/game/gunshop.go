package game

import (
	"fmt"
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/sabre-internal/personal.sebastian-luczak1-ctr/sta/internal/drive"
)

const shopMessageSeconds = 2.5

// shopState is the gun shop screen: which line is highlighted and the last thing the shopkeeper said.
type shopState struct {
	selection   int
	message     string
	messageLeft float64
	bad         bool // The message is a refusal.
}

// buyMessage is what the shopkeeper says about a sale.
func buyMessage(result drive.BuyResult) (message string, ok bool) {
	switch result {
	case drive.BuyOK:
		return "SOLD!", true
	case drive.BuyTooPoor:
		return "NOT ENOUGH COINS", false
	case drive.BuyWanted:
		return "NOT TO YOU. THE COPS ARE AFTER YOU", false
	case drive.BuyFull:
		return "YOU CANNOT CARRY ANY MORE", false
	default:
		return "COME BACK TO THE DOOR", false
	}
}

// openShop pauses the game and shows the gun shop.
func (g *Game) openShop() {
	g.mode = screenShop
	g.shop = shopState{}
}

// updateShop moves the highlight, sells what is asked for and lets the player leave. The world stands still.
func (g *Game) updateShop() error {
	stock := g.sim.Stock()
	delta := 0
	if inpututil.IsKeyJustPressed(ebiten.KeyArrowUp) || inpututil.IsKeyJustPressed(ebiten.KeyW) {
		delta--
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyArrowDown) || inpututil.IsKeyJustPressed(ebiten.KeyS) {
		delta++
	}
	g.shop.selection = stepSelection(g.shop.selection, delta, len(stock))
	g.shop.messageLeft = max(0, g.shop.messageLeft-1.0/drive.TicksPerSecond)

	switch {
	case inpututil.IsKeyJustPressed(ebiten.KeyEscape):
		g.mode = screenPlaying
	case inpututil.IsKeyJustPressed(ebiten.KeyEnter), inpututil.IsKeyJustPressed(ebiten.KeyNumpadEnter),
		inpututil.IsKeyJustPressed(ebiten.KeySpace):
		message, ok := buyMessage(g.sim.Buy(g.shop.selection))
		g.shop = shopState{selection: g.shop.selection, message: message, messageLeft: shopMessageSeconds, bad: !ok}
		for _, purchase := range g.sim.Purchases() {
			g.wallet.spend(purchase)
		}
	}
	g.wallet.step(g.sim.Coins())
	return nil
}

// drawShop dims the world and lists what the gun shop sells.
func (g *Game) drawShop(screen *ebiten.Image) {
	bounds := screen.Bounds()
	dim := ebiten.DrawImageOptions{}
	dim.GeoM.Scale(float64(bounds.Dx()), float64(bounds.Dy()))
	dim.ColorScale.Scale(0, 0, 0, 0.75)
	screen.DrawImage(g.pixel, &dim)

	layer := g.menuLayer
	layer.Clear()
	g.drawCentred(layer, "GUN SHOP", 16, 14, menuPink)
	fill(layer, image.Rect(48, 38, drive.Width-48, 40), menuPink)
	fill(layer, image.Rect(48, 42, drive.Width-48, 43), menuTeal)

	stock := g.sim.Stock()
	const top, spacing = 52.0, 36.0
	for i, item := range stock {
		rowY := top + spacing*float64(i)
		name, detail := item.Weapon.Name(), item.Weapon.Blurb()
		if item.Kind == drive.ItemAmmo {
			name = item.Weapon.Name() + " AMMO"
			detail = fmt.Sprintf("+%d ROUNDS  YOU HAVE %d", item.Rounds, g.sim.Ammo(item.Weapon))
		} else {
			detail = fmt.Sprintf("%s  %d ROUNDS", detail, item.Rounds)
		}
		ink, detailInk := color.Color(menuIdle), color.Color(hudFaint)
		if i == g.shop.selection {
			ink, detailInk = menuLit, hudDim
			fill(layer, image.Rect(40, int(rowY)-4, drive.Width-40, int(rowY)+30), color.NRGBA{R: 255, G: 255, B: 255, A: 22})
			fill(layer, image.Rect(40, int(rowY)-4, 42, int(rowY)+30), menuPink)
		}
		g.drawTextAt(layer, name, 16, 52, rowY, ink)
		price := fmt.Sprintf("%d", item.Price)
		priceWidth, _ := measureText(price, g.face(16))
		priceInk := color.Color(coinGold)
		if item.Price > g.sim.Coins() {
			priceInk = menuPink
		}
		g.drawTextAt(layer, price, 16, drive.Width-52-priceWidth, rowY, priceInk)
		g.drawTextAt(layer, detail, 8, 52, rowY+19, detailInk)
	}

	g.drawTextAt(layer, "COINS "+formatCoins(g.sim.Coins()), 8, 52, 170, coinGold)
	if g.shop.messageLeft > 0 {
		ink := color.Color(menuTeal)
		if g.shop.bad {
			ink = menuPink
		}
		g.drawCentred(layer, g.shop.message, 8, 196, ink)
	}
	g.drawCentred(layer, "UP/DOWN: SELECT   ENTER: BUY   ESC: LEAVE", 8, 238, menuIdle)

	opts := ebiten.DrawImageOptions{}
	opts.GeoM.Scale(float64(g.resolution), float64(g.resolution))
	screen.DrawImage(layer, &opts)
}
