package game

import (
	"image"
	"image/color"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/sebastianluczak/sta/internal/drive"
	"github.com/sebastianluczak/sta/internal/sfx"
)

// consoleLines is how many log lines the console keeps.
const consoleLines = 8

// consoleState is the debug console: what has been typed, the log, and where the
// cursor sits in the input.
type consoleState struct {
	input  []rune
	log    []string
	cursor int
}

// openConsole pauses the game and shows the console.
func (g *Game) openConsole() {
	g.mode = screenConsole
	g.console = consoleState{log: []string{"STA DEBUG CONSOLE. TYPE HELP."}}
	g.sound.pause()
	g.sound.beep(sfx.UISelect)
}

// updateConsole reads the keyboard into the input line and runs commands. The world stands still.
func (g *Game) updateConsole() error {
	c := &g.console
	if grown := ebiten.AppendInputChars(c.input); len(grown) > len(c.input) {
		c.input = grown
		c.cursor = len(c.input) // Typing appends; the cursor follows to the end.
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyBackspace) && len(c.input) > 0 {
		if c.cursor > 0 {
			c.input = append(c.input[:c.cursor-1], c.input[c.cursor:]...)
			c.cursor--
		}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyLeft) && c.cursor > 0 {
		c.cursor--
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyRight) && c.cursor < len(c.input) {
		c.cursor++
	}
	switch {
	case inpututil.IsKeyJustPressed(ebiten.KeyEscape):
		g.mode = screenPlaying
		g.sound.beep(sfx.UIBack)
	case inpututil.IsKeyJustPressed(ebiten.KeyEnter), inpututil.IsKeyJustPressed(ebiten.KeyNumpadEnter):
		line := strings.TrimSpace(string(c.input))
		c.log = append(c.log, "> "+line)
		c.log = append(c.log, g.runCommand(line)...)
		if extra := len(c.log) - consoleLines; extra > 0 {
			c.log = c.log[extra:]
		}
		c.input, c.cursor = c.input[:0], 0
		g.sound.beep(sfx.UISelect)
	}
	g.wallet.step(g.sim.Coins())
	return nil
}

// runCommand carries out a console command and returns what to print.
func (g *Game) runCommand(line string) []string {
	cmd := strings.ToUpper(strings.TrimSpace(line))
	if arg, ok := strings.CutPrefix(cmd, "MISSION "); ok {
		return g.debugMission(arg)
	}
	switch cmd {
	case "IDDQD":
		g.sim.SetGod(true)
		return []string{"GOD MODE ON."}
	case "IDKFA":
		g.sim.GiveArsenal()
		return []string{"ARSENAL GRANTED."}
	case "GOD":
		g.sim.SetGod(!g.sim.God())
		if g.sim.God() {
			return []string{"GOD MODE ON."}
		}
		return []string{"GOD MODE OFF."}
	case "MISSION", "NEXT":
		return g.debugCycle()
	case "CLEAR", "CLEARMISSION":
		g.sim.DebugClearMission()
		return []string{"MISSION CLEARED."}
	case "HELP":
		return []string{
			"IDDQD - GOD MODE", "IDKFA - ALL WEAPONS AND AMMO", "GOD - TOGGLE GOD MODE",
			"MISSION - CYCLE JOBS", "MISSION <NAME> - START A JOB", "CLEAR - DROP THE JOB", "ESC - CLOSE",
		}
	case "":
		return nil
	default:
		return []string{"UNKNOWN COMMAND: " + cmd}
	}
}

// debugCycle starts the next job in the cycle and says which.
func (g *Game) debugCycle() []string {
	kind, ok := g.sim.DebugCycleMission()
	if !ok {
		return []string{"NO JOB AVAILABLE HERE. MOVE AND TRY AGAIN."}
	}
	return []string{"STARTED " + drive.MissionName(kind) + "."}
}

// debugMission starts the job named in a "MISSION <name>" command, by name or number in the cycle.
func (g *Game) debugMission(arg string) []string {
	arg = strings.TrimSpace(arg)
	kind, ok := drive.MissionKindByName(arg)
	if !ok {
		if n, err := strconv.Atoi(arg); err == nil && n >= 1 && n <= len(drive.MissionCycle()) {
			kind = drive.MissionCycle()[n-1]
			ok = true
		}
	}
	if !ok {
		return []string{"UNKNOWN JOB: " + arg + ". TRY " + strings.Join(drive.MissionNames(), ", ") + "."}
	}
	if !g.sim.DebugStartMission(kind) {
		return []string{"NO " + drive.MissionName(kind) + " AVAILABLE HERE. MOVE AND TRY AGAIN."}
	}
	return []string{"STARTED " + drive.MissionName(kind) + "."}
}

// drawConsole dims the world and shows the log and the input line.
func (g *Game) drawConsole(screen *ebiten.Image) {
	bounds := screen.Bounds()
	dim := ebiten.DrawImageOptions{}
	dim.GeoM.Scale(float64(bounds.Dx()), float64(bounds.Dy()))
	dim.ColorScale.Scale(0, 0, 0, 0.8)
	screen.DrawImage(g.pixel, &dim)

	layer := g.menuLayer
	layer.Clear()
	fill(layer, image.Rect(40, 40, drive.Width-40, drive.Height-40), color.NRGBA{R: 6, G: 10, B: 18, A: 235})
	g.drawCentred(layer, "DEBUG CONSOLE", 16, 50, menuTeal)

	y := 76.0
	for _, line := range g.console.log {
		g.drawTextAt(layer, line, 8, 52, y, hudDim)
		y += 12
	}

	// The input line, with the cursor drawn after the text.
	prompt := "> " + string(g.console.input)
	g.drawTextAt(layer, prompt, 8, 52, drive.Height-52, hudBright)
	if g.ticks/8%2 == 0 {
		before := "> " + string(g.console.input[:g.console.cursor])
		w, _ := measureText(before, g.face(8))
		fill(layer, image.Rect(52+int(w), drive.Height-53, 53+int(w), drive.Height-43), hudBright)
	}

	g.drawCentred(layer, "ENTER: RUN   ESC: CLOSE", 8, drive.Height-30, hudFaint)

	opts := ebiten.DrawImageOptions{}
	opts.GeoM.Scale(float64(g.resolution), float64(g.resolution))
	screen.DrawImage(layer, &opts)
}
