package game

import (
	"image"
	"testing"

	"github.com/sabre-internal/personal.sebastian-luczak1-ctr/sta/internal/drive"
)

func TestShopLotIsFoundAndDrawnOnTheMap(t *testing.T) {
	t.Parallel()

	city := drive.New().City()
	lot := shopLot(city)
	if lot.Empty() || !city.Repair.In(lot) {
		t.Fatalf("shop lot %v should hold the repair pad %v", lot, city.Repair)
	}
	img := renderMinimap(city)
	p := image.Pt((lot.Min.X+10)/minimapScale+minimapMargin, (lot.Min.Y+10)/minimapScale+minimapMargin)
	if got := img.RGBAAt(p.X, p.Y); got != minimapRepair {
		t.Errorf("the shop shows as %v on the minimap, want %v", got, minimapRepair)
	}
	if shopLot(drive.City{}) != (image.Rectangle{}) {
		t.Error("a city with no shop should have no shop lot")
	}
}

func TestRepairShopRoofsStandOut(t *testing.T) {
	t.Parallel()

	shop := roofTone(0, 0, drive.BlockRepair)
	for _, other := range append(roofTones[:], roofTone(0, 0, drive.BlockWarehouse)) {
		if shop == other {
			t.Errorf("the repair shop's roof %v is the same as another building's", shop)
		}
	}
	if shop.B <= shop.R {
		t.Errorf("repair shop roof %v should be a distinctive blue", shop)
	}
}

func TestSpendingShowsAPopupWithoutAFlash(t *testing.T) {
	t.Parallel()

	var w walletDisplay
	w.spend(drive.Purchase{Item: drive.PurchaseRepair, Cost: 50, X: 3, Y: 4})
	if len(w.popups) != 1 || w.flash != 0 {
		t.Fatalf("%d popups with flash %v, want one popup and no flash: money going out is not good news", len(w.popups), w.flash)
	}
	if p := w.popups[0]; !p.spent || p.amount != 50 || p.item != drive.PurchaseRepair || p.x != 3 || p.y != 4 {
		t.Errorf("popup %+v does not describe the purchase", p)
	}
	if purchaseLabel(drive.PurchaseRepair) != "REPAIR" || purchaseLabel(0) != "" {
		t.Error("purchase labels wrong")
	}
	for range int(popupSeconds*drive.TicksPerSecond) + 3 {
		w.step(0)
	}
	if len(w.popups) != 0 {
		t.Error("the spending popup outlived its time")
	}
}

func TestRepairBurstTwinklesOutwardsAndFades(t *testing.T) {
	t.Parallel()

	shower := newSparkShower()
	shower.repairBurst(50, 60)
	if len(shower.sparks) != 30 || len(shower.flashes) != 0 {
		t.Fatalf("%d sparkles and %d flashes, want 30 and none", len(shower.sparks), len(shower.flashes))
	}
	for _, p := range shower.sparks {
		if p.kind != kindSparkle || p.x != 50 || p.y != 60 {
			t.Fatalf("sparkle %+v should start at the car", p)
		}
	}
	for range 2 * drive.TicksPerSecond {
		shower.step()
	}
	if len(shower.sparks) != 0 {
		t.Errorf("%d sparkles after two seconds", len(shower.sparks))
	}
}
