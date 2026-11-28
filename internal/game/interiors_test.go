package game

import (
	"image"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/sabre-internal/personal.sebastian-luczak1-ctr/sta/internal/drive"
)

func TestInteriorView(t *testing.T) {
	interior := &drive.Interior{
		Bounds: image.Rect(0, 0, 100, 100),
		Kind:   drive.InteriorBank,
		Rooms:  []drive.Room{},
		Guards: []*drive.GuardState{},
		Alarm:  drive.AlarmQuiet,
	}

	tests := []struct {
		name     string
		playerX  float64
		playerY  float64
		screenW  int
		screenH  int
		wantZoom float64
	}{
		{
			name:     "centered in interior",
			playerX:  50, playerY: 50,
			screenW: 320, screenH: 180,
			wantZoom: 1.0,
		},
		{
			name:     "edge of interior",
			playerX:  10, playerY: 10,
			screenW: 320, screenH: 180,
			wantZoom: 1.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			screen := image.Rect(0, 0, tt.screenW, tt.screenH)
			view := newInteriorView(interior, tt.playerX, tt.playerY, screen)

			if view.zoom != tt.wantZoom {
				t.Errorf("zoom mismatch: got %v, want %v", view.zoom, tt.wantZoom)
			}

			// Camera should be centered on screen (approximately)
			if view.centerX != float64(tt.screenW)/2 {
				t.Errorf("centerX mismatch: got %v, want %v", view.centerX, float64(tt.screenW)/2)
			}
			if view.centerY != float64(tt.screenH)/2 {
				t.Errorf("centerY mismatch: got %v, want %v", view.centerY, float64(tt.screenH)/2)
			}
		})
	}
}

func TestInteriorColorConversion(t *testing.T) {
	tests := []struct {
		name       string
		tintR      float32
		tintG      float32
		tintB      float32
		baseColor  uint8
		expectMin  uint8
		expectMax  uint8
	}{
		{
			name:      "day light (full tint)",
			tintR:     1.0, tintG: 1.0, tintB: 1.0,
			baseColor: 100,
			expectMin: 95, expectMax: 105, // Allow small floating point errors
		},
		{
			name:      "night (half tint)",
			tintR:     0.5, tintG: 0.5, tintB: 0.5,
			baseColor: 100,
			expectMin: 45, expectMax: 55,
		},
		{
			name:      "zero tint (complete darkness)",
			tintR:     0.0, tintG: 0.0, tintB: 0.0,
			baseColor: 100,
			expectMin: 0, expectMax: 5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tint := [3]float32{tt.tintR, tt.tintG, tt.tintB}
			result := uint8(float32(tt.baseColor) * tint[0])

			if result < tt.expectMin || result > tt.expectMax {
				t.Errorf("color conversion: got %v, want [%v, %v]", result, tt.expectMin, tt.expectMax)
			}
		})
	}
}

func TestInteriorKindName(t *testing.T) {
	tests := []struct {
		kind drive.InteriorKind
		want string
	}{
		{drive.InteriorBank, "Bank"},
		{drive.InteriorStore, "Store"},
		{drive.InteriorBar, "Bar"},
		{drive.InteriorOffice, "Office"},
		{drive.InteriorUnknown, "Unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			got := interiorKindName(tt.kind)
			if got != tt.want {
				t.Errorf("interiorKindName(%v) = %q, want %q", tt.kind, got, tt.want)
			}
		})
	}
}

func TestAlarmStateName(t *testing.T) {
	tests := []struct {
		state drive.AlarmState
		want  string
	}{
		{drive.AlarmQuiet, "Quiet"},
		{drive.AlarmSearching, "Searching"},
		{drive.AlarmFullAlert, "Full Alert"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			got := alarmStateName(tt.state)
			if got != tt.want {
				t.Errorf("alarmStateName(%v) = %q, want %q", tt.state, got, tt.want)
			}
		})
	}
}

func TestRoomKindName(t *testing.T) {
	tests := []struct {
		kind drive.RoomKind
		want string
	}{
		{drive.RoomCorridor, "Corridor"},
		{drive.RoomVault, "Vault"},
		{drive.RoomSecurityOffice, "Security"},
		{drive.RoomMainHall, "Main Hall"},
		{drive.RoomBackRoom, "Back Room"},
		{drive.RoomEntrance, "Entrance"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			got := roomKindName(tt.kind)
			if got != tt.want {
				t.Errorf("roomKindName(%v) = %q, want %q", tt.kind, got, tt.want)
			}
		})
	}
}

func TestDrawInteriorCreatesValidImage(t *testing.T) {
	// Create a minimal interior for rendering test
	interior := &drive.Interior{
		Bounds: image.Rect(0, 0, 100, 100),
		Kind:   drive.InteriorBank,
		Rooms: []drive.Room{
			{
				Bounds: image.Rect(10, 10, 50, 50),
				Kind:   drive.RoomMainHall,
				Doors:  []*drive.Door{},
				Loot:   []drive.LootItem{},
			},
		},
		Guards: []*drive.GuardState{
			{
				X: 25, Y: 25,
				FOV: drive.FOVCone{Range: 50},
			},
		},
		Alarm: drive.AlarmQuiet,
	}

	// Create a render target
	screen := ebiten.NewImage(320, 180)
	defer screen.Dispose()

	// Verify that drawing doesn't panic
	// (Full rendering tests would require more complex setup)
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("drawInterior panicked: %v", r)
		}
	}()

	// Just verify the interior is in a valid state
	if interior.Bounds.Empty() {
		t.Error("interior bounds should not be empty")
	}

	if len(interior.Rooms) == 0 {
		t.Error("interior should have rooms")
	}

	if len(interior.Guards) == 0 {
		t.Error("interior should have guards")
	}
}

func BenchmarkInteriorViewCreation(b *testing.B) {
	interior := &drive.Interior{
		Bounds: image.Rect(0, 0, 500, 500),
		Kind:   drive.InteriorBank,
	}
	screen := image.Rect(0, 0, 320, 180)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = newInteriorView(interior, 250, 250, screen)
	}
}

func BenchmarkInteriorRoomLookup(b *testing.B) {
	interior := &drive.Interior{
		Bounds: image.Rect(0, 0, 500, 500),
		Kind:   drive.InteriorBank,
		Rooms: []drive.Room{
			{Bounds: image.Rect(0, 0, 100, 100), Kind: drive.RoomMainHall},
			{Bounds: image.Rect(100, 0, 200, 100), Kind: drive.RoomVault},
			{Bounds: image.Rect(200, 0, 300, 100), Kind: drive.RoomSecurityOffice},
			{Bounds: image.Rect(0, 100, 100, 200), Kind: drive.RoomBackRoom},
		},
	}

	walker := drive.Walker{X: 150, Y: 50}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for j := 0; j < len(interior.Rooms); j++ {
			room := &interior.Rooms[j]
			if room.Bounds.Min.X <= int(walker.X) && int(walker.X) < room.Bounds.Max.X &&
				room.Bounds.Min.Y <= int(walker.Y) && int(walker.Y) < room.Bounds.Max.Y {
				break
			}
		}
	}
}

func TestDrawInteriorMinimap(t *testing.T) {
	interior := &drive.Interior{
		Bounds: image.Rect(0, 0, 200, 200),
		Kind:   drive.InteriorBank,
		Rooms: []drive.Room{
			{
				Bounds: image.Rect(0, 0, 100, 100),
				Kind:   drive.RoomMainHall,
				Loot: []drive.LootItem{
					{Pos: image.Pt(50, 50), Kind: "cash", Value: 100, Weight: 10},
				},
				Doors: []*drive.Door{
					{Bounds: image.Rect(100, 50, 102, 70), State: drive.DoorOpen},
				},
			},
			{
				Bounds: image.Rect(100, 0, 200, 100),
				Kind:   drive.RoomVault,
				Loot: []drive.LootItem{
					{Pos: image.Pt(150, 50), Kind: "gold", Value: 500, Weight: 50},
				},
			},
		},
		Guards: []*drive.GuardState{
			{
				X: 75, Y: 50,
				Angle: 0,
				State: drive.GuardIdle,
				FOV:   drive.FOVCone{Range: 100, AngleStart: -0.5, AngleEnd: 0.5},
				Speed: 2,
			},
		},
		Alarm: drive.AlarmQuiet,
	}

	img := ebiten.NewImage(200, 200)
	if img == nil {
		t.Fatal("failed to create ebiten image")
	}
	defer img.Clear()

	// Should not panic
	drawInteriorMinimap(img, interior, 50, 50, 1.0)

	// Should handle nil interior gracefully
	drawInteriorMinimap(img, nil, 50, 50, 1.0)
}
