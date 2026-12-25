package splashquest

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

type Mode string

const (
	ModeBubble Mode = "bubble"
	ModeFeed   Mode = "feed"
	ModeRace   Mode = "race"
)

type Critter struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Emoji string `json:"emoji"`
	Color string `json:"color"`
	Cost  int    `json:"cost"`
}

type World struct {
	Grade       Grade  `json:"grade"`
	Label       string `json:"label"`
	AgeBand     string `json:"ageBand"`
	MathSkill   string `json:"mathSkill"`
	EnglishSkill string `json:"englishSkill"`
	Color       string `json:"color"`
}

type Question struct {
	Index   int      `json:"index"`
	Prompt  string   `json:"prompt"`
	Speak   string   `json:"speak,omitempty"`
	Visual  string   `json:"visual,omitempty"`
	Answer  string   `json:"answer"`
	Choices []string `json:"choices"`
	Hint    string   `json:"hint,omitempty"`
	Subject Subject  `json:"subject"`
	Grade   Grade    `json:"grade"`
}

type Session struct {
	Grade     Grade      `json:"grade"`
	Subject   Subject    `json:"subject"`
	Mode      Mode       `json:"mode"`
	Seed      string     `json:"seed"`
	Questions []Question `json:"questions"`
}

type CompleteReq struct {
	PlayerID       string  `json:"-"`
	Grade          Grade   `json:"grade"`
	Subject        Subject `json:"subject"`
	Mode           Mode    `json:"mode"`
	CorrectCount   int     `json:"correctCount"`
	TotalQuestions int     `json:"totalQuestions"`
	DurationMs     int     `json:"durationMs"`
}

type GradeMastery struct {
	Grade   Grade   `json:"grade"`
	Subject Subject `json:"subject"`
	Plays   int     `json:"plays"`
	Stars   int     `json:"stars"`
	BestPct int     `json:"bestPct"`
}

type PlayerStats struct {
	PlayerID         string         `json:"playerId"`
	Coins            int            `json:"coins"`
	TotalStars       int            `json:"totalStars"`
	TotalXP          int            `json:"totalXp"`
	Rank             string         `json:"rank"`
	StreakDays       int            `json:"streakDays"`
	ActiveCritter    string         `json:"activeCritter"`
	UnlockedCritters []string       `json:"unlockedCritters"`
	Mastery          []GradeMastery `json:"mastery"`
}
