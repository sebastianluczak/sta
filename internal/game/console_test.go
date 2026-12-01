package game

import (
	"strings"
	"testing"

	"github.com/sebastianluczak/sta/internal/drive"
)

// testConsoleGame is a game with just enough set up to run console commands.
func testConsoleGame(t *testing.T) *Game {
	t.Helper()
	font, err := newMenuFont()
	if err != nil {
		t.Fatal(err)
	}
	return &Game{sim: drive.New(), menuFont: font}
}

func TestConsoleIddqdEnablesGodMode(t *testing.T) {
	t.Parallel()

	g := testConsoleGame(t)
	g.runCommand("iddqd")
	if !g.sim.God() {
		t.Error("IDDQD did not enable god mode")
	}
}

func TestConsoleIdkfaGivesArsenal(t *testing.T) {
	t.Parallel()

	g := testConsoleGame(t)
	g.runCommand("idkfa")
	for _, w := range drive.Weapons {
		if !g.sim.Owns(w) {
			t.Errorf("IDKFA did not grant %v", w)
		}
	}
}

func TestConsoleGodToggles(t *testing.T) {
	t.Parallel()

	g := testConsoleGame(t)
	g.runCommand("god")
	if !g.sim.God() {
		t.Error("GOD did not turn god mode on")
	}
	g.runCommand("god")
	if g.sim.God() {
		t.Error("GOD did not turn god mode off")
	}
}

func TestConsoleUnknownCommandIsReported(t *testing.T) {
	t.Parallel()

	g := testConsoleGame(t)
	out := strings.Join(g.runCommand("nonsense"), " ")
	if !strings.Contains(out, "UNKNOWN") {
		t.Errorf("unknown command gave %q", out)
	}
}

func TestConsoleHelpListsCheats(t *testing.T) {
	t.Parallel()

	g := testConsoleGame(t)
	out := strings.Join(g.runCommand("help"), " ")
	if !strings.Contains(out, "IDDQD") || !strings.Contains(out, "IDKFA") {
		t.Errorf("help gave %q", out)
	}
}