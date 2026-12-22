package munchmath

import (
	"reflect"
	"testing"
	"time"
)

func TestAllWorldsAndLevelsSolvable(t *testing.T) {
	for _, w := range ListWorlds() {
		for lvlNum := 1; lvlNum <= w.LevelCount; lvlNum++ {
			lvl, err := GenerateLevel(w.ID, lvlNum, "")
			if err != nil {
				t.Fatalf("world %s lvl %d: %v", w.ID, lvlNum, err)
			}

			var solIDs []string
			for _, b := range lvl.Blocks {
				if b.InSolution {
					solIDs = append(solIDs, b.ID)
				}
			}
			if len(solIDs) == 0 {
				t.Fatalf("world %s lvl %d: no solution blocks generated", w.ID, lvlNum)
			}

			eval := EvaluateTray(lvl, solIDs)
			if !eval.Solved || !eval.GateOpen {
				t.Fatalf("world %s lvl %d: solution %v gave %s, want %s",
					w.ID, lvlNum, solIDs, eval.CurrentLabel, lvl.Tray.TargetLabel)
			}
		}
	}
}

func TestSeedDeterminism(t *testing.T) {
	a, err := GenerateLevel(WorldFractions, 5, "FIXED-SEED")
	if err != nil {
		t.Fatal(err)
	}
	b, err := GenerateLevel(WorldFractions, 5, "FIXED-SEED")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(a, b) {
		t.Fatalf("expected identical levels for identical seed")
	}
}

func TestDailyDeterminism(t *testing.T) {
	day := time.Date(2026, 12, 21, 16, 0, 0, 0, time.UTC)
	d1, err := GenerateDailyLevel(day)
	if err != nil {
		t.Fatal(err)
	}
	d2, err := GenerateDailyLevel(day)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(d1, d2) {
		t.Fatalf("daily level was not deterministic")
	}
}

func TestEmptyTrayDoesNotUnlockGate(t *testing.T) {
	lvl, err := GenerateLevel(WorldAddition, 1, "")
	if err != nil {
		t.Fatal(err)
	}
	eval := EvaluateTray(lvl, nil)
	if eval.Solved || eval.GateOpen {
		t.Fatalf("empty tray should not unlock gate")
	}
}
