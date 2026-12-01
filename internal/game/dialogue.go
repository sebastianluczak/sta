package game

import (
	"image"
	"image/color"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/sebastianluczak/sta/internal/drive"
	"github.com/sebastianluczak/sta/internal/sfx"
)

// dialogueState is the conversation screen: which line is highlighted.
type dialogueState struct {
	selection int
}

// openDialogue pauses the game and shows the conversation the player has started.
func (g *Game) openDialogue() {
	g.mode = screenDialogue
	g.dialogue = dialogueState{}
	g.sound.pause()
	g.sound.beep(sfx.UISelect)
}

// moveSelection steps the highlight by delta when there is something to choose, and reports the new
// selection. A node with no options never moves, so an empty choice list cannot divide by zero.
func moveSelection(current, delta, count int) int {
	if count <= 0 {
		return current
	}
	return stepSelection(current, delta, count)
}

// updateDialogue moves the highlight, says what the player chose and lets them leave. The world stands still.
func (g *Game) updateDialogue() error {
	node, open := g.sim.Dialogue()
	if !open {
		g.mode = screenPlaying
		return nil
	}
	delta := 0
	if inpututil.IsKeyJustPressed(ebiten.KeyArrowUp) || inpututil.IsKeyJustPressed(ebiten.KeyW) {
		delta--
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyArrowDown) || inpututil.IsKeyJustPressed(ebiten.KeyS) {
		delta++
	}
	if moved := moveSelection(g.dialogue.selection, delta, len(node.Options)); moved != g.dialogue.selection {
		g.sound.beep(sfx.UIMove)
		g.dialogue.selection = moved
	}

	confirm := inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeyNumpadEnter) ||
		inpututil.IsKeyJustPressed(ebiten.KeySpace)
	switch {
	case inpututil.IsKeyJustPressed(ebiten.KeyEscape):
		g.leaveDialogue()
	case confirm && len(node.Options) == 0:
		// A node with nothing to say: the only thing to do is leave.
		g.leaveDialogue()
	case confirm:
		g.sound.beep(sfx.UISelect)
		if !g.sim.ChooseDialogue(g.dialogue.selection) {
			g.mode = screenPlaying
		}
		g.dialogue.selection = 0
	}
	g.wallet.step(g.sim.Coins())
	return nil
}

// leaveDialogue closes the conversation and hands control back to the player.
func (g *Game) leaveDialogue() {
	g.sim.CloseDialogue()
	g.mode = screenPlaying
	g.sound.beep(sfx.UIBack)
}

// wrapLines breaks a line into rows that fit a width, on spaces.
func wrapLines(text string, face *text.GoTextFace, width float64) []string {
	words := strings.Fields(text)
	if len(words) == 0 {
		return nil
	}
	var lines []string
	line := words[0]
	for _, w := range words[1:] {
		if lineWidth, _ := measureText(line+" "+w, face); lineWidth <= width {
			line += " " + w
			continue
		}
		lines = append(lines, line)
		line = w
	}
	return append(lines, line)
}

// drawDialogue dims the world and shows what the other person said, and what the player can say back.
func (g *Game) drawDialogue(screen *ebiten.Image) {
	bounds := screen.Bounds()
	dim := ebiten.DrawImageOptions{}
	dim.GeoM.Scale(float64(bounds.Dx()), float64(bounds.Dy()))
	dim.ColorScale.Scale(0, 0, 0, 0.75)
	screen.DrawImage(g.pixel, &dim)

	layer := g.menuLayer
	layer.Clear()
	node, open := g.sim.Dialogue()
	if !open {
		return
	}
	g.drawCentred(layer, node.Speaker, 16, 14, menuPink)
	fill(layer, image.Rect(48, 38, drive.Width-48, 40), menuPink)
	fill(layer, image.Rect(48, 42, drive.Width-48, 43), menuTeal)

	// The line, wrapped over as many rows as it needs.
	lines := wrapLines(node.Line, g.face(8), drive.Width-104)
	y := 54.0
	for _, line := range lines {
		g.drawTextAt(layer, line, 8, 52, y, hudBright)
		y += 12
	}
	y += 8

	for i, opt := range node.Options {
		ink := color.Color(menuIdle)
		if i == g.dialogue.selection {
			ink = menuLit
			fill(layer, image.Rect(40, int(y)-4, drive.Width-40, int(y)+18), color.NRGBA{R: 255, G: 255, B: 255, A: 22})
			fill(layer, image.Rect(40, int(y)-4, 42, int(y)+18), menuPink)
		}
		g.drawTextAt(layer, opt.Text, 8, 52, y, ink)
		y += 22
	}

	hint := "UP/DOWN: SELECT   ENTER: SAY   ESC: LEAVE"
	if len(node.Options) == 0 {
		hint = "ENTER: LEAVE   ESC: LEAVE"
	}
	g.drawCentred(layer, hint, 8, 238, menuIdle)

	opts := ebiten.DrawImageOptions{}
	opts.GeoM.Scale(float64(g.resolution), float64(g.resolution))
	screen.DrawImage(layer, &opts)
}
