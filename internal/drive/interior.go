package drive

import (
	"image"
	"math"
	"math/rand/v2"
	"slices"
)

const (
	// WallThickness is how thick a building's outer walls are, in pixels.
	WallThickness = 4
	// LampHeight is how high the ceiling lamps hang above the floor; every piece of furniture stands lower.
	LampHeight = 56
	// tallEnoughToHide is how tall furniture must stand to block the view across a room.
	tallEnoughToHide = 16
)

// FurnitureKind says what a piece of furniture is, so the game knows how to paint it.
type FurnitureKind int

const (
	FurnitureCounter FurnitureKind = iota + 1
	FurnitureShelf
	FurnitureDisplayCase
	FurnitureGunRack
	FurnitureCrate
	FurniturePartition // An inner wall.
	FurnitureTable     // A table with a chair on every side; the footprint includes the chairs.
	FurnitureDesk      // A desk with its screen and a chair; the chair is at the south end.
	FurnitureSofa      // A sofa; its back is against whichever wall is nearest.
	FurnitureLootCrate // A pallet of goods worth stealing, if its Loot is set.
	FurnitureVault
)

// Furniture is something solid standing on the floor.
type Furniture struct {
	Rect   image.Rectangle // World pixels.
	Kind   FurnitureKind
	Height int   // How tall it stands: it throws shadows, and its top catches the lamps.
	Goods  Goods // For a shelf, what is stacked on it and sold from it; zero for anything else.
	Loot   Loot  // For a loot crate, what is on the pallet; zero once there is nothing worth taking.
}

// OpeningKind says whether a gap in the outer wall is a way through or only a window.
type OpeningKind int

const (
	OpeningDoor OpeningKind = iota + 1
	OpeningWindow
)

// Opening is a gap in an outer wall: a door the player walks through, or a window that only lets light in.
type Opening struct {
	Kind   OpeningKind
	Span   image.Rectangle // The piece of wall it replaces, in world pixels.
	Inward image.Point     // A unit step from the wall into the room.
}

// InteriorKind says what a building is used for.
type InteriorKind int

const (
	InteriorGunShop InteriorKind = iota + 1
	InteriorStore
	InteriorCafe
	InteriorOffice
	InteriorLounge
	InteriorWarehouse // Full of goods, and guarded.
	InteriorFence     // Buys stolen goods, no questions asked.
	InteriorBank
)

// FloorStyle is how the main part of a floor is finished.
type FloorStyle int

const (
	FloorBoards FloorStyle = iota + 1
	FloorCarpet
	FloorTiles
	FloorConcrete
)

// Interior is the walkable inside of a building: the room's floor, the ways in and out, what stands on the floor and
// what lights it. The building's footprint is the same rectangle the city treats as solid from outside, so the inside is
// laid out in ordinary world pixels.
type Interior struct {
	Kind      InteriorKind
	Building  image.Rectangle
	Floor     image.Rectangle // The room inside the outer walls.
	Openings  []Opening
	Furniture []Furniture
	Lamps     []image.Point   // Ceiling lamps, hanging LampHeight above these floor points.
	Main      image.Rectangle // The part of the floor given the finish below; the rest is bare concrete.
	Style     FloorStyle
	Mat       image.Rectangle // A doormat on the floor inside the front door.
	Occupants []Occupant      // Who is in the building when the player first walks in.
	Browse    []BrowseSpot    // Where the browsers stop to look at the shelves.
	Patrol    []image.Point   // Where the guards walk to on their rounds.
	solids    []image.Rectangle
	sight     []image.Rectangle // What is tall enough to hide someone from the other side of the room.
	grid      *walkGrid
}

// Contains reports whether a world point is under the building's roof, doorways included.
func (in Interior) Contains(x, y float64) bool {
	return image.Pt(int(math.Floor(x)), int(math.Floor(y))).In(in.Building)
}

// blocks reports whether a circle at (x, y) touches a wall or a piece of furniture.
func (in Interior) blocks(x, y, radius float64) bool {
	for _, solid := range in.solids {
		if touches(x, y, radius, solid) {
			return true
		}
	}
	return false
}

// blocksPoint reports whether a pixel is part of a wall or a piece of furniture.
func (in Interior) blocksPoint(pt image.Point) bool {
	return slices.ContainsFunc(in.solids, func(solid image.Rectangle) bool { return pt.In(solid) })
}

// newInterior closes the room's outer walls around its doors and gathers every solid the player can bump into.
func newInterior(building image.Rectangle, openings []Opening, furniture []Furniture, lamps []image.Point) Interior {
	in := Interior{
		Building:  building,
		Floor:     building.Inset(WallThickness),
		Openings:  openings,
		Furniture: furniture,
		Lamps:     lamps,
	}
	var doors []image.Rectangle
	for _, opening := range openings {
		if opening.Kind == OpeningDoor {
			doors = append(doors, opening.Span)
		}
	}
	b, t := building, WallThickness
	for _, wall := range [...]image.Rectangle{
		image.Rect(b.Min.X, b.Min.Y, b.Max.X, b.Min.Y+t),
		image.Rect(b.Min.X, b.Max.Y-t, b.Max.X, b.Max.Y),
		image.Rect(b.Min.X, b.Min.Y+t, b.Min.X+t, b.Max.Y-t),
		image.Rect(b.Max.X-t, b.Min.Y+t, b.Max.X, b.Max.Y-t),
	} {
		in.solids = append(in.solids, cutDoors(wall, doors)...)
	}
	for _, piece := range furniture {
		in.solids = append(in.solids, piece.Rect)
		if piece.Height >= tallEnoughToHide {
			in.sight = append(in.sight, piece.Rect)
		}
	}
	return in
}

// cutDoors returns what is left of a wall strip once the doorways in it are taken out.
func cutDoors(wall image.Rectangle, doors []image.Rectangle) []image.Rectangle {
	pieces := []image.Rectangle{wall}
	for _, door := range doors {
		if !door.Overlaps(wall) {
			continue
		}
		var next []image.Rectangle
		for _, piece := range pieces {
			if piece.Dx() >= piece.Dy() {
				next = append(next,
					image.Rect(piece.Min.X, piece.Min.Y, min(piece.Max.X, door.Min.X), piece.Max.Y),
					image.Rect(max(piece.Min.X, door.Max.X), piece.Min.Y, piece.Max.X, piece.Max.Y))
			} else {
				next = append(next,
					image.Rect(piece.Min.X, piece.Min.Y, piece.Max.X, min(piece.Max.Y, door.Min.Y)),
					image.Rect(piece.Min.X, max(piece.Min.Y, door.Max.Y), piece.Max.X, piece.Max.Y))
			}
		}
		pieces = slices.DeleteFunc(next, image.Rectangle.Empty)
	}
	return pieces
}

// gunShopInterior lays out the gun shop inside its building: a sales floor with a counter, a storeroom behind it and a
// back hall. The front door is in the north wall, facing the street, and the back door in the south wall.
func gunShopInterior(building image.Rectangle) Interior {
	at := func(x0, y0, x1, y1 int) image.Rectangle { return image.Rect(x0, y0, x1, y1).Add(building.Min) }
	north, south, west, east := image.Pt(0, 1), image.Pt(0, -1), image.Pt(1, 0), image.Pt(-1, 0)
	w := WallThickness
	bw, bh := building.Dx(), building.Dy()

	openings := []Opening{
		{OpeningDoor, at(66, 0, 78, w), north},
		{OpeningDoor, at(104, bh-w, 116, bh), south},
		{OpeningWindow, at(12, 0, 56, w), north},
		{OpeningWindow, at(90, 0, 132, w), north},
		{OpeningWindow, at(14, bh-w, 40, bh), south},
		{OpeningWindow, at(60, bh-w, 86, bh), south},
		{OpeningWindow, at(bw-w, 30, bw, 62), east},
		{OpeningWindow, at(0, 30, w, 62), west},
	}
	furniture := []Furniture{
		{Rect: at(4, 16, 12, 88), Kind: FurnitureGunRack, Height: 14},
		{Rect: at(24, 22, 52, 32), Kind: FurnitureDisplayCase, Height: 8},
		{Rect: at(88, 22, 128, 32), Kind: FurnitureDisplayCase, Height: 8},
		{Rect: at(36, 56, 136, 66), Kind: FurnitureCounter, Height: 12},
		{Rect: at(130, 70, 140, 92), Kind: FurnitureShelf, Height: 18},
		{Rect: at(40, 84, 120, 90), Kind: FurnitureShelf, Height: 18},
		{Rect: at(4, 92, 56, 96), Kind: FurniturePartition, Height: 40},
		{Rect: at(70, 92, 96, 96), Kind: FurniturePartition, Height: 40},
		{Rect: at(8, 100, 24, 116), Kind: FurnitureCrate, Height: 14},
		{Rect: at(26, 106, 38, 116), Kind: FurnitureCrate, Height: 10},
		{Rect: at(50, 112, 92, 120), Kind: FurnitureShelf, Height: 18},
		{Rect: at(128, 100, 140, 118), Kind: FurnitureCrate, Height: 14},
	}
	lamps := []image.Point{
		{X: 40, Y: 44}, {X: 104, Y: 44}, {X: 70, Y: 76}, {X: 48, Y: 106}, {X: 118, Y: 104},
	}
	for i := range lamps {
		lamps[i] = lamps[i].Add(building.Min)
	}
	in := newInterior(building, openings, furniture, lamps)
	in.Kind = InteriorGunShop
	in.Main, in.Style = at(4, 4, 140, 92), FloorBoards
	in.Mat = at(56, 4, 88, 20)
	rng := rand.New(rand.NewPCG(7, 7))
	in.stock(rng)
	in.populate(rng)
	return in
}

// InteriorAt reports which interior's roof a world point is under, if any.
func (c City) InteriorAt(x, y float64) (index int, ok bool) {
	for i, in := range c.Interiors {
		if in.Contains(x, y) {
			return i, true
		}
	}
	return 0, false
}

// Inside reports which interior the player is walking around in, if any. Only someone on foot can be inside.
func (s *Simulation) Inside() (index int, ok bool) {
	if !s.onFoot {
		return 0, false
	}
	return s.city.InteriorAt(s.walker.X, s.walker.Y)
}
