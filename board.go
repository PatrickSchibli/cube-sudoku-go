package cubesudoku

import "fmt"

// Board holds numeric digits in release cell order. Zero means blank.
type Board [CellCount]uint8

// ParseBoard decodes exactly 386 ASCII digits. It accepts partially filled boards.
func ParseBoard(digits string) (Board, error) {
	if len(digits) != CellCount {
		return Board{}, fmt.Errorf("expected %d digits, got %d bytes", CellCount, len(digits))
	}
	var b Board
	for i := range b {
		if digits[i] < '0' || digits[i] > '9' {
			return Board{}, fmt.Errorf("expected a digit at cell %d", i)
		}
		b[i] = digits[i] - '0'
	}
	return b, nil
}

// Validate checks a complete candidate against the clues and all 150 units.
// Each candidate cell must be in 1..9. Error indices are zero-based.
// It uses no stored solution and does not test uniqueness.
func Validate(givens, candidate Board) error {
	for i, d := range candidate {
		switch {
		case givens[i] > 9:
			return fmt.Errorf("invalid clue %d at cell %d", givens[i], i)
		case d == 0 || d > 9:
			return fmt.Errorf("invalid solution digit %d at cell %d", d, i)
		case givens[i] != 0 && givens[i] != d:
			return fmt.Errorf("changed clue at cell %d: want %d, got %d", i, givens[i], d)
		}
	}
	for i := range cube.Units {
		var seen [10]bool
		for _, cell := range cube.Units[i] {
			d := candidate[cell]
			if seen[d] {
				return fmt.Errorf("repeated digit %d in unit %d at cell %d", d, i, cell)
			}
			seen[d] = true
		}
	}
	return nil
}
