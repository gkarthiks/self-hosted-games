package starsprout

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

type Kind string

const (
	KindPhonics Kind = "phonics"
	KindStory   Kind = "story"
	KindMath    Kind = "math"
)

type Step struct {
	Title   string   `json:"title"`
	Speak   string   `json:"speak"`
	Visual  string   `json:"visual,omitempty"`
	Text    string   `json:"text"`
	Choices []string `json:"choices,omitempty"`
	Answer  string   `json:"answer,omitempty"`
	Hint    string   `json:"hint,omitempty"`
}

type Activity struct {
	ID          string `json:"id"`
	Grade       Grade  `json:"grade"`
	Kind        Kind   `json:"kind"`
	Title       string `json:"title"`
	Subtitle    string `json:"subtitle"`
	Emoji       string `json:"emoji"`
	Color       string `json:"color"`
	FlowerEmoji string `json:"flowerEmoji"`
	Steps       []Step `json:"steps"`
}

type ActivitySummary struct {
	ID          string `json:"id"`
	Grade       Grade  `json:"grade"`
	Kind        Kind   `json:"kind"`
	Title       string `json:"title"`
	Subtitle    string `json:"subtitle"`
	Emoji       string `json:"emoji"`
	Color       string `json:"color"`
	FlowerEmoji string `json:"flowerEmoji"`
	StepCount   int    `json:"stepCount"`
}

type ClearRow struct {
	ActivityID string `json:"activityId"`
	Grade      Grade  `json:"grade"`
	Kind       Kind   `json:"kind"`
	Blooms     int    `json:"blooms"`
}

type PlayerStats struct {
	PlayerID     string     `json:"playerId"`
	StarsPlanted int        `json:"starsPlanted"`
	StoriesRead  int        `json:"storiesRead"`
	TotalXP      int        `json:"totalXp"`
	StreakDays   int        `json:"streakDays"`
	Clears       []ClearRow `json:"clears"`
}
