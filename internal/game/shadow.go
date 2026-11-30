package game

import (
	"cmp"
	"image"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/sabre-internal/personal.sebastian-luczak1-ctr/sta/internal/drive"
)

type point struct{ x, y float64 }

// shadowPolygon is the area a rectangle sweeps out when it is dragged by (dx, dy): the shadow of a tall building.
func shadowPolygon(rect image.Rectangle, dx, dy float64) []point {
	x0, y0, x1, y1 := float64(rect.Min.X), float64(rect.Min.Y), float64(rect.Max.X), float64(rect.Max.Y)
	return sweepPolygon([]point{{x0, y0}, {x1, y0}, {x1, y1}, {x0, y1}}, dx, dy)
}

// sweepPolygon is the area a convex shape sweeps out when it is dragged by (dx, dy).
func sweepPolygon(shape []point, dx, dy float64) []point {
	swept := make([]point, 0, 2*len(shape))
	for _, p := range shape {
		swept = append(swept, p, point{p.x + dx, p.y + dy})
	}
	return convexHull(swept)
}

// convexHull returns the corners of the smallest convex polygon holding every point, using Andrew's monotone chain.
func convexHull(points []point) []point {
	sorted := slices.Clone(points)
	slices.SortFunc(sorted, func(a, b point) int {
		return cmp.Or(cmp.Compare(a.x, b.x), cmp.Compare(a.y, b.y))
	})
	sorted = slices.Compact(sorted)
	if len(sorted) < 3 {
		return sorted
	}

	cross := func(o, a, b point) float64 { return (a.x-o.x)*(b.y-o.y) - (a.y-o.y)*(b.x-o.x) }
	hull := make([]point, 0, len(sorted)+1)
	for _, p := range sorted {
		for len(hull) >= 2 && cross(hull[len(hull)-2], hull[len(hull)-1], p) <= 0 {
			hull = hull[:len(hull)-1]
		}
		hull = append(hull, p)
	}
	lower := len(hull) + 1
	for i := len(sorted) - 2; i >= 0; i-- {
		p := sorted[i]
		for len(hull) >= lower && cross(hull[len(hull)-2], hull[len(hull)-1], p) <= 0 {
			hull = hull[:len(hull)-1]
		}
		hull = append(hull, p)
	}
	return hull[:len(hull)-1]
}

// drawShadows darkens the ground behind every building and tree in view, once for each light that casts a shadow.
func (g *Game) drawShadows(screen *ebiten.Image, view ebiten.GeoM, visible image.Rectangle, sky skyState) {
	for _, cast := range sky.shadows {
		if cast.alpha < 0.01 {
			continue
		}
		var vertices []ebiten.Vertex
		var indices []uint16
		addPolygon := func(hull []point) {
			first := uint16(len(vertices))
			for _, corner := range hull {
				x, y := view.Apply(corner.x, corner.y)
				vertices = append(vertices, ebiten.Vertex{
					DstX: float32(x), DstY: float32(y),
					SrcX: 0.5, SrcY: 0.5,
					ColorA: float32(cast.alpha),
				})
			}
			for i := uint16(1); int(i)+1 < len(hull); i++ {
				indices = append(indices, first, first+i, first+i+1)
			}
		}
		for _, block := range g.sim.City().Blocks {
			for _, roof := range block.Buildings {
				// A shadow can reach into view from a building that is itself off screen.
				reach := roof.Inset(-int(max(abs(cast.dx), abs(cast.dy))) - 1)
				if !reach.Overlaps(visible) {
					continue
				}
				addPolygon(shadowPolygon(roof, cast.dx, cast.dy))
			}
		}
		for _, booth := range g.sim.City().Booths {
			if booth.Rect.Inset(-int(max(abs(cast.dx), abs(cast.dy))) - 1).Overlaps(visible) {
				addPolygon(shadowPolygon(booth.Rect, cast.dx*boothShadowScale, cast.dy*boothShadowScale))
			}
		}
		treeDx, treeDy := cast.dx*treeShadowScale, cast.dy*treeShadowScale
		for _, tree := range g.trees {
			radius := float64(treeRadii[tree.variant])
			reach := int(max(abs(treeDx), abs(treeDy))+radius) + 1
			if !image.Rect(tree.at.X, tree.at.Y, tree.at.X, tree.at.Y).Inset(-reach).Overlaps(visible) {
				continue
			}
			// A little smaller than the canopy, so the shadow is tucked under the leaves.
			addPolygon(sweepPolygon(circlePoints(tree.at, 0.9*radius, 10), treeDx, treeDy))
		}
		carDx, carDy := cast.dx*carShadowScale, cast.dy*carShadowScale
		addCar := func(x, y, angle float64) {
			if image.Pt(int(x), int(y)).In(visible) {
				addPolygon(sweepPolygon(carFootprint(x, y, angle), carDx, carDy))
			}
		}
		player := g.sim.Car()
		addCar(player.X, player.Y, player.Angle)
		for _, group := range [...][]drive.Vehicle{g.sim.Parked(), g.sim.Traffic()} {
			for _, v := range group {
				addCar(v.X, v.Y, v.Angle)
			}
		}
		person := func(x, y, scale float64) {
			if image.Pt(int(x), int(y)).In(visible) {
				addPolygon(sweepPolygon(discPoints(x, y, pedShadowRadius, pedShadowSegments), cast.dx*scale, cast.dy*scale))
			}
		}
		for _, towel := range g.sim.City().Towels {
			if towel.Umbrella && image.Pt(int(towel.X), int(towel.Y)).In(visible) {
				addPolygon(sweepPolygon(discPoints(towel.X, towel.Y, umbrellaRadius-1, 10), cast.dx*umbrellaShadowScale, cast.dy*umbrellaShadowScale))
			}
		}
		for _, ped := range g.sim.Pedestrians() {
			scale := pedShadowScale
			if ped.State == drive.PedDown {
				scale = pedDownShadow
			}
			person(ped.X, ped.Y, scale)
		}
		for _, cop := range g.sim.Cops() {
			scale := pedShadowScale
			if cop.Down {
				scale = pedDownShadow
			}
			person(cop.X, cop.Y, scale)
		}
		if wasted, _ := g.sim.Wasted(); g.sim.OnFoot() && !wasted {
			walker := g.sim.Walker()
			person(walker.X, walker.Y, pedShadowScale)
		}
		if len(indices) > 0 {
			screen.DrawTriangles(vertices, indices, g.pixel, nil)
		}
	}
}

func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}
