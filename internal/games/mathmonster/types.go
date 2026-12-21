package mathmonster

import "errors"

var (
	ErrInvalidGrade = errors.New("grade must be between 1 and 8")
	ErrBossNotFound = errors.New("boss not found")
	ErrInvalidCount = errors.New("question count must be between 1 and 50")
)

type Topic string

const (
	TopicAll            Topic = "all"
	TopicAddition       Topic = "addition"
	TopicSubtraction    Topic = "subtraction"
	TopicMultiplication Topic = "multiplication"
	TopicDivision       Topic = "division"
	TopicFractions      Topic = "fractions"
	TopicDecimals       Topic = "decimals"
	TopicAlgebra        Topic = "algebra"
)

type BattleMode string

const (
	ModeBoss  BattleMode = "boss"
	ModeArena BattleMode = "arena"
	ModeDaily BattleMode = "daily"
	ModeDuel  BattleMode = "duel"
)

type Realm struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	MinGrade    int      `json:"minGrade"`
	MaxGrade    int      `json:"maxGrade"`
	ThemeColor  string   `json:"themeColor"`
	Topics      []Topic  `json:"topics"`
	BossIDs     []string `json:"bossIds"`
}

type Boss struct {
	ID            string  `json:"id"`
	RealmID       string  `json:"realmId"`
	Name          string  `json:"name"`
	Title         string  `json:"title"`
	SpriteKey     string  `json:"spriteKey"` // maps to frontend SVG component
	Grade         int     `json:"grade"`
	Topics        []Topic `json:"topics"`
	MaxHP         int     `json:"maxHp"`
	AttackDamage  int     `json:"attackDamage"`
	SpecialAttack string  `json:"specialAttack"`
	TimeLimitSec  int     `json:"timeLimitSec"` // seconds per question
	QuestionCount int     `json:"questionCount"`
	XPReward      int     `json:"xpReward"`
}

type Question struct {
	Index      int      `json:"index"`
	Prompt     string   `json:"prompt"`
	Answer     string   `json:"answer"`
	Choices    []string `json:"choices"`
	Topic      Topic    `json:"topic"`
	Grade      int      `json:"grade"`
	TimeLimit  int      `json:"timeLimitSec"`
}

type Battle struct {
	Mode          BattleMode `json:"mode"`
	Seed          string     `json:"seed"`
	Grade         int        `json:"grade"`
	Topic         Topic      `json:"topic"`
	Boss          *Boss      `json:"boss,omitempty"`
	PlayerMaxHP   int        `json:"playerMaxHp"`
	TimeLimitSec  int        `json:"timeLimitSec"`
	Questions     []Question `json:"questions"`
}

type AnswerEval struct {
	Correct       bool `json:"correct"`
	DamageDealt   int  `json:"damageDealt"`
	DamageTaken   int  `json:"damageTaken"`
	NewStreak     int  `json:"newStreak"`
	Multiplier    int  `json:"multiplier"`
	SpeedBonus    int  `json:"speedBonus"`
}
