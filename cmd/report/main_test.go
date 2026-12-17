package main

import (
	"bytes"
	"encoding/csv"
	"slices"
	"testing"
)

func TestReport(t *testing.T) {
	var output bytes.Buffer
	if err := report(&output); err != nil {
		t.Fatal(err)
	}
	r := csv.NewReader(&output)
	r.Comma = '\t'
	r.FieldsPerRecord = 7
	rows, err := r.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 16 {
		t.Fatalf("expected a header and 15 rows, got %d", len(rows))
	}
	for i, split := range []string{"train", "validation", "test"} {
		for j, tier := range []string{"easy", "medium", "hard", "expert", "master"} {
			row := rows[1+i*5+j]
			if row[0] != split || row[1] != tier {
				t.Fatalf("unexpected row order: %v", row)
			}
		}
	}
	want := []string{"test", "master", "100", "68", "75.37", "83", "swordfish=4, x_wing=23, xy_wing=73"}
	if !slices.Equal(rows[15], want) {
		t.Fatalf("last group: %v", rows[15])
	}
}
