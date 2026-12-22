package munchmath

import (
	"fmt"
	"math"
	"math/rand/v2"
	"strconv"
)

const (
	StageW = 1000
	StageH = 600
)

var blockPalette = []string{
	"#f97316", // orange
	"#eab308", // amber
	"#22c55e", // green
	"#06b6d4", // cyan
	"#6366f1", // indigo
	"#ec4899", // pink
}

func buildLevel(rng *rand.Rand, world World, levelNum int, seed string) *Level {
	var targetNum, targetDen int
	var rawBlocks []Block
	var hint string

	switch world.ID {
	case WorldAddition:
		targetNum, targetDen, rawBlocks, hint = genAdditionLevel(rng, levelNum)
	case WorldSubtraction:
		targetNum, targetDen, rawBlocks, hint = genSubtractionLevel(rng, levelNum)
	case WorldMultiplication:
		targetNum, targetDen, rawBlocks, hint = genMultiplicationLevel(rng, levelNum)
	case WorldFractions:
		targetNum, targetDen, rawBlocks, hint = genFractionLevel(rng, levelNum)
	default:
		targetNum, targetDen, rawBlocks, hint = genAdditionLevel(rng, levelNum)
	}

	// Shuffle block order so solution blocks aren't grouped together.
	rng.Shuffle(len(rawBlocks), func(i, j int) {
		rawBlocks[i], rawBlocks[j] = rawBlocks[j], rawBlocks[i]
	})

	// Place blocks cleanly across two upper ledges.
	shelf1Y := 170
	shelf2Y := 290
	for i := range rawBlocks {
		rawBlocks[i].ID = fmt.Sprintf("b%d", i+1)
		if rawBlocks[i].Color == "" {
			rawBlocks[i].Color = blockPalette[i%len(blockPalette)]
		}
		if i < 3 {
			rawBlocks[i].Spawn = Point{X: 110 + i*175, Y: shelf1Y}
		} else {
			rawBlocks[i].Spawn = Point{X: 140 + (i-3)*175, Y: shelf2Y}
		}
	}

	targetFloat := float64(targetNum) / float64(targetDen)
	trayWidthPx := clampInt(int(math.Round(targetFloat*26))+110, 170, 320)

	platforms := []Rect{
		{X: 60, Y: 215, W: 520, H: 18},  // upper block shelf
		{X: 90, Y: 335, W: 480, H: 18},  // lower block shelf
		{X: 0, Y: 520, W: StageW, H: 80}, // main floor
	}

	trayRect := Rect{X: 330, Y: 468, W: trayWidthPx, H: 52}
	gateRect := Rect{X: 745, Y: 330, W: 24, H: 190}

	return &Level{
		WorldID:     world.ID,
		LevelNum:    levelNum,
		Seed:        seed,
		StageWidth:  StageW,
		StageHeight: StageH,
		Hint:        hint,
		XPReward:    world.XPPerLevel,
		Platforms:   platforms,
		Tray: Tray{
			Rect:        trayRect,
			TargetNum:   targetNum,
			TargetDen:   targetDen,
			TargetLabel: formatFrac(targetNum, targetDen),
			WidthUnits:  targetFloat,
			MaxSlots:    4,
		},
		Gate: Gate{
			Rect:   gateRect,
			Hinge:  Point{X: gateRect.X + gateRect.W/2, Y: gateRect.Y},
			WireTo: Point{X: trayRect.X + trayRect.W, Y: trayRect.Y + trayRect.H/2},
		},
		MonsterSpawn: Point{X: 130, Y: 472},
		Portal: Portal{
			Center: Point{X: 895, Y: 445},
			Radius: 46,
		},
		Blocks: rawBlocks,
	}
}

func genAdditionLevel(rng *rand.Rand, levelNum int) (int, int, []Block, string) {
	// Target scales gently from 4..6 in early levels up to 10..18 in later levels.
	minTarget := 3 + levelNum
	maxTarget := minTarget + 4
	target := minTarget + rng.IntN(maxTarget-minTarget+1)

	parts := 2
	if levelNum >= 5 {
		parts = 3
	}

	solVals := splitPositive(rng, target, parts)
	blocks := make([]Block, 0, parts+3)
	for _, v := range solVals {
		blocks = append(blocks, intBlock(v, true))
	}

	// Add 3 distractors near the solution values.
	for i := 0; i < 3; i++ {
		d := rng.IntN(max(3, target-1)) + 1
		blocks = append(blocks, intBlock(d, false))
	}
	return target, 1, blocks, fmt.Sprintf("Drop blocks onto the tray that add up to %d.", target)
}

func genSubtractionLevel(rng *rand.Rand, levelNum int) (int, int, []Block, string) {
	target := 3 + levelNum/2 + rng.IntN(5)
	sub := 2 + rng.IntN(4+levelNum/2)
	big := target + sub // big + (-sub) == target

	blocks := []Block{
		intBlock(big, true),
		negBlock(-sub, true),
		intBlock(big+1, false),
		negBlock(-(sub + 1), false),
		intBlock(max(1, target-1), false),
	}
	return target, 1, blocks, fmt.Sprintf("Balance positive and negative blocks to equal %d.", target)
}

func genMultiplicationLevel(rng *rand.Rand, levelNum int) (int, int, []Block, string) {
	a := 2 + rng.IntN(3+levelNum/3) // 2..6
	b := 2 + rng.IntN(4+levelNum/3) // 2..7
	prod := a * b
	extra := 0
	if levelNum >= 5 {
		extra = 1 + rng.IntN(4)
	}
	target := prod + extra

	blocks := []Block{
		{
			Num:        prod,
			Den:        1,
			Label:      fmt.Sprintf("%d×%d", a, b),
			WidthUnits: float64(min(8, a+b)),
			InSolution: true,
		},
	}
	if extra > 0 {
		blocks = append(blocks, intBlock(extra, true))
	}

	// Distractor factor blocks & unit blocks.
	blocks = append(blocks,
		Block{Num: a * (b + 1), Den: 1, Label: fmt.Sprintf("%d×%d", a, b+1), WidthUnits: float64(min(8, a+b+1))},
		Block{Num: (a + 1) * b, Den: 1, Label: fmt.Sprintf("%d×%d", a+1, b), WidthUnits: float64(min(8, a+b+1))},
		intBlock(max(1, extra+2), false),
	)
	return target, 1, blocks, fmt.Sprintf("Combine factor blocks to reach %d.", target)
}

func genFractionLevel(rng *rand.Rand, levelNum int) (int, int, []Block, string) {
	denoms := []int{2, 4}
	if levelNum >= 4 {
		denoms = []int{3, 4, 6}
	}
	if levelNum >= 7 {
		denoms = []int{4, 6, 8}
	}
	d := denoms[rng.IntN(len(denoms))]
	// Target is either 1 whole (d/d) or 3/2..2 wholes in higher levels.
	targetNum := d
	if levelNum >= 6 && rng.IntN(2) == 0 {
		targetNum = d + d/2
	}
	n1 := rng.IntN(targetNum-1) + 1
	n2 := targetNum - n1

	blocks := []Block{
		fracBlock(n1, d, true),
		fracBlock(n2, d, true),
		fracBlock(1, d, false),
		fracBlock(max(1, n1-1), d, false),
		fracBlock(min(d-1, n2+1), d, false),
	}
	g := gcd(targetNum, d)
	return targetNum / g, d / g, blocks, fmt.Sprintf("Piece the fraction blocks together to make %s.", formatFrac(targetNum/g, d/g))
}

func splitPositive(rng *rand.Rand, total, parts int) []int {
	if parts <= 1 || total <= parts {
		res := make([]int, parts)
		for i := range res {
			res[i] = 1
		}
		res[0] += max(0, total-parts)
		return res
	}
	out := make([]int, parts)
	rem := total
	for i := 0; i < parts-1; i++ {
		maxPick := rem - (parts - 1 - i)
		val := rng.IntN(maxPick) + 1
		out[i] = val
		rem -= val
	}
	out[parts-1] = rem
	return out
}

func intBlock(v int, inSol bool) Block {
	return Block{
		Num:        v,
		Den:        1,
		Label:      strconv.Itoa(v),
		WidthUnits: float64(clampInt(v, 1, 8)),
		InSolution: inSol,
	}
}

func negBlock(v int, inSol bool) Block {
	return Block{
		Num:        v,
		Den:        1,
		Label:      strconv.Itoa(v),
		Color:      "#f43f5e", // rose tint for negative counter-weights
		WidthUnits: float64(clampInt(-v, 1, 6)),
		InSolution: inSol,
	}
}

func fracBlock(num, den int, inSol bool) Block {
	g := gcd(num, den)
	rn, rd := num/g, den/g
	return Block{
		Num:        rn,
		Den:        rd,
		Label:      formatFrac(rn, rd),
		WidthUnits: math.Max(1.2, (float64(rn)/float64(rd))*4.0),
		InSolution: inSol,
	}
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
