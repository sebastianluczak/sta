package drive

import (
	"image"
	"math"
	"math/rand/v2"
	"slices"
	"sync"
)

const (
	doorWidth = 12
	laneDepth = 18 // How far in from a door nothing may stand.
	// MaxLamps is the most ceiling lamps an interior may have.
	MaxLamps = 6
	// MaxFurniture is the most pieces of furniture an interior may hold.
	MaxFurniture = 16
	// MaxOpenings is the most doors and windows an interior may have.
	MaxOpenings = 8

	gridStep    = 2    // Pixels between the points the walkability check visits.
	minCoverage = 0.92 // How much of the open floor a walker must be able to reach.
)

// generatedKey identifies a layout: what the building is and which kind of place it was made into.
type generatedKey struct {
	building image.Rectangle
	kind     InteriorKind
}

// generated remembers each building's layout: the same footprint always gives the same inside, and working it out
// takes a moment.
var generated sync.Map

// addDowntownInteriors lets the player into the two larger buildings of every downtown block. The third is a
// narrow strip, too shallow to hold a room.
func (c *City) addDowntownInteriors() {
	for i := range c.Blocks {
		block := &c.Blocks[i]
		if block.Kind != BlockDowntown {
			continue
		}
		for j := range min(2, len(block.Buildings)) {
			kind := InteriorKind(0) // Whatever the building's position suggests.
			if i == fenceRow*columns+fenceCol && j == 0 {
				kind = InteriorFence
			}
			block.Interiors[j] = len(c.Interiors)
			c.Interiors = append(c.Interiors, generateInterior(block.Buildings[j], kind))
		}
	}
}

// addWarehouseInteriors lets the player into the big building of every warehouse lot. The second is too shallow for a
// room, like the narrow downtown strips.
func (c *City) addWarehouseInteriors() {
	for i := range c.Blocks {
		block := &c.Blocks[i]
		if block.Kind == BlockWarehouse {
			block.Interiors[0] = len(c.Interiors)
			c.Interiors = append(c.Interiors, generateInterior(block.Buildings[0], InteriorWarehouse))
		}
	}
}

func (c *City) addBankInteriors() {
	for i := range c.Blocks {
		block := &c.Blocks[i]
		if block.Kind == BlockBank {
			block.Interiors[0] = len(c.Interiors)
			c.Interiors = append(c.Interiors, generateInterior(block.Buildings[0], InteriorBank))
		}
	}
}

// generateInterior lays out the inside of a building from its footprint alone: of the kind given, or if that is zero of
// whichever ordinary kind the building's position suggests. A layout that leaves part of the floor cut off is thrown
// away and another tried; if none works the room is left empty.
func generateInterior(building image.Rectangle, want InteriorKind) Interior {
	key := generatedKey{building, want}
	if cached, ok := generated.Load(key); ok {
		return cached.(Interior)
	}
	seed := uint64(building.Min.X)*73856093 ^ uint64(building.Min.Y)*19349663 ^ 0x9e3779b97f4a7c15
	seed ^= seed >> 29
	seed *= 0xbf58476d1ce4e5b9
	seed ^= seed >> 32
	kind := want
	if kind == 0 {
		kind = InteriorStore + InteriorKind(seed%4)
	}

	var in Interior
	found := false
	for attempt := range uint64(24) {
		in, found = layoutInterior(building, kind, rand.New(rand.NewPCG(seed, attempt)), true)
		if found {
			break
		}
	}
	if !found {
		// Nothing worked: leave the place empty. A shop needs its counter, so it becomes an empty office.
		fallback := InteriorOffice
		if kind == InteriorWarehouse {
			fallback = InteriorWarehouse
		}
		in, _ = layoutInterior(building, fallback, rand.New(rand.NewPCG(seed, 99)), false)
	}
	generated.Store(key, in)
	return in
}

// layoutInterior makes one attempt at a building's inside and reports whether a walker can get about all of it.
func layoutInterior(building image.Rectangle, kind InteriorKind, rng *rand.Rand, furnish bool) (Interior, bool) {
	w, h, t := building.Dx(), building.Dy(), WallThickness
	floor := image.Rect(t, t, w-t, h-t)
	frontX, backX := doorCentre(rng, w), doorCentre(rng, w)
	p := planner{floor: floor, rng: rng, clear: []image.Rectangle{
		image.Rect(frontX-9, t, frontX+9, t+laneDepth),
		image.Rect(backX-9, h-t-laneDepth, backX+9, h-t),
	}}
	if furnish {
		switch kind {
		case InteriorStore:
			p.store()
		case InteriorCafe:
			p.cafe()
		case InteriorOffice:
			p.office()
		case InteriorLounge:
			p.lounge()
		case InteriorWarehouse:
			p.warehouse()
		case InteriorFence:
			p.fence()
		case InteriorBank:
			p.bank()
		}
	}
	lamps, lit := p.lamps()

	openings := []Opening{
		{OpeningDoor, image.Rect(frontX-doorWidth/2, 0, frontX+doorWidth/2, t), image.Pt(0, 1)},
		{OpeningDoor, image.Rect(backX-doorWidth/2, h-t, backX+doorWidth/2, h), image.Pt(0, -1)},
	}
	openings = append(openings, windowsFor(w, h, frontX, backX, rng)...)

	origin := building.Min
	for i := range openings {
		openings[i].Span = openings[i].Span.Add(origin)
	}
	furniture := make([]Furniture, len(p.items))
	for i, item := range p.items {
		furniture[i] = Furniture{Rect: item.Rect.Add(origin), Kind: item.Kind, Height: item.Height}
	}
	for i := range lamps {
		lamps[i] = lamps[i].Add(origin)
	}

	in := newInterior(building, openings, furniture, lamps)
	in.Kind = kind
	in.Main, in.Style = floor.Add(origin), floorFor(kind, rng)
	in.Mat = image.Rect(frontX-10, t, frontX+10, t+8).Add(origin)
	in.stock(rng)
	for i := range in.Furniture {
		if in.Furniture[i].Kind == FurnitureLootCrate {
			in.Furniture[i].Loot = lootFor(rng.Float64())
		}
	}
	populated := in.populate(rng)
	// A warehouse with hardly anything to steal is not worth the trip.
	stocked := kind != InteriorWarehouse || !furnish || countKind(in.Furniture, FurnitureLootCrate) >= minPallets
	if kind == InteriorBank {
		stocked = countKind(in.Furniture, FurnitureVault) == 1
	}
	return in, lit && populated && stocked && in.wellFormed()
}

// minPallets is the fewest pallets worth stealing a warehouse may have.
const minPallets = 4

func countKind(furniture []Furniture, kind FurnitureKind) int {
	n := 0
	for _, f := range furniture {
		if f.Kind == kind {
			n++
		}
	}
	return n
}

// stock puts goods on the shelves: ammunition in the gun shop, and in the other shops whatever suits them. Shelves in
// an office hold files, not goods.
func (in *Interior) stock(rng *rand.Rand) {
	var goods []Goods
	switch in.Kind {
	case InteriorGunShop:
		goods = []Goods{GoodsAmmo}
	case InteriorStore:
		goods = []Goods{GoodsSnack, GoodsSoda, GoodsMedkit, GoodsSnack}
	case InteriorCafe:
		goods = []Goods{GoodsCoffee, GoodsCake}
	case InteriorLounge:
		goods = []Goods{GoodsBeer, GoodsSnack}
	case InteriorWarehouse:
		goods = []Goods{GoodsCargo}
	default:
		return
	}
	next := rng.IntN(len(goods))
	for i := range in.Furniture {
		if in.Furniture[i].Kind == FurnitureShelf {
			in.Furniture[i].Goods = goods[next%len(goods)]
			next++
		}
	}
}

// floorFor picks how a kind of building has its floor finished.
func floorFor(kind InteriorKind, rng *rand.Rand) FloorStyle {
	switch kind {
	case InteriorCafe:
		return FloorTiles
	case InteriorBank:
		return FloorTiles
	case InteriorOffice:
		return FloorCarpet
	case InteriorLounge:
		return []FloorStyle{FloorBoards, FloorCarpet}[rng.IntN(2)]
	case InteriorWarehouse:
		return FloorConcrete
	case InteriorFence:
		return FloorBoards
	}
	return []FloorStyle{FloorBoards, FloorTiles}[rng.IntN(2)]
}

// doorCentre picks where along a wall of the given length a door goes, clear of the corners.
func doorCentre(rng *rand.Rand, length int) int {
	low := WallThickness + 4 + doorWidth/2
	high := max(low, length-low)
	return low + rng.IntN(high-low+1)
}

// windowsFor puts windows in the walls on either side of the doors, and sometimes in the side walls of a tall
// building. Everything is in building pixels.
func windowsFor(w, h, frontX, backX int, rng *rand.Rand) []Opening {
	t := WallThickness
	var windows []Opening
	for _, wall := range [...]struct {
		doorX  int
		y0, y1 int
		inward image.Point
	}{
		{frontX, 0, t, image.Pt(0, 1)},
		{backX, h - t, h, image.Pt(0, -1)},
	} {
		for _, run := range [...][2]int{{8, wall.doorX - doorWidth/2 - 6}, {wall.doorX + doorWidth/2 + 6, w - 8}} {
			if length := run[1] - run[0]; length >= 18 {
				size := min(length, 36)
				middle := (run[0] + run[1]) / 2
				windows = append(windows, Opening{OpeningWindow, image.Rect(middle-size/2, wall.y0, middle-size/2+size, wall.y1), wall.inward})
			}
		}
	}
	if h >= 80 {
		for _, side := range [...]struct {
			x0, x1 int
			inward image.Point
		}{{0, t, image.Pt(1, 0)}, {w - t, w, image.Pt(-1, 0)}} {
			if rng.IntN(10) < 7 {
				y := 12 + rng.IntN(h-24-24+1)
				windows = append(windows, Opening{OpeningWindow, image.Rect(side.x0, y, side.x1, y+24), side.inward})
			}
		}
	}
	return windows
}

// planner places furniture in a room, in building pixels, by trying random spots until one is clear.
type planner struct {
	floor image.Rectangle
	clear []image.Rectangle // Never built on: the way in from each door.
	items []Furniture
	rng   *rand.Rand
}

func (p *planner) fits(r image.Rectangle, gap int) bool {
	if !r.In(p.floor) || len(p.items) >= MaxFurniture {
		return false
	}
	for _, lane := range p.clear {
		if r.Overlaps(lane) {
			return false
		}
	}
	for _, item := range p.items {
		if r.Inset(-gap).Overlaps(item.Rect) {
			return false
		}
	}
	return true
}

func (p *planner) add(kind FurnitureKind, height int, r image.Rectangle) {
	p.items = append(p.items, Furniture{Rect: r, Kind: kind, Height: height})
}

// scatter stands a w by h piece anywhere in the room with gap pixels to spare around it.
func (p *planner) scatter(kind FurnitureKind, height, w, h, gap int) bool {
	if p.floor.Dx() < w || p.floor.Dy() < h {
		return false
	}
	for range 60 {
		x := p.floor.Min.X + p.rng.IntN(p.floor.Dx()-w+1)
		y := p.floor.Min.Y + p.rng.IntN(p.floor.Dy()-h+1)
		if r := image.Rect(x, y, x+w, y+h); p.fits(r, gap) {
			p.add(kind, height, r)
			return true
		}
	}
	return false
}

type wallSide int

const (
	north wallSide = iota
	south
	west
	east
)

// hug stands a piece against a wall: length along the wall and depth into the room.
func (p *planner) hug(side wallSide, kind FurnitureKind, height, length, depth, gap int) bool {
	along := p.floor.Dx()
	if side == west || side == east {
		along = p.floor.Dy()
	}
	if along < length {
		return false
	}
	for range 40 {
		var r image.Rectangle
		offset := p.rng.IntN(along - length + 1)
		switch side {
		case north:
			r = image.Rect(p.floor.Min.X+offset, p.floor.Min.Y, p.floor.Min.X+offset+length, p.floor.Min.Y+depth)
		case south:
			r = image.Rect(p.floor.Min.X+offset, p.floor.Max.Y-depth, p.floor.Min.X+offset+length, p.floor.Max.Y)
		case west:
			r = image.Rect(p.floor.Min.X, p.floor.Min.Y+offset, p.floor.Min.X+depth, p.floor.Min.Y+offset+length)
		default:
			r = image.Rect(p.floor.Max.X-depth, p.floor.Min.Y+offset, p.floor.Max.X, p.floor.Min.Y+offset+length)
		}
		if p.fits(r, gap) {
			p.add(kind, height, r)
			return true
		}
	}
	return false
}

// sideWall picks west or east.
func (p *planner) sideWall() wallSide { return []wallSide{west, east}[p.rng.IntN(2)] }

func (p *planner) store() {
	for range 2 + p.rng.IntN(2) {
		p.hug(p.sideWall(), FurnitureShelf, 18, 24+p.rng.IntN(28), 8, 3)
	}
	p.scatter(FurnitureCounter, 12, 36, 8, 10)
	for range 1 + p.rng.IntN(2) {
		if p.rng.IntN(2) == 0 {
			p.scatter(FurnitureShelf, 18, 26+p.rng.IntN(8), 8, 10)
		} else {
			p.scatter(FurnitureShelf, 18, 8, 26+p.rng.IntN(8), 10)
		}
	}
	for range 1 + p.rng.IntN(3) {
		size := 8 + 2*p.rng.IntN(3)
		p.scatter(FurnitureCrate, 12, size, size, 5)
	}
}

func (p *planner) cafe() {
	p.scatter(FurnitureCounter, 12, 36, 8, 12)
	p.hug(p.sideWall(), FurnitureShelf, 18, 20+p.rng.IntN(10), 6, 3)
	for range 2 + p.rng.IntN(4) {
		p.scatter(FurnitureTable, 10, 18, 18, 3)
	}
}

func (p *planner) office() {
	for range 3 + p.rng.IntN(4) {
		p.scatter(FurnitureDesk, 10, 20, 14, 6)
	}
	p.hug(p.sideWall(), FurnitureShelf, 18, 20+p.rng.IntN(14), 8, 3)
	if p.rng.IntN(2) == 0 {
		p.hug(p.sideWall(), FurniturePartition, 40, 2, 24+p.rng.IntN(10), 6)
	}
	p.scatter(FurnitureCrate, 12, 10, 10, 6)
}

// warehouse fills a big room with racks of cargo, pallets worth stealing and a few crates. The lanes between them are
// what the guards walk, and what the player hides in.
func (p *planner) warehouse() {
	for range 3 + p.rng.IntN(2) {
		p.scatter(FurnitureShelf, 18, 44+p.rng.IntN(20), 8, 12)
	}
	for range 5 + p.rng.IntN(3) {
		p.scatter(FurnitureLootCrate, 14, 14, 14, 8)
	}
	for range 2 + p.rng.IntN(2) {
		size := 10 + 2*p.rng.IntN(3)
		p.scatter(FurnitureCrate, 14, size, size, 8)
	}
}

func (p *planner) bank() {
	p.scatter(FurnitureVault, 20, 20, 20, 12)
	p.scatter(FurnitureCounter, 12, 40, 8, 12)
	for range 2 {
		p.scatter(FurnitureDesk, 10, 20, 14, 8)
	}
}

// fence is a back room with a counter, where the dealer stands, and crates of other people's property.
func (p *planner) fence() {
	p.scatter(FurnitureCounter, 12, 36, 8, 12)
	p.hug(p.sideWall(), FurnitureShelf, 18, 24+p.rng.IntN(10), 8, 3)
	for range 2 + p.rng.IntN(3) {
		p.scatter(FurnitureCrate, 12, 10, 10, 6)
	}
}

func (p *planner) lounge() {
	for range 1 + p.rng.IntN(2) {
		p.hug(p.sideWall(), FurnitureSofa, 8, 26, 10, 4)
	}
	p.scatter(FurnitureCounter, 12, 36, 8, 12)
	for range 1 + p.rng.IntN(3) {
		p.scatter(FurnitureTable, 10, 18, 18, 3)
	}
	if p.rng.IntN(2) == 0 {
		p.scatter(FurnitureSofa, 8, 26, 10, 8)
	}
}

// lamps hangs ceiling lamps over open floor, spread as far apart as the room allows. It reports false if there is no
// open floor to hang one over.
func (p *planner) lamps() ([]image.Point, bool) {
	want := min(MaxLamps, max(2, (p.floor.Dx()*p.floor.Dy()+900)/1800))
	room := func(pt image.Point, margin float64) bool {
		for _, item := range p.items {
			if rectGap(float64(pt.X)+0.5, float64(pt.Y)+0.5, item.Rect) < margin {
				return false
			}
		}
		return true
	}
	var spots []image.Point
	for _, margin := range [...]float64{6, 3} {
		spots = spots[:0]
		for y := p.floor.Min.Y + 8; y <= p.floor.Max.Y-8; y += 4 {
			for x := p.floor.Min.X + 8; x <= p.floor.Max.X-8; x += 4 {
				if pt := image.Pt(x, y); room(pt, margin) {
					spots = append(spots, pt)
				}
			}
		}
		if len(spots) > 0 {
			break
		}
	}
	if len(spots) == 0 {
		return nil, false
	}
	middle := p.floor.Min.Add(p.floor.Size().Div(2))
	chosen := []image.Point{slices.MinFunc(spots, func(a, b image.Point) int {
		return distanceSquared(a, middle) - distanceSquared(b, middle)
	})}
	for len(chosen) < want {
		best, bestGap := image.Point{}, 0
		for _, pt := range spots {
			nearest := math.MaxInt
			for _, other := range chosen {
				nearest = min(nearest, distanceSquared(pt, other))
			}
			if nearest > bestGap {
				best, bestGap = pt, nearest
			}
		}
		if bestGap < 28*28 {
			break
		}
		chosen = append(chosen, best)
	}
	return chosen, true
}

func distanceSquared(a, b image.Point) int {
	d := a.Sub(b)
	return d.X*d.X + d.Y*d.Y
}

// wellFormed reports whether a walker can get from the front door to the back door and to the lamps, and across nearly
// all of the open floor, so no corner of the room is walled off by furniture.
func (in Interior) wellFormed() bool {
	grid := in.grid
	if grid == nil {
		grid = newWalkGrid(in)
	}
	var doors []Opening
	for _, opening := range in.Openings {
		if opening.Kind == OpeningDoor {
			doors = append(doors, opening)
		}
	}
	if len(doors) == 0 || !grid.isFree(grid.cell(in.doorInside(doors[0]))) {
		return false
	}
	seen := grid.flood(in.doorInside(doors[0]))
	for _, door := range doors[1:] {
		if !grid.reaches(seen, in.doorInside(door)) {
			return false
		}
	}
	for _, lamp := range in.Lamps {
		if !grid.reaches(seen, lamp) {
			return false
		}
	}
	openFloor, reached := 0, 0
	for row := range grid.rows {
		for column := range grid.columns {
			cell := image.Pt(column, row)
			if !image.Pt(grid.point(cell).X, grid.point(cell).Y).In(in.Floor) || !grid.isFree(cell) {
				continue
			}
			openFloor++
			if seen[row*grid.columns+column] {
				reached++
			}
		}
	}
	return openFloor > 0 && float64(reached) >= minCoverage*float64(openFloor)
}

// rectGap is how far a point is from a rectangle: zero on or inside it.
func rectGap(x, y float64, r image.Rectangle) float64 {
	dx := max(float64(r.Min.X)-x, 0, x-float64(r.Max.X))
	dy := max(float64(r.Min.Y)-y, 0, y-float64(r.Max.Y))
	return math.Hypot(dx, dy)
}
