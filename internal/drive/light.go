package drive

import (
	"image"
	"math"
)

// LightSweep casts rays from (x, y) fanning spread radians either side of heading, and returns how far
// each travels before a building stops it, up to limit. Rays run from heading-spread to heading+spread;
// rays must be at least 2.
func (c City) LightSweep(x, y, heading, spread, limit float64, rays int) []float64 {
	blockers := c.buildingsNear(x, y, limit)
	reach := make([]float64, rays)
	for i := range reach {
		sin, cos := math.Sincos(heading + spread*(2*float64(i)/float64(rays-1)-1))
		reach[i] = castRay(blockers, x, y, cos, sin, limit)
	}
	return reach
}

// sees reports whether no building stands between the two points.
func (c City) sees(x0, y0, x1, y1 float64) bool {
	dx, dy := x1-x0, y1-y0
	distance := math.Hypot(dx, dy)
	if distance == 0 {
		return true
	}
	return castRay(c.buildingsNear(x0, y0, distance), x0, y0, dx/distance, dy/distance, distance) >= distance
}

func (c City) buildingsNear(x, y, reach float64) []image.Rectangle {
	near := []image.Rectangle{}
	for _, block := range c.Blocks {
		for _, building := range block.Buildings {
			dx := x - clamp(x, float64(building.Min.X), float64(building.Max.X))
			dy := y - clamp(y, float64(building.Min.Y), float64(building.Max.Y))
			if dx*dx+dy*dy < reach*reach {
				near = append(near, building)
			}
		}
	}
	return near
}

// castRay returns the distance along the unit direction (dx, dy) to the nearest blocker, or limit if none.
func castRay(blockers []image.Rectangle, x, y, dx, dy, limit float64) float64 {
	nearest := limit
	for _, blocker := range blockers {
		if distance, ok := hitRect(x, y, dx, dy, blocker); ok {
			nearest = min(nearest, distance)
		}
	}
	return nearest
}

// hitRect intersects a ray with a rectangle using the slab method. A ray starting inside hits at distance 0.
func hitRect(x, y, dx, dy float64, rect image.Rectangle) (float64, bool) {
	enter, exit := 0.0, math.Inf(1)
	for _, axis := range [...]struct{ origin, direction, low, high float64 }{
		{x, dx, float64(rect.Min.X), float64(rect.Max.X)},
		{y, dy, float64(rect.Min.Y), float64(rect.Max.Y)},
	} {
		if axis.direction == 0 {
			if axis.origin < axis.low || axis.origin > axis.high {
				return 0, false
			}
			continue
		}
		near, far := (axis.low-axis.origin)/axis.direction, (axis.high-axis.origin)/axis.direction
		if near > far {
			near, far = far, near
		}
		enter, exit = max(enter, near), min(exit, far)
		if enter > exit {
			return 0, false
		}
	}
	return enter, true
}
