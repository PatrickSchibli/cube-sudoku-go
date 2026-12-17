package cubesudoku_test

import (
	"fmt"
	"os"

	"github.com/PatrickSchibli/cube-sudoku-go"
)

func ExampleLoad() {
	puzzles, err := cubesudoku.Load(cubesudoku.Test)
	if err != nil {
		panic(err)
	}
	fmt.Println(len(puzzles), puzzles[0].ID, puzzles[0].GivensCount)
	// Output: 500 cs-008b3199000c372cb3743a38 119
}

func ExamplePositions() {
	geometry := cubesudoku.Geometry()
	corner := geometry.FaceGrids[cubesudoku.ZPos][0][8]
	fmt.Println(corner, geometry.CoordinatesXYZ[corner])
	for _, view := range cubesudoku.Positions(corner) {
		fmt.Println(view.Face, view.Row, view.Column)
	}
	// Output:
	// 153 [8 0 8]
	// x_pos 8 0
	// y_neg 8 8
	// z_pos 0 8
}

func ExampleValidate() {
	puzzles, err := cubesudoku.Load(cubesudoku.Train)
	if err != nil {
		panic(err)
	}
	p := puzzles[0]
	candidate := p.Solution
	fmt.Println(cubesudoku.Validate(p.Givens, candidate) == nil)
	candidate[153] = 0
	fmt.Println(cubesudoku.Validate(p.Givens, candidate) == nil)
	// Output:
	// true
	// false
}

func ExampleSummarize() {
	puzzles, err := cubesudoku.Load(cubesudoku.Train)
	if err != nil {
		panic(err)
	}
	stats := cubesudoku.Summarize(puzzles)
	master := stats[cubesudoku.Master]
	fmt.Println(master.Count, master.Techniques["swordfish"])
	fmt.Printf("%.2f clues on average\n", master.MeanClues())
	// Output:
	// 800 26
	// 75.68 clues on average
}

func ExampleNewReader() {
	// Path relative to the module root in this example.
	f, err := os.Open("data/train.jsonl")
	if err != nil {
		panic(err)
	}
	defer f.Close()
	first, err := cubesudoku.NewReader(f).Read()
	if err != nil {
		panic(err)
	}
	fmt.Println(first.AppDifficulty, first.Givens[153], first.Solution[153])
	// Output: master 0 8
}
