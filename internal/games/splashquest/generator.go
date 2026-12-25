package splashquest

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"hash/fnv"
	mathrand "math/rand"
	"strconv"
	"strings"
)

var critters = []Critter{
	{ID: "otter", Name: "Pip Otter", Emoji: "🦦", Color: "#06b6d4", Cost: 0},
	{ID: "frog", Name: "Hop Frog", Emoji: "🐸", Color: "#10b981", Cost: 40},
	{ID: "duck", Name: "Sunny Duck", Emoji: "🦆", Color: "#f59e0b", Cost: 80},
	{ID: "dolphin", Name: "Dash Dolphin", Emoji: "🐬", Color: "#3b82f6", Cost: 140},
	{ID: "octopus", Name: "Inky Octo", Emoji: "🐙", Color: "#a855f7", Cost: 220},
	{ID: "narwhal", Name: "Star Narwhal", Emoji: "🦄", Color: "#ec4899", Cost: 320},
}

var worlds = []World{
	{Grade: GradePreK, Label: "Pre-K", AgeBand: "Ages 3–4", MathSkill: "Counting & Shapes", EnglishSkill: "Letters & First Sounds", Color: "#06b6d4"},
	{Grade: GradeK, Label: "Kindergarten", AgeBand: "Ages 5–6", MathSkill: "Add/Sub within 10", EnglishSkill: "CVC Words & Rhymes", Color: "#14b8a6"},
	{Grade: Grade1, Label: "Grade 1", AgeBand: "Ages 6–7", MathSkill: "Add/Sub within 20", EnglishSkill: "Sight Words & Blends", Color: "#10b981"},
	{Grade: Grade2, Label: "Grade 2", AgeBand: "Ages 7–8", MathSkill: "2-Digit Math & Skip Count", EnglishSkill: "Plurals & Opposites", Color: "#84cc16"},
	{Grade: Grade3, Label: "Grade 3", AgeBand: "Ages 8–9", MathSkill: "Multiply, Divide & Fractions", EnglishSkill: "Synonyms & Parts of Speech", Color: "#f59e0b"},
	{Grade: Grade4, Label: "Grade 4", AgeBand: "Ages 9–10", MathSkill: "Factors, Multi-Digit & Decimals", EnglishSkill: "Prefixes, Suffixes & Idioms", Color: "#f97316"},
	{Grade: Grade5, Label: "Grade 5", AgeBand: "Ages 10–11", MathSkill: "Fractions, Order of Ops & Ratios", EnglishSkill: "Roots, Context Clues & Grammar", Color: "#ec4899"},
}

func ListCritters() []Critter { return critters }
func ListWorlds() []World     { return worlds }

func GetCritter(id string) (Critter, bool) {
	for _, c := range critters {
		if c.ID == id {
			return c, true
		}
	}
	return Critter{}, false
}

func ValidGrade(g Grade) bool {
	for _, x := range AllGrades {
		if x == g {
			return true
		}
	}
	return false
}

func newSeed() string {
	b := make([]byte, 4)
	_, _ = rand.Read(b)
	return strings.ToUpper(hex.EncodeToString(b))
}

func rngFromSeed(seed string) *mathrand.Rand {
	h := fnv.New64a()
	_, _ = h.Write([]byte(seed))
	return mathrand.New(mathrand.NewSource(int64(h.Sum64())))
}

func GenerateSession(grade Grade, subject Subject, mode Mode, count int) (Session, error) {
	if !ValidGrade(grade) {
		return Session{}, fmt.Errorf("invalid grade: %s", grade)
	}
	if subject != SubjectMath && subject != SubjectEnglish {
		return Session{}, fmt.Errorf("invalid subject: %s", subject)
	}
	if mode != ModeBubble && mode != ModeFeed && mode != ModeRace {
		mode = ModeBubble
	}
	if count < 5 || count > 15 {
		count = 8
	}
	seed := newSeed()
	rng := rngFromSeed(fmt.Sprintf("%s-%s-%s-%s", grade, subject, mode, seed))
	qs := make([]Question, 0, count)
	for i := 0; i < count; i++ {
		var q Question
		if subject == SubjectMath {
			q = genMath(rng, grade, i)
		} else {
			q = genEnglish(rng, grade, i)
		}
		q.Index = i
		q.Grade = grade
		q.Subject = subject
		shuffleChoices(rng, q.Choices)
		qs = append(qs, q)
	}
	return Session{Grade: grade, Subject: subject, Mode: mode, Seed: seed, Questions: qs}, nil
}

func shuffleChoices(rng *mathrand.Rand, s []string) {
	rng.Shuffle(len(s), func(i, j int) { s[i], s[j] = s[j], s[i] })
}

func uniqueChoicesInt(rng *mathrand.Rand, ans int, minVal int) []string {
	seen := map[int]bool{ans: true}
	out := []string{strconv.Itoa(ans)}
	for len(out) < 4 {
		delta := rng.Intn(7) - 3
		if delta == 0 {
			delta = 1
		}
		cand := ans + delta
		if cand < minVal {
			cand = ans + rng.Intn(5) + 1
		}
		if !seen[cand] {
			seen[cand] = true
			out = append(out, strconv.Itoa(cand))
		}
	}
	return out
}

func genMath(rng *mathrand.Rand, grade Grade, idx int) Question {
	switch grade {
	case GradePreK:
		emojis := []string{"🐟", "🐚", "🫧", "⭐", "🍎", "🦆"}
		sym := emojis[rng.Intn(len(emojis))]
		n := rng.Intn(6) + 1
		return Question{
			Prompt:  fmt.Sprintf("Count the %s!", sym),
			Speak:   "How many do you see?",
			Visual:  strings.Repeat(sym+" ", n),
			Answer:  strconv.Itoa(n),
			Choices: uniqueChoicesInt(rng, n, 1),
			Hint:    "Tap each one as you count.",
		}
	case GradeK:
		if idx%2 == 0 {
			a, b := rng.Intn(6), rng.Intn(5)+1
			ans := a + b
			return Question{Prompt: fmt.Sprintf("%d + %d = ?", a, b), Answer: strconv.Itoa(ans), Choices: uniqueChoicesInt(rng, ans, 0), Hint: "Count up from the bigger number."}
		}
		a := rng.Intn(6) + 4
		b := rng.Intn(a) + 1
		ans := a - b
		return Question{Prompt: fmt.Sprintf("%d − %d = ?", a, b), Answer: strconv.Itoa(ans), Choices: uniqueChoicesInt(rng, ans, 0), Hint: "Take away using your fingers."}
	case Grade1:
		if idx%2 == 0 {
			a, b := rng.Intn(10)+3, rng.Intn(9)+2
			ans := a + b
			return Question{Prompt: fmt.Sprintf("%d + %d = ?", a, b), Answer: strconv.Itoa(ans), Choices: uniqueChoicesInt(rng, ans, 0)}
		}
		a := rng.Intn(10) + 10
		b := rng.Intn(9) + 1
		ans := a - b
		return Question{Prompt: fmt.Sprintf("%d − %d = ?", a, b), Answer: strconv.Itoa(ans), Choices: uniqueChoicesInt(rng, ans, 0)}
	case Grade2:
		if idx%3 == 0 {
			step := []int{2, 5, 10}[rng.Intn(3)]
			start := (rng.Intn(5) + 1) * step
			ans := start + step*3
			return Question{
				Prompt:  fmt.Sprintf("%d, %d, %d, ?", start, start+step, start+step*2),
				Answer:  strconv.Itoa(ans),
				Choices: uniqueChoicesInt(rng, ans, 0),
				Hint:    fmt.Sprintf("Skip count by %d!", step),
			}
		}
		a, b := rng.Intn(40)+15, rng.Intn(30)+10
		if idx%2 == 0 {
			ans := a + b
			return Question{Prompt: fmt.Sprintf("%d + %d = ?", a, b), Answer: strconv.Itoa(ans), Choices: uniqueChoicesInt(rng, ans, 0)}
		}
		ans := a - b + 30
		return Question{Prompt: fmt.Sprintf("%d − %d = ?", a+30, b), Answer: strconv.Itoa(ans), Choices: uniqueChoicesInt(rng, ans, 0)}
	case Grade3:
		if idx%3 == 2 {
			b := rng.Intn(8) + 2
			q := rng.Intn(9) + 2
			return Question{Prompt: fmt.Sprintf("%d ÷ %d = ?", b*q, b), Answer: strconv.Itoa(q), Choices: uniqueChoicesInt(rng, q, 1)}
		}
		a, b := rng.Intn(9)+2, rng.Intn(9)+2
		return Question{Prompt: fmt.Sprintf("%d × %d = ?", a, b), Answer: strconv.Itoa(a*b), Choices: uniqueChoicesInt(rng, a*b, 1)}
	case Grade4:
		switch idx % 3 {
		case 0:
			a, b := rng.Intn(20)+12, rng.Intn(7)+3
			return Question{Prompt: fmt.Sprintf("%d × %d = ?", a, b), Answer: strconv.Itoa(a * b), Choices: uniqueChoicesInt(rng, a*b, 10)}
		case 1:
			n := rng.Intn(9) + 1
			d := rng.Intn(9) + 1
			ans := fmt.Sprintf("%.1f", float64(n+d)/10.0)
			choices := []string{ans, fmt.Sprintf("%.1f", float64(n+d+1)/10.0), fmt.Sprintf("%.1f", float64(n+d+2)/10.0), fmt.Sprintf("%.1f", float64(maxInt(1, n+d-1))/10.0)}
			return Question{Prompt: fmt.Sprintf("0.%d + 0.%d = ?", n, d), Answer: ans, Choices: choices}
		default:
			a := (rng.Intn(5) + 2) * 2
			b := rng.Intn(5) + 3
			ans := a * b
			return Question{Prompt: fmt.Sprintf("Area of %d × %d rectangle?", a, b), Answer: strconv.Itoa(ans), Choices: uniqueChoicesInt(rng, ans, 1)}
		}
	default: // Grade5
		switch idx % 3 {
		case 0:
			a, b, c := rng.Intn(6)+2, rng.Intn(5)+2, rng.Intn(8)+1
			ans := a + b*c
			return Question{Prompt: fmt.Sprintf("%d + %d × %d = ?", a, b, c), Answer: strconv.Itoa(ans), Choices: uniqueChoicesInt(rng, ans, 1), Hint: "Multiply before adding!"}
		case 1:
			d := []int{4, 5, 8, 10}[rng.Intn(4)]
			a := rng.Intn(d-1) + 1
			b := rng.Intn(d-a) + 1
			if b == 0 {
				b = 1
			}
			ans := fmt.Sprintf("%d/%d", a+b, d)
			choices := []string{ans, fmt.Sprintf("%d/%d", a+b+1, d), fmt.Sprintf("%d/%d", maxInt(1, a+b-1), d), fmt.Sprintf("%d/%d", a+b, d+2)}
			return Question{Prompt: fmt.Sprintf("%d/%d + %d/%d = ?", a, d, b, d), Answer: ans, Choices: choices}
		default:
			x := rng.Intn(12) + 3
			k := rng.Intn(9) + 2
			return Question{Prompt: fmt.Sprintf("If x + %d = %d, x = ?", k, x+k), Answer: strconv.Itoa(x), Choices: uniqueChoicesInt(rng, x, 1)}
		}
	}
}

type engItem struct {
	prompt  string
	speak   string
	visual  string
	answer  string
	choices []string
	hint    string
}

var englishBank = map[Grade][]engItem{
	GradePreK: {
		{prompt: "Which letter starts Apple?", speak: "Apple. Which letter starts Apple?", visual: "🍎", answer: "A", choices: []string{"A", "B", "D", "M"}},
		{prompt: "Which letter starts Ball?", speak: "Ball. Which letter starts Ball?", visual: "⚽", answer: "B", choices: []string{"B", "P", "T", "S"}},
		{prompt: "Which letter starts Cat?", speak: "Cat. Which letter starts Cat?", visual: "🐱", answer: "C", choices: []string{"C", "F", "G", "L"}},
		{prompt: "Which letter starts Dog?", speak: "Dog. Which letter starts Dog?", visual: "🐶", answer: "D", choices: []string{"D", "K", "R", "N"}},
		{prompt: "Which letter starts Sun?", speak: "Sun. Which letter starts Sun?", visual: "☀️", answer: "S", choices: []string{"S", "M", "H", "W"}},
		{prompt: "Which letter starts Fish?", speak: "Fish. Which letter starts Fish?", visual: "🐠", answer: "F", choices: []string{"F", "V", "Z", "J"}},
		{prompt: "Find the lowercase of M", visual: "M", answer: "m", choices: []string{"m", "n", "w", "u"}},
		{prompt: "Find the lowercase of B", visual: "B", answer: "b", choices: []string{"b", "d", "p", "q"}},
		{prompt: "Which animal says 'Moo'?", visual: "🎵", answer: "Cow", choices: []string{"Cow", "Duck", "Frog", "Bee"}},
		{prompt: "Find the uppercase of r", visual: "r", answer: "R", choices: []string{"R", "B", "K", "N"}},
	},
	GradeK: {
		{prompt: "Which word rhymes with CAT?", answer: "Hat", choices: []string{"Hat", "Dog", "Cup", "Sun"}},
		{prompt: "Which word rhymes with LOG?", answer: "Frog", choices: []string{"Frog", "Pen", "Sip", "Map"}},
		{prompt: "Spell the picture", visual: "☀️", answer: "SUN", choices: []string{"SUN", "SON", "SAN", "SIN"}},
		{prompt: "Spell the picture", visual: "🐷", answer: "PIG", choices: []string{"PIG", "PEG", "BIG", "BAG"}},
		{prompt: "Spell the picture", visual: "🐛", answer: "BUG", choices: []string{"BUG", "BIG", "BAG", "RUG"}},
		{prompt: "Which word rhymes with CAKE?", answer: "Lake", choices: []string{"Lake", "Book", "Fish", "Tree"}},
		{prompt: "Pick the vowel in 'MAP'", answer: "A", choices: []string{"A", "M", "P", "T"}},
		{prompt: "Pick the ending sound of 'BED'", answer: "D", choices: []string{"D", "B", "E", "G"}},
	},
	Grade1: {
		{prompt: "Fill the blend: __ip (boat)", visual: "🚢", answer: "sh", choices: []string{"sh", "ch", "th", "wh"}},
		{prompt: "Fill the blend: __air (seat)", visual: "🪑", answer: "ch", choices: []string{"ch", "sh", "st", "bl"}},
		{prompt: "Which word is spelled right?", answer: "friend", choices: []string{"friend", "freind", "frend", "friand"}},
		{prompt: "Opposite of 'hot'?", answer: "cold", choices: []string{"cold", "warm", "tall", "soft"}},
		{prompt: "Opposite of 'big'?", answer: "small", choices: []string{"small", "loud", "fast", "happy"}},
		{prompt: "Pick the plural of 'cat'", answer: "cats", choices: []string{"cats", "cates", "catz", "cat"}},
		{prompt: "Complete: She ___ happy.", answer: "is", choices: []string{"is", "are", "am", "be"}},
		{prompt: "Complete: They ___ playing.", answer: "are", choices: []string{"are", "is", "was", "am"}},
	},
	Grade2: {
		{prompt: "Plural of 'box'?", answer: "boxes", choices: []string{"boxes", "boxs", "boxies", "box"}},
		{prompt: "Plural of 'baby'?", answer: "babies", choices: []string{"babies", "babys", "babe", "babes"}},
		{prompt: "Synonym for 'happy'?", answer: "glad", choices: []string{"glad", "angry", "tiny", "slow"}},
		{prompt: "Antonym for 'empty'?", answer: "full", choices: []string{"full", "dark", "quiet", "deep"}},
		{prompt: "Pick the verb: 'Birds fly high.'", answer: "fly", choices: []string{"fly", "Birds", "high", "the"}},
		{prompt: "Pick the adjective: 'A red kite.'", answer: "red", choices: []string{"red", "kite", "A", "sky"}},
		{prompt: "Past tense of 'jump'?", answer: "jumped", choices: []string{"jumped", "jumping", "jumps", "jamp"}},
		{prompt: "Contraction for 'do not'?", answer: "don't", choices: []string{"don't", "do'nt", "dont'", "does't"}},
	},
	Grade3: {
		{prompt: "Synonym for 'enormous'?", answer: "huge", choices: []string{"huge", "tiny", "weak", "calm"}},
		{prompt: "Antonym for 'ancient'?", answer: "modern", choices: []string{"modern", "dusty", "old", "heavy"}},
		{prompt: "Pick the homophone: 'I ___ a book.'", answer: "read", choices: []string{"read", "red", "reed", "rid"}},
		{prompt: "Part of speech: 'quickly'", answer: "Adverb", choices: []string{"Adverb", "Noun", "Pronoun", "Article"}},
		{prompt: "Prefix meaning 'not': ___happy", answer: "un-", choices: []string{"un-", "re-", "pre-", "bi-"}},
		{prompt: "Fix it: 'We ___ to the park yesterday.'", answer: "went", choices: []string{"went", "goed", "go", "going"}},
		{prompt: "Which sentence needs a '?'", answer: "Where is my hat", choices: []string{"Where is my hat", "My hat is blue", "Put on your hat", "What a nice hat"}},
		{prompt: "Plural of 'child'?", answer: "children", choices: []string{"children", "childs", "childes", "childrens"}},
	},
	Grade4: {
		{prompt: "Meaning of prefix 'pre-'?", answer: "before", choices: []string{"before", "after", "again", "under"}},
		{prompt: "Meaning of suffix '-ful'?", answer: "full of", choices: []string{"full of", "without", "able to", "one who"}},
		{prompt: "Idiom: 'Piece of cake' means…", answer: "very easy", choices: []string{"very easy", "delicious", "broken", "expensive"}},
		{prompt: "Pick the correct homophone: '___ house is blue.'", answer: "Their", choices: []string{"Their", "There", "They're", "Thier"}},
		{prompt: "Simile or metaphor? 'He ran like the wind.'", answer: "Simile", choices: []string{"Simile", "Metaphor", "Adverb", "Hyperbole"}},
		{prompt: "Synonym for 'courageous'?", answer: "brave", choices: []string{"brave", "timid", "sleepy", "careless"}},
		{prompt: "Pick the preposition: 'The cat hid under the bed.'", answer: "under", choices: []string{"under", "cat", "hid", "bed"}},
		{prompt: "Best verb: 'The flock of birds ___ south.'", answer: "flies", choices: []string{"flies", "fly", "flying", "flied"}},
	},
	Grade5: {
		{prompt: "Root 'tele' (telescope, telephone) means…", answer: "far / distant", choices: []string{"far / distant", "small", "water", "light"}},
		{prompt: "Root 'aqua' (aquarium, aquatic) means…", answer: "water", choices: []string{"water", "earth", "wind", "fire"}},
		{prompt: "Context clue: 'The arid desert had zero rain.' 'arid' means…", answer: "very dry", choices: []string{"very dry", "crowded", "freezing", "muddy"}},
		{prompt: "Identify the figurative language: 'Time is a thief.'", answer: "Metaphor", choices: []string{"Metaphor", "Simile", "Alliteration", "Onomatopoeia"}},
		{prompt: "Which word is spelled correctly?", answer: "necessary", choices: []string{"necessary", "necesary", "neccessary", "neccesary"}},
		{prompt: "Choose the right word: 'Hard work will ___ your score.'", answer: "affect", choices: []string{"affect", "effect", "infect", "defect"}},
		{prompt: "What is the main subject: 'After lunch, the tired hikers climbed the ridge.'", answer: "hikers", choices: []string{"hikers", "lunch", "ridge", "tired"}},
		{prompt: "Antonym for 'scarce'?", answer: "abundant", choices: []string{"abundant", "rare", "hidden", "fragile"}},
	},
}

func genEnglish(rng *mathrand.Rand, grade Grade, idx int) Question {
	bank := englishBank[grade]
	item := bank[(idx+rng.Intn(len(bank)))%len(bank)]
	choices := make([]string, len(item.choices))
	copy(choices, item.choices)
	return Question{
		Prompt:  item.prompt,
		Speak:   item.speak,
		Visual:  item.visual,
		Answer:  item.answer,
		Choices: choices,
		Hint:    item.hint,
	}
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
