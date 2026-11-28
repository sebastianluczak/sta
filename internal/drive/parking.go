package drive

import "image"

const (
	stallWidth = 14 // Distance between the painted lines of a bay.
	stallDepth = 24 // Length of those lines.
	stallRowY  = 50 // How far each row of bays sits from the middle of the lot.
)

// StallDividers returns the x positions of the painted lines that split a car park lot into bays.
func StallDividers(lot image.Rectangle) []int {
	var dividers []int
	for x := lot.Min.X + 18; x < lot.Max.X-14; x += stallWidth {
		dividers = append(dividers, x)
	}
	return dividers
}

// StallRows returns the y positions of the middle of the two rows of bays and the length of the lines painted in each.
func StallRows(lot image.Rectangle) (rows [2]int, depth int) {
	mid := lot.Min.Y + lot.Dy()/2
	return [2]int{mid - stallRowY, mid + stallRowY}, stallDepth
}

// stallCentres returns the middle of every bay in the lot.
func stallCentres(lot image.Rectangle) []image.Point {
	dividers := StallDividers(lot)
	rows, _ := StallRows(lot)
	var centres []image.Point
	for i := 0; i+1 < len(dividers); i++ {
		for _, y := range rows {
			centres = append(centres, image.Pt(dividers[i]+stallWidth/2, y))
		}
	}
	return centres
}
