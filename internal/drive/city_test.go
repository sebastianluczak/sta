package drive

import (
	"image"
	"slices"
	"testing"
)

func overlapsAny(rect image.Rectangle, others []image.Rectangle) bool {
	return slices.ContainsFunc(others, func(other image.Rectangle) bool { return rect.Overlaps(other) })
}

func TestNewCity_WaterAndBridges(t *testing.T) {
	t.Parallel()

	city := newCity()
	if len(city.Water) == 0 || len(city.Bridges) != len(bridgeStreets) {
		t.Fatalf("expected water and %d bridges, got %d water bodies and %d bridges",
			len(bridgeStreets), len(city.Water), len(city.Bridges))
	}
	for _, deck := range city.Bridges {
		if !deck.In(city.Bounds) || overlapsAny(deck, city.Water) {
			t.Errorf("bridge %v must lie on the map and leave the road dry", deck)
		}
	}

	submerged := 0
	for _, block := range city.Blocks {
		isWater := block.Kind == BlockWater
		if isWater {
			submerged++
		}
		if isWater != overlapsAny(block.Lot, city.Water) {
			t.Errorf("lot %v kind %d disagrees with the water layout", block.Lot, block.Kind)
		}
		if isWater && len(block.Buildings) != 0 {
			t.Errorf("water lot %v has buildings", block.Lot)
		}
		for _, building := range block.Buildings {
			if overlapsAny(building, city.Water) {
				t.Errorf("building %v stands in water", building)
			}
		}
	}
	if submerged == 0 {
		t.Fatal("no lot was submerged")
	}
}

func TestNewCity_Poles(t *testing.T) {
	t.Parallel()

	city := newCity()
	if len(city.Poles) == 0 {
		t.Fatal("streets have no light poles")
	}
	for _, pole := range city.Poles {
		if slices.ContainsFunc(city.Water, func(water image.Rectangle) bool { return pole.Base.In(water) }) {
			t.Errorf("pole at %v stands in water", pole.Base)
		}
		if !city.fits(float64(pole.Head.X), float64(pole.Head.Y)) {
			t.Errorf("lamp head %v is not over drivable road", pole.Head)
		}
	}
}

func TestNewCity_Nodes(t *testing.T) {
	t.Parallel()

	city := newCity()
	crossings := 0
	for i, node := range city.Nodes[:4*len(city.Blocks)] {
		isWater := city.Blocks[i/4].Kind == BlockWater
		if isWater != (len(node.Links) == 0) {
			t.Errorf("node %d: water lots must have no sidewalk and dry lots must have one", i)
		}
		for _, link := range node.Links {
			if link.IsCrossing {
				crossings++
			}
			if !slices.Contains(city.Nodes[link.To].Links, Link{To: i, IsCrossing: link.IsCrossing}) {
				t.Errorf("link %d -> %d has no way back", i, link.To)
			}
			from, to := node.Pos, city.Nodes[link.To].Pos
			for step := 0; step <= 10; step++ {
				x := float64(from.X) + float64(step)/10*float64(to.X-from.X)
				y := float64(from.Y) + float64(step)/10*float64(to.Y-from.Y)
				if !city.clearFor(x, y, pedRadius) {
					t.Fatalf("link %d -> %d walks into a building or water at (%.0f, %.0f)", i, link.To, x, y)
				}
			}
		}
	}
	if crossings == 0 {
		t.Fatal("pedestrians have no way across the streets")
	}
}

func TestCity_fits_Water(t *testing.T) {
	t.Parallel()

	city := newCity()
	river := city.Water[0]
	deck := city.Bridges[0]
	cases := []struct {
		name string
		x, y float64
		want bool
	}{
		{name: "mid river", x: float64(river.Min.X + river.Dx()/2), y: float64(river.Min.Y + river.Dy()/2), want: false},
		{name: "bridge centre", x: float64(deck.Min.X + deck.Dx()/2), y: float64(deck.Min.Y + deck.Dy()/2), want: true},
		{name: "bridge rail", x: float64(deck.Min.X + deck.Dx()/2), y: float64(deck.Min.Y + carRadius - 1), want: false},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := city.fits(tt.x, tt.y); got != tt.want {
				t.Fatalf("fits(%.0f, %.0f) = %t, want %t", tt.x, tt.y, got, tt.want)
			}
		})
	}
}

func TestCity_PolesNear(t *testing.T) {
	t.Parallel()

	const reach, limit = 70, 3
	city := newCity()
	pole := city.Poles[len(city.Poles)/2]
	x, y := float64(pole.Head.X), float64(pole.Head.Y)

	near := city.PolesNear(x, y, reach, limit)
	if len(near) == 0 || len(near) > limit || near[0] != pole {
		t.Fatalf("expected the pole underfoot first, at most %d poles: %+v", limit, near)
	}
	previous := -1.0
	for _, other := range near {
		dx, dy := float64(other.Head.X)-x, float64(other.Head.Y)-y
		distance := dx*dx + dy*dy
		if distance >= reach*reach || distance < previous {
			t.Fatalf("poles must be within reach and nearest first: %+v", near)
		}
		previous = distance
	}
	if far := city.PolesNear(-1000, -1000, reach, limit); len(far) != 0 {
		t.Fatalf("no pole should be near a point off the map: %+v", far)
	}
}

func TestCity_PolesNear_Occluded(t *testing.T) {
	t.Parallel()

	city := wallCity()
	city.Poles = []Pole{{Head: image.Pt(200, 0)}}
	if behind := city.PolesNear(0, 0, 300, 4); len(behind) != 0 {
		t.Fatalf("a lamp behind a building must not light the car: %+v", behind)
	}
	if clear := city.PolesNear(0, 200, 300, 4); len(clear) != 1 {
		t.Fatalf("a lamp in plain sight should light the car: %+v", clear)
	}
}
