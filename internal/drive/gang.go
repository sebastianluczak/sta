package drive

import "image"

// Gang is a crew that holds a continuous area of the city. The area is a block
// range; its edges fall on the middle of the roads, so neighbouring gangs meet
// at the centre of the crossing between them.
type Gang struct {
	Name  string
	Color [3]uint8 // R, G, B, for the minimap.

	// The blocks the gang holds, as a half-open range of columns and rows.
	Col0, Row0 int
	Col1, Row1 int
}

// gangNames and gangColours give the four crews their identity. Colours are
// strong hues that read on the dark minimap.
var (
	gangNames   = [...]string{"The Kestrels", "Dockside Crew", "The Foundry", "Marrow Boys"}
	gangColours = [...][3]uint8{
		{200, 40, 60},  // crimson
		{150, 60, 200}, // violet
		{40, 160, 90},  // emerald
		{50, 120, 210}, // azure
	}
)

// addGangs splits the city into four territories, one per gang, cut along the
// middle streets so each crew's area is continuous and they meet at crossings.
func (c *City) addGangs() {
	midCol, midRow := columns/2, rows/2
	// Reading order: north-west, north-east, south-west, south-east.
	ranges := [...]struct{ c0, r0, c1, r1 int }{
		{0, 0, midCol, midRow},
		{midCol, 0, columns, midRow},
		{0, midRow, midCol, rows},
		{midCol, midRow, columns, rows},
	}
	c.Gangs = make([]Gang, len(ranges))
	for i, r := range ranges {
		c.Gangs[i] = Gang{
			Name: gangNames[i], Color: gangColours[i],
			Col0: r.c0, Row0: r.r0, Col1: r.c1, Row1: r.r1,
		}
	}
}

// blockAt is the column and row of the block a point is in. A point on a road
// belongs to the block on its side of the road's centre line, so the boundary
// between two areas runs down the middle of the crossing.
func (c City) blockAt(x, y float64) (col, row int) {
	col = int((x - roadWidth/2) / blockPitch)
	row = int((y - roadWidth/2) / blockPitch)
	return clampInt(col, 0, columns-1), clampInt(row, 0, rows-1)
}

// GangAt reports which gang holds the area a point is in.
func (c City) GangAt(x, y float64) (Gang, bool) {
	col, row := c.blockAt(x, y)
	for _, g := range c.Gangs {
		if col >= g.Col0 && col < g.Col1 && row >= g.Row0 && row < g.Row1 {
			return g, true
		}
	}
	return Gang{}, false
}

// TerritoryRect is the area one block holds: its square, reaching to the middle
// of each surrounding road. Neighbouring blocks' squares meet at road centres.
func TerritoryRect(col, row int) image.Rectangle {
	return image.Rect(
		col*blockPitch+roadWidth/2, row*blockPitch+roadWidth/2,
		(col+1)*blockPitch+roadWidth/2, (row+1)*blockPitch+roadWidth/2,
	)
}

// GangArea is one land block's territory and the gang that holds it.
type GangArea struct {
	Rect  image.Rectangle
	Color [3]uint8
}

// GangAreas lists the territory of every land block, for the minimap to tint.
// The one-off landmarks (parks, the repair and gun shops, the banks) are left
// out, so they keep their own colours.
func (c City) GangAreas() []GangArea {
	var areas []GangArea
	for i, block := range c.Blocks {
		switch block.Kind {
		case BlockWater, BlockPark, BlockRepair, BlockGunShop, BlockBank:
			continue
		}
		col, row := i%columns, i/columns
		g, ok := c.gangAtBlock(col, row)
		if !ok {
			continue
		}
		areas = append(areas, GangArea{Rect: TerritoryRect(col, row), Color: g.Color})
	}
	return areas
}

// gangAtBlock is the gang holding a block, by its column and row.
func (c City) gangAtBlock(col, row int) (Gang, bool) {
	for _, g := range c.Gangs {
		if col >= g.Col0 && col < g.Col1 && row >= g.Row0 && row < g.Row1 {
			return g, true
		}
	}
	return Gang{}, false
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
