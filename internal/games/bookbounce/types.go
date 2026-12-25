package bookbounce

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

type Subject string

const (
	SubjectMath    Subject = "math"
	SubjectEnglish Subject = "english"
)

type BookPanel struct {
	SceneEmoji string `json:"sceneEmoji"`
	BgColor    string `json:"bgColor"`
	Caption    string `json:"caption"`
	Speech     string `json:"speech,omitempty"`
}

type QuizQ struct {
	Prompt  string   `json:"prompt"`
	Choices []string `json:"choices"`
	Answer  string   `json:"answer"`
}

type Book struct {
	ID       string      `json:"id"`
	Grade    Grade       `json:"grade"`
	Title    string      `json:"title"`
	Genre    string      `json:"genre"`
	CoverBg  string      `json:"coverBg"`
	Emoji    string      `json:"emoji"`
	Panels   []BookPanel `json:"panels"`
	Quiz     []QuizQ     `json:"quiz"`
}

type BookSummary struct {
	ID         string `json:"id"`
	Grade      Grade  `json:"grade"`
	Title      string `json:"title"`
	Genre      string `json:"genre"`
	CoverBg    string `json:"coverBg"`
	Emoji      string `json:"emoji"`
	PanelCount int    `json:"panelCount"`
}

type HopperRound struct {
	Prompt string   `json:"prompt"`
	Answer string   `json:"answer"`
	Lanes  []string `json:"lanes"` // 3 choices falling into 3 sky lanes
}

type BookReadRow struct {
	BookID    string `json:"bookId"`
	Grade     Grade  `json:"grade"`
	QuizScore int    `json:"quizScore"`
	Reads     int    `json:"reads"`
}

type PlayerStats struct {
	PlayerID   string        `json:"playerId"`
	BooksRead  int           `json:"booksRead"`
	ArcadeBest int           `json:"arcadeBest"`
	TotalXP    int           `json:"totalXp"`
	StreakDays int           `json:"streakDays"`
	BookReads  []BookReadRow `json:"bookReads"`
}
