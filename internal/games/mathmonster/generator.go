package mathmonster

import (
	"fmt"
	"math/rand/v2"
	"strconv"
)

func topicsForGrade(grade int) []Topic {
	switch grade {
	case 1, 2:
		return []Topic{TopicAddition, TopicSubtraction}
	case 3, 4:
		return []Topic{TopicMultiplication, TopicDivision}
	case 5, 6:
		return []Topic{TopicFractions, TopicDecimals}
	default:
		return []Topic{TopicAlgebra, TopicFractions, TopicDecimals}
	}
}

func generateQuestion(rng *rand.Rand, index, grade int, topic Topic, timeLimit int) Question {
	if topic == TopicAll {
		pool := topicsForGrade(grade)
		topic = pool[rng.IntN(len(pool))]
	}

	var prompt, answer string
	var choices []string

	switch topic {
	case TopicAddition:
		prompt, answer, choices = genAddition(rng, grade)
	case TopicSubtraction:
		prompt, answer, choices = genSubtraction(rng, grade)
	case TopicMultiplication:
		prompt, answer, choices = genMultiplication(rng, grade)
	case TopicDivision:
		prompt, answer, choices = genDivision(rng, grade)
	case TopicFractions:
		prompt, answer, choices = genFraction(rng, grade)
	case TopicDecimals:
		prompt, answer, choices = genDecimal(rng, grade)
	case TopicAlgebra:
		prompt, answer, choices = genAlgebra(rng, grade)
	default:
		prompt, answer, choices = genAddition(rng, grade)
		topic = TopicAddition
	}

	return Question{
		Index:     index,
		Prompt:    prompt,
		Answer:    answer,
		Choices:   choices,
		Topic:     topic,
		Grade:     grade,
		TimeLimit: timeLimit,
	}
}

func genAddition(rng *rand.Rand, grade int) (string, string, []string) {
	maxVal := 10
	switch {
	case grade == 2:
		maxVal = 50
	case grade >= 3:
		maxVal = 200
	}
	a := rng.IntN(maxVal) + 1
	b := rng.IntN(maxVal) + 1
	ans := a + b
	return fmt.Sprintf("%d + %d = ?", a, b), strconv.Itoa(ans), intChoices(rng, ans, []int{ans + 1, ans - 1, ans + 10, ans - 10, ans + 2})
}

func genSubtraction(rng *rand.Rand, grade int) (string, string, []string) {
	maxVal := 15
	switch {
	case grade == 2:
		maxVal = 60
	case grade >= 3:
		maxVal = 200
	}
	a := rng.IntN(maxVal) + 2
	b := rng.IntN(a) + 1 // keep non-negative for lower grades
	ans := a - b
	return fmt.Sprintf("%d - %d = ?", a, b), strconv.Itoa(ans), intChoices(rng, ans, []int{ans + 1, ans - 1, ans + 10, a + b, ans + 2})
}

func genMultiplication(rng *rand.Rand, grade int) (string, string, []string) {
	maxA, maxB := 10, 10
	if grade >= 4 {
		maxA, maxB = 12, 12
	}
	if grade >= 6 {
		maxA, maxB = 15, 12
	}
	a := rng.IntN(maxA-1) + 2
	b := rng.IntN(maxB-1) + 2
	ans := a * b
	return fmt.Sprintf("%d × %d = ?", a, b), strconv.Itoa(ans), intChoices(rng, ans, []int{ans + a, ans - a, ans + b, ans + 1, ans - 1})
}

func genDivision(rng *rand.Rand, grade int) (string, string, []string) {
	maxDiv := 10
	if grade >= 4 {
		maxDiv = 12
	}
	divisor := rng.IntN(maxDiv-1) + 2
	quotient := rng.IntN(maxDiv-1) + 2
	dividend := divisor * quotient // guaranteed clean integer quotient
	return fmt.Sprintf("%d ÷ %d = ?", dividend, divisor), strconv.Itoa(quotient), intChoices(rng, quotient, []int{quotient + 1, quotient - 1, quotient + 2, divisor})
}

func genFraction(rng *rand.Rand, grade int) (string, string, []string) {
	denoms := []int{2, 3, 4, 5, 6, 8}
	if grade >= 6 {
		denoms = []int{3, 4, 5, 6, 8, 10, 12}
	}
	d1 := denoms[rng.IntN(len(denoms))]
	d2 := d1
	if grade >= 6 && rng.IntN(2) == 0 {
		d2 = denoms[rng.IntN(len(denoms))]
	}
	n1 := rng.IntN(d1-1) + 1
	n2 := rng.IntN(d2-1) + 1

	num := n1*d2 + n2*d1
	den := d1 * d2
	g := gcd(num, den)
	num /= g
	den /= g

	ans := formatFraction(num, den)
	traps := []string{
		formatFraction(n1+n2, d1+d2), // classic student mistake: adding denominators
		formatFraction(num+1, den),
		formatFraction(max(1, num-1), den),
		formatFraction(num, den+1),
	}
	return fmt.Sprintf("%d/%d + %d/%d = ?", n1, d1, n2, d2), ans, stringChoices(rng, ans, traps)
}

// genDecimal uses integer tenths to avoid IEEE-754 floating-point drift.
func genDecimal(rng *rand.Rand, grade int) (string, string, []string) {
	maxTenths := 99 // up to 9.9
	if grade >= 6 {
		maxTenths = 250 // up to 25.0
	}
	a := rng.IntN(maxTenths) + 11
	b := rng.IntN(maxTenths) + 11

	isSub := rng.IntN(2) == 0
	var ans int
	var prompt string
	if isSub {
		if b > a {
			a, b = b, a
		}
		ans = a - b
		prompt = fmt.Sprintf("%s - %s = ?", formatTenths(a), formatTenths(b))
	} else {
		ans = a + b
		prompt = fmt.Sprintf("%s + %s = ?", formatTenths(a), formatTenths(b))
	}

	ansStr := formatTenths(ans)
	traps := []string{
		formatTenths(ans + 1),
		formatTenths(max(0, ans-1)),
		formatTenths(ans + 10),
		formatTenths(max(0, ans-10)),
		formatTenths(ans + 2),
	}
	return prompt, ansStr, stringChoices(rng, ansStr, traps)
}

func genAlgebra(rng *rand.Rand, grade int) (string, string, []string) {
	// Grade 7: ax + b = c; Grade 8: ax - b = c or a(x + b) = c
	x := rng.IntN(12) + 1
	a := rng.IntN(8) + 2
	b := rng.IntN(15) + 1

	var prompt string
	if grade >= 8 && rng.IntN(2) == 0 {
		c := a * (x + b)
		prompt = fmt.Sprintf("Solve for x: %d(x + %d) = %d", a, b, c)
	} else if rng.IntN(2) == 0 {
		c := a*x + b
		prompt = fmt.Sprintf("Solve for x: %dx + %d = %d", a, b, c)
	} else {
		c := a*x - b
		prompt = fmt.Sprintf("Solve for x: %dx - %d = %d", a, b, c)
	}

	return prompt, strconv.Itoa(x), intChoices(rng, x, []int{x + 1, x - 1, x + 2, x + a, x * 2})
}

func intChoices(rng *rand.Rand, answer int, traps []int) []string {
	seen := map[int]bool{answer: true}
	out := []string{strconv.Itoa(answer)}

	for _, t := range traps {
		if len(out) == 4 {
			break
		}
		if t >= 0 && !seen[t] {
			seen[t] = true
			out = append(out, strconv.Itoa(t))
		}
	}
	for offset := 1; len(out) < 4; offset++ {
		cand := answer + offset
		if !seen[cand] {
			seen[cand] = true
			out = append(out, strconv.Itoa(cand))
		}
	}

	rng.Shuffle(len(out), func(i, j int) { out[i], out[j] = out[j], out[i] })
	return out
}

func stringChoices(rng *rand.Rand, answer string, traps []string) []string {
	seen := map[string]bool{answer: true}
	out := []string{answer}

	for _, t := range traps {
		if len(out) == 4 {
			break
		}
		if t != "" && !seen[t] {
			seen[t] = true
			out = append(out, t)
		}
	}
	for i := 1; len(out) < 4; i++ {
		fallback := fmt.Sprintf("%d", i)
		if !seen[fallback] {
			seen[fallback] = true
			out = append(out, fallback)
		}
	}

	rng.Shuffle(len(out), func(i, j int) { out[i], out[j] = out[j], out[i] })
	return out
}

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	if a < 0 {
		return -a
	}
	return a
}

func formatFraction(num, den int) string {
	if den == 1 {
		return strconv.Itoa(num)
	}
	return fmt.Sprintf("%d/%d", num, den)
}

func formatTenths(tenths int) string {
	return fmt.Sprintf("%d.%d", tenths/10, tenths%10)
}
