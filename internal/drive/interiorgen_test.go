package drive

import (
	"image"
	"reflect"
	"testing"
)

func TestEveryLargeDowntownBuildingCanBeEntered(t *testing.T) {
	t.Parallel()

	city := newCity()
	entered, downtown, warehouses, fences, bankCount := 0, 0, 0, 0, 0
	for _, block := range city.Blocks {
		for j, building := range block.Buildings {
			index := block.interiorIndex(j)
			switch {
			case block.Kind == BlockGunShop:
				if index < 0 || city.Interiors[index].Kind != InteriorGunShop {
					t.Errorf("gun shop building %d has interior %d", j, index)
				}
			case block.Kind == BlockWarehouse && j == 0:
				warehouses++
				if index < 0 || city.Interiors[index].Kind != InteriorWarehouse || city.Interiors[index].Building != building {
					t.Fatalf("warehouse %v has interior %d", building, index)
				}
			case block.Kind == BlockBank && j == 0:
				bankCount++
				if index < 0 || city.Interiors[index].Kind != InteriorBank || city.Interiors[index].Building != building {
					t.Fatalf("bank %v has interior %d", building, index)
				}
			case block.Kind == BlockDowntown && j < 2:
				downtown++
				if index >= 0 && city.Interiors[index].Kind == InteriorFence {
					fences++
				}
				if index < 0 {
					t.Fatalf("downtown building %v cannot be entered", building)
				}
				if city.Interiors[index].Building != building {
					t.Errorf("building %v is given the interior of %v", building, city.Interiors[index].Building)
				}
				entered++
			case index >= 0:
				t.Errorf("%v building %d at %v can be entered, want only downtown, warehouses and the gun shop", block.Kind, j, building)
			}
		}
	}
	if entered != downtown || downtown < 100 {
		t.Errorf("%d downtown buildings entered of %d", entered, downtown)
	}
	if len(city.Interiors) != downtown+warehouses+bankCount+1 || warehouses < 50 || bankCount != len(banks) {
		t.Errorf("%d interiors for %d downtown buildings, %d warehouses and the gun shop", len(city.Interiors), downtown, warehouses)
	}
	if fences != 1 {
		t.Errorf("%d fences, want exactly one", fences)
	}
	seen := map[int]bool{}
	for _, block := range city.Blocks {
		for j := range block.Buildings {
			if index := block.interiorIndex(j); index >= 0 {
				if seen[index] {
					t.Fatalf("interior %d belongs to two buildings", index)
				}
				seen[index] = true
			}
		}
	}
}

func TestGeneratedInteriorsAreWellFormed(t *testing.T) {
	t.Parallel()

	for i, in := range newCity().Interiors {
		if in.Floor != in.Building.Inset(WallThickness) || !in.Main.In(in.Floor) || in.Style == 0 || in.Kind == 0 {
			t.Errorf("interior %d: floor %v main %v style %v kind %v in building %v", i, in.Floor, in.Main, in.Style, in.Kind, in.Building)
		}
		if len(in.Furniture) > MaxFurniture || len(in.Openings) > MaxOpenings || len(in.Lamps) == 0 || len(in.Lamps) > MaxLamps {
			t.Errorf("interior %d has %d furniture, %d openings, %d lamps", i, len(in.Furniture), len(in.Openings), len(in.Lamps))
		}
		if !in.wellFormed() {
			t.Errorf("interior %d (%v, kind %v) cuts off part of its floor", i, in.Building, in.Kind)
		}

		for a, piece := range in.Furniture {
			if !piece.Rect.In(in.Floor) || piece.Height <= 0 || piece.Height >= LampHeight || piece.Kind == 0 {
				t.Errorf("interior %d: %+v must stand inside the room, below the lamps", i, piece)
			}
			for _, other := range in.Furniture[a+1:] {
				if piece.Rect.Overlaps(other.Rect) {
					t.Errorf("interior %d: %v and %v overlap", i, piece.Rect, other.Rect)
				}
			}
			for _, lamp := range in.Lamps {
				if lamp.In(piece.Rect) {
					t.Errorf("interior %d: lamp %v hangs over %v", i, lamp, piece.Rect)
				}
			}
		}
		for _, lamp := range in.Lamps {
			if !lamp.In(in.Floor) {
				t.Errorf("interior %d: lamp %v is outside the room", i, lamp)
			}
		}

		doors := 0
		for a, opening := range in.Openings {
			if !opening.Span.In(in.Building) || opening.Span.Overlaps(in.Floor) || opening.Span.Empty() {
				t.Errorf("interior %d: %v %v must sit in the outer wall", i, opening.Kind, opening.Span)
			}
			for _, other := range in.Openings[a+1:] {
				if opening.Span.Overlaps(other.Span) {
					t.Errorf("interior %d: openings %v and %v overlap", i, opening.Span, other.Span)
				}
			}
			if opening.Kind != OpeningDoor {
				continue
			}
			doors++
			// From the inner face of the wall, laneDepth deep and three pixels wider than the door either side.
			lane := opening.Span.Add(opening.Inward.Mul(WallThickness))
			lane = lane.Union(lane.Add(opening.Inward.Mul(laneDepth - WallThickness)))
			lane = image.Rect(lane.Min.X-3, lane.Min.Y, lane.Max.X+3, lane.Max.Y)
			for _, piece := range in.Furniture {
				if piece.Rect.Overlaps(lane.Intersect(in.Floor)) {
					t.Errorf("interior %d: %v blocks the way in from the door at %v", i, piece.Rect, opening.Span)
				}
			}
		}
		if doors != 2 {
			t.Errorf("interior %d has %d doors, want 2", i, doors)
		}
		if in.Mat.Empty() || !in.Mat.In(in.Floor) {
			t.Errorf("interior %d: doormat %v is not on the floor", i, in.Mat)
		}
	}
}

func TestGeneratedInteriorsVary(t *testing.T) {
	t.Parallel()

	city := newCity()
	kinds := map[InteriorKind]int{}
	styles := map[FloorStyle]int{}
	pieces := map[FurnitureKind]int{}
	layouts := map[string]bool{}
	bare := 0
	downtown := 0
	for _, in := range city.Interiors[1:] {
		if in.Kind == InteriorWarehouse || in.Kind == InteriorFence || in.Kind == InteriorBank {
			continue
		}
		downtown++
		kinds[in.Kind]++
		styles[in.Style]++
		for _, piece := range in.Furniture {
			pieces[piece.Kind]++
		}
		if len(in.Furniture) < 3 {
			bare++
		}
		layouts[reflect.ValueOf(in.Furniture).String()+in.Building.String()] = true
	}
	for _, kind := range []InteriorKind{InteriorStore, InteriorCafe, InteriorOffice, InteriorLounge} {
		if kinds[kind] < downtown/10 {
			t.Errorf("only %d of %d downtown interiors are kind %v", kinds[kind], downtown, kind)
		}
	}
	for _, style := range []FloorStyle{FloorBoards, FloorCarpet, FloorTiles} {
		if styles[style] == 0 {
			t.Errorf("no interior has floor style %v", style)
		}
	}
	for _, kind := range []FurnitureKind{FurnitureCounter, FurnitureShelf, FurnitureCrate, FurnitureTable, FurnitureDesk, FurnitureSofa, FurniturePartition} {
		if pieces[kind] == 0 {
			t.Errorf("no interior has furniture kind %v", kind)
		}
	}
	if bare > downtown/20 {
		t.Errorf("%d of %d downtown interiors came out bare: the generator is giving up too often", bare, downtown)
	}
}

func TestGenerationIsDeterministic(t *testing.T) {
	t.Parallel()

	first, second := newCity().Interiors, newCity().Interiors
	if !reflect.DeepEqual(first, second) {
		t.Fatal("two cities have different interiors")
	}
	building := image.Rect(100, 100, 170, 210)
	generated.Delete(building)
	a := generateInterior(building, 0)
	generated.Delete(building)
	if b := generateInterior(building, 0); !reflect.DeepEqual(a, b) {
		t.Fatal("the same footprint gave two different insides")
	}
}

func TestGeneratedInteriorsCanBeWalkedFromDoorToDoor(t *testing.T) {
	t.Parallel()

	city := newCity()
	for i := 1; i < len(city.Interiors); i += 11 {
		in := city.Interiors[i]
		var doors []Opening
		for _, opening := range in.Openings {
			if opening.Kind == OpeningDoor {
				doors = append(doors, opening)
			}
		}
		outside := func(door Opening) image.Point {
			return centreOf(door.Span).Sub(door.Inward.Mul(2 * WallThickness))
		}
		seen := reachable(city, outside(doors[0]), pedRadius, in.Building.Inset(-12))
		if !seen[outside(doors[1])] {
			t.Errorf("interior %d (%v): no route from outside the front door to outside the back door", i, in.Building)
		}
		for _, lamp := range in.Lamps {
			if !seen[lamp] {
				t.Errorf("interior %d: nobody can reach the floor under the lamp at %v", i, lamp)
			}
		}
	}
}

func TestNoCarCanEnterAGeneratedInterior(t *testing.T) {
	t.Parallel()

	city := newCity()
	for i := 1; i < len(city.Interiors); i += 17 {
		in := city.Interiors[i]
		front := centreOf(in.Openings[0].Span).Sub(in.Openings[0].Inward.Mul(3 * WallThickness))
		for p := range reachable(city, front, carRadius, in.Building.Inset(-16)) {
			if p.In(in.Building) {
				t.Fatalf("a car reached %v inside interior %d", p, i)
			}
		}
	}
}

func TestSolidBuildingsAndInteriorsDiffer(t *testing.T) {
	t.Parallel()

	city := newCity()
	var enterable, strip image.Rectangle
	for _, block := range city.Blocks {
		if block.Kind == BlockDowntown {
			enterable, strip = block.Buildings[0], block.Buildings[2]
			break
		}
	}
	middle := centreOf(strip)
	if city.clearFor(float64(middle.X), float64(middle.Y), pedRadius) {
		t.Error("the narrow downtown strip building should stay solid")
	}
	index, ok := city.InteriorAt(float64(enterable.Min.X+enterable.Dx()/2), float64(enterable.Min.Y+enterable.Dy()/2))
	if !ok || city.Interiors[index].Building != enterable {
		t.Fatalf("InteriorAt in the middle of %v = %d, %v", enterable, index, ok)
	}
	if _, ok := city.InteriorAt(float64(strip.Min.X+2), float64(strip.Min.Y+2)); ok {
		t.Error("the solid strip building reports an interior")
	}
	in := city.Interiors[index]
	door := in.Openings[0]
	inside := centreOf(door.Span).Add(door.Inward.Mul(WallThickness + 2))
	if !city.clearFor(float64(inside.X), float64(inside.Y), pedRadius) {
		t.Errorf("the floor just inside the front door at %v is blocked", inside)
	}
	if city.blocksBullet(float64(inside.X)+0.5, float64(inside.Y)+0.5) {
		t.Error("rounds cannot fly in through the front door")
	}
	wall := in.Building.Min.Add(image.Pt(1, in.Building.Dy()/2))
	if !city.blocksBullet(float64(wall.X)+0.5, float64(wall.Y)+0.5) {
		t.Error("rounds pass through an outer wall")
	}
}
