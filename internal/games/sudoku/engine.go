package sudoku

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/bits"
	"math/rand/v2"
	"strings"
)

// Generate creates a random valid Sudoku puzzle with a guaranteed unique solution.
func Generate(size GridSize, diff Difficulty) (*Puzzle, error) {
	targetGivens, ok := TargetGivens(size, diff)
	if !ok {
		return nil, ErrInvalidConfig
	}

	n := int(size)
	totalCells := n * n
	solution := make([]int, totalCells)
	if !fillRandomBoard(solution, size) {
		return nil, fmt.Errorf("failed to generate complete %dx%d board", n, n)
	}

	initial := make([]int, totalCells)
	copy(initial, solution)

	// Shuffle cell indices and dig holes while preserving strict uniqueness.
	order := rand.Perm(totalCells)
	givens := totalCells

	for _, idx := range order {
		if givens <= targetGivens {
			break
		}
		backup := initial[idx]
		initial[idx] = 0

		if CountSolutions(initial, size, 2) == 1 {
			givens--
		} else {
			initial[idx] = backup
		}
	}

	return &Puzzle{
		Size:       size,
		Difficulty: diff,
		BoardHash:  HashBoard(size, initial),
		Initial:    initial,
		Solution:   solution,
	}, nil
}

// GenerateUnique generates a puzzle whose BoardHash has not been seen by the player.
func GenerateUnique(size GridSize, diff Difficulty, alreadyPlayed func(hash string) (bool, error), maxAttempts int) (*Puzzle, error) {
	if maxAttempts <= 0 {
		maxAttempts = 15
	}
	for i := 0; i < maxAttempts; i++ {
		p, err := Generate(size, diff)
		if err != nil {
			return nil, err
		}
		seen, err := alreadyPlayed(p.BoardHash)
		if err != nil {
			return nil, err
		}
		if !seen {
			return p, nil
		}
	}
	return nil, ErrMaxAttemptsReached
}

// HashBoard produces a stable SHA-256 fingerprint of a puzzle's starting state.
func HashBoard(size GridSize, grid []int) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("%d:", size))
	for _, v := range grid {
		sb.WriteByte(byte('0' + v))
	}
	sum := sha256.Sum256([]byte(sb.String()))
	return hex.EncodeToString(sum[:])
}

// CountSolutions counts solutions up to `limit` using bitmask + MRV backtracking.
func CountSolutions(grid []int, size GridSize, limit int) int {
	boxR, boxC, ok := BoxDimensions(size)
	if !ok || len(grid) != int(size)*int(size) {
		return 0
	}

	n := int(size)
	boxesPerRow := n / boxC
	fullMask := uint16((1 << (n + 1)) - 2)

	rowMask := make([]uint16, n)
	colMask := make([]uint16, n)
	boxMask := make([]uint16, n)
	work := make([]int, len(grid))
	copy(work, grid)

	for i, val := range work {
		if val == 0 {
			continue
		}
		if val < 1 || val > n {
			return 0
		}
		r, c := i/n, i%n
		b := (r/boxR)*boxesPerRow + (c / boxC)
		bit := uint16(1) << uint(val)
		if (rowMask[r]&bit) != 0 || (colMask[c]&bit) != 0 || (boxMask[b]&bit) != 0 {
			return 0
		}
		rowMask[r] |= bit
		colMask[c] |= bit
		boxMask[b] |= bit
	}

	solutions := 0
	var dfs func()
	dfs = func() {
		if solutions >= limit {
			return
		}

		bestIdx := -1
		bestCount := n + 1
		var bestAvail uint16

		for i, val := range work {
			if val != 0 {
				continue
			}
			r, c := i/n, i%n
			b := (r/boxR)*boxesPerRow + (c / boxC)
			avail := fullMask &^ (rowMask[r] | colMask[c] | boxMask[b])
			cnt := bits.OnesCount16(avail)
			if cnt == 0 {
				return
			}
			if cnt < bestCount {
				bestCount = cnt
				bestIdx = i
				bestAvail = avail
				if cnt == 1 {
					break
				}
			}
		}

		if bestIdx == -1 {
			solutions++
			return
		}

		r, c := bestIdx/n, bestIdx%n
		b := (r/boxR)*boxesPerRow + (c / boxC)

		for mask := bestAvail; mask != 0; mask &= mask - 1 {
			val := bits.TrailingZeros16(mask)
			bit := uint16(1) << uint(val)

			work[bestIdx] = val
			rowMask[r] |= bit
			colMask[c] |= bit
			boxMask[b] |= bit

			dfs()

			work[bestIdx] = 0
			rowMask[r] &^= bit
			colMask[c] &^= bit
			boxMask[b] &^= bit

			if solutions >= limit {
				return
			}
		}
	}

	dfs()
	return solutions
}

// GetHint prioritizes flagging an existing mistake; otherwise reveals the most constrained empty cell.
func GetHint(current, solution []int, size GridSize) (*HintResult, error) {
	boxR, boxC, ok := BoxDimensions(size)
	if !ok || len(current) != int(size)*int(size) || len(solution) != len(current) {
		return nil, ErrInvalidConfig
	}

	n := int(size)

	// 1. If the player has an incorrect value on the board, point it out first.
	for i := 0; i < len(current); i++ {
		if current[i] != 0 && current[i] != solution[i] {
			return &HintResult{
				Type:    HintFixMistake,
				Row:     i / n,
				Col:     i % n,
				Index:   i,
				Value:   solution[i],
				Message: "This cell has an incorrect value",
			}, nil
		}
	}

	// 2. Otherwise, pick the empty cell with the fewest valid candidates.
	boxesPerRow := n / boxC
	fullMask := uint16((1 << (n + 1)) - 2)
	rowMask := make([]uint16, n)
	colMask := make([]uint16, n)
	boxMask := make([]uint16, n)

	for i, val := range current {
		if val == 0 {
			continue
		}
		r, c := i/n, i%n
		b := (r/boxR)*boxesPerRow + (c / boxC)
		bit := uint16(1) << uint(val)
		rowMask[r] |= bit
		colMask[c] |= bit
		boxMask[b] |= bit
	}

	bestIdx := -1
	bestCount := n + 1

	for i, val := range current {
		if val != 0 {
			continue
		}
		r, c := i/n, i%n
		b := (r/boxR)*boxesPerRow + (c / boxC)
		avail := fullMask &^ (rowMask[r] | colMask[c] | boxMask[b])
		cnt := bits.OnesCount16(avail)
		if cnt < bestCount {
			bestCount = cnt
			bestIdx = i
			if cnt == 1 {
				break
			}
		}
	}

	if bestIdx == -1 {
		return nil, ErrPuzzleAlreadySolved
	}

	msg := "Logical next cell revealed"
	if bestCount == 1 {
		msg = "Only one valid number fits in this cell"
	}

	return &HintResult{
		Type:    HintRevealCell,
		Row:     bestIdx / n,
		Col:     bestIdx % n,
		Index:   bestIdx,
		Value:   solution[bestIdx],
		Message: msg,
	}, nil
}

func fillRandomBoard(grid []int, size GridSize) bool {
	boxR, boxC, _ := BoxDimensions(size)
	n := int(size)
	boxesPerRow := n / boxC
	fullMask := uint16((1 << (n + 1)) - 2)

	rowMask := make([]uint16, n)
	colMask := make([]uint16, n)
	boxMask := make([]uint16, n)

	var dfs func() bool
	dfs = func() bool {
		bestIdx := -1
		bestCount := n + 1
		var bestAvail uint16

		for i, val := range grid {
			if val != 0 {
				continue
			}
			r, c := i/n, i%n
			b := (r/boxR)*boxesPerRow + (c / boxC)
			avail := fullMask &^ (rowMask[r] | colMask[c] | boxMask[b])
			cnt := bits.OnesCount16(avail)
			if cnt == 0 {
				return false
			}
			if cnt < bestCount {
				bestCount = cnt
				bestIdx = i
				bestAvail = avail
				if cnt == 1 {
					break
				}
			}
		}

		if bestIdx == -1 {
			return true
		}

		candidates := make([]int, 0, bestCount)
		for mask := bestAvail; mask != 0; mask &= mask - 1 {
			candidates = append(candidates, bits.TrailingZeros16(mask))
		}
		rand.Shuffle(len(candidates), func(i, j int) {
			candidates[i], candidates[j] = candidates[j], candidates[i]
		})

		r, c := bestIdx/n, bestIdx%n
		b := (r/boxR)*boxesPerRow + (c / boxC)

		for _, val := range candidates {
			bit := uint16(1) << uint(val)
			grid[bestIdx] = val
			rowMask[r] |= bit
			colMask[c] |= bit
			boxMask[b] |= bit

			if dfs() {
				return true
			}

			grid[bestIdx] = 0
			rowMask[r] &^= bit
			colMask[c] &^= bit
			boxMask[b] &^= bit
		}
		return false
	}

	return dfs()
}
