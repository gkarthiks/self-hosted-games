package gradearcade

import (
	"fmt"
	"math/rand"
	"strconv"
	"time"
)

var cabinets = []CabinetInfo{
	{ID: CabMathBlast, Title: "Math Blast", Description: "Fast-paced target blaster for sharp mental math", Emoji: "🚀", Color: "#8b5cf6", Subject: "Math"},
	{ID: CabWordScramble, Title: "Word Scramble", Description: "Unscramble jumbled tiles to spell the word", Emoji: "🔤", Color: "#ec4899", Subject: "English"},
	{ID: CabMemoryMatch, Title: "Memory Match", Description: "Flip cards and match equations, words & pictures", Emoji: "🃏", Color: "#06b6d4", Subject: "Math + English"},
	{ID: CabLogicSeq, Title: "Pattern Pop", Description: "Spot the secret rule & complete the sequence", Emoji: "🧩", Color: "#f59e0b", Subject: "Logic + Math"},
}

func ListCabinets() []CabinetInfo { return cabinets }

func ValidGrade(g Grade) bool {
	for _, x := range AllGrades {
		if x == g {
			return true
		}
	}
	return false
}

var wordBank = map[Grade][]QuizItem{
	GradePreK: {{Prompt: "🐱 Meow animal", Answer: "CAT"}, {Prompt: "🐶 Bark pet", Answer: "DOG"}, {Prompt: "☀️ Bright sky ball", Answer: "SUN"}, {Prompt: "🐛 Little crawler", Answer: "BUG"}, {Prompt: "🎩 Head wear", Answer: "HAT"}, {Prompt: "🐷 Farm oinker", Answer: "PIG"}},
	GradeK:    {{Prompt: "🐸 Pond jumper", Answer: "FROG"}, {Prompt: "⭐ Night sparkle", Answer: "STAR"}, {Prompt: "🐟 Swims in water", Answer: "FISH"}, {Prompt: "🍰 Birthday treat", Answer: "CAKE"}, {Prompt: "🦆 Pond bird", Answer: "DUCK"}, {Prompt: "📚 Read pages", Answer: "BOOK"}},
	Grade1:    {{Prompt: "😊 Feeling good", Answer: "HAPPY"}, {Prompt: "🍏 Crunchy fruit", Answer: "APPLE"}, {Prompt: "☁️ Fluffy in sky", Answer: "CLOUD"}, {Prompt: "🚂 Tracks rider", Answer: "TRAIN"}, {Prompt: "💧 Falls from sky", Answer: "WATER"}, {Prompt: "😊 Smiling face", Answer: "SMILE"}},
	Grade2:    {{Prompt: "🌙 Night light", Answer: "PLANET"}, {Prompt: "🌳 Green canopy", Answer: "FOREST"}, {Prompt: "✏️ Writing tool", Answer: "PENCIL"}, {Prompt: "🏖️ Beach sand", Answer: "ISLAND"}, {Prompt: "🚀 Space ship", Answer: "ROCKET"}, {Prompt: "🌻 Pretty bloom", Answer: "FLOWER"}},
	Grade3:    {{Prompt: "🧩 Brain teaser", Answer: "PUZZLE"}, {Prompt: "🦁 King of cats", Answer: "JUNGLE"}, {Prompt: "🌈 After rain", Answer: "BRIDGE"}, {Prompt: "🎵 Musical tune", Answer: "MELODY"}, {Prompt: "🧭 Find direction", Answer: "COMPASS"}, {Prompt: "⚡ Sky flash", Answer: "THUNDER"}},
	Grade4:    {{Prompt: "🌋 Lava mountain", Answer: "VOLCANO"}, {Prompt: "🔭 Star viewer", Answer: "GALAXY"}, {Prompt: "🧪 Science room", Answer: "ELEMENT"}, {Prompt: "🗺️ Big journey", Answer: "EXPLORE"}, {Prompt: "📚 Many books", Answer: "LIBRARY"}, {Prompt: "⚖️ Fair measure", Answer: "BALANCE"}},
	Grade5:    {{Prompt: "🌌 Outer cosmos", Answer: "UNIVERSE"}, {Prompt: "🧠 Quick thinking", Answer: "STRATEGY"}, {Prompt: "📐 Math angle", Answer: "TRIANGLE"}, {Prompt: "✍️ Author's craft", Answer: "METAPHOR"}, {Prompt: "🧬 Living system", Answer: "ORGANISM"}, {Prompt: "🏆 Big victory", Answer: "CHAMPION"}},
}

var memoryBank = map[Grade][]MemoryPair{
	GradePreK: {{Left: "🍎", Right: "A"}, {Left: "🐶", Right: "D"}, {Left: "●●●", Right: "3"}, {Left: "★★", Right: "2"}, {Left: "🐱", Right: "C"}, {Left: "●●●●", Right: "4"}},
	GradeK:    {{Left: "2 + 1", Right: "3"}, {Left: "4 + 1", Right: "5"}, {Left: "CAT", Right: "🐱"}, {Left: "SUN", Right: "☀️"}, {Left: "5 − 2", Right: "3"}, {Left: "DOG", Right: "🐶"}},
	Grade1:    {{Left: "7 + 5", Right: "12"}, {Left: "10 − 4", Right: "6"}, {Left: "hot", Right: "cold"}, {Left: "big", Right: "small"}, {Left: "8 + 8", Right: "16"}, {Left: "up", Right: "down"}},
	Grade2:    {{Left: "3 × 4", Right: "12"}, {Left: "25 + 15", Right: "40"}, {Left: "happy", Right: "glad"}, {Left: "fast", Right: "quick"}, {Left: "50 − 20", Right: "30"}, {Left: "child", Right: "kids"}},
	Grade3:    {{Left: "6 × 7", Right: "42"}, {Left: "36 ÷ 6", Right: "6"}, {Left: "huge", Right: "enormous"}, {Left: "begin", Right: "start"}, {Left: "8 × 4", Right: "32"}, {Left: "1/2", Right: "0.5"}},
	Grade4:    {{Left: "12 × 5", Right: "60"}, {Left: "3/4", Right: "0.75"}, {Left: "pre-", Right: "before"}, {Left: "re-", Right: "again"}, {Left: "81 ÷ 9", Right: "9"}, {Left: "aqua", Right: "water"}},
	Grade5:    {{Left: "15 × 4", Right: "60"}, {Left: "2/5", Right: "40%"}, {Left: "bio", Right: "life"}, {Left: "geo", Right: "earth"}, {Left: "3² + 4", Right: "13"}, {Left: "tele", Right: "far"}},
}

var logicBank = map[Grade][]QuizItem{
	GradePreK: {
		{Prompt: "🔴, 🔵, 🔴, 🔵, ?", Answer: "🔴", Choices: []string{"🔴", "🔵", "🟢", "🟡"}},
		{Prompt: "1, 2, 3, ?", Answer: "4", Choices: []string{"4", "2", "6", "1"}},
		{Prompt: "⭐, ⭐, 🌙, ⭐, ⭐, ?", Answer: "🌙", Choices: []string{"🌙", "⭐", "☀️", "☁️"}},
		{Prompt: "🐱, 🐶, 🐱, 🐶, ?", Answer: "🐱", Choices: []string{"🐱", "🐶", "🐸", "🦆"}},
		{Prompt: "A, B, C, ?", Answer: "D", Choices: []string{"D", "F", "A", "E"}},
	},
	GradeK: {
		{Prompt: "2, 4, 6, ?", Answer: "8", Choices: []string{"8", "7", "9", "10"}},
		{Prompt: "5, 4, 3, ?", Answer: "2", Choices: []string{"2", "1", "4", "6"}},
		{Prompt: "10, 20, 30, ?", Answer: "40", Choices: []string{"40", "35", "50", "25"}},
		{Prompt: "▲, ■, ▲, ■, ?", Answer: "▲", Choices: []string{"▲", "■", "●", "★"}},
		{Prompt: "A, A, B, B, C, ?", Answer: "C", Choices: []string{"C", "D", "A", "B"}},
	},
	Grade1: {
		{Prompt: "5, 10, 15, ?", Answer: "20", Choices: []string{"20", "18", "25", "16"}},
		{Prompt: "3, 6, 9, ?", Answer: "12", Choices: []string{"12", "10", "11", "15"}},
		{Prompt: "12, 10, 8, ?", Answer: "6", Choices: []string{"6", "7", "4", "5"}},
		{Prompt: "1, 3, 5, 7, ?", Answer: "9", Choices: []string{"9", "8", "10", "11"}},
		{Prompt: "20, 15, 10, ?", Answer: "5", Choices: []string{"5", "0", "8", "12"}},
	},
	Grade2: {
		{Prompt: "4, 8, 12, 16, ?", Answer: "20", Choices: []string{"20", "18", "24", "22"}},
		{Prompt: "100, 90, 80, ?", Answer: "70", Choices: []string{"70", "60", "75", "85"}},
		{Prompt: "2, 5, 8, 11, ?", Answer: "14", Choices: []string{"14", "13", "15", "12"}},
		{Prompt: "A, C, E, G, ?", Answer: "I", Choices: []string{"I", "H", "J", "F"}},
		{Prompt: "1, 2, 4, 8, ?", Answer: "16", Choices: []string{"16", "10", "12", "14"}},
	},
	Grade3: {
		{Prompt: "7, 14, 21, 28, ?", Answer: "35", Choices: []string{"35", "32", "36", "42"}},
		{Prompt: "1, 4, 9, 16, ?", Answer: "25", Choices: []string{"25", "20", "24", "36"}},
		{Prompt: "64, 32, 16, ?", Answer: "8", Choices: []string{"8", "4", "12", "10"}},
		{Prompt: "3, 6, 12, 24, ?", Answer: "48", Choices: []string{"48", "36", "30", "42"}},
		{Prompt: "10, 13, 17, 22, ?", Answer: "28", Choices: []string{"28", "26", "27", "29"}},
	},
	Grade4: {
		{Prompt: "1, 1, 2, 3, 5, ?", Answer: "8", Choices: []string{"8", "7", "6", "9"}},
		{Prompt: "2, 6, 18, 54, ?", Answer: "162", Choices: []string{"162", "108", "72", "124"}},
		{Prompt: "9, 16, 25, 36, ?", Answer: "49", Choices: []string{"49", "45", "48", "64"}},
		{Prompt: "0.2, 0.5, 0.8, ?", Answer: "1.1", Choices: []string{"1.1", "1.0", "1.2", "0.9"}},
		{Prompt: "100, 95, 85, 70, ?", Answer: "50", Choices: []string{"50", "55", "45", "60"}},
	},
	Grade5: {
		{Prompt: "1, 8, 27, 64, ?", Answer: "125", Choices: []string{"125", "100", "96", "144"}},
		{Prompt: "2, 3, 5, 7, 11, ?", Answer: "13", Choices: []string{"13", "12", "14", "15"}},
		{Prompt: "1/2, 1/4, 1/8, ?", Answer: "1/16", Choices: []string{"1/16", "1/12", "1/10", "1/6"}},
		{Prompt: "3, 5, 9, 17, ?", Answer: "33", Choices: []string{"33", "25", "31", "34"}},
		{Prompt: "5, 11, 23, 47, ?", Answer: "95", Choices: []string{"95", "71", "89", "94"}},
	},
}

func BuildGame(grade Grade, cab Cabinet) (GamePayload, error) {
	if !ValidGrade(grade) {
		return GamePayload{}, fmt.Errorf("invalid grade")
	}
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	switch cab {
	case CabMathBlast:
		items := make([]QuizItem, 0, 10)
		for i := 0; i < 10; i++ {
			items = append(items, genBlastItem(rng, grade, i))
		}
		return GamePayload{Grade: grade, Cabinet: cab, Items: items}, nil
	case CabWordScramble:
		src := wordBank[grade]
		items := make([]QuizItem, len(src))
		copy(items, src)
		rng.Shuffle(len(items), func(i, j int) { items[i], items[j] = items[j], items[i] })
		return GamePayload{Grade: grade, Cabinet: cab, Items: items}, nil
	case CabMemoryMatch:
		pairs := make([]MemoryPair, len(memoryBank[grade]))
		copy(pairs, memoryBank[grade])
		return GamePayload{Grade: grade, Cabinet: cab, Pairs: pairs}, nil
	case CabLogicSeq:
		src := logicBank[grade]
		items := make([]QuizItem, len(src))
		copy(items, src)
		for i := range items {
			c := make([]string, len(items[i].Choices))
			copy(c, items[i].Choices)
			rng.Shuffle(len(c), func(a, b int) { c[a], c[b] = c[b], c[a] })
			items[i].Choices = c
		}
		return GamePayload{Grade: grade, Cabinet: cab, Items: items}, nil
	default:
		return GamePayload{}, fmt.Errorf("unknown cabinet")
	}
}

func genBlastItem(rng *rand.Rand, grade Grade, i int) QuizItem {
	var prompt string
	var ans int
	switch grade {
	case GradePreK:
		ans = rng.Intn(5) + 1
		syms := []string{"★", "●", "◆", "♥"}
		s := syms[rng.Intn(len(syms))]
		prompt = ""
		for k := 0; k < ans; k++ {
			prompt += s + " "
		}
	case GradeK:
		a, b := rng.Intn(5)+1, rng.Intn(5)
		ans = a + b
		prompt = fmt.Sprintf("%d + %d", a, b)
	case Grade1:
		a, b := rng.Intn(9)+2, rng.Intn(9)+2
		if i%2 == 0 {
			ans = a + b
			prompt = fmt.Sprintf("%d + %d", a, b)
		} else {
			ans = a + b - b
			prompt = fmt.Sprintf("%d − %d", a+b, b)
		}
	case Grade2:
		a, b := rng.Intn(30)+12, rng.Intn(25)+6
		ans = a + b
		prompt = fmt.Sprintf("%d + %d", a, b)
	case Grade3:
		a, b := rng.Intn(9)+2, rng.Intn(9)+2
		ans = a * b
		prompt = fmt.Sprintf("%d × %d", a, b)
	case Grade4:
		if i%2 == 0 {
			a, b := rng.Intn(12)+4, rng.Intn(9)+3
			ans = a * b
			prompt = fmt.Sprintf("%d × %d", a, b)
		} else {
			b := rng.Intn(8) + 2
			ans = rng.Intn(11) + 2
			prompt = fmt.Sprintf("%d ÷ %d", b*ans, b)
		}
	default:
		a, b, c := rng.Intn(7)+2, rng.Intn(6)+2, rng.Intn(9)+1
		ans = a*b + c
		prompt = fmt.Sprintf("%d × %d + %d", a, b, c)
	}
	seen := map[int]bool{ans: true}
	choices := []string{strconv.Itoa(ans)}
	for len(choices) < 4 {
		cand := ans + rng.Intn(7) - 3
		if cand < 0 {
			cand = ans + rng.Intn(5) + 1
		}
		if !seen[cand] {
			seen[cand] = true
			choices = append(choices, strconv.Itoa(cand))
		}
	}
	rng.Shuffle(len(choices), func(a, b int) { choices[a], choices[b] = choices[b], choices[a] })
	return QuizItem{Prompt: prompt, Answer: strconv.Itoa(ans), Choices: choices}
}
