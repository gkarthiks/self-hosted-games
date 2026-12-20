package sudoku

import "errors"

type GridSize int

const (
	Size4 GridSize = 4
	Size6 GridSize = 6
	Size9 GridSize = 9
)

type Difficulty string

const (
	DifficultyEasy   Difficulty = "easy"
	DifficultyMedium Difficulty = "medium"
	DifficultyHard   Difficulty = "hard"
	DifficultyExpert Difficulty = "expert"
)

type HintType string

const (
	HintFixMistake HintType = "fix_mistake"
	HintRevealCell HintType = "reveal_cell"
)

var (
	ErrInvalidConfig       = errors.New("invalid grid size or difficulty combination")
	ErrPuzzleAlreadySolved = errors.New("puzzle is already solved")
	ErrMaxAttemptsReached  = errors.New("failed to generate an unseen puzzle within attempt limit")
)

type Puzzle struct {
	Size       GridSize   `json:"grid_size"`
	Difficulty Difficulty `json:"difficulty"`
	BoardHash  string     `json:"board_hash"`
	Initial    []int      `json:"initial_grid"`
	Solution   []int      `json:"solution_grid"`
}

type HintResult struct {
	Type    HintType `json:"type"`
	Row     int      `json:"row"`
	Col     int      `json:"col"`
	Index   int      `json:"index"`
	Value   int      `json:"value"`
	Message string   `json:"message"`
}

// BoxDimensions returns (boxRows, boxCols) for supported grid sizes.
// 4x4 -> 2x2, 6x6 -> 2x3, 9x9 -> 3x3.
func BoxDimensions(size GridSize) (int, int, bool) {
	switch size {
	case Size4:
		return 2, 2, true
	case Size6:
		return 2, 3, true
	case Size9:
		return 3, 3, true
	default:
		return 0, 0, false
	}
}

// TargetGivens returns the desired number of pre-filled cells for a (size, difficulty) pair.
func TargetGivens(size GridSize, diff Difficulty) (int, bool) {
	switch size {
	case Size4:
		switch diff {
		case DifficultyEasy:
			return 10, true
		case DifficultyMedium:
			return 6, true
		}
	case Size6:
		switch diff {
		case DifficultyEasy:
			return 22, true
		case DifficultyMedium:
			return 16, true
		case DifficultyHard:
			return 12, true
		}
	case Size9:
		switch diff {
		case DifficultyEasy:
			return 42, true
		case DifficultyMedium:
			return 34, true
		case DifficultyHard:
			return 28, true
		case DifficultyExpert:
			return 23, true
		}
	}
	return 0, false
}
