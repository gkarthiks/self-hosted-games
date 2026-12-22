package munchmath

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"strings"
	"time"
)

func NewRNG(seed string) *rand.Rand {
	sum := sha256.Sum256([]byte(seed))
	s1 := binary.LittleEndian.Uint64(sum[0:8])
	s2 := binary.LittleEndian.Uint64(sum[8:16])
	return rand.New(rand.NewPCG(s1, s2))
}

// GenerateLevel returns a deterministic 2D puzzle level for a given world & level number.
func GenerateLevel(worldID WorldID, levelNum int, seed string) (*Level, error) {
	world, ok := GetWorld(worldID)
	if !ok {
		return nil, ErrWorldNotFound
	}
	if levelNum < 1 || levelNum > 20 {
		return nil, ErrInvalidLevel
	}
	if seed == "" {
		seed = fmt.Sprintf("MM-%s-L%02d", world.ID, levelNum)
	}
	return buildLevel(NewRNG(seed), *world, levelNum, seed), nil
}

// GenerateDailyLevel returns today's shared puzzle across all household players.
func GenerateDailyLevel(date time.Time) (*Level, error) {
	dayKey := date.UTC().Format("2006-01-02")
	rng := NewRNG("DAILY-" + dayKey)
	world := worlds[rng.IntN(len(worlds))]
	levelNum := rng.IntN(world.LevelCount) + 1
	return buildLevel(rng, world, levelNum, "DAILY-"+dayKey), nil
}

// EvaluateTray sums the placed blocks using exact rational math and checks if the gate opens.
func EvaluateTray(level *Level, placedBlockIDs []string) TrayEval {
	byID := make(map[string]Block, len(level.Blocks))
	for _, b := range level.Blocks {
		byID[b.ID] = b
	}

	seen := make(map[string]bool, len(placedBlockIDs))
	sumNum, sumDen := 0, 1
	terms := make([]string, 0, len(placedBlockIDs))

	for _, id := range placedBlockIDs {
		if seen[id] {
			continue
		}
		b, ok := byID[id]
		if !ok {
			continue
		}
		seen[id] = true
		sumNum, sumDen = addFrac(sumNum, sumDen, b.Num, b.Den)
		if len(terms) == 0 {
			terms = append(terms, b.Label)
		} else if b.Num < 0 {
			terms = append(terms, fmt.Sprintf("- %s", strings.TrimPrefix(b.Label, "-")))
		} else {
			terms = append(terms, fmt.Sprintf("+ %s", b.Label))
		}
	}

	solved := len(terms) > 0 && sumNum*level.Tray.TargetDen == level.Tray.TargetNum*sumDen
	curLabel := formatFrac(sumNum, sumDen)
	eq := ""
	if len(terms) > 0 {
		eq = fmt.Sprintf("%s = %s", strings.Join(terms, " "), curLabel)
	}

	return TrayEval{
		Solved:       solved,
		GateOpen:     solved,
		CurrentNum:   sumNum,
		CurrentDen:   sumDen,
		CurrentLabel: curLabel,
		Equation:     eq,
	}
}

func addFrac(n1, d1, n2, d2 int) (int, int) {
	num := n1*d2 + n2*d1
	den := d1 * d2
	g := gcd(num, den)
	if den < 0 {
		num, den = -num, -den
	}
	return num / g, den / g
}

func gcd(a, b int) int {
	if a < 0 {
		a = -a
	}
	if b < 0 {
		b = -b
	}
	for b != 0 {
		a, b = b, a%b
	}
	if a == 0 {
		return 1
	}
	return a
}

func formatFrac(num, den int) string {
	if den == 1 || num == 0 {
		return fmt.Sprintf("%d", num)
	}
	return fmt.Sprintf("%d/%d", num, den)
}
