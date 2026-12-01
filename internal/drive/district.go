package drive

import (
	"image"
	"math/rand/v2"
	"slices"
)

// StreetName is a named street line. A vertical street runs north-south at a fixed x; a horizontal one runs
// east-west at a fixed y. Index is the line's position in City.StreetsX or City.StreetsY.
type StreetName struct {
	Name     string
	Vertical bool
	Index    int
}

// District is a named part of the city. Every block belongs to exactly one; Blocks lists which.
type District struct {
	Name   string
	Blocks []int // Indices into City.Blocks.
	Bounds image.Rectangle
}

// Name pools. Three streets are named per district, so the pools need only a handful of names each; the rest of
// a district's streets stay unnamed.
var (
	streetNames = []string{
		"Kestrel St", "Foundry Row", "Marrow Lane", "Harrow St", "Cinder Way",
		"Lantern St", "Quarry Row", "Bishop St", "Weaver Lane", "Salt St",
		"Copper Row", "Mercer St", "Vane Lane", "Oriel St", "Tanner Row",
		"Gallows St", "Pike Lane", "Sable St", "Rook Row", "Amber Way",
		"Verge St", "Collier Row", "Dray Lane", "Ember St", "Flint Row",
		"Grange St", "Hollow Lane", "Ingot Row", "Juniper St", "Kiln Way",
	}

	districtNames = []string{
		"The Narrows", "Docklands", "The Warren", "Old Town", "The Yards",
		"Kestrel Heights", "The Shambles", "Cinderbank", "Saltmarsh", "The Foundry",
	}
)

// addDistricts lays out the city's districts and names its streets. It runs once, at generation, and is
// deterministic: the same city always gets the same names.
func (c *City) addDistricts() {
	rng := rand.New(rand.NewPCG(districtSeed, districtSeed))
	names := slices.Clone(streetNames)
	rng.Shuffle(len(names), func(i, j int) { names[i], names[j] = names[j], names[i] })
	districtPool := slices.Clone(districtNames)
	rng.Shuffle(len(districtPool), func(i, j int) { districtPool[i], districtPool[j] = districtPool[j], districtPool[i] })

	c.Districts = c.layDistricts(districtPool)
	c.StreetNames = c.nameStreets(names)
}

// districtSeed fixes the naming, so a street or district keeps its name between games.
const districtSeed = 0x51a7

// layDistricts groups the blocks into named regions. Every block is assigned to exactly one, by what kind
// of block it is; the water and the beach are left out, as nobody lives there.
func (c *City) layDistricts(pool []string) []District {
	var districts []District
	take := func(name string, match func(Block) bool) {
		var indices []int
		for i, block := range c.Blocks {
			if match(block) {
				indices = append(indices, i)
			}
		}
		if len(indices) == 0 {
			return
		}
		bounds := c.Blocks[indices[0]].Lot
		for _, i := range indices[1:] {
			bounds = bounds.Union(c.Blocks[i].Lot)
		}
		districts = append(districts, District{Name: name, Blocks: indices, Bounds: bounds})
	}
	// The order matters: the first match wins, so the specific regions come before the general ones. The
	// one-off blocks (the repair shop, the gun shop, the banks) count as downtown, so nobody is left out.
	take(pool[0], func(b Block) bool { return b.Kind == BlockPark })
	take(pool[1], func(b Block) bool { return b.Kind == BlockWarehouse })
	take(pool[2], func(b Block) bool { return b.Kind == BlockParking })
	take(pool[3], func(b Block) bool {
		switch b.Kind {
		case BlockDowntown, BlockRepair, BlockGunShop, BlockBank:
			return true
		}
		return false
	})
	return districts
}

// nameStreets names three streets in each district, picking lines that border it. It alternates vertical and
// horizontal lines, so a district gets a mix of both when it can.
func (c *City) nameStreets(pool []string) []StreetName {
	var named []StreetName
	used := map[line]bool{} // A line is named once, whichever district claims it.
	next := 0
	add := func(vertical bool, index int) {
		named = append(named, StreetName{Name: pool[next%len(pool)], Vertical: vertical, Index: index})
		used[line{vertical, index}] = true
		next++
	}
	for _, district := range c.Districts {
		claimed := 0
		// Alternate, starting with whichever kind has a free line, until three are named or neither has one.
		for vertical := true; claimed < 3; vertical = !vertical {
			one := c.nameOneStreet(district, vertical, used, add)
			claimed += one
			if one == 0 && vertical {
				// The vertical pass found nothing; try horizontal once more before giving up.
				claimed += c.nameOneStreet(district, false, used, add)
			}
			if claimed == 0 {
				break
			}
		}
	}
	return named
}

// line identifies a street line: an orientation and an index into StreetsX or StreetsY.
type line struct {
	vertical bool
	index    int
}

// nameOneStreet names the first free line of an orientation that borders a district, and reports how many it named.
func (c City) nameOneStreet(district District, vertical bool, used map[line]bool, add func(bool, int)) int {
	count := len(c.StreetsY)
	if vertical {
		count = len(c.StreetsX)
	}
	for i := range count {
		if used[line{vertical, i}] || !c.streetBordersDistrict(i, vertical, district) {
			continue
		}
		add(vertical, i)
		return 1
	}
	return 0
}

// streetBordersDistrict reports whether a street line runs along the edge of one of a district's blocks.
func (c City) streetBordersDistrict(index int, vertical bool, district District) bool {
	for _, bi := range district.Blocks {
		lot := c.Blocks[bi].Lot
		var line, near int
		if vertical {
			line = c.StreetsX[index]
			near = min(iabs(line-lot.Min.X), iabs(line-lot.Max.X))
		} else {
			line = c.StreetsY[index]
			near = min(iabs(line-lot.Min.Y), iabs(line-lot.Max.Y))
		}
		if near <= roadWidth {
			return true
		}
	}
	return false
}

// DistrictAt reports which district a world point is in, by the block it stands in.
func (c City) DistrictAt(x, y float64) (District, bool) {
	at := image.Pt(int(x), int(y))
	for i, block := range c.Blocks {
		if !at.In(block.Lot) {
			continue
		}
		for _, d := range c.Districts {
			if slices.Contains(d.Blocks, i) {
				return d, true
			}
		}
	}
	return District{}, false
}

// StreetAt names the street a point is on, if that street is one of the named ones. It picks the nearest line.
func (c City) StreetAt(x, y float64) (string, bool) {
	best, found, bestDistance := "", false, float64(roadWidth)
	for _, s := range c.StreetNames {
		var distance float64
		if s.Vertical {
			distance = abs(x - float64(c.StreetsX[s.Index]))
		} else {
			distance = abs(y - float64(c.StreetsY[s.Index]))
		}
		if distance < bestDistance {
			best, found, bestDistance = s.Name, true, distance
		}
	}
	return best, found
}

func abs(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

func iabs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
