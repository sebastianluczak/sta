package game

import (
	"image"
	"testing"

	"github.com/sabre-internal/personal.sebastian-luczak1-ctr/sta/internal/drive"
)

func TestDoorstepSitsJustOutsideTheDoor(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name   string
		door   drive.Opening
		inward image.Point
	}{
		{"north wall", drive.Opening{Kind: drive.OpeningDoor, Span: image.Rect(100, 50, 112, 54), Inward: image.Pt(0, 1)}, image.Pt(0, 1)},
		{"south wall", drive.Opening{Kind: drive.OpeningDoor, Span: image.Rect(100, 150, 112, 154), Inward: image.Pt(0, -1)}, image.Pt(0, -1)},
		{"west wall", drive.Opening{Kind: drive.OpeningDoor, Span: image.Rect(50, 100, 54, 112), Inward: image.Pt(1, 0)}, image.Pt(1, 0)},
		{"east wall", drive.Opening{Kind: drive.OpeningDoor, Span: image.Rect(150, 100, 154, 112), Inward: image.Pt(-1, 0)}, image.Pt(-1, 0)},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			step := doorstep(tt.door)
			if step.Overlaps(tt.door.Span) {
				t.Errorf("step %v overlaps the doorway %v", step, tt.door.Span)
			}
			// Touching the wall: moving it one pixel inward must put it on the doorway.
			if !step.Add(tt.inward).Overlaps(tt.door.Span) {
				t.Errorf("step %v does not touch the door %v", step, tt.door.Span)
			}
			along := step.Dx()
			doorAlong := tt.door.Span.Dx()
			if tt.inward.X != 0 {
				along, doorAlong = step.Dy(), tt.door.Span.Dy()
			}
			if along != doorAlong+6 {
				t.Errorf("step is %d wide for a %d door, want 3 spare either side", along, doorAlong)
			}
		})
	}
}

func TestEveryEnterableKindHasADoorstepColour(t *testing.T) {
	t.Parallel()

	for _, in := range drive.New().City().Interiors {
		if in.Kind == drive.InteriorGunShop {
			continue
		}
		if _, ok := doorstepColours[in.Kind]; !ok {
			t.Fatalf("interior kind %v has no doorstep colour", in.Kind)
		}
	}
}
