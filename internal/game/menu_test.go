package game

import (
	"errors"
	"slices"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/sabre-internal/personal.sebastian-luczak1-ctr/sta/internal/drive"
)

func TestMenuEntries(t *testing.T) {
	t.Parallel()

	withQuit := func(entries ...menuEntry) []menuEntry {
		if canQuit {
			entries = append(entries, entryQuit)
		}
		return entries
	}
	if got, want := menuEntries(false), withQuit(entryNewGame); !slices.Equal(got, want) {
		t.Errorf("menu before a game = %v, want %v", got, want)
	}
	if got, want := menuEntries(true), withQuit(entryResume, entryNewGame); !slices.Equal(got, want) {
		t.Errorf("menu in a paused game = %v, want %v", got, want)
	}
	for _, entry := range menuEntries(true) {
		if entry.label() == "" {
			t.Errorf("entry %d has no label", entry)
		}
	}
}

func TestStepSelectionWraps(t *testing.T) {
	t.Parallel()

	cases := []struct {
		current, delta, count, want int
	}{
		{0, 1, 3, 1},
		{2, 1, 3, 0},
		{0, -1, 3, 2},
		{1, 0, 3, 1},
		{0, -1, 2, 1},
		{0, 5, 2, 1},
	}
	for _, tt := range cases {
		if got := stepSelection(tt.current, tt.delta, tt.count); got != tt.want {
			t.Errorf("stepSelection(%d, %d, %d) = %d, want %d", tt.current, tt.delta, tt.count, got, tt.want)
		}
	}
}

func newMenuTestGame() *Game {
	return &Game{sim: drive.New(), sparks: newSparkShower(), zoom: 0.6, hour: 3, timeSpeed: 2}
}

func TestStartsInTheMenuWithoutAGame(t *testing.T) {
	t.Parallel()

	g := newMenuTestGame()
	if g.mode != screenMenu || g.hasGame {
		t.Fatalf("a fresh game starts in mode %v with hasGame=%v, want the menu and no game", g.mode, g.hasGame)
	}
}

func TestNewGameStartsFresh(t *testing.T) {
	t.Parallel()

	g := newMenuTestGame()
	g.sim.Step(drive.Input{Throttle: 1})
	g.menuSelection = 1
	if err := g.choose(entryNewGame); err != nil {
		t.Fatal(err)
	}
	if g.mode != screenPlaying || !g.hasGame {
		t.Errorf("after NEW GAME: mode %v, hasGame %v, want playing with a game", g.mode, g.hasGame)
	}
	if g.hour != startHour || g.zoom != 1 || g.timeSpeed != 0 || g.menuSelection != 0 {
		t.Errorf("clock and camera not reset: hour %v zoom %v speed %d selection %d", g.hour, g.zoom, g.timeSpeed, g.menuSelection)
	}
	if car := g.sim.Car(); car.Speed != 0 {
		t.Errorf("car still moving at %v after a new game", car.Speed)
	}
}

func TestOpeningTheMenuPausesAndResumeContinues(t *testing.T) {
	t.Parallel()

	g := newMenuTestGame()
	if err := g.choose(entryNewGame); err != nil {
		t.Fatal(err)
	}
	g.menuSelection = 2
	g.openMenu()
	if g.mode != screenMenu || g.menuSelection != 0 {
		t.Fatalf("after opening: mode %v selection %d, want the menu with RESUME highlighted", g.mode, g.menuSelection)
	}
	if !g.hasGame || menuEntries(g.hasGame)[0] != entryResume {
		t.Error("a paused game must offer RESUME first")
	}
	if err := g.choose(entryResume); err != nil || g.mode != screenPlaying {
		t.Errorf("RESUME gave mode %v, err %v; want playing", g.mode, err)
	}
}

func TestQuitEndsTheGame(t *testing.T) {
	t.Parallel()

	if err := newMenuTestGame().choose(entryQuit); !errors.Is(err, ebiten.Termination) {
		t.Fatalf("QUIT returned %v, want ebiten.Termination", err)
	}
}

func TestMenuFontLoads(t *testing.T) {
	t.Parallel()

	if _, err := newMenuFont(); err != nil {
		t.Fatal(err)
	}
}
