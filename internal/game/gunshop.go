package game

import (
	"fmt"
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/sabre-internal/personal.sebastian-luczak1-ctr/sta/internal/drive"
	"github.com/sabre-internal/personal.sebastian-luczak1-ctr/sta/internal/sfx"
)

const shopMessageSeconds = 2.5

// shopState is the shop screen: which shop it is, which line is highlighted and the last thing the shopkeeper said.
type shopState struct {
	kind        drive.ShopKind
	selection   int
	message     string
	messageLeft float64
	bad         bool // The message is a refusal.
}

// buyMessage is what the shopkeeper says about a sale.
func buyMessage(result drive.BuyResult) (message string, ok bool) { return result.Message() }

// openShop pauses the game and shows the menu of the shopkeeper the player is talking to.
func (g *Game) openShop() {
	kind, _ := g.sim.ShopNearby()
	g.mode = screenShop
	g.shop = shopState{kind: kind}
	g.sound.pause()
	g.sound.beep(sfx.UISelect)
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
	if moved := stepSelection(g.shop.selection, delta, len(stock)); moved != g.shop.selection {
		g.sound.beep(sfx.UIMove)
		g.shop.selection = moved
	}
	g.shop.messageLeft = max(0, g.shop.messageLeft-1.0/drive.TicksPerSecond)

	switch {
	case inpututil.IsKeyJustPressed(ebiten.KeyEscape):
		g.mode = screenPlaying
		g.sound.beep(sfx.UIBack)
	case inpututil.IsKeyJustPressed(ebiten.KeyEnter), inpututil.IsKeyJustPressed(ebiten.KeyNumpadEnter),
		inpututil.IsKeyJustPressed(ebiten.KeySpace):
		// The world is paused, so the simulation does not clear its lists of what happened: only the new ones count.
		before, healedBefore := len(g.sim.Purchases()), len(g.sim.Heals())
		message, ok := buyMessage(g.sim.Buy(g.shop.selection))
		g.shop = shopState{kind: g.shop.kind, selection: g.shop.selection, message: message, messageLeft: shopMessageSeconds, bad: !ok}
		bought := g.sim.Purchases()[before:]
		for _, purchase := range bought {
			g.wallet.spend(purchase)
		}
		g.soundSale(ok, bought, g.sim.Heals()[healedBefore:])
	}
	g.wallet.step(g.sim.Coins())
	return nil
}

// drawShop dims the world and lists what the shopkeeper sells.
func (g *Game) drawShop(screen *ebiten.Image) {
	bounds := screen.Bounds()
	dim := ebiten.DrawImageOptions{}
	dim.GeoM.Scale(float64(bounds.Dx()), float64(bounds.Dy()))
	dim.ColorScale.Scale(0, 0, 0, 0.75)
	screen.DrawImage(g.pixel, &dim)

	layer := g.menuLayer
	layer.Clear()
	g.drawCentred(layer, shopTitle(g.shop.kind), 16, 14, menuPink)
	fill(layer, image.Rect(48, 38, drive.Width-48, 40), menuPink)
	fill(layer, image.Rect(48, 42, drive.Width-48, 43), menuTeal)

	stock := g.sim.Stock()
	const top = 52.0
	spacing := 36.0
	if len(stock) > 3 {
		spacing = 30
	}
	for i, item := range stock {
		rowY := top + spacing*float64(i)
		name, detail := shopItemText(item, g.sim.Ammo(item.Weapon))
		ink, detailInk := color.Color(menuIdle), color.Color(hudFaint)
		if i == g.shop.selection {
			ink, detailInk = menuLit, hudDim
			fill(layer, image.Rect(40, int(rowY)-4, drive.Width-40, int(rowY)+int(spacing)-6), color.NRGBA{R: 255, G: 255, B: 255, A: 22})
			fill(layer, image.Rect(40, int(rowY)-4, 42, int(rowY)+int(spacing)-6), menuPink)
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

	below := top + spacing*float64(len(stock)) + 4
	g.drawTextAt(layer, "COINS "+formatCoins(g.sim.Coins()), 8, 52, below, coinGold)
	if g.shop.messageLeft > 0 {
		ink := color.Color(menuTeal)
		if g.shop.bad {
			ink = menuPink
		}
		g.drawCentred(layer, g.shop.message, 8, below+26, ink)
	}
	g.drawCentred(layer, "UP/DOWN: SELECT   ENTER: BUY   ESC: LEAVE", 8, 238, menuIdle)

	opts := ebiten.DrawImageOptions{}
	opts.GeoM.Scale(float64(g.resolution), float64(g.resolution))
	screen.DrawImage(layer, &opts)
}
