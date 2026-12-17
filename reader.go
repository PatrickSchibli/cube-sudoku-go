package cubesudoku

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"slices"
)

// Reader streams v1 benchmark records, one JSON object per line.
type Reader struct {
	scanner *bufio.Scanner
	line    int
}

// NewReader creates a reader for the benchmark JSON Lines format.
// Lines must fit in the default [bufio.Scanner] buffer limit (64 KiB).
func NewReader(src io.Reader) *Reader {
	return &Reader{scanner: bufio.NewScanner(src)}
}

// Read returns the next puzzle or [io.EOF] at the end of the stream.
// It checks the six fields, ID, labels, clue count and solution.
// Errors include a one-based line number. After an invalid record, the next
// call reads the following line. A source error terminates the scan.
// Cross-record uniqueness and split membership are outside the reader's scope.
func (r *Reader) Read() (Puzzle, error) {
	if !r.scanner.Scan() {
		if err := r.scanner.Err(); err != nil {
			return Puzzle{}, fmt.Errorf("line %d: %w", r.line+1, err)
		}
		return Puzzle{}, io.EOF
	}
	r.line++
	p, err := decodeRecord(r.scanner.Bytes())
	if err != nil {
		return Puzzle{}, fmt.Errorf("line %d: %w", r.line, err)
	}
	return p, nil
}

func decodeRecord(line []byte) (Puzzle, error) {
	var p Puzzle
	var givens, solution string
	var count *int
	// Consume each exact key once. Unmarshalling into a struct alone would
	// silently accept duplicate fields and case-insensitive spellings.
	fields := map[string]any{
		"puzzle_id":      &p.ID,
		"app_difficulty": &p.AppDifficulty,
		"engine_rating":  &p.EngineRating,
		"givens_count":   &count,
		"givens":         &givens,
		"solution":       &solution,
	}
	dec := json.NewDecoder(bytes.NewReader(line))
	if token, err := dec.Token(); err != nil || token != json.Delim('{') {
		return Puzzle{}, fmt.Errorf("expected a JSON object")
	}
	for dec.More() {
		token, err := dec.Token()
		if err != nil {
			return Puzzle{}, err
		}
		key, ok := token.(string)
		if !ok || fields[key] == nil {
			return Puzzle{}, fmt.Errorf("unknown or duplicate field %q", key)
		}
		if err := dec.Decode(fields[key]); err != nil {
			return Puzzle{}, fmt.Errorf("%s: %w", key, err)
		}
		delete(fields, key)
	}
	if token, err := dec.Token(); err != nil || token != json.Delim('}') ||
		len(bytes.Trim(line[dec.InputOffset():], " \t\r\n")) != 0 {
		return Puzzle{}, fmt.Errorf("expected exactly one complete JSON object")
	}
	if len(fields) != 0 || count == nil {
		return Puzzle{}, fmt.Errorf("expected all six v1 fields and an integer givens_count")
	}

	tiers := Difficulties()
	if !slices.Contains(tiers[:], p.AppDifficulty) {
		return Puzzle{}, fmt.Errorf("unknown app_difficulty %q", p.AppDifficulty)
	}
	switch p.EngineRating {
	case "naked_single", "hidden_single", "naked_subset", "pointing_subset",
		"hidden_subset", "x_wing", "swordfish", "jellyfish", "xy_wing":
	default:
		return Puzzle{}, fmt.Errorf("unknown engine_rating %q", p.EngineRating)
	}
	var err error
	p.Givens, err = ParseBoard(givens)
	if err != nil {
		return Puzzle{}, fmt.Errorf("givens: %w", err)
	}
	hash := sha256.Sum256([]byte(givens))
	if p.ID != fmt.Sprintf("cs-%x", hash[:12]) {
		return Puzzle{}, fmt.Errorf("puzzle_id does not match givens")
	}
	for _, d := range p.Givens {
		if d != 0 {
			p.GivensCount++
		}
	}
	if *count != p.GivensCount {
		return Puzzle{}, fmt.Errorf("givens_count: expected %d, got %d", p.GivensCount, *count)
	}
	p.Solution, err = ParseBoard(solution)
	if err != nil {
		return Puzzle{}, fmt.Errorf("solution: %w", err)
	}
	if err := Validate(p.Givens, p.Solution); err != nil {
		return Puzzle{}, fmt.Errorf("solution: %w", err)
	}
	return p, nil
}
