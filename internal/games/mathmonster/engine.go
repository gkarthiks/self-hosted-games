package mathmonster

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"math/rand/v2"
	"strings"
	"time"
)

const (
	DefaultPlayerHP = 100
	BaseAttackDmg   = 20
)

// NewRNG derives a deterministic PCG RNG from any string seed (date, duel code, etc.).
func NewRNG(seed string) *rand.Rand {
	sum := sha256.Sum256([]byte(seed))
	s1 := binary.LittleEndian.Uint64(sum[0:8])
	s2 := binary.LittleEndian.Uint64(sum[8:16])
	return rand.New(rand.NewPCG(s1, s2))
}

// RandomSeed generates a short, shareable 8-character uppercase battle code for 1v1 duels.
func RandomSeed() string {
	var buf [8]byte
	binary.LittleEndian.PutUint64(buf[:], rand.Uint64())
	return strings.ToUpper(hex.EncodeToString(buf[:4]))
}

// NewBossBattle builds a Quest Realm boss encounter.
func NewBossBattle(bossID, seed string) (*Battle, error) {
	boss, ok := GetBoss(bossID)
	if !ok {
		return nil, ErrBossNotFound
	}
	if seed == "" {
		seed = RandomSeed()
	}

	rng := NewRNG(seed)
	questions := make([]Question, boss.QuestionCount)
	for i := 0; i < boss.QuestionCount; i++ {
		topic := boss.Topics[rng.IntN(len(boss.Topics))]
		questions[i] = generateQuestion(rng, i, boss.Grade, topic, boss.TimeLimitSec)
	}

	return &Battle{
		Mode:         ModeBoss,
		Seed:         seed,
		Grade:        boss.Grade,
		Topic:        TopicAll,
		Boss:         boss,
		PlayerMaxHP:  DefaultPlayerHP,
		TimeLimitSec: boss.TimeLimitSec,
		Questions:    questions,
	}, nil
}

// NewArenaBattle builds a custom Battle Arena or 1v1 Seeded Duel run.
func NewArenaBattle(mode BattleMode, grade int, topic Topic, count int, seed string) (*Battle, error) {
	if grade < 1 || grade > 8 {
		return nil, ErrInvalidGrade
	}
	if count < 1 || count > 50 {
		return nil, ErrInvalidCount
	}
	if topic == "" {
		topic = TopicAll
	}
	if seed == "" {
		seed = RandomSeed()
	}

	timeLimit := 15
	if grade >= 5 {
		timeLimit = 18
	}
	if grade >= 7 {
		timeLimit = 20
	}

	rng := NewRNG(seed)
	questions := make([]Question, count)
	for i := 0; i < count; i++ {
		questions[i] = generateQuestion(rng, i, grade, topic, timeLimit)
	}

	return &Battle{
		Mode:         mode,
		Seed:         seed,
		Grade:        grade,
		Topic:        topic,
		PlayerMaxHP:  DefaultPlayerHP,
		TimeLimitSec: timeLimit,
		Questions:    questions,
	}, nil
}

// NewDailyBattle generates today's deterministic Daily Challenge for a given grade.
func NewDailyBattle(grade int, date time.Time) (*Battle, error) {
	seed := "DAILY-" + date.UTC().Format("2006-01-02") + "-G" + string(rune('0'+grade))
	return NewArenaBattle(ModeDaily, grade, TopicAll, 12, seed)
}

// StreakMultiplier returns 1x, 2x (3+), 3x (6+), or 5x (10+).
func StreakMultiplier(streak int) int {
	switch {
	case streak >= 10:
		return 5
	case streak >= 6:
		return 3
	case streak >= 3:
		return 2
	default:
		return 1
	}
}

// EvaluateAnswer computes combat damage, combo multiplier, and speed bonus for a single turn.
func EvaluateAnswer(q Question, submitted string, elapsedMs int, currentStreak int, bossAttack int) AnswerEval {
	correct := strings.TrimSpace(submitted) == q.Answer
	if !correct {
		if bossAttack <= 0 {
			bossAttack = 20
		}
		return AnswerEval{
			Correct:     false,
			DamageTaken: bossAttack,
			NewStreak:   0,
			Multiplier:  1,
		}
	}

	newStreak := currentStreak + 1
	mult := StreakMultiplier(newStreak)

	// Award up to +10 speed bonus when answered in the first half of the timer.
	speedBonus := 0
	limitMs := q.TimeLimit * 1000
	if limitMs > 0 && elapsedMs >= 0 && elapsedMs < limitMs/2 {
		speedBonus = 10
	}

	return AnswerEval{
		Correct:     true,
		DamageDealt: BaseAttackDmg*mult + speedBonus,
		NewStreak:   newStreak,
		Multiplier:  mult,
		SpeedBonus:  speedBonus,
	}
}
