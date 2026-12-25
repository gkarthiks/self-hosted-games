package gradearcade

import "testing"

func TestBuildGameAllGradesAndCabinets(t *testing.T) {
	for _, g := range AllGrades {
		for _, c := range []Cabinet{CabMathBlast, CabWordScramble, CabMemoryMatch, CabLogicSeq} {
			p, err := BuildGame(g, c)
			if err != nil {
				t.Fatalf("grade %s cabinet %s failed: %v", g, c, err)
			}
			if c == CabMemoryMatch && len(p.Pairs) == 0 {
				t.Fatalf("grade %s memory match empty", g)
			}
			if c != CabMemoryMatch && len(p.Items) == 0 {
				t.Fatalf("grade %s cabinet %s empty", g, c)
			}
		}
	}
}
