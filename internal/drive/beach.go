package drive

import (
	"image"
	"math"
	"math/rand/v2"
)

const (
	// BeachWidth is how far, in pixels, the sand reaches out from the island's edge before the sea begins.
	BeachWidth = 150
	// TowelColors is the number of towel colours.
	TowelColors = 6

	waterEdgeInset = 8 // The sea begins this far in from the sand's outer edge: the waterline sits there on average.
	seaReach       = 260
	towelSpacing   = 150.0
	towelClearance = 24.0
	shoreStep      = 120.0
	beachSeed      = 55
)

// Towel is a towel on the sand. Some have a sunbather on them and some a beach umbrella over them.
type Towel struct {
	X, Y, Angle float64
	Color       int
	Umbrella    bool
}

// waterEdge is the rectangle inside which the ground is sand or land: past it is the sea.
func (c City) waterEdge() image.Rectangle { return c.Bounds.Inset(-(BeachWidth - waterEdgeInset)) }

// InSea reports whether a point is out in the sea, past the beach.
func (c City) InSea(x, y float64) bool {
	edge := c.waterEdge()
	return x < float64(edge.Min.X) || x >= float64(edge.Max.X) || y < float64(edge.Min.Y) || y >= float64(edge.Max.Y)
}

// OnSand reports whether a point is on the beach: outside the island's streets but not yet in the sea.
func (c City) OnSand(x, y float64) bool {
	if c.InSea(x, y) {
		return false
	}
	at := image.Pt(int(math.Floor(x)), int(math.Floor(y)))
	if at.In(c.Bounds) {
		return false
	}
	for _, water := range c.Water {
		if at.In(water) {
			return false
		}
	}
	return true
}

// addBeach scatters towels along the sand and lays a path for people to stroll along it.
func (c *City) addBeach() {
	rng := rand.New(rand.NewPCG(beachSeed, beachSeed))
	b := c.Bounds
	type side struct {
		horizontal bool // The shore runs along x.
		along      [2]float64
		edge       float64 // The land edge's fixed coordinate.
		outward    float64 // +1 or -1, away from the land.
	}
	sides := [...]side{
		{true, [2]float64{float64(b.Min.X), float64(b.Max.X)}, float64(b.Min.Y), -1},
		{true, [2]float64{float64(b.Min.X), float64(b.Max.X)}, float64(b.Max.Y), 1},
		{false, [2]float64{float64(b.Min.Y), float64(b.Max.Y)}, float64(b.Min.X), -1},
		{false, [2]float64{float64(b.Min.Y), float64(b.Max.Y)}, float64(b.Max.X), 1},
	}
	for _, sd := range sides {
		for pos := sd.along[0] + 90; pos < sd.along[1]-90; pos += towelSpacing * (0.7 + 0.6*rng.Float64()) {
			depth := 30 + rng.Float64()*(BeachWidth-80)
			x, y := pos, sd.edge+sd.outward*depth
			angle := 0.0
			if !sd.horizontal {
				x, y = sd.edge+sd.outward*depth, pos
				angle = math.Pi / 2
			}
			towel := Towel{
				X: x, Y: y,
				Angle:    angle + (rng.Float64()-0.5)*0.6,
				Color:    rng.IntN(TowelColors),
				Umbrella: rng.Float64() < 0.4,
			}
			if c.clearFor(x, y, 10) && c.towelRoom(towel) {
				c.Towels = append(c.Towels, towel)
			}
		}
	}
	c.addShorePath()
}

func (c City) towelRoom(t Towel) bool {
	for _, other := range c.Towels {
		if math.Hypot(other.X-t.X, other.Y-t.Y) < towelClearance {
			return false
		}
	}
	return true
}

// addShorePath adds sidewalk-graph nodes all round the middle of the beach, linked in a ring, except where the river
// crosses it.
func (c *City) addShorePath() {
	ring := c.Bounds.Inset(-BeachWidth / 2)
	corners := [4]image.Point{ring.Min, {X: ring.Max.X, Y: ring.Min.Y}, ring.Max, {X: ring.Min.X, Y: ring.Max.Y}}
	first := len(c.Nodes)
	for i, from := range corners {
		to := corners[(i+1)%4]
		length := math.Hypot(float64(to.X-from.X), float64(to.Y-from.Y))
		steps := max(1, int(math.Ceil(length/shoreStep)))
		for k := range steps {
			t := float64(k) / float64(steps)
			c.Nodes = append(c.Nodes, Node{Pos: image.Pt(
				from.X+int(math.Round(t*float64(to.X-from.X))),
				from.Y+int(math.Round(t*float64(to.Y-from.Y))),
			)})
		}
	}
	count := len(c.Nodes) - first
	for k := range count {
		a, b := first+k, first+(k+1)%count
		if c.walkway(c.Nodes[a].Pos, c.Nodes[b].Pos) {
			c.Nodes[a].Links = append(c.Nodes[a].Links, Link{To: b})
			c.Nodes[b].Links = append(c.Nodes[b].Links, Link{To: a})
		}
	}
}

// walkway reports whether a pedestrian can walk the straight line between two points.
func (c City) walkway(from, to image.Point) bool {
	length := math.Hypot(float64(to.X-from.X), float64(to.Y-from.Y))
	for d := 0.0; d <= length; d += 6 {
		t := d / length
		x := float64(from.X) + t*float64(to.X-from.X)
		y := float64(from.Y) + t*float64(to.Y-from.Y)
		if !c.clearFor(x, y, pedRadius) {
			return false
		}
	}
	return true
}
