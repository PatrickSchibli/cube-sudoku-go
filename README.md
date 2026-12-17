# Cube Sudoku Benchmark for Go

Use `cubesudoku` to test a solver against 5,000 three-dimensional Sudoku
puzzles. Each of the six 9×9 faces follows ordinary Sudoku rules. Along an
edge, one cell belongs to two faces. At a corner, it belongs to three. A
board holds just 386 digits for all 486 face positions.

The [benchmark methodology](https://www.dream-factory.app/cubesudoku/en/datasets)
explains cell ordering, puzzle generation, difficulty labels and the split by
solution family. The [Zenodo dataset](https://doi.org/10.5281/zenodo.24342566)
archives version 1.0.0, including checksums and the independent verification
script.

## Run locally

The module uses Go 1.22 or later and only the standard library. It embeds the
three JSON Lines files and the cube topology, so it works offline. From the
module root, run the tests and print a tab-separated report.

```sh
go test ./...
go run ./cmd/report
go doc -all .
```

## Follow a corner across three faces

In the first training puzzle, cell 153 is blank. Its solution digit is 8.
Each of the three positions below points to the same entry in the board.

```go
package main

import (
    "fmt"
    "log"

    "github.com/PatrickSchibli/cube-sudoku-go"
)

func main() {
    rows, err := cubesudoku.Load(cubesudoku.Train)
    if err != nil {
        log.Fatal(err)
    }
    p := rows[0]
    cube := cubesudoku.Geometry()
    corner := cube.FaceGrids[cubesudoku.ZPos][0][8]
    for _, pos := range cubesudoku.Positions(corner) {
        id := cube.FaceGrids[pos.Face][pos.Row][pos.Column]
        fmt.Printf("%s[%d][%d]  cell %d  %d -> %d\n",
            pos.Face, pos.Row, pos.Column, id, p.Givens[id], p.Solution[id])
    }
    if err := cubesudoku.Validate(p.Givens, p.Solution); err != nil {
        log.Fatal(err)
    }
}
```

```text
x_pos[8][0]  cell 153  0 -> 8
y_neg[8][8]  cell 153  0 -> 8
z_pos[0][8]  cell 153  0 -> 8
```

Cell indices, face rows, columns and Cartesian coordinates start at zero.
`Geometry().Units` contains all 150 distinct rows, columns and 3×3 boxes
in the order defined in [topology.json](data/topology.json).

## Evaluate a solver

Give the solver `p.Givens` and the public geometry. Keep `p.Solution` and
`p.EngineRating` for scoring and analysis. A `Board` is a fixed-length array
of numeric digits. Zero marks a blank. Use `ParseBoard` to convert a string
of 386 ASCII digits into a board.

Pass the output to `Validate(p.Givens, candidate)`. A valid candidate
preserves the clues and contains each digit from 1 to 9 once in every unit.
The function checks those constraints directly. It does not solve the puzzle
or prove uniqueness.

| Split | Records | Per difficulty |
| --- | ---: | ---: |
| `Train` | 4,000 | 800 |
| `Validation` | 500 | 100 |
| `Test` | 500 | 100 |

Keep the three partitions separate. For example, call `Summarize` once per
split and use `Difficulties()` to iterate over Easy, Medium, Hard, Expert and
Master in order. Each group reports the puzzle count, minimum, mean and
maximum clue counts, and a histogram of the hardest techniques on the
reference solve paths. The same technique can occur in several tiers.

## Read a JSON Lines stream

For a file or any `io.Reader`, use `r := cubesudoku.NewReader(src)` and
call `r.Read()` until `io.EOF`. Each input line holds one v1 record.
Parsing errors identify the line, starting at 1. Records must fit within
the default 64 KiB scanner limit. See the [executable examples](example_test.go).

| JSON field | Go field | Check |
| --- | --- | --- |
| `puzzle_id` | `ID` | `cs-` followed by the first 24 hex digits of the SHA-256 hash of the givens string |
| `app_difficulty` | `AppDifficulty` | One of the five published tiers |
| `engine_rating` | `EngineRating` | Recognized reference technique |
| `givens_count` | `GivensCount` | Count of nonzero clues |
| `givens` | `Givens` | 386 digits in cell order |
| `solution` | `Solution` | Complete valid board preserving the clues |

The reader checks individual records. The archived verifier also checks
the original split assignments and duplicate solution families across all
48 rotations and reflections of the cube.

## Attribution

Patrick Schibli / Dream Factory (2026). Cube Sudoku Benchmark, version 1.0.0.
The files in `data/` are unchanged and licensed under
[CC BY 4.0](https://creativecommons.org/licenses/by/4.0/). The Go code,
tests, examples and documentation use the [Apache License 2.0](LICENSE).
See [NOTICE](NOTICE) for attribution.
