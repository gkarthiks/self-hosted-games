package hatchisland

import "testing"

func TestAllIslandsAndLessons(t *testing.T) {
	if len(ListIslands()) != len(AllGrades) {
		t.Fatalf("expected %d islands, got %d", len(AllGrades), len(ListIslands()))
	}
	for _, isl := range ListIslands() {
		if len(isl.Lessons) < 3 {
			t.Fatalf("island %s has fewer than 3 lessons", isl.Grade)
		}
		for _, l := range isl.Lessons {
			if len(l.Challenges) == 0 {
				t.Fatalf("lesson %s empty", l.ID)
			}
		}
	}
}
