package game

import (
	"math"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/sabre-internal/personal.sebastian-luczak1-ctr/sta/internal/drive"
)

func TestCombatKeys(t *testing.T) {
	t.Parallel()

	held := map[ebiten.Key]bool{}
	tapped := map[ebiten.Key]bool{}
	pressed := func(k ebiten.Key) bool { return held[k] }
	justPressed := func(k ebiten.Key) bool { return tapped[k] }

	if fire, next, selected := combatKeys(pressed, justPressed); fire || next || selected != drive.WeaponNone {
		t.Error("no keys pressed should do nothing")
	}
	held[ebiten.KeySpace] = true
	tapped[ebiten.KeyTab] = true
	tapped[ebiten.Key2] = true
	fire, next, selected := combatKeys(pressed, justPressed)
	if !fire || !next || selected != drive.WeaponSMG {
		t.Errorf("fire %v next %v selected %v; want fire, next and the SMG", fire, next, selected)
	}
	if len(weaponKeys) != len(drive.Weapons) {
		t.Errorf("%d weapon keys for %d weapons", len(weaponKeys), len(drive.Weapons))
	}
	for _, w := range drive.Weapons {
		if gunLengths[w] <= 0 {
			t.Errorf("weapon %v has no sprite size", w)
		}
	}
	if !(gunLengths[drive.WeaponPistol] < gunLengths[drive.WeaponSMG] && gunLengths[drive.WeaponSMG] < gunLengths[drive.WeaponShotgun]) {
		t.Error("guns should be longer from the pistol to the shotgun")
	}
}

func TestShopkeeperMessages(t *testing.T) {
	t.Parallel()

	if message, ok := buyMessage(drive.BuyOK); !ok || message == "" {
		t.Error("a sale should be good news")
	}
	for _, result := range []drive.BuyResult{drive.BuyTooPoor, drive.BuyWanted, drive.BuyFull, drive.BuyNotHere, drive.BuyNoSuchItem} {
		if message, ok := buyMessage(result); ok || message == "" {
			t.Errorf("result %v should be a refusal with a message", result)
		}
	}
	a, _ := buyMessage(drive.BuyTooPoor)
	b, _ := buyMessage(drive.BuyWanted)
	if a == b {
		t.Error("being too poor and being wanted should be told apart")
	}
}

func TestPurchaseLabelsForTheGunShop(t *testing.T) {
	t.Parallel()

	if purchaseLabel(drive.PurchaseWeapon) != "WEAPON" || purchaseLabel(drive.PurchaseAmmo) != "AMMO" {
		t.Error("gun shop purchases need labels for their popups")
	}
}

func TestSirensAlternateRedAndBlue(t *testing.T) {
	t.Parallel()

	if sirenPhase(0) != 0 || sirenPhase(sirenTicks) != 1 || sirenPhase(2*sirenTicks) != 0 {
		t.Error("the roof lights should swap every few ticks")
	}
	_, redY := sirenOffset(0)
	_, blueY := sirenOffset(1)
	if redY*blueY >= 0 {
		t.Errorf("red light at y=%v and blue at y=%v: they should sit either side of the car", redY, blueY)
	}
	redX, _ := sirenOffset(0)
	if math.Abs(redX) > carWidth/2 {
		t.Error("the roof lights should be on the roof")
	}
}

func TestStarOutlineAlternatesPointsAndNotches(t *testing.T) {
	t.Parallel()

	points := starPoints(100, 50, 10)
	if len(points) != 10 {
		t.Fatalf("%d points, want 10", len(points))
	}
	for i, p := range points {
		d := math.Hypot(p.x-100, p.y-50)
		want := 10.0
		if i%2 == 1 {
			want = 4.2
		}
		if math.Abs(d-want) > 1e-9 {
			t.Errorf("point %d is %.2f from the centre, want %.2f", i, d, want)
		}
	}
	if points[0].y >= 50 {
		t.Error("a star should point upwards")
	}
}

func TestPoliceCarLooksLikeOne(t *testing.T) {
	t.Parallel()

	cop := renderPoliceCar()
	if cop.Bounds().Dx() != carWidth || cop.Bounds().Dy() != carHeight {
		t.Fatalf("police car is %v, want %dx%d", cop.Bounds().Size(), carWidth, carHeight)
	}
	plain := renderCar(modelSedan, color255(232, 232, 238), color255(232, 232, 238), false, false)
	if n := differences(cop, plain); n < 20 {
		t.Errorf("a police car differs from a white sedan in only %d pixels", n)
	}
	if luminance(cop.NRGBAAt(14, 4)) > 60 || luminance(cop.NRGBAAt(2, 4)) > 60 {
		t.Error("the bonnet and boot should be black")
	}
	if luminance(cop.NRGBAAt(5, 3)) > 120 && luminance(cop.NRGBAAt(11, 3)) > 120 {
		// The windows are dark glass whatever the paint.
		t.Error("the glass should still be dark")
	}
	if luminance(cop.NRGBAAt(7, 4)) > 90 {
		t.Errorf("the light bar should be a dark strip on the roof, got luminance %.0f", luminance(cop.NRGBAAt(7, 4)))
	}
	if sirenRedY >= sirenBlueY {
		t.Error("the red light should be on the driver's side, above the blue")
	}
}

func TestPoliceOfficerWearsAUniform(t *testing.T) {
	t.Parallel()

	cop := pedLooks[copLook]
	if !cop.badge || cop.style != hairCap || cop.shirt.B <= cop.shirt.R {
		t.Errorf("the officer's look %+v should be a navy uniform with a cap and badge", cop)
	}
	img := renderPed(cop, 0)
	for _, y := range []int{1, 7} {
		if img.NRGBAAt(4, y) != nrgba(rgb(240, 200, 70)) {
			t.Errorf("shoulder pixel (4, %d) is %v, want gold", y, img.NRGBAAt(4, y))
		}
	}
	for i, look := range pedLooks[:copLook] {
		if look.shirt == cop.shirt {
			t.Errorf("outfit %d wears the police uniform", i)
		}
		if look.badge {
			t.Errorf("outfit %d has a badge", i)
		}
	}
}

func TestGunShopShowsOnTheMapAndHasItsOwnRoof(t *testing.T) {
	t.Parallel()

	city := drive.New().City()
	if len(city.Shops) != 1 {
		t.Fatalf("%d shops, want the gun shop", len(city.Shops))
	}
	door := city.Shops[0].Door
	for _, block := range city.Blocks {
		if block.Kind != drive.BlockGunShop {
			continue
		}
		p := block.Lot.Min.Add(block.Lot.Size().Div(2))
		img := renderMinimap(city)
		if got := img.RGBAAt(p.X/minimapScale+minimapMargin, 12/minimapScale+0+block.Lot.Min.Y/minimapScale+minimapMargin); got == minimapRoad {
			t.Error("the gun shop lot is painted as road on the map")
		}
		if !door.In(block.Lot) {
			t.Errorf("door %v is outside the shop's lot %v", door, block.Lot)
		}
		return
	}
	t.Fatal("the city has no gun shop block")
}

func TestGunShopRoofIsItsOwnColour(t *testing.T) {
	t.Parallel()

	gun := roofTone(0, 0, drive.BlockGunShop)
	for _, other := range append(roofTones[:], roofTone(0, 0, drive.BlockWarehouse), roofTone(0, 0, drive.BlockRepair)) {
		if gun == other {
			t.Errorf("the gun shop roof %v matches another building", gun)
		}
	}
	if gun.R <= gun.B {
		t.Errorf("gun shop roof %v should be red", gun)
	}
}
