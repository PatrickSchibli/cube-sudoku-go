// Package cubesudoku reads the Cube Sudoku Benchmark and checks solutions
// to six connected 9×9 Sudoku grids.
//
// In a cube, two faces share every edge and three faces meet at each corner.
// The 486 positions on the six faces refer to 386 physical cells. A [Board]
// stores each digit once. Use [Positions] to find every view of a cell and
// [Geometry] to get the 150 distinct rows, columns and boxes.
//
// [Load] reads one of the three embedded splits. [NewReader] reads a JSON
// Lines stream in the same format. For an evaluation, give your solver only
// the clues and geometry, then use [Validate] to check the returned board.
// [Summarize] compares clue counts and reference techniques by difficulty.
//
// The [benchmark methodology] explains the cell order, uniqueness checks
// and assignment of solution families to the training, validation and test
// sets. The [Zenodo dataset] archives version 1.0.0 and its verification script.
//
// [benchmark methodology]: https://www.dream-factory.app/cubesudoku/en/datasets
// [Zenodo dataset]: https://doi.org/10.5281/zenodo.24342566
package cubesudoku
