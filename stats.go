package cubesudoku

// Stats summarizes the original clues and reference techniques of one tier.
type Stats struct {
	Count                          int
	MinClues, MaxClues, TotalClues int
	Techniques                     map[string]int // Number of puzzles per EngineRating.
}

// MeanClues returns the mean number of clues per puzzle, or 0 for an empty group.
func (s Stats) MeanClues() float64 {
	if s.Count == 0 {
		return 0
	}
	return float64(s.TotalClues) / float64(s.Count)
}

// Summarize groups records by app difficulty. Only tiers present in the
// input appear in the result. Call once per split for separate comparisons.
func Summarize(puzzles []Puzzle) map[Difficulty]Stats {
	out := make(map[Difficulty]Stats)
	for i := range puzzles {
		p := &puzzles[i]
		s := out[p.AppDifficulty]
		if s.Count == 0 {
			s.MinClues = p.GivensCount
			s.Techniques = make(map[string]int)
		}
		s.Count++
		s.MinClues = min(s.MinClues, p.GivensCount)
		s.MaxClues = max(s.MaxClues, p.GivensCount)
		s.TotalClues += p.GivensCount
		s.Techniques[p.EngineRating]++
		out[p.AppDifficulty] = s
	}
	return out
}
