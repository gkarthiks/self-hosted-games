package hatchisland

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

type Challenge struct {
	Prompt  string   `json:"prompt"`
	Speak   string   `json:"speak,omitempty"`
	Visual  string   `json:"visual,omitempty"`
	Choices []string `json:"choices"`
	Answer  string   `json:"answer"`
}

type Lesson struct {
	ID         string      `json:"id"`
	Grade      Grade       `json:"grade"`
	NodeIndex  int         `json:"nodeIndex"`
	Title      string      `json:"title"`
	Subject    string      `json:"subject"` // math | english | mixed
	Emoji      string      `json:"emoji"`
	EggsReward int         `json:"eggsReward"`
	Challenges []Challenge `json:"challenges"`
}

type Island struct {
	Grade   Grade    `json:"grade"`
	Name    string   `json:"name"`
	Color   string   `json:"color"`
	Emoji   string   `json:"emoji"`
	Lessons []Lesson `json:"lessons"`
}

type Pet struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Emoji  string `json:"emoji"`
	Rarity string `json:"rarity"`
	Cost   int    `json:"cost"`
}

type CabinItem struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Emoji string `json:"emoji"`
	Cost  int    `json:"cost"`
	Slot  string `json:"slot"` // wall | floor | desk | sky
}

type LessonClear struct {
	LessonID string `json:"lessonId"`
	Grade    Grade  `json:"grade"`
	Stars    int    `json:"stars"`
	Clears   int    `json:"clears"`
}

type PlayerStats struct {
	PlayerID    string        `json:"playerId"`
	GoldenEggs  int           `json:"goldenEggs"`
	TotalStars  int           `json:"totalStars"`
	TotalXP     int           `json:"totalXp"`
	StreakDays  int           `json:"streakDays"`
	Clears      []LessonClear `json:"clears"`
	Pets        []string      `json:"pets"`
	CabinItems  []string      `json:"cabinItems"`
}
