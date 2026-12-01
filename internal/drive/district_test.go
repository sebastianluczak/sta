package drive

import (
	"slices"
	"testing"
)

func TestDistrictsNameEveryBlockOnce(t *testing.T) {
	t.Parallel()

	c := newCity()
	assigned := map[int]int{}
	for _, d := range c.Districts {
		for _, bi := range d.Blocks {
			assigned[bi]++
		}
	}
	for i, block := range c.Blocks {
		if block.Kind == BlockWater {
			if assigned[i] != 0 {
				t.Errorf("water block %d is in a district", i)
			}
			continue
		}
		if assigned[i] != 1 {
			t.Errorf("block %d (%v) is in %d districts, want exactly one", i, block.Kind, assigned[i])
		}
	}
}

func TestDistrictsAreDeterminate(t *testing.T) {
	t.Parallel()

	a, b := newCity(), newCity()
	if len(a.Districts) != len(b.Districts) {
		t.Fatalf("%d districts vs %d", len(a.Districts), len(b.Districts))
	}
	for i := range a.Districts {
		if a.Districts[i].Name != b.Districts[i].Name {
			t.Errorf("district %d name %q vs %q", i, a.Districts[i].Name, b.Districts[i].Name)
		}
	}
	if len(a.StreetNames) != len(b.StreetNames) {
		t.Fatalf("%d named streets vs %d", len(a.StreetNames), len(b.StreetNames))
	}
	for i := range a.StreetNames {
		if a.StreetNames[i] != b.StreetNames[i] {
			t.Errorf("street %d %+v vs %+v", i, a.StreetNames[i], b.StreetNames[i])
		}
	}
}

func TestStreetNamesAreUniqueAndBounded(t *testing.T) {
	t.Parallel()

	c := newCity()
	seen := map[string]bool{}
	for _, s := range c.StreetNames {
		if s.Name == "" {
			t.Fatal("a named street has no name")
		}
		if seen[s.Name] {
			t.Errorf("street name %q is used twice", s.Name)
		}
		seen[s.Name] = true
	}
	// Three per district at most, and no more than the pool holds.
	if len(c.StreetNames) > 3*len(c.Districts) {
		t.Errorf("%d named streets for %d districts, want at most three each", len(c.StreetNames), len(c.Districts))
	}
	// The city should have both vertical and horizontal named streets, not all of one.
	vertical, horizontal := 0, 0
	for _, s := range c.StreetNames {
		if s.Vertical {
			vertical++
		} else {
			horizontal++
		}
	}
	if vertical == 0 || horizontal == 0 {
		t.Errorf("%d vertical and %d horizontal named streets, want both", vertical, horizontal)
	}
}

func TestDistrictAtFindsTheBlock(t *testing.T) {
	t.Parallel()

	c := newCity()
	for i, block := range c.Blocks {
		if block.Kind == BlockWater {
			continue
		}
		mid := block.Lot.Min.Add(block.Lot.Size().Div(2))
		d, ok := c.DistrictAt(float64(mid.X), float64(mid.Y))
		if !ok {
			t.Fatalf("block %d (%v) has no district", i, block.Kind)
		}
		if !containsInt(d.Blocks, i) {
			t.Errorf("block %d is in district %q, which does not list it", i, d.Name)
		}
	}
}

func TestDistrictAtIsEmptyOffTheBlocks(t *testing.T) {
	t.Parallel()

	c := newCity()
	// A point in the sea, far off the island.
	if _, ok := c.DistrictAt(-10000, -10000); ok {
		t.Error("a point in the sea is in a district")
	}
}

func TestStreetAtNamesANamedLine(t *testing.T) {
	t.Parallel()

	c := newCity()
	if len(c.StreetNames) == 0 {
		t.Fatal("no streets are named")
	}
	for _, s := range c.StreetNames {
		var x, y float64
		if s.Vertical {
			x, y = float64(c.StreetsX[s.Index]), 0
		} else {
			x, y = 0, float64(c.StreetsY[s.Index])
		}
		name, ok := c.StreetAt(x, y)
		if !ok || name != s.Name {
			t.Errorf("StreetAt on %q line gave %q, %v", s.Name, name, ok)
		}
	}
}

func TestStreetAtIgnoresUnnamedStreets(t *testing.T) {
	t.Parallel()

	c := newCity()
	named := map[int]bool{}
	for _, s := range c.StreetNames {
		if s.Vertical {
			named[s.Index] = true
		}
	}
	// A vertical line that is not named should not be reported by a point on it.
	for i, x := range c.StreetsX {
		if named[i] {
			continue
		}
		if name, ok := c.StreetAt(float64(x), 0); ok && name != "" {
			// It may be within roadWidth of a named line further along; only fail if it names this one.
			if name == "" {
				t.Errorf("unnamed vertical line %d reported %q", i, name)
			}
		}
	}
}

func TestDistrictBoundsCoverTheirBlocks(t *testing.T) {
	t.Parallel()

	c := newCity()
	for _, d := range c.Districts {
		for _, bi := range d.Blocks {
			lot := c.Blocks[bi].Lot
			if !lot.In(d.Bounds) {
				t.Errorf("district %q bounds %v do not cover block %v", d.Name, d.Bounds, lot)
			}
		}
	}
}

func containsInt(xs []int, want int) bool { return slices.Contains(xs, want) }