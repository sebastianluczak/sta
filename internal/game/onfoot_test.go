package game

import (
	"image/color"
	"math"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/sabre-internal/personal.sebastian-luczak1-ctr/sta/internal/drive"
)

func TestPlayersCarIsPinkAndStriped(t *testing.T) {
	t.Parallel()

	if len(vehicleBodies) != drive.VehicleColors {
		t.Fatalf("%d paint jobs, simulation hands out %d", len(vehicleBodies), drive.VehicleColors)
	}
	if got := vehicleBodies[drive.PlayerColour]; got != (color.RGBA{R: 225, G: 70, B: 99, A: 255}) {
		t.Errorf("the player's paint is %v, want pink", got)
	}
	if drive.PlayerModel != modelSports {
		t.Errorf("the player starts in model %d, want the sports car (%d)", drive.PlayerModel, modelSports)
	}
	if !hasStripe(drive.PlayerModel, drive.PlayerColour) {
		t.Error("the player's own car should always have its stripe")
	}
	if stripe := stripeFor(vehicleBodies[drive.PlayerColour]); stripe.R < 200 {
		t.Errorf("stripe %v on the pink car should be white", stripe)
	}
}

func TestDoorSpritesMatchThePaint(t *testing.T) {
	t.Parallel()

	for colour, paint := range vehicleBodies {
		door := renderDoor(paint)
		if door.Bounds().Dx() != doorLength || door.Bounds().Dy() != doorThickness {
			t.Fatalf("door %d is %v, want %dx%d", colour, door.Bounds().Size(), doorLength, doorThickness)
		}
		if door.NRGBAAt(0, 0).A != 255 || door.NRGBAAt(doorLength-1, 1).A != 255 {
			t.Errorf("door %d has transparent pixels", colour)
		}
		if door.NRGBAAt(2, 1) != glassColour {
			t.Errorf("door %d has no window", colour)
		}
	}
}

func TestDoorSwingsOutFromTheDriversSide(t *testing.T) {
	t.Parallel()

	var view ebiten.GeoM
	hinge := func(open float64, angle float64) (float64, float64) {
		opts := doorTransform(100, 50, angle, open, view)
		return opts.GeoM.Apply(doorLength, doorThickness/2.0)
	}
	tip := func(open float64, angle float64) (float64, float64) {
		opts := doorTransform(100, 50, angle, open, view)
		return opts.GeoM.Apply(0, doorThickness/2.0)
	}

	for _, open := range [...]float64{0, 0.5, 1} {
		x, y := hinge(open, 0)
		if math.Abs(x-(100+doorHingeX)) > 1e-9 || math.Abs(y-(50+doorHingeY)) > 1e-9 {
			t.Errorf("hinge at (%.2f, %.2f) with the door %.0f%% open, want it fixed by the windscreen pillar", x, y, 100*open)
		}
	}
	shutX, shutY := tip(0, 0)
	if math.Abs(shutX-(100+doorHingeX-doorLength)) > 1e-9 || math.Abs(shutY-(50+doorHingeY)) > 1e-9 {
		t.Errorf("a shut door's far end is at (%.2f, %.2f), want it lying back along the car's side", shutX, shutY)
	}
	if _, openY := tip(1, 0); openY >= shutY-3 {
		t.Errorf("an open door's far end is at y=%.2f (shut: %.2f), want it swung well out to the driver's side", openY, shutY)
	}

	// The hinge turns with the car: facing south, the driver's side is east of the car.
	x, y := hinge(1, math.Pi/2)
	if math.Abs(x-(100-doorHingeY)) > 1e-9 || math.Abs(y-(50+doorHingeX)) > 1e-9 {
		t.Errorf("hinge on a car facing south at (%.2f, %.2f), want the sprite's offset rotated a quarter turn", x, y)
	}
}

func TestPlayerOnFootHasAnOutfitOfTheirOwn(t *testing.T) {
	t.Parallel()

	if playerLook != drive.PedLooks {
		t.Fatalf("playerLook = %d, want the first outfit after the %d the simulation hands out", playerLook, drive.PedLooks)
	}
	var sprites pedSprites
	if len(sprites.walk) != drive.PedLooks+2 || len(sprites.down) != drive.PedLooks+2 {
		t.Errorf("sprite tables have %d and %d outfits, want %d: the crowd's, the player's and the police's", len(sprites.walk), len(sprites.down), drive.PedLooks+2)
	}
}

func TestDrinkDropsAreTinyRedAndPoolless(t *testing.T) {
	t.Parallel()

	shower := newSparkShower()
	shower.drinkBurst(50, 60)
	if len(shower.sparks) != 16 {
		t.Fatalf("a spilled drink threw %d drops, want 16", len(shower.sparks))
	}
	if len(shower.flashes) != 0 {
		t.Error("a dropped drink must not flash like a collision")
	}
	var east, west, north, south int
	for _, drop := range shower.sparks {
		if drop.kind != kindDrink || drop.x != 50 || drop.y != 60 {
			t.Fatalf("drop %+v should be a drink drop starting at the spill", drop)
		}
		if speed := math.Hypot(drop.vx, drop.vy); speed < 20 || speed > 75 {
			t.Errorf("drop flies at %.1f px/s, want a gentle splash", speed)
		}
		switch {
		case drop.vx > 0:
			east++
		case drop.vx < 0:
			west++
		}
		switch {
		case drop.vy > 0:
			south++
		case drop.vy < 0:
			north++
		}
	}
	if east == 0 || west == 0 || north == 0 || south == 0 {
		t.Errorf("drops went east %d west %d north %d south %d, want a splash in every direction", east, west, north, south)
	}
	for range 2 * drive.TicksPerSecond {
		shower.step()
	}
	if len(shower.sparks) != 0 {
		t.Errorf("%d drops still in the air after two seconds", len(shower.sparks))
	}
}
