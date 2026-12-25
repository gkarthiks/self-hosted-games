package gradearcade

type Grade string

const (
	GradePreK Grade = "prek"
	GradeK    Grade = "k"
	Grade1    Grade = "1"
	Grade2    Grade = "2"
	Grade3    Grade = "3"
	Grade4    Grade = "4"
	Grade5    Grade = "5"
)

var AllGrades = []Grade{GradePreK, GradeK, Grade1, Grade2, Grade3, Grade4, Grade5}

type Cabinet string

const (
	CabMathBlast    Cabinet = "math_blast"
	CabWordScramble Cabinet = "word_scramble"
	CabMemoryMatch  Cabinet = "memory_match"
	CabLogicSeq     Cabinet = "logic_seq"
)

type CabinetInfo struct {
	ID          Cabinet `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Emoji       string  `json:"emoji"`
	Color       string  `json:"color"`
	Subject     string  `json:"subject"`
}

type QuizItem struct {
	Prompt  string   `json:"prompt"`
	Answer  string   `json:"answer"`
	Choices []string `json:"choices,omitempty"`
	Hint    string   `json:"hint,omitempty"`
}

type MemoryPair struct {
	Left  string `json:"left"`
	Right string `json:"right"`
}

type GamePayload struct {
	Grade   Grade        `json:"grade"`
	Cabinet Cabinet      `json:"cabinet"`
	Items   []QuizItem   `json:"items,omitempty"`
	Pairs   []MemoryPair `json:"pairs,omitempty"`
}

type CompleteReq struct {
	PlayerID   string  `json:"-"`
	Grade      Grade   `json:"grade"`
	Cabinet    Cabinet `json:"cabinet"`
	Score      int     `json:"score"`
	DurationMs int     `json:"durationMs"`
}

type HighScoreRow struct {
	Grade     Grade   `json:"grade"`
	Cabinet   Cabinet `json:"cabinet"`
	BestScore int     `json:"bestScore"`
	Plays     int     `json:"plays"`
}

type LeaderboardEntry struct {
	PlayerID   string `json:"playerId"`
	PlayerName string `json:"playerName"`
	BestScore  int    `json:"bestScore"`
	Plays      int    `json:"plays"`
}

type PlayerStats struct {
	PlayerID   string         `json:"playerId"`
	TotalScore int            `json:"totalScore"`
	TotalPlays int            `json:"totalPlays"`
	TotalXP    int            `json:"totalXp"`
	StreakDays int            `json:"streakDays"`
	HighScores []HighScoreRow `json:"highScores"`
}
