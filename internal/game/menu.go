package game

import (
	"bytes"
	_ "embed"
	"fmt"
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/sebastianluczak/sta/internal/drive"
	"github.com/sebastianluczak/sta/internal/sfx"
	"github.com/sebastianluczak/sta/internal/store"
)

//go:embed pressstart2p.ttf
var menuFontData []byte

func newMenuFont() (*text.GoTextFaceSource, error) {
	font, err := text.NewGoTextFaceSource(bytes.NewReader(menuFontData))
	if err != nil {
		return nil, fmt.Errorf("load menu font: %w", err)
	}
	return font, nil
}

// screenMode says whether the player is in the menu or driving.
type screenMode int

const (
	screenMenu screenMode = iota
	screenPlaying
	screenShop     // A shopkeeper's menu.
	screenDialogue // A conversation with someone the story is about.
	screenConsole  // The debug console.
)

// menuEntry is one choice in the menu.
type menuEntry int

const (
	entryResume menuEntry = iota + 1
	entryNewGame
	entryQuit
)

func (e menuEntry) label() string {
	switch e {
	case entryResume:
		return "RESUME"
	case entryNewGame:
		return "NEW GAME"
	default:
		return "QUIT"
	}
}

// menuEntries lists the choices: resuming only makes sense once a game has been started, and a game in a browser tab
// has nothing to quit to.
func menuEntries(hasGame bool) []menuEntry {
	entries := []menuEntry{entryNewGame}
	if hasGame {
		entries = []menuEntry{entryResume, entryNewGame}
	}
	if canQuit {
		entries = append(entries, entryQuit)
	}
	return entries
}

// stepSelection moves the highlighted entry by delta, wrapping around the ends.
func stepSelection(current, delta, count int) int {
	return ((current+delta)%count + count) % count
}

// openMenu pauses the game and shows the menu with the first entry selected.
func (g *Game) openMenu() {
	g.mode = screenMenu
	g.menuSelection = 0
	g.sound.pause()
	g.sound.beep(sfx.UIBack)
}

// startNewGame starts over from nothing: a fresh city, the clock and car reset, and an empty wallet.
func (g *Game) startNewGame() { g.startGame(false) }

// startGame resets the city, the clock and the car and hands over the controls. After a death the player keeps their
// coins; a brand new game does not.
func (g *Game) startGame(keepWallet bool) {
	g.sim.Reset()
	if !keepWallet {
		g.sim.ClearWallet()
		g.sim.ClearInventory()
	}
	g.wallet = walletDisplay{shown: float64(g.sim.Coins())}
	g.sparks = newSparkShower()
	g.skids = skidMarks{}
	g.hour = startHour
	g.timeSpeed = 0
	g.zoom = 1
	g.debugZoom = 1
	g.shake = 0
	g.shop = shopState{}
	g.dialogue = dialogueState{}
	g.repairedFlash = 0
	g.hasGame = true
	g.mode = screenPlaying
	g.menuSelection = 0
	g.helpTimer = helpSeconds
	g.life = lifeTracker{}
	g.sim.StartLife()
	g.sound.reset()
	g.sound.getIn()
}

func (g *Game) choose(entry menuEntry) error {
	switch entry {
	case entryResume:
		g.mode = screenPlaying
	case entryNewGame:
		g.startNewGame()
	case entryQuit:
		return ebiten.Termination
	}
	return nil
}

// updateMenu moves the selection and acts on it. Before the first game the city carries on behind the menu with the
// car parked; once a game is paused, everything in it stands still.
func (g *Game) updateMenu() error {
	entries := menuEntries(g.hasGame)
	delta := 0
	if inpututil.IsKeyJustPressed(ebiten.KeyArrowUp) || inpututil.IsKeyJustPressed(ebiten.KeyW) {
		delta--
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyArrowDown) || inpututil.IsKeyJustPressed(ebiten.KeyS) {
		delta++
	}
	if moved := stepSelection(g.menuSelection, delta, len(entries)); moved != g.menuSelection {
		g.sound.beep(sfx.UIMove)
		g.menuSelection = moved
	}

	switch {
	case g.hasGame && inpututil.IsKeyJustPressed(ebiten.KeyEscape):
		g.mode = screenPlaying
		g.sound.beep(sfx.UIBack)
	case inpututil.IsKeyJustPressed(ebiten.KeyEnter), inpututil.IsKeyJustPressed(ebiten.KeyNumpadEnter),
		inpututil.IsKeyJustPressed(ebiten.KeySpace):
		g.sound.beep(sfx.UISelect)
		return g.choose(entries[g.menuSelection])
	}

	if !g.hasGame {
		g.updateClock()
		g.sim.Step(drive.Input{})
	}
	return nil
}

var (
	menuPink  = color.RGBA{R: 225, G: 70, B: 99, A: 255}
	menuTeal  = color.RGBA{R: 118, G: 222, B: 211, A: 255}
	menuAmber = color.RGBA{R: 255, G: 200, B: 110, A: 255}
	menuIdle  = color.RGBA{R: 120, G: 132, B: 160, A: 255}
	menuLit   = color.RGBA{R: 255, G: 235, B: 160, A: 255}
)

// measureText is how wide and tall a line of text is in a face.
func measureText(line string, face *text.GoTextFace) (width, height float64) {
	return text.Measure(line, face, 0)
}

func (g *Game) face(size float64) *text.GoTextFace {
	return &text.GoTextFace{Source: g.menuFont, Size: size}
}

// drawCentred draws a line of text horizontally centred on the menu layer.
func (g *Game) drawCentred(dst *ebiten.Image, line string, size, y float64, ink color.Color) {
	face := g.face(size)
	width, _ := text.Measure(line, face, 0)
	g.drawTextAt(dst, line, size, math.Round((drive.Width-width)/2), y, ink)
}

func (g *Game) drawTextAt(dst *ebiten.Image, line string, size, x, y float64, ink color.Color) {
	opts := &text.DrawOptions{}
	opts.GeoM.Translate(x, y)
	opts.ColorScale.ScaleWithColor(ink)
	text.Draw(dst, line, g.face(size), opts)
}

// drawMenu dims the world and draws the title and the choices over it, at the native size and scaled up.
func (g *Game) drawMenu(screen *ebiten.Image) {
	bounds := screen.Bounds()
	dim := ebiten.DrawImageOptions{}
	dim.GeoM.Scale(float64(bounds.Dx()), float64(bounds.Dy()))
	veil := float32(0.6)
	if g.hasGame {
		veil = 0.72
	}
	dim.ColorScale.Scale(0, 0, 0, veil)
	screen.DrawImage(g.pixel, &dim)

	layer := g.menuLayer
	layer.Clear()

	// The title: a chunky extruded logo in the colour of the player's car.
	const logo = "STA"
	logoFace := g.face(64)
	logoWidth, _ := text.Measure(logo, logoFace, 0)
	x, y := math.Round((drive.Width-logoWidth)/2), 20.0
	for depth := 6.0; depth >= 1; depth-- {
		g.drawTextAt(layer, logo, 64, x+depth, y+depth, color.RGBA{R: uint8(60 + 8*depth), G: 14, B: 40, A: 255})
	}
	g.drawTextAt(layer, logo, 64, x-1, y-1, color.RGBA{R: 255, G: 150, B: 170, A: 255})
	g.drawTextAt(layer, logo, 64, x, y, menuPink)

	fill(layer, image.Rect(48, 98, drive.Width-48, 100), menuPink)
	fill(layer, image.Rect(48, 102, drive.Width-48, 103), menuTeal)
	subtitle, subtitleInk := "DRIVE THE CITY", color.Color(menuTeal)
	if g.hasGame {
		subtitle, subtitleInk = "PAUSED", menuAmber
	}
	g.drawCentred(layer, subtitle, 8, 110, subtitleInk)
	best := color.Color(menuIdle)
	if g.scores.state.HighScores != (store.HighScores{}) {
		best = menuAmber
	}
	g.drawCentred(layer, bestLine(g.scores.state.HighScores), 8, 122, best)

	// The choices, with the player's car as the cursor.
	const top, spacing = 140.0, 26.0
	for i, entry := range menuEntries(g.hasGame) {
		rowY := top + spacing*float64(i)
		ink := color.Color(menuIdle)
		if i == g.menuSelection {
			ink = menuLit
			fill(layer, image.Rect(40, int(rowY)-6, drive.Width-40, int(rowY)+22), color.NRGBA{R: 255, G: 255, B: 255, A: 22})
			fill(layer, image.Rect(40, int(rowY)-6, 42, int(rowY)+22), menuPink)
			width, _ := text.Measure(entry.label(), g.face(16), 0)
			bob := math.Round(2 * math.Sin(float64(g.ticks)/8))
			cursor := ebiten.DrawImageOptions{}
			cursor.GeoM.Translate(math.Round((drive.Width-width)/2)-30+bob, rowY+3)
			layer.DrawImage(g.car, &cursor)
		}
		g.drawCentred(layer, entry.label(), 16, rowY+1, color.RGBA{A: 255})
		g.drawCentred(layer, entry.label(), 16, rowY, ink)
	}

	hint := "UP/DOWN: SELECT   ENTER: CHOOSE"
	if g.hasGame {
		hint += "   ESC: RESUME"
	}
	g.drawCentred(layer, hint, 8, 238, menuIdle)

	opts := ebiten.DrawImageOptions{}
	opts.GeoM.Scale(float64(g.resolution), float64(g.resolution))
	screen.DrawImage(layer, &opts)
}
