package cubesudoku

import (
	"embed"
	"fmt"
	"io"
)

// Split names one of the official disjoint partitions.
type Split string

const (
	Train      Split = "train"      // 800 puzzles per tier
	Validation Split = "validation" // 100 puzzles per tier
	Test       Split = "test"       // 100 puzzles per tier
)

// Difficulty is the puzzle's requested app tier.
type Difficulty string

const (
	Easy   Difficulty = "easy"
	Medium Difficulty = "medium"
	Hard   Difficulty = "hard"
	Expert Difficulty = "expert"
	Master Difficulty = "master"
)

// Difficulties lists the tiers from easiest to hardest.
func Difficulties() [5]Difficulty {
	return [5]Difficulty{Easy, Medium, Hard, Expert, Master}
}

// Puzzle is one benchmark record. Only Givens is input to a solver.
type Puzzle struct {
	ID            string // "cs-" followed by the first 24 hex digits of the givens' SHA-256
	AppDifficulty Difficulty
	EngineRating  string // Hardest technique on the reference solve path.
	GivensCount   int    // Number of nonzero cells in the original Givens.
	Givens        Board
	Solution      Board
}

//go:embed data/train.jsonl data/validation.jsonl data/test.jsonl
var files embed.FS

// Load returns a fresh slice of validated records in the original file order.
// The embedded data is available offline. An unknown split returns an error.
func Load(split Split) ([]Puzzle, error) {
	var count int
	switch split {
	case Train:
		count = 4000
	case Validation, Test:
		count = 500
	default:
		return nil, fmt.Errorf("cubesudoku: unknown split %q", split)
	}
	f, err := files.Open("data/" + string(split) + ".jsonl")
	if err != nil {
		return nil, err
	}
	defer f.Close()
	r := NewReader(f)
	rows := make([]Puzzle, 0, count)
	for {
		p, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("%s: %w", split, err)
		}
		rows = append(rows, p)
	}
	if len(rows) != count {
		return nil, fmt.Errorf("%s: expected %d puzzles, got %d", split, count, len(rows))
	}
	return rows, nil
}
