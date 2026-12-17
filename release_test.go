package cubesudoku_test

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"testing"

	"github.com/PatrickSchibli/cube-sudoku-go"
)

func TestRelease(t *testing.T) {
	var manifest struct {
		Files map[string]struct {
			SHA256 string `json:"sha256"`
		} `json:"files"`
		Ratings map[cubesudoku.Difficulty]map[string]int `json:"engine_rating_counts"`
	}
	raw, err := os.ReadFile("data/manifest.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &manifest); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"train.jsonl", "validation.jsonl", "test.jsonl", "topology.json"} {
		b, err := os.ReadFile("data/" + name)
		if err != nil {
			t.Fatal(err)
		}
		if fmt.Sprintf("%x", sha256.Sum256(b)) != manifest.Files[name].SHA256 {
			t.Fatal("checksum mismatch", name)
		}
	}

	ratings := make(map[cubesudoku.Difficulty]map[string]int)
	ids := make(map[string]bool)
	solutions := make(map[cubesudoku.Board]bool)
	for _, tc := range []struct {
		split  cubesudoku.Split
		size   int
		totals [5]int
	}{
		{cubesudoku.Train, 800, [5]int{142400, 96318, 60321, 60307, 60546}},
		{cubesudoku.Validation, 100, [5]int{17800, 12229, 7539, 7573, 7580}},
		{cubesudoku.Test, 100, [5]int{17800, 12023, 7529, 7566, 7537}},
	} {
		rows, err := cubesudoku.Load(tc.split)
		if err != nil {
			t.Fatal(err)
		}
		if len(rows) != 5*tc.size {
			t.Fatalf("%s length %d", tc.split, len(rows))
		}
		for i := range rows {
			p := &rows[i]
			if ids[p.ID] || solutions[p.Solution] {
				t.Fatal("duplicate record", p.ID)
			}
			ids[p.ID] = true
			solutions[p.Solution] = true
			if err := cubesudoku.Validate(p.Givens, p.Solution); err != nil {
				t.Fatalf("%s: %v", p.ID, err)
			}
		}
		stats := cubesudoku.Summarize(rows)
		if len(stats) != 5 {
			t.Fatal("wrong number of tiers", tc.split)
		}
		for n, tier := range cubesudoku.Difficulties() {
			s := stats[tier]
			if s.Count != tc.size || s.TotalClues != tc.totals[n] || s.MeanClues() != float64(tc.totals[n])/float64(tc.size) {
				t.Fatalf("%s/%s: %+v", tc.split, tier, s)
			}
			if s.MinClues > s.MaxClues || (tier == cubesudoku.Easy && (s.MinClues != 178 || s.MaxClues != 178)) {
				t.Fatalf("%s/%s clue range %d..%d", tc.split, tier, s.MinClues, s.MaxClues)
			}
			if ratings[tier] == nil {
				ratings[tier] = map[string]int{}
			}
			for label, count := range s.Techniques {
				ratings[tier][label] += count
			}
		}
	}
	for _, tier := range cubesudoku.Difficulties() {
		if !maps.Equal(ratings[tier], manifest.Ratings[tier]) {
			t.Fatalf("%s: %v", tier, ratings[tier])
		}
	}
	if len(ids) != 5000 {
		t.Fatalf("got %d IDs", len(ids))
	}
}

func TestSplitAndEmptyInput(t *testing.T) {
	for _, split := range []cubesudoku.Split{"", "Train", "../data/train", "all"} {
		if _, err := cubesudoku.Load(split); err == nil {
			t.Fatal("accepted invalid split", split)
		}
	}
	if len(cubesudoku.Summarize(nil)) != 0 || (cubesudoku.Stats{}).MeanClues() != 0 {
		t.Fatal("nonempty summary")
	}
	a, err := cubesudoku.Load(cubesudoku.Test)
	if err != nil {
		t.Fatal(err)
	}
	a[0].Solution[153] = 0
	b, err := cubesudoku.Load(cubesudoku.Test)
	if err != nil {
		t.Fatal(err)
	}
	if b[0].Solution[153] != 1 {
		t.Fatal("Load returned shared storage")
	}
}
