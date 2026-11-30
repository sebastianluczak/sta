package game

import (
	"errors"
	"fmt"
	"image/color"
	"log/slog"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/sabre-internal/personal.sebastian-luczak1-ctr/sta/internal/store"
)

// scoreboard is the player's high scores and where they are kept between games.
type scoreboard struct {
	path  string // Empty when the scores cannot be kept: they then last only as long as the game does.
	state store.State
}

// loadScoreboard reads the high scores from the state file. A game must start whatever is wrong with the file, so
// problems are logged and the player carries on with empty scores.
func loadScoreboard() scoreboard {
	path, err := store.DefaultPath()
	if err != nil {
		slog.Warn("high scores will not be kept", "error", err)
		return scoreboard{state: store.State{Version: store.Version}}
	}
	state, err := store.Load(path)
	switch {
	case errors.Is(err, store.ErrNewer):
		// Never save over a file a newer game wrote.
		slog.Warn("high scores will not be kept", "path", path, "error", err)
		return scoreboard{state: state}
	case err != nil:
		slog.Warn("starting with empty high scores", "path", path, "error", err)
	}
	return scoreboard{path: path, state: state}
}

// record adds a finished life to the high scores and saves them if a record fell.
func (b *scoreboard) record(life store.Life) store.Records {
	records := b.state.Record(life)
	if records.Any() && b.path != "" {
		if err := store.Save(b.path, b.state); err != nil {
			slog.Warn("could not save high scores", "path", b.path, "error", err)
		}
	}
	return records
}

// lifeResult is how a life that has just ended went, and which records it broke.
type lifeResult struct {
	life    store.Life
	records store.Records
}

// lifeTracker follows the player's current life: how long it has lasted and, once it has ended, how it went. A life runs
// from a new game, or from the last death, to the next death.
type lifeTracker struct {
	hours    float64 // Game time lived so far, whatever the clock has been doing: fast, skipped or paused.
	recorded bool    // The death has been written to the high scores.
	result   lifeResult
}

func (l lifeTracker) days() float64 { return l.hours / 24 }

// clockStep is how many game hours pass in one tick at a clock speed.
func clockStep(speedIndex int) float64 { return float64(timeSpeeds[speedIndex]) / ticksPerGameHour }

// checkDeath ends the life the moment the player is killed or arrested, once, and keeps the result for the screen
// that tells them how they did.
func (g *Game) checkDeath() {
	if g.life.recorded {
		return
	}
	wasted, _ := g.sim.Wasted()
	busted, _ := g.sim.Busted()
	if !wasted && !busted {
		return
	}
	g.endLife()
}

// endLife records the life that has just ended.
func (g *Game) endLife() {
	life := store.Life{Money: g.sim.Earned(), Days: g.life.days()}
	g.life.result = lifeResult{life: life, records: g.scores.record(life)}
	g.life.recorded = true
}

// formatDays is how long a life lasted, to a tenth of a day.
func formatDays(days float64) string { return fmt.Sprintf("%.1f", math.Max(0, days)) }

// lifeLines are the lines that sum up a life that has ended: what it earned and how long it lasted, which records it
// broke, and the best so far.
func lifeLines(result lifeResult, best store.HighScores) (summary string, records []string, bests string) {
	summary = fmt.Sprintf("EARNED %s   LIVED %s DAYS", formatCoins(result.life.Money), formatDays(result.life.Days))
	if result.records.Money {
		records = append(records, "NEW BEST MONEY!")
	}
	if result.records.Days {
		records = append(records, "NEW BEST DAYS!")
	}
	return summary, records, bestLine(best)
}

// bestLine states the high scores, or that there are none yet.
func bestLine(best store.HighScores) string {
	if best == (store.HighScores{}) {
		return "NO HIGH SCORES YET"
	}
	return fmt.Sprintf("BEST  %s COINS   %s DAYS", formatCoins(best.Money), formatDays(best.Days))
}

// drawLifeSummary writes how the life that has just ended went, centred on the screen from y downwards, fading in with
// the death screen it sits on.
func (g *Game) drawLifeSummary(screen *ebiten.Image, y, fadeIn float64) {
	b := screen.Bounds()
	_, label, clock, _ := hudSizes(b.Dy())
	summary, records, best := lifeLines(g.life.result, g.scores.state.HighScores)
	line := func(text string, size float64, ink [3]uint8) {
		width, _ := measureText(text, g.face(size))
		x := math.Round((float64(b.Dx()) - width) / 2)
		g.drawTextAt(screen, text, size, x+1, y+1, color.NRGBA{A: uint8(200 * fadeIn)})
		g.drawTextAt(screen, text, size, x, y, color.NRGBA{R: ink[0], G: ink[1], B: ink[2], A: uint8(255 * fadeIn)})
		y += size + label*0.6
	}
	line(summary, clock, [3]uint8{240, 240, 250})
	for _, record := range records {
		line(record, label, [3]uint8{255, 200, 60})
	}
	line(best, label, [3]uint8{150, 162, 190})
}
