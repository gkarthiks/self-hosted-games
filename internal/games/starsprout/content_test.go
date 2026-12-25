package starsprout

import "testing"

func TestAllGradesHaveAllKinds(t *testing.T) {
	for _, g := range AllGrades {
		list := ListSummaries(g)
		seen := map[Kind]bool{}
		for _, a := range list {
			seen[a.Kind] = true
		}
		for _, k := range []Kind{KindPhonics, KindStory, KindMath} {
			if !seen[k] {
				t.Fatalf("grade %s missing kind %s", g, k)
			}
		}
	}
}
