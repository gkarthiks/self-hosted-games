package mathmonster

import (
	"reflect"
	"slices"
	"testing"
	"time"
)

func TestSeededDeterminism(t *testing.T) {
	b1, err := NewArenaBattle(ModeDuel, 6, TopicAll, 15, "DUEL-ABC123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	b2, err := NewArenaBattle(ModeDuel, 6, TopicAll, 15, "DUEL-ABC123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !reflect.DeepEqual(b1.Questions, b2.Questions) {
		t.Fatalf("expected identical questions for the same duel seed")
	}
}

func TestAllBossBattlesValid(t *testing.T) {
	for _, boss := range ListBosses() {
		b, err := NewBossBattle(boss.ID, "TEST-SEED")
		if err != nil {
			t.Fatalf("boss %s failed: %v", boss.ID, err)
		}
		if len(b.Questions) != boss.QuestionCount {
			t.Fatalf("boss %s: got %d questions, want %d", boss.ID, len(b.Questions), boss.QuestionCount)
		}
		for _, q := range b.Questions {
			if len(q.Choices) != 4 {
				t.Fatalf("boss %s q%d: expected 4 choices, got %d", boss.ID, q.Index, len(q.Choices))
			}
			if !slices.Contains(q.Choices, q.Answer) {
				t.Fatalf("boss %s q%d: answer %q missing from choices %v", boss.ID, q.Index, q.Answer, q.Choices)
			}
		}
	}
}

func TestDailyBattleDeterminism(t *testing.T) {
	day := time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC)
	d1, err := NewDailyBattle(4, day)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	d2, err := NewDailyBattle(4, day)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if d1.Seed != d2.Seed || !reflect.DeepEqual(d1.Questions, d2.Questions) {
		t.Fatalf("daily battle was not deterministic")
	}
}

func TestEvaluateAnswerCombos(t *testing.T) {
	q := Question{Answer: "42", TimeLimit: 14}

	// Fast answer hitting 3-streak -> 2x multiplier + 10 speed bonus = 50 dmg
	res := EvaluateAnswer(q, "42", 3000, 2, 20)
	if !res.Correct || res.Multiplier != 2 || res.DamageDealt != 50 {
		t.Fatalf("unexpected combo eval: %+v", res)
	}

	// Wrong answer resets streak and deals boss damage
	miss := EvaluateAnswer(q, "41", 5000, 5, 25)
	if miss.Correct || miss.NewStreak != 0 || miss.DamageTaken != 25 {
		t.Fatalf("unexpected miss eval: %+v", miss)
	}
}
