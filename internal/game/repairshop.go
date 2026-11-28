package game

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/sabre-internal/personal.sebastian-luczak1-ctr/sta/internal/drive"
)

// repairedSeconds is how long the card keeps saying "REPAIRED" after the car is done.
const repairedSeconds = 1.8

// drawRepairBay paints the repair shop's lot: a dark road through the middle with edge lines, hazard stripes where
// it meets each street, chevrons showing the way, and a pad with a white cross where the car stops.
func drawRepairBay(dst *ebiten.Image, lot image.Rectangle) {
	left, right := lot.Min.X+80, lot.Min.X+112
	asphalt := albedo(30, 34, 48)
	fill(dst, image.Rect(left, lot.Min.Y, right, lot.Max.Y), asphalt)

	yellow, black := albedo(150, 124, 30), albedo(18, 20, 28)
	for _, x := range [...]int{left, right - 1} {
		fill(dst, image.Rect(x, lot.Min.Y+16, x+1, lot.Max.Y-16), yellow)
	}
	// Hazard stripes across both mouths of the bay.
	for _, band := range [...]int{lot.Min.Y + 5, lot.Max.Y - 15} {
		for y := band; y < band+10; y++ {
			for x := left; x < right; x++ {
				ink := yellow
				if ((x+y)/4)%2 == 0 {
					ink = black
				}
				fill(dst, image.Rect(x, y, x+1, y+1), ink)
			}
		}
	}

	// Chevrons pointing south, the direction the sign faces.
	white := albedo(120, 126, 150)
	centre := (left + right) / 2
	for _, y := range [...]int{lot.Min.Y + 34, lot.Min.Y + 50, lot.Max.Y - 62, lot.Max.Y - 46} {
		for i := range 5 {
			fill(dst, image.Rect(centre-4+i, y+i, centre-3+i, y+i+1), white)
			fill(dst, image.Rect(centre+4-i, y+i, centre+5-i, y+i+1), white)
		}
	}

	// The pad.
	pad := image.Rect(left, lot.Min.Y+70, right, lot.Min.Y+122)
	fill(dst, pad, albedo(24, 80, 98))
	for _, edge := range [...]image.Rectangle{
		image.Rect(pad.Min.X, pad.Min.Y, pad.Max.X, pad.Min.Y+1),
		image.Rect(pad.Min.X, pad.Max.Y-1, pad.Max.X, pad.Max.Y),
		image.Rect(pad.Min.X, pad.Min.Y, pad.Min.X+1, pad.Max.Y),
		image.Rect(pad.Max.X-1, pad.Min.Y, pad.Max.X, pad.Max.Y),
	} {
		fill(dst, edge, white)
	}
	mid := pad.Min.Add(pad.Size().Div(2))
	fill(dst, image.Rect(mid.X-2, mid.Y-9, mid.X+2, mid.Y+9), albedo(210, 220, 235))
	fill(dst, image.Rect(mid.X-9, mid.Y-2, mid.X+9, mid.Y+2), albedo(210, 220, 235))
}

// shopLot finds the repair shop's lot in the city, or an empty rectangle if there is none.
func shopLot(city drive.City) image.Rectangle {
	for _, block := range city.Blocks {
		if block.Kind == drive.BlockRepair {
			return block.Lot
		}
	}
	return image.Rectangle{}
}

// repairCard is the notice at the top of the screen that tells a driver near the shop what it offers and, once a
// repair is under way, how far along it is.
func (h *hud) repairCard() {
	g := h.g
	title, message := "REPAIR SHOP", ""
	accent, ink := menuTeal, hudBright
	progress, working := g.sim.Repairing()
	switch offer := g.sim.RepairOffer(); {
	case g.repairedFlash > 0:
		message, accent = "REPAIRED!", menuTeal
	case offer == drive.OfferWorking:
		message = "REPAIRING"
	case offer == drive.OfferReady:
		title, message = "REPAIR SHOP  50", "STOP IN THE BAY"
	case offer == drive.OfferTooPoor:
		message, accent, ink = "NEED 50 COINS", menuPink, menuPink
	case offer == drive.OfferNotNeeded:
		message, ink = "NO REPAIRS NEEDED", hudDim
	default:
		return
	}

	inner := max(h.width(title, h.label), h.width(message, h.clock))
	width := inner + 2*h.pad
	height := 2*h.pad + h.label + h.gap*0.4 + h.clock
	if working {
		height += h.gap*0.5 + h.label*0.6
	}
	x, y := (h.w-width)/2, h.margin
	h.panel(rect(x, y, width, height), accent, 1)
	h.text(title, h.label, x+h.pad, y+h.pad, hudDim)
	h.text(message, h.clock, x+h.pad, y+h.pad+h.label+h.gap*0.4, ink)
	if working && g.repairedFlash <= 0 {
		barY := y + h.pad + h.label + h.gap*0.4 + h.clock + h.gap*0.5
		fill(h.dst, rect(x+h.pad, barY, inner, h.label*0.6), fade(hudBright, 0.12))
		fill(h.dst, rect(x+h.pad, barY, inner*progress, h.label*0.6), fade(menuTeal, 1))
	}
}
