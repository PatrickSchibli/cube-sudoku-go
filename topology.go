package cubesudoku

import (
	_ "embed"
	"encoding/json"
	"maps"
)

const (
	// CellCount is the number of distinct cells on the cube surface.
	CellCount = 386
	// UnitCount is the number of distinct Sudoku constraints across all faces.
	UnitCount = 150
)

// Face identifies a plane in the coordinate system of topology.json.
// Negative faces have the named coordinate fixed at 0, positive faces at 8.
type Face string

const (
	XNeg Face = "x_neg"
	XPos Face = "x_pos"
	YNeg Face = "y_neg"
	YPos Face = "y_pos"
	ZNeg Face = "z_neg"
	ZPos Face = "z_pos"
)

// Topology maps the six 9×9 grids to zero-based physical cell indices.
type Topology struct {
	// CoordinatesXYZ[cell] is the cell's (x, y, z) triple.
	CoordinatesXYZ [CellCount][3]int `json:"coordinates_xyz"`
	// FaceGrids[face][row][column] is an index into a Board.
	FaceGrids map[Face][9][9]int `json:"face_grids"`
	// Units lists the cell indices of each distinct row, column and 3×3 box.
	Units [UnitCount][9]int `json:"units"`
}

//go:embed data/topology.json
var topologyJSON []byte

// Decode the immutable release asset once. Tests independently reconstruct
// all faces and units from Cartesian coordinates.
var cube = func() Topology {
	var t Topology
	if err := json.Unmarshal(topologyJSON, &t); err != nil {
		panic("cubesudoku: invalid embedded topology: " + err.Error())
	}
	return t
}()

// Geometry returns an independent copy of the benchmark's topology.
// Keep the result when working with multiple boards.
func Geometry() Topology {
	t := cube
	t.FaceGrids = maps.Clone(cube.FaceGrids)
	return t
}

// Position is a zero-based row and column on one face.
type Position struct {
	Face        Face
	Row, Column int
}

// Positions returns the one, two or three views of a physical cell, in
// XNeg, XPos, YNeg, YPos, ZNeg, ZPos order. An invalid index returns nil.
func Positions(cell int) []Position {
	if cell < 0 || cell >= CellCount {
		return nil
	}
	point := cube.CoordinatesXYZ[cell]
	x, y, z := point[0], point[1], point[2]
	views := make([]Position, 0, 3)
	if x == 0 {
		views = append(views, Position{XNeg, z, y})
	}
	if x == 8 {
		views = append(views, Position{XPos, z, y})
	}
	if y == 0 {
		views = append(views, Position{YNeg, z, x})
	}
	if y == 8 {
		views = append(views, Position{YPos, z, x})
	}
	if z == 0 {
		views = append(views, Position{ZNeg, y, x})
	}
	if z == 8 {
		views = append(views, Position{ZPos, y, x})
	}
	return views
}
