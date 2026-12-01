package drive

import (
	"testing"
)

func TestFourGangsHoldFourAreas(t *testing.T) {
	t.Parallel()

	c := newCity()
	if len(c.Gangs) != 4 {
		t.Fatalf("%d gangs, want 4", len(c.Gangs))
	}
	// The four areas are the quadrants: together they cover every block once.
	covered := map[int]int{}
	for _, g := range c.Gangs {
		for row := g.Row0; row < g.Row1; row++ {
			for col := g.Col0; col < g.Col1; col++ {
				covered[row*columns+col]++
			}
		}
	}
	for i := range c.Blocks {
		if covered[i] != 1 {
			t.Errorf("block %d is in %d gang areas, want exactly 1", i, covered[i])
		}
	}
}

func TestGangAreasAreContinuousQuadrants(t *testing.T) {
	t.Parallel()

	c := newCity()
	midCol, midRow := columns/2, rows/2
	want := []struct{ c0, r0, c1, r1 int }{
		{0, 0, midCol, midRow},
		{midCol, 0, columns, midRow},
		{0, midRow, midCol, rows},
		{midCol, midRow, columns, rows},
	}
	for i, g := range c.Gangs {
		if g.Col0 != want[i].c0 || g.Row0 != want[i].r0 || g.Col1 != want[i].c1 || g.Row1 != want[i].r1 {
			t.Errorf("gang %d area is (%d,%d)-(%d,%d), want %v", i, g.Col0, g.Row0, g.Col1, g.Row1, want[i])
		}
	}
}

func TestGangColoursAreDistinct(t *testing.T) {
	t.Parallel()

	seen := map[[3]uint8]bool{}
	for _, g := range newCity().Gangs {
		if seen[g.Color] {
			t.Errorf("gang colour %v is shared", g.Color)
		}
		seen[g.Color] = true
	}
}

func TestGangAtFindsTheArea(t *testing.T) {
	t.Parallel()

	c := newCity()
	for _, g := range c.Gangs {
		// The middle of the gang's area.
		col := (g.Col0 + g.Col1) / 2
		row := (g.Row0 + g.Row1) / 2
		x := float64(col*blockPitch + blockPitch/2)
		y := float64(row*blockPitch + blockPitch/2)
		got, ok := c.GangAt(x, y)
		if !ok || got.Name != g.Name {
			t.Errorf("GangAt middle of %q gave %q, %v", g.Name, got.Name, ok)
		}
	}
}

func TestGangBoundaryIsTheCrossingMiddle(t *testing.T) {
	t.Parallel()

	c := newCity()
	// The vertical boundary between the west and east gangs is the centre line
	// of street midCol. A point just west of it is west; just east is east.
	midCol := columns / 2
	line := midCol*blockPitch + roadWidth/2
	west, okW := c.GangAt(float64(line-1), 0)
	east, okE := c.GangAt(float64(line+1), 0)
	if !okW || !okE {
		t.Fatal("no gang on one side of the boundary")
	}
	if west.Name == east.Name {
		t.Errorf("both sides of the crossing middle are %q, want different gangs", west.Name)
	}
	// The west gang is the one whose area includes column midCol-1.
	if west.Col1 != midCol {
		t.Errorf("west gang ends at column %d, want %d", west.Col1, midCol)
	}
}

func TestTerritoryRectsMeetAtRoadCentres(t *testing.T) {
	t.Parallel()

	// Two horizontally adjacent blocks' territory squares share an edge at the
	// middle of the road between them, with no gap or overlap.
	a := TerritoryRect(0, 0)
	b := TerritoryRect(1, 0)
	if a.Max.X != b.Min.X {
		t.Errorf("territories meet at %d and %d, want the same x", a.Max.X, b.Min.X)
	}
	if want := blockPitch + roadWidth/2; a.Max.X != want {
		t.Errorf("boundary at %d, want the road centre %d", a.Max.X, want)
	}
}

func TestGangAreasAreBlockSquares(t *testing.T) {
	t.Parallel()

	c := newCity()
	areas := c.GangAreas()
	if len(areas) == 0 {
		t.Fatal("no gang areas")
	}
	// Every area is a blockPitch square reaching to road centres, and water is
	// never tinted.
	for _, a := range areas {
		if a.Rect.Dx() != blockPitch || a.Rect.Dy() != blockPitch {
			t.Errorf("area %v is %dx%d, want %dx%d", a.Rect, a.Rect.Dx(), a.Rect.Dy(), blockPitch, blockPitch)
		}
	}
	for _, b := range c.Blocks {
		if b.Kind != BlockWater {
			continue
		}
		mid := b.Lot.Min.Add(b.Lot.Size().Div(2))
		for _, a := range areas {
			if mid.In(a.Rect) {
				t.Errorf("water block at %v is inside a gang area", b.Lot)
			}
		}
	}
}
