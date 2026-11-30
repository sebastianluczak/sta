package drive

import "image"

const (
	boothSize = 7
	// boothReach is how close to a telephone booth the player must stand to pick up its phone.
	boothReach = 14.0
	// boothEvery makes one block in this many have a booth by its street.
	boothEvery = 6
)

// Booth is a telephone booth standing on the pavement.
type Booth struct {
	Rect image.Rectangle // Its footprint, in world pixels.
}

// Centre is the middle of the booth.
func (b Booth) Centre() (x, y float64) {
	return float64(b.Rect.Min.X+b.Rect.Max.X) / 2, float64(b.Rect.Min.Y+b.Rect.Max.Y) / 2
}

// addBooths stands a telephone booth by the street on roughly one block in six: in the gap between the buildings of a
// downtown block, and by the north edge of a warehouse lot or a car park, where nothing else stands.
func (c *City) addBooths() {
	for i, block := range c.Blocks {
		switch block.Kind {
		case BlockDowntown, BlockWarehouse, BlockParking:
		default:
			continue
		}
		h := uint32(i+1) * 2654435761
		if h>>9%boothEvery != 0 {
			continue
		}
		x := 110 + int(h>>17%17) - 8 // Clear of the first downtown building, which ends by 97, and short of the second at 124.
		const y = 13                 // Beside the sidewalk path, not on it.
		rect := image.Rect(x-boothSize/2, y-boothSize/2, x+boothSize/2+1, y+boothSize/2+1).Add(block.Lot.Min)
		c.Booths = append(c.Booths, Booth{Rect: rect})
	}
}

// boothBlocks reports whether a circle at (x, y) touches a telephone booth. Booths are solid to the player and their car;
// pedestrians keep to the sidewalk path beside them.
func (c City) boothBlocks(x, y, radius float64) bool {
	for _, booth := range c.Booths {
		if touches(x, y, radius, booth.Rect) {
			return true
		}
	}
	return false
}
