package bookbounce

import "testing"

func TestBooksAndHopperAllGrades(t *testing.T) {
	for _, g := range AllGrades {
		if len(ListBooks(g)) == 0 {
			t.Fatalf("grade %s has no books", g)
		}
		for _, s := range []Subject{SubjectMath, SubjectEnglish} {
			rounds, err := BuildHopperRun(g, s)
			if err != nil || len(rounds) != 10 {
				t.Fatalf("hopper %s %s failed: %v", g, s, err)
			}
		}
	}
}
