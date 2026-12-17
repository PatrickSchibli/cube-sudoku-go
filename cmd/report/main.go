// Command report prints per-split benchmark statistics as tab-separated values.
package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"os"
	"sort"
	"strings"

	"github.com/PatrickSchibli/cube-sudoku-go"
)

func main() {
	if err := report(os.Stdout); err != nil {
		log.Fatal(err)
	}
}

func report(w io.Writer) error {
	out := bufio.NewWriter(w)
	fmt.Fprintln(out, "split\ttier\tpuzzles\tmin_clues\tmean_clues\tmax_clues\ttechniques")
	for _, split := range []cubesudoku.Split{cubesudoku.Train, cubesudoku.Validation, cubesudoku.Test} {
		puzzles, err := cubesudoku.Load(split)
		if err != nil {
			return err
		}
		groups := cubesudoku.Summarize(puzzles)
		for _, tier := range cubesudoku.Difficulties() {
			s := groups[tier]
			var counts []string
			for label, n := range s.Techniques {
				counts = append(counts, fmt.Sprintf("%s=%d", label, n))
			}
			sort.Strings(counts)
			fmt.Fprintf(out, "%s\t%s\t%d\t%d\t%.2f\t%d\t%s\n",
				split, tier, s.Count, s.MinClues, s.MeanClues(), s.MaxClues, strings.Join(counts, ", "))
		}
	}
	return out.Flush()
}
