package game

import (
	"strings"
	"testing"
)

// dialogueGame is a game with just enough set up to measure text.
func dialogueGame(t *testing.T) *Game {
	t.Helper()
	font, err := newMenuFont()
	if err != nil {
		t.Fatalf("load menu font: %v", err)
	}
	return &Game{menuFont: font}
}

func TestWrapLinesFitsTheWidth(t *testing.T) {
	t.Parallel()

	g := dialogueGame(t)
	face := g.face(8)
	lines := wrapLines("THE BANK ON THE SQUARE AFTER DARK THE VAULT IS YOURS", face, 120)
	if len(lines) < 2 {
		t.Fatalf("a long line wrapped to %d rows, want more than one", len(lines))
	}
	for _, line := range lines {
		if width, _ := measureText(line, face); width > 120 {
			t.Errorf("row %q is wider than the limit", line)
		}
	}
	if strings.Join(lines, " ") != "THE BANK ON THE SQUARE AFTER DARK THE VAULT IS YOURS" {
		t.Errorf("wrapped rows %v lost words", lines)
	}
}

func TestWrapLinesLeavesShortTextAlone(t *testing.T) {
	t.Parallel()

	g := dialogueGame(t)
	if lines := wrapLines("HELLO", g.face(8), 200); len(lines) != 1 || lines[0] != "HELLO" {
		t.Errorf("short line wrapped to %v", lines)
	}
}

func TestDialogueSelectionWraps(t *testing.T) {
	t.Parallel()

	// Two options: down from the last wraps to the first, and back.
	if got := stepSelection(1, 1, 2); got != 0 {
		t.Errorf("down from the last option gave %d, want 0", got)
	}
	if got := stepSelection(0, -1, 2); got != 1 {
		t.Errorf("up from the first option gave %d, want 1", got)
	}
}

func TestMoveSelectionHandlesNoOptions(t *testing.T) {
	t.Parallel()

	// A node with nothing to say must not move the highlight, and must not divide by zero.
	if got := moveSelection(0, 1, 0); got != 0 {
		t.Errorf("moveSelection with no options gave %d, want 0", got)
	}
	if got := moveSelection(0, -1, 0); got != 0 {
		t.Errorf("moveSelection up with no options gave %d, want 0", got)
	}
}
