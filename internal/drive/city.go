package drive

import (
	"cmp"
	"image"
	"math"
	"slices"
)

const (
	blockPitch = 256
	roadWidth  = 64
	columns    = 16
	rows       = 12

	riverCol  = 5
	poleArm   = 14 // How far a lamp head reaches over the road.
	poleInset = 1  // How far a pole foot stands in from the curb.
	pedInset  = 7  // How far a sidewalk path runs inside the lot edge.

	// The repair shop is the block at this column and row: two buildings with a drive-through bay between them that
	// runs the whole way across the block, from one street to the next.
	repairCol, repairRow = 1, 2

	// The gun shop is the block just west of the repair shop: one big building with its door facing the street.
	gunCol, gunRow = 0, 2

	// The fence is the larger building of this downtown block, far from the warehouses to the south and east.
	fenceCol, fenceRow = 7, 3
)

var banks = [...]image.Point{{7, 2}, {8, 4}}

// bridgeStreets lists, in ascending order, the horizontal streets that cross the river.
var bridgeStreets = [...]int{2, 5, 8, 11}

// parks lists the (column, row) blocks laid out as parks.
var parks = [...]image.Point{{2, 2}, {3, 2}, {4, 0}, {1, 4}, {6, 5}, {7, 5}, {9, 9}}

// BlockKind distinguishes the city block silhouettes and surfaces.
type BlockKind int

const (
	BlockDowntown BlockKind = iota + 1
	BlockWarehouse
	BlockPark
	BlockParking
	BlockWater
	BlockRepair  // The drive-through repair shop.
	BlockGunShop // The gun shop.
	BlockBank
)

// Block describes a sidewalk or lot and any solid building footprints.
type Block struct {
	Lot       image.Rectangle
	Buildings []image.Rectangle
	Kind      BlockKind
	// Interiors says, for each building, which entry of City.Interiors is its inside, or -1 for a building that cannot
	// be entered. It may be shorter than Buildings, which means the same.
	Interiors []int
}

// interiorIndex is the index in City.Interiors of a building's inside, or -1 if it has none.
func (b Block) interiorIndex(building int) int {
	if building < len(b.Interiors) {
		return b.Interiors[building]
	}
	return -1
}

// ShopKind says what a shop sells.
type ShopKind int

const (
	ShopGuns ShopKind = iota + 1
	ShopStore
	ShopCafe
	ShopBar
)

// Shop is a shop with a mat outside its door; the shopkeeper inside does the selling.
type Shop struct {
	Kind ShopKind
	Door image.Rectangle // The mat outside.
}

// Pole is a street lamp standing on a curb with its lamp head reaching over the road.
type Pole struct {
	Base image.Point
	Head image.Point
}

// Node is a corner of the sidewalk path around a lot. Node 4*i+k is corner k (NW, NE, SE, SW) of Blocks[i].
type Node struct {
	Pos   image.Point
	Links []Link
}

// Link is a walkable edge to another node.
type Link struct {
	To         int
	IsCrossing bool // Crosses a street instead of following a lot edge.
}

// City holds fixed geometry. Its slices are read-only after generation.
type City struct {
	Bounds      image.Rectangle
	StreetsX    []int // Vertical street centerlines.
	StreetsY    []int // Horizontal street centerlines.
	Blocks      []Block
	Repair      image.Rectangle   // The pad in the middle of the repair bay, where a stopped car is repaired.
	Shops       []Shop            // Shops the player can walk into.
	Interiors   []Interior        // Buildings the player can walk inside.
	Booths      []Booth           // Telephone booths, which ring with missions.
	Towels      []Towel           // Towels on the beach.
	Playable    image.Rectangle   // Everything cars and people can reach: the island, its beach and some of the sea.
	Water       []image.Rectangle // Solid: the car stops at the shore.
	Bridges     []image.Rectangle // Road decks between the water segments they span.
	Poles       []Pole
	Nodes       []Node       // Sidewalk graph for pedestrians; water lots have no links.
	Gangs       []Gang       // Four crews, each holding a continuous area of the city.
	Districts   []District   // Named parts of the city; every block is in exactly one.
	StreetNames []StreetName // The named street lines; most streets are unnamed.
}

func newCity() City {
	city := City{
		Bounds:   image.Rect(0, 0, columns*blockPitch+roadWidth, rows*blockPitch+roadWidth),
		Playable: image.Rect(0, 0, columns*blockPitch+roadWidth, rows*blockPitch+roadWidth).Inset(-(BeachWidth + seaReach)),
		StreetsX: make([]int, columns+1),
		StreetsY: make([]int, rows+1),
		Blocks:   make([]Block, 0, columns*rows),
		Water:    []image.Rectangle{},
		Bridges:  make([]image.Rectangle, 0, len(bridgeStreets)),
		Poles:    []Pole{},
	}
	for col := range city.StreetsX {
		city.StreetsX[col] = col*blockPitch + roadWidth/2
	}
	for row := range city.StreetsY {
		city.StreetsY[row] = row*blockPitch + roadWidth/2
	}
	city.addWater()
	for row := range rows {
		for col := range columns {
			lot := lots(col, row, col, row)
			submerged := slices.ContainsFunc(city.Water, func(water image.Rectangle) bool { return lot.In(water) })
			city.Blocks = append(city.Blocks, makeBlock(col, row, submerged))
		}
	}
	if shop := city.Blocks[gunRow*columns+gunCol]; shop.Kind == BlockGunShop {
		city.Shops = append(city.Shops, Shop{Kind: ShopGuns, Door: image.Rect(84, 26, 108, 48).Add(shop.Lot.Min)})
		shop.Interiors[0] = len(city.Interiors)
		city.Interiors = append(city.Interiors, gunShopInterior(shop.Buildings[0]))
	}
	city.addDowntownInteriors()
	city.addWarehouseInteriors()
	city.addBankInteriors()
	city.addBooths()
	if shop := city.Blocks[repairRow*columns+repairCol]; shop.Kind == BlockRepair {
		city.Repair = image.Rect(80, 70, 112, 122).Add(shop.Lot.Min)
	}
	city.addPoles()
	city.addNodes()
	city.addBeach()
	city.addDistricts()
	city.addGangs()
	return city
}

// lots spans the lots from (col0, row0) to (col1, row1) inclusive, including the streets between them.
func lots(col0, row0, col1, row1 int) image.Rectangle {
	return image.Rect(
		col0*blockPitch+roadWidth,
		row0*blockPitch+roadWidth,
		(col1+1)*blockPitch,
		(row1+1)*blockPitch,
	)
}

// addWater lays a river down the map with bridge decks where the bridge streets cross it, plus a lake.
func (c *City) addWater() {
	river := lots(riverCol, 0, riverCol, rows-1)
	top := 0
	for _, street := range bridgeStreets {
		deck := image.Rect(river.Min.X, street*blockPitch, river.Max.X, street*blockPitch+roadWidth)
		first := top
		if len(c.Bridges) == 0 {
			first = c.Bounds.Min.Y - (BeachWidth + seaReach + 50) // The river runs on through the beach to the sea.
		}
		c.addWaterBody(image.Rect(river.Min.X, first, river.Max.X, deck.Min.Y))
		c.Bridges = append(c.Bridges, deck)
		top = deck.Max.Y
	}
	c.addWaterBody(image.Rect(river.Min.X, top, river.Max.X, c.Bounds.Max.Y+BeachWidth+seaReach+50))
	c.addWaterBody(lots(11, 7, 12, 8))
}

// addWaterBody skips empty rectangles, which would otherwise collide as a bare line.
func (c *City) addWaterBody(water image.Rectangle) {
	if !water.Empty() {
		c.Water = append(c.Water, water)
	}
}

// addPoles staggers a lamp along each curb of every street segment, leaving out submerged streets.
func (c *City) addPoles() {
	const half = roadWidth / 2
	for _, y := range c.StreetsY {
		for col := range columns {
			x := col*blockPitch + roadWidth
			c.addPole(image.Pt(x+48, y-half+poleInset), image.Pt(0, 1))
			c.addPole(image.Pt(x+144, y+half-poleInset), image.Pt(0, -1))
		}
	}
	for _, x := range c.StreetsX {
		for row := range rows {
			y := row*blockPitch + roadWidth
			c.addPole(image.Pt(x-half+poleInset, y+144), image.Pt(1, 0))
			c.addPole(image.Pt(x+half-poleInset, y+48), image.Pt(-1, 0))
		}
	}
}

func (c *City) addPole(base, toward image.Point) {
	if slices.ContainsFunc(c.Water, func(water image.Rectangle) bool { return base.In(water) }) {
		return
	}
	c.Poles = append(c.Poles, Pole{Base: base, Head: base.Add(toward.Mul(poleArm))})
}

// addNodes walks a path around every dry lot and joins neighbouring lots with street crossings at their corners.
func (c *City) addNodes() {
	c.Nodes = make([]Node, 4*len(c.Blocks))
	connect := func(a, b int, isCrossing bool) {
		c.Nodes[a].Links = append(c.Nodes[a].Links, Link{To: b, IsCrossing: isCrossing})
		c.Nodes[b].Links = append(c.Nodes[b].Links, Link{To: a, IsCrossing: isCrossing})
	}
	for i, block := range c.Blocks {
		path := block.Lot.Inset(pedInset)
		corners := [4]image.Point{path.Min, {X: path.Max.X, Y: path.Min.Y}, path.Max, {X: path.Min.X, Y: path.Max.Y}}
		for k, corner := range corners {
			c.Nodes[4*i+k].Pos = corner
		}
	}
	for i, block := range c.Blocks {
		if block.Kind == BlockWater {
			continue
		}
		for k := range 4 {
			connect(4*i+k, 4*i+(k+1)%4, false)
		}
		if east := i + 1; i%columns+1 < columns && c.Blocks[east].Kind != BlockWater {
			connect(4*i+1, 4*east, true)
			connect(4*i+2, 4*east+3, true)
		}
		if south := i + columns; i/columns+1 < rows && c.Blocks[south].Kind != BlockWater {
			connect(4*i+3, 4*south, true)
			connect(4*i+2, 4*south+1, true)
		}
	}
}

func makeBlock(col, row int, submerged bool) Block {
	origin := image.Pt(col*blockPitch+roadWidth, row*blockPitch+roadWidth)
	block := Block{
		Lot:       image.Rect(0, 0, blockPitch-roadWidth, blockPitch-roadWidth).Add(origin),
		Buildings: []image.Rectangle{},
	}
	switch {
	case submerged:
		block.Kind = BlockWater
	case col == gunCol && row == gunRow:
		block.Kind = BlockGunShop
		block.Buildings = append(block.Buildings, image.Rect(24, 48, 168, 172).Add(origin))
	case col == repairCol && row == repairRow:
		block.Kind = BlockRepair
		block.Buildings = append(block.Buildings,
			image.Rect(16, 16, 80, 176).Add(origin),
			image.Rect(112, 16, 176, 176).Add(origin),
		)
	case slices.Contains(banks[:], image.Pt(col, row)):
		block.Kind = BlockBank
		block.Buildings = append(block.Buildings, image.Rect(16, 24, 176, 168).Add(origin))
	case slices.Contains(parks[:], image.Pt(col, row)):
		block.Kind = BlockPark
	case (col+2*row)%7 == 3:
		block.Kind = BlockParking
	case row >= 8 || col >= 11:
		block.Kind = BlockWarehouse
		block.Buildings = append(block.Buildings,
			image.Rect(16, 24, 171, 109).Add(origin),
			image.Rect(30, 132, 144, 171).Add(origin),
		)
	default:
		block.Kind = BlockDowntown
		offset := 6 * ((2*col + row) % 4)
		block.Buildings = append(block.Buildings,
			image.Rect(14, 14, 79+offset, 124).Add(origin),
			image.Rect(124, 20+offset, 175, 150).Add(origin),
			image.Rect(20, 151, 85+offset, 175).Add(origin),
		)
	}
	block.Interiors = slices.Repeat([]int{-1}, len(block.Buildings))
	return block
}

func (c City) fits(x, y float64) bool { return c.clearFor(x, y, carRadius) }

// clearFor reports whether a circle of the given radius at (x, y) stays on the map and off rivers and buildings. The
// sea itself is not solid: cars can drive into it, and drown.
func (c City) clearFor(x, y, radius float64) bool {
	bounds := c.Playable.Inset(int(math.Ceil(radius)))
	if x < float64(bounds.Min.X) || x > float64(bounds.Max.X) ||
		y < float64(bounds.Min.Y) || y > float64(bounds.Max.Y) {
		return false
	}

	for _, water := range c.Water {
		if touches(x, y, radius, water) {
			return false
		}
	}
	for _, block := range c.Blocks {
		for i, building := range block.Buildings {
			if index := block.interiorIndex(i); index >= 0 {
				if c.Interiors[index].blocks(x, y, radius) {
					return false
				}
				continue
			}
			if touches(x, y, radius, building) {
				return false
			}
		}
	}
	return true
}

// touches reports whether the circle centred at (x, y) overlaps the rectangle.
func touches(x, y, radius float64, rect image.Rectangle) bool {
	dx := x - clamp(x, float64(rect.Min.X), float64(rect.Max.X))
	dy := y - clamp(y, float64(rect.Min.Y), float64(rect.Max.Y))
	return dx*dx+dy*dy < radius*radius
}

// PolesNear returns up to limit poles whose lamp heads lie within reach of (x, y) and in plain sight of it,
// nearest first.
func (c City) PolesNear(x, y, reach float64, limit int) []Pole {
	type candidate struct {
		pole     Pole
		distance float64
	}
	found := []candidate{}
	for _, pole := range c.Poles {
		headX, headY := float64(pole.Head.X), float64(pole.Head.Y)
		dx, dy := headX-x, headY-y
		distance := dx*dx + dy*dy
		if distance < reach*reach && c.sees(x, y, headX, headY) {
			found = append(found, candidate{pole: pole, distance: distance})
		}
	}
	slices.SortFunc(found, func(a, b candidate) int { return cmp.Compare(a.distance, b.distance) })

	poles := make([]Pole, 0, min(limit, len(found)))
	for _, near := range found[:min(limit, len(found))] {
		poles = append(poles, near.pole)
	}
	return poles
}
