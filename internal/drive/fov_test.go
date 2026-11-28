package drive

import (
	"image"
	"math"
	"testing"
)

func TestFOVConeBasicVision(t *testing.T) {
	tests := []struct {
		name    string
		cone    FOVCone
		target  image.Point
		want    bool
		inPeri  bool
	}{
		{
			name: "Target in range and angle",
			cone: FOVCone{
				Pos:        image.Pt(100, 100),
				AngleStart: 0,
				AngleEnd:   math.Pi / 2,
				Range:      100,
				Peripheral: 0.1,
			},
			target: image.Pt(150, 100), // Directly right, within range
			want:   true,
			inPeri: false,
		},
		{
			name: "Target out of range",
			cone: FOVCone{
				Pos:        image.Pt(100, 100),
				AngleStart: 0,
				AngleEnd:   math.Pi / 2,
				Range:      40, // Changed from 50 to 40 (target is 50 units away)
				Peripheral: 0.1,
			},
			target: image.Pt(150, 100), // Directly right, out of range
			want:   false,
			inPeri: false,
		},
		{
			name: "Target outside cone angle",
			cone: FOVCone{
				Pos:        image.Pt(100, 100),
				AngleStart: 0,
				AngleEnd:   math.Pi / 4,
				Range:      200,
				Peripheral: 0.1,
			},
			target: image.Pt(100, 150), // Directly down (not in 0 to π/4)
			want:   false,
			inPeri: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, inPeri := tt.cone.CanSee(tt.target, nil)
			if got != tt.want {
				t.Errorf("CanSee() = %v, want %v", got, tt.want)
			}
			if inPeri != tt.inPeri {
				t.Errorf("inPeripheral = %v, want %v", inPeri, tt.inPeri)
			}
		})
	}
}

func TestFOVConeBlockedAngles(t *testing.T) {
	cone := FOVCone{
		Pos:        image.Pt(0, 0),
		AngleStart: 0,
		AngleEnd:   math.Pi / 2,
		Range:      100,
		Peripheral: 0.1,
	}

	// Block a range from 0 to π/4 (like a closed door)
	cone.BlockAngleRange(0, math.Pi/4)

	// Target at angle π/8 (blocked) should not be visible
	targetBlocked := image.Pt(70, 25) // Roughly at π/8
	got, _ := cone.CanSee(targetBlocked, nil)
	if got {
		t.Errorf("Blocked angle should not be visible, but got %v", got)
	}

	// Target at angle 3π/8 (not blocked) should be visible
	targetVisible := image.Pt(50, 70) // Roughly at 3π/8
	got, _ = cone.CanSee(targetVisible, nil)
	if !got {
		t.Errorf("Unblocked angle should be visible, but got %v", got)
	}
}

func TestAngleInRange(t *testing.T) {
	tests := []struct {
		name  string
		angle float64
		start float64
		end   float64
		want  bool
	}{
		{
			name:  "Angle in simple range",
			angle: math.Pi / 4,
			start: 0,
			end:   math.Pi / 2,
			want:  true,
		},
		{
			name:  "Angle outside range",
			angle: math.Pi,
			start: 0,
			end:   math.Pi / 2,
			want:  false,
		},
		{
			name:  "Angle in wrapped range (start > end)",
			angle: 1.8 * math.Pi,
			start: 1.5 * math.Pi,
			end:   0.5 * math.Pi,
			want:  true,
		},
		{
			name:  "Angle outside wrapped range",
			angle: math.Pi,
			start: 1.5 * math.Pi,
			end:   0.5 * math.Pi,
			want:  false,
		},
		{
			name:  "Angle at boundary",
			angle: 0,
			start: 0,
			end:   math.Pi / 2,
			want:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := angleInRange(tt.angle, tt.start, tt.end)
			if got != tt.want {
				t.Errorf("angleInRange(%v, %v, %v) = %v, want %v", tt.angle, tt.start, tt.end, got, tt.want)
			}
		})
	}
}

func TestNormalizeAngle(t *testing.T) {
	tests := []struct {
		name  string
		angle float64
		want  float64
	}{
		{
			name:  "Positive angle in range",
			angle: math.Pi / 4,
			want:  math.Pi / 4,
		},
		{
			name:  "Angle > 2π",
			angle: 3 * math.Pi,
			want:  math.Pi,
		},
		{
			name:  "Negative angle",
			angle: -math.Pi / 4,
			want:  7 * math.Pi / 4,
		},
		{
			name:  "Zero",
			angle: 0,
			want:  0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := normalizeAngle(tt.angle)
			if !almostEqual(got, tt.want, 1e-9) {
				t.Errorf("normalizeAngle(%v) = %v, want %v", tt.angle, got, tt.want)
			}
		})
	}
}

func TestLineSegmentIntersectsRect(t *testing.T) {
	tests := []struct {
		name  string
		start image.Point
		end   image.Point
		rect  image.Rectangle
		want  bool
	}{
		{
			name:  "Line passes through rect",
			start: image.Pt(0, 0),
			end:   image.Pt(100, 100),
			rect:  image.Rect(40, 40, 60, 60),
			want:  true,
		},
		{
			name:  "Line misses rect entirely",
			start: image.Pt(0, 0),
			end:   image.Pt(100, 0),
			rect:  image.Rect(40, 40, 60, 60),
			want:  false,
		},
		{
			name:  "Line segment starts in rect",
			start: image.Pt(50, 50),
			end:   image.Pt(100, 100),
			rect:  image.Rect(40, 40, 60, 60),
			want:  true,
		},
		{
			name:  "Line segment ends in rect",
			start: image.Pt(0, 0),
			end:   image.Pt(50, 50),
			rect:  image.Rect(40, 40, 60, 60),
			want:  true,
		},
		{
			name:  "Degenerate: start == end, inside rect",
			start: image.Pt(50, 50),
			end:   image.Pt(50, 50),
			rect:  image.Rect(40, 40, 60, 60),
			want:  true,
		},
		{
			name:  "Degenerate: start == end, outside rect",
			start: image.Pt(0, 0),
			end:   image.Pt(0, 0),
			rect:  image.Rect(40, 40, 60, 60),
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := lineSegmentIntersectsRect(tt.start, tt.end, tt.rect)
			if got != tt.want {
				t.Errorf("lineSegmentIntersectsRect(%v, %v, %v) = %v, want %v",
					tt.start, tt.end, tt.rect, got, tt.want)
			}
		})
	}
}

func TestFOVConeLineOfSight(t *testing.T) {
	cone := FOVCone{
		Pos:        image.Pt(0, 0),
		AngleStart: -math.Pi / 4,
		AngleEnd:   math.Pi / 4,
		Range:      200,
		Peripheral: 0.1,
	}

	obstacle := image.Rect(80, -20, 120, 20)

	// Target directly ahead, partially blocked
	targetBlocked := image.Pt(150, 0)
	got, _ := cone.CanSee(targetBlocked, []image.Rectangle{obstacle})
	if got {
		t.Errorf("Target behind obstacle should not be visible, but got %v", got)
	}

	// Target to the side of the obstacle (should be visible)
	targetVisible := image.Pt(150, 50)
	got, _ = cone.CanSee(targetVisible, []image.Rectangle{obstacle})
	if !got {
		t.Errorf("Target not behind obstacle should be visible, but got %v", got)
	}
}

// almostEqual checks if two floats are approximately equal.
func almostEqual(a, b, epsilon float64) bool {
	if a == b {
		return true
	}
	return math.Abs(a-b) < epsilon
}
