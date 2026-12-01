package game

import (
	"testing"
)

func TestWindowTitle(t *testing.T) {
	got := windowTitle(59.6, 21.5)
	want := "sta | 21:30 | 60 FPS"
	if got != want {
		t.Errorf("windowTitle = %q, want %q", got, want)
	}
}

func TestDefaultResolutionIsFixed(t *testing.T) {
	// The render scale no longer changes at runtime; it is a fixed value.
	if defaultResolution < 1 {
		t.Errorf("defaultResolution %d, want at least 1", defaultResolution)
	}
}
