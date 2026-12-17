package cubesudoku_test

import (
	"bufio"
	"encoding/json"
	"errors"
	"io"
	"os"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/PatrickSchibli/cube-sudoku-go"
)

func fixture(t *testing.T) string {
	t.Helper()
	f, err := os.Open("data/train.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	s := bufio.NewScanner(f)
	if !s.Scan() {
		t.Fatal("missing fixture")
	}
	return s.Text()
}

func TestReader(t *testing.T) {
	line := fixture(t)
	var raw map[string]any
	if err := json.Unmarshal([]byte(line), &raw); err != nil {
		t.Fatal(err)
	}
	sorted, err := json.Marshal(raw)
	if err != nil {
		t.Fatal(err)
	}
	r := cubesudoku.NewReader(strings.NewReader(line + "\r\n\n\t" + string(sorted)))
	first, err := r.Read()
	if err != nil {
		t.Fatal(err)
	}
	if first.ID != "cs-00061facd4160521fe80624d" || first.AppDifficulty != cubesudoku.Master ||
		first.EngineRating != "swordfish" || first.GivensCount != 79 || first.Givens[153] != 0 || first.Solution[153] != 8 {
		t.Fatal("unexpected first record")
	}
	if _, err := r.Read(); err == nil || !strings.Contains(err.Error(), "line 2:") {
		t.Fatalf("bad line: %v", err)
	}
	got, err := r.Read()
	if err != nil || first != got {
		t.Fatal("failed to resume after blank line", err)
	}
	if _, err := r.Read(); err != io.EOF {
		t.Fatalf("end of stream: %v", err)
	}

	sourceErr := errors.New("failed to read")
	if _, err := cubesudoku.NewReader(iotest.ErrReader(sourceErr)).Read(); !errors.Is(err, sourceErr) {
		t.Fatalf("lost source error: %v", err)
	}
}

func TestReaderRejectsBadRecords(t *testing.T) {
	line := fixture(t)
	replace := func(s, replacement string) string { return strings.Replace(line, s, replacement, 1) }
	for name, invalid := range map[string]string{
		"array":               "[]",
		"unknown key":         replace("puzzle_id", "id"),
		"case variant":        replace("app_difficulty", "APP_DIFFICULTY"),
		"duplicate":           replace("{", `{"givens_count":79,`),
		"missing":             replace(`"givens_count":79,`, ""),
		"wrong count":         replace(":79,", ":80,"),
		"null count":          replace(":79,", ":null,"),
		"string count":        replace(":79,", `:"79",`),
		"bad ID":              replace("cs-0", "cs-1"),
		"unknown tier":        replace("master", "custom"),
		"unknown rating":      replace("swordfish", "custom"),
		"short board":         replace("08000000", "8000000"),
		"invalid digit":       replace("08000000", "a8000000"),
		"changed givens":      replace("08000000", "09000000"),
		"bad solution length": replace(`"solution":"`, `"solution":"0`),
		"wrong solution":      replace(line[len(line)-3:], "0\"}"),
		"unclosed":            line[:len(line)-1],
		"two objects":         line + line,
		"extra data":          line + " trailing",
		"oversized":           strings.Repeat(" ", bufio.MaxScanTokenSize) + line,
	} {
		t.Run(name, func(t *testing.T) {
			if invalid == line {
				t.Fatal("test did not alter input")
			}
			if _, err := cubesudoku.NewReader(strings.NewReader(invalid)).Read(); err == nil ||
				!strings.Contains(err.Error(), "line 1:") {
				t.Fatalf("expected line error, got %v", err)
			}
		})
	}
}

func TestValidate(t *testing.T) {
	p, err := cubesudoku.NewReader(strings.NewReader(fixture(t))).Read()
	if err != nil {
		t.Fatal(err)
	}
	var empty cubesudoku.Board
	if b, err := cubesudoku.ParseBoard(strings.Repeat("0", cubesudoku.CellCount)); err != nil || b != empty {
		t.Fatal("parse empty board", err)
	}
	for _, n := range []int{0, 385, 387} {
		if _, err := cubesudoku.ParseBoard(strings.Repeat("1", n)); err == nil {
			t.Fatal("invalid length accepted", n)
		}
	}
	// A permutation of all nine digits satisfies every unit but changes clues.
	permuted := p.Solution
	for i, d := range permuted {
		permuted[i] = d%9 + 1
	}
	if err := cubesudoku.Validate(empty, permuted); err != nil {
		t.Fatal(err)
	}
	check := func(givens, candidate cubesudoku.Board, want string) {
		t.Helper()
		err := cubesudoku.Validate(givens, candidate)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("want %q, got %v", want, err)
		}
	}
	check(p.Givens, permuted, "changed clue at cell 1")
	bad := p.Givens
	bad[0] = 10
	check(bad, p.Solution, "invalid clue")
	for _, digit := range []uint8{0, 10, 255} {
		candidate := p.Solution
		candidate[153] = digit
		check(p.Givens, candidate, "invalid solution digit")
	}
	duplicate := p.Solution
	duplicate[0] = duplicate[1]
	check(empty, duplicate, "unit 0 ")
}
