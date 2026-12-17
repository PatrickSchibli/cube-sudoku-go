package cubesudoku_test

import (
	"slices"
	"testing"

	"github.com/PatrickSchibli/cube-sudoku-go"
)

// Reconstruct the release order from first visits to Cartesian coordinates.
// A correct number of rows alone would not rule out a flipped face or a
// missing box replaced with a different unit.
func TestTopology(t *testing.T) {
	cube := cubesudoku.Geometry()
	faces := []cubesudoku.Face{cubesudoku.XNeg, cubesudoku.XPos, cubesudoku.YNeg, cubesudoku.YPos, cubesudoku.ZNeg, cubesudoku.ZPos}
	if len(cube.FaceGrids) != len(faces) {
		t.Fatal("wrong number of faces")
	}
	ids := make(map[[3]int]int)
	var views [386][]cubesudoku.Position
	units := make(map[[9]int]bool)
	for i, face := range faces {
		grid, ok := cube.FaceGrids[face]
		if !ok {
			t.Fatal("missing face", face)
		}
		for row := range 9 {
			var col, box [9]int
			for c := range 9 {
				k := i / 2
				var point [3]int
				point[k] = (i % 2) * 8
				j := 0
				for axis := range 3 {
					if axis != k {
						point[axis] = [2]int{c, row}[j]
						j++
					}
				}
				id, seen := ids[point]
				if !seen {
					id = len(ids)
					ids[point] = id
				}
				if grid[row][c] != id || cube.CoordinatesXYZ[id] != point {
					t.Fatalf("%s[%d][%d]: want index %d at %v", face, row, c, id, point)
				}
				views[id] = append(views[id], cubesudoku.Position{Face: face, Row: row, Column: c})
				col[c] = grid[c][row]
				box[c] = grid[3*(row/3)+c/3][3*(row%3)+c%3]
			}
			for _, u := range [][9]int{grid[row], col, box} {
				slices.Sort(u[:])
				units[u] = true
			}
		}
	}
	if len(ids) != 386 || len(units) != 150 {
		t.Fatalf("%d cells and %d units", len(ids), len(units))
	}
	var previous [9]int
	for i, u := range cube.Units {
		if !units[u] || (i > 0 && slices.Compare(previous[:], u[:]) >= 0) {
			t.Fatalf("unexpected unit %d: %v", i, u)
		}
		previous = u
		delete(units, u)
	}
	if len(units) != 0 {
		t.Fatal("missing units")
	}
	var counts [4]int
	for id, want := range views {
		if got := cubesudoku.Positions(id); !slices.Equal(got, want) {
			t.Fatalf("positions for %d: got %v, want %v", id, got, want)
		}
		counts[len(want)]++
	}
	if counts != [4]int{0, 294, 84, 8} {
		t.Fatalf("cell multiplicities: %v", counts)
	}
	for _, bad := range []int{-1, 386} {
		if cubesudoku.Positions(bad) != nil {
			t.Fatal("accepted invalid index", bad)
		}
	}
}

func TestGeometryIsIndependent(t *testing.T) {
	changed := cubesudoku.Geometry()
	changed.Units[0][0] = 99
	changed.CoordinatesXYZ[0][0] = 99
	delete(changed.FaceGrids, cubesudoku.XNeg)
	clean := cubesudoku.Geometry()
	if clean.Units[0][0] != 0 || clean.CoordinatesXYZ[0][0] != 0 || len(clean.FaceGrids) != 6 {
		t.Fatal("Geometry leaked mutable data")
	}
}
