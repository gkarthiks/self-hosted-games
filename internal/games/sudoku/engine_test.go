package sudoku

import "testing"

func TestGenerateAllConfigs(t *testing.T) {
	configs := []struct {
		size GridSize
		diff Difficulty
	}{
		{Size4, DifficultyEasy},
		{Size4, DifficultyMedium},
		{Size6, DifficultyEasy},
		{Size6, DifficultyMedium},
		{Size6, DifficultyHard},
		{Size9, DifficultyEasy},
		{Size9, DifficultyMedium},
		{Size9, DifficultyHard},
		{Size9, DifficultyExpert},
	}

	for _, tc := range configs {
		p, err := Generate(tc.size, tc.diff)
		if err != nil {
			t.Fatalf("Generate(%d, %s) failed: %v", tc.size, tc.diff, err)
		}
		if sols := CountSolutions(p.Initial, tc.size, 2); sols != 1 {
			t.Fatalf("Generate(%d, %s) expected 1 unique solution, got %d", tc.size, tc.diff, sols)
		}
		if sols := CountSolutions(p.Solution, tc.size, 2); sols != 1 {
			t.Fatalf("Generate(%d, %s) invalid solution grid", tc.size, tc.diff)
		}
	}
}

func TestGetHintFixMistakeAndReveal(t *testing.T) {
	p, err := Generate(Size6, DifficultyEasy)
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	current := make([]int, len(p.Initial))
	copy(current, p.Initial)

	// Reveal an empty cell
	hint, err := GetHint(current, p.Solution, p.Size)
	if err != nil {
		t.Fatalf("GetHint reveal failed: %v", err)
	}
	if hint.Type != HintRevealCell || hint.Value != p.Solution[hint.Index] {
		t.Fatalf("unexpected reveal hint: %+v", hint)
	}

	// Introduce a deliberate mistake and verify hint catches it first
	wrongVal := (p.Solution[hint.Index] % int(p.Size)) + 1
	current[hint.Index] = wrongVal

	fixHint, err := GetHint(current, p.Solution, p.Size)
	if err != nil {
		t.Fatalf("GetHint mistake failed: %v", err)
	}
	if fixHint.Type != HintFixMistake || fixHint.Index != hint.Index || fixHint.Value != p.Solution[hint.Index] {
		t.Fatalf("expected mistake hint at %d, got %+v", hint.Index, fixHint)
	}
}

func BenchmarkGenerate9x9Expert(b *testing.B) {
	for i := 0; i < b.N; i++ {
		if _, err := Generate(Size9, DifficultyExpert); err != nil {
			b.Fatal(err)
		}
	}
}
