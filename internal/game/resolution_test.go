package game

import (
	"fmt"
	"testing"

	"github.com/sebastianluczak/sta/internal/drive"
)

func TestStepResolution(t *testing.T) {
	tests := []struct {
		name           string
		current, delta int
		want           int
	}{
		{"increase", 2, 1, 3},
		{"decrease", 2, -1, 1},
		{"clamp at max", maxResolution, 1, maxResolution},
		{"clamp at min", minResolution, -1, minResolution},
		{"no change", 3, 0, 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := stepResolution(tt.current, tt.delta); got != tt.want {
				t.Errorf("stepResolution(%d, %d) = %d, want %d", tt.current, tt.delta, got, tt.want)
			}
		})
	}
}

func TestWindowTitle(t *testing.T) {
	got := windowTitle(59.6, 2, 21.5)
	want := fmt.Sprintf("sta | 21:30 | 60 FPS | %dx%d", int(2*drive.Width), int(2*drive.Height))
	if got != want {
		t.Errorf("windowTitle = %q, want %q", got, want)
	}
}
