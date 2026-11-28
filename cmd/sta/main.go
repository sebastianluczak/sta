// Command sta runs the desktop driving game.
package main

import (
	"log/slog"
	"os"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/sabre-internal/personal.sebastian-luczak1-ctr/sta/internal/drive"
	"github.com/sabre-internal/personal.sebastian-luczak1-ctr/sta/internal/game"
)

// app starts the game maximised: Ebitengine can only maximise a window once it exists, so this waits for the first frame.
// The window size set in main is what the window restores to when the player un-maximises it.
type app struct {
	*game.Game
	isMaximised bool
}

func (a *app) Update() error {
	if !a.isMaximised {
		ebiten.MaximizeWindow()
		a.isMaximised = true
	}
	return a.Game.Update()
}

func main() {
	ebiten.SetWindowTitle("sta | Drive")
	ebiten.SetWindowSize(drive.Width*2, drive.Height*2)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetTPS(drive.TicksPerSecond)

	g, err := game.New()
	if err != nil {
		slog.Error("create game", "error", err)
		os.Exit(1)
	}
	if err := ebiten.RunGame(&app{Game: g}); err != nil {
		slog.Error("run game", "error", err)
		os.Exit(1)
	}
}
