package mathmonster

var realms = []Realm{
	{
		ID:          "whispering-woods",
		Name:        "Whispering Woods",
		Description: "Addition and subtraction trails for young adventurers",
		MinGrade:    1,
		MaxGrade:    2,
		ThemeColor:  "#10b981",
		Topics:      []Topic{TopicAddition, TopicSubtraction},
		BossIDs:     []string{"grumble-goblin", "gloop-slime"},
	},
	{
		ID:          "clockwork-citadel",
		Name:        "Clockwork Citadel",
		Description: "Gears of multiplication and clean division",
		MinGrade:    3,
		MaxGrade:    4,
		ThemeColor:  "#f59e0b",
		Topics:      []Topic{TopicMultiplication, TopicDivision},
		BossIDs:     []string{"multiplytron-9000", "divisaur-rex"},
	},
	{
		ID:          "dragons-peak",
		Name:        "Dragon's Peak",
		Description: "Volcanic trials of fractions and decimals",
		MinGrade:    5,
		MaxGrade:    6,
		ThemeColor:  "#ef4444",
		Topics:      []Topic{TopicFractions, TopicDecimals},
		BossIDs:     []string{"anubis-mummy", "pythagoras-dragon"},
	},
	{
		ID:          "chaos-dimension",
		Name:        "Chaos Dimension",
		Description: "Pre-algebra rifts and multi-step equations",
		MinGrade:    7,
		MaxGrade:    8,
		ThemeColor:  "#8b5cf6",
		Topics:      []Topic{TopicAlgebra, TopicMultiplication, TopicFractions},
		BossIDs:     []string{"vex-phantom", "algebrador-titan"},
	},
}

var bosses = []Boss{
	{
		ID:            "grumble-goblin",
		RealmID:       "whispering-woods",
		Name:          "Grumble",
		Title:         "The Math Goblin",
		SpriteKey:     "goblin",
		Grade:         1,
		Topics:        []Topic{TopicAddition},
		MaxHP:         120,
		AttackDamage:  15,
		SpecialAttack: "Pebble Toss",
		TimeLimitSec:  15,
		QuestionCount: 10,
		XPReward:      100,
	},
	{
		ID:            "gloop-slime",
		RealmID:       "whispering-woods",
		Name:          "Gloop",
		Title:         "The Subtraction Slime",
		SpriteKey:     "slime",
		Grade:         2,
		Topics:        []Topic{TopicAddition, TopicSubtraction},
		MaxHP:         160,
		AttackDamage:  18,
		SpecialAttack: "Acid Splash",
		TimeLimitSec:  15,
		QuestionCount: 12,
		XPReward:      150,
	},
	{
		ID:            "multiplytron-9000",
		RealmID:       "clockwork-citadel",
		Name:          "Multiplytron-9000",
		Title:         "Clockwork Automaton",
		SpriteKey:     "automaton",
		Grade:         3,
		Topics:        []Topic{TopicMultiplication},
		MaxHP:         200,
		AttackDamage:  20,
		SpecialAttack: "Gear Barrage",
		TimeLimitSec:  14,
		QuestionCount: 12,
		XPReward:      220,
	},
	{
		ID:            "divisaur-rex",
		RealmID:       "clockwork-citadel",
		Name:          "Divisaur Rex",
		Title:         "Iron-Clad Warden",
		SpriteKey:     "divisaur",
		Grade:         4,
		Topics:        []Topic{TopicMultiplication, TopicDivision},
		MaxHP:         240,
		AttackDamage:  22,
		SpecialAttack: "Tail Split",
		TimeLimitSec:  14,
		QuestionCount: 14,
		XPReward:      280,
	},
	{
		ID:            "anubis-mummy",
		RealmID:       "dragons-peak",
		Name:          "Anubis",
		Title:         "The Fraction Mummy",
		SpriteKey:     "mummy",
		Grade:         5,
		Topics:        []Topic{TopicFractions},
		MaxHP:         280,
		AttackDamage:  24,
		SpecialAttack: "Ratio Wrap",
		TimeLimitSec:  18,
		QuestionCount: 14,
		XPReward:      350,
	},
	{
		ID:            "pythagoras-dragon",
		RealmID:       "dragons-peak",
		Name:          "Pythagoras",
		Title:         "The Flame Dragon",
		SpriteKey:     "dragon",
		Grade:         6,
		Topics:        []Topic{TopicFractions, TopicDecimals},
		MaxHP:         320,
		AttackDamage:  25,
		SpecialAttack: "Inferno Decimal",
		TimeLimitSec:  18,
		QuestionCount: 15,
		XPReward:      420,
	},
	{
		ID:            "vex-phantom",
		RealmID:       "chaos-dimension",
		Name:          "Vex",
		Title:         "The Variable Phantom",
		SpriteKey:     "phantom",
		Grade:         7,
		Topics:        []Topic{TopicAlgebra},
		MaxHP:         360,
		AttackDamage:  28,
		SpecialAttack: "Unknown Strike",
		TimeLimitSec:  20,
		QuestionCount: 15,
		XPReward:      500,
	},
	{
		ID:            "algebrador-titan",
		RealmID:       "chaos-dimension",
		Name:          "Algebrador",
		Title:         "The Chaos Titan",
		SpriteKey:     "titan",
		Grade:         8,
		Topics:        []Topic{TopicAlgebra, TopicFractions, TopicDecimals},
		MaxHP:         420,
		AttackDamage:  30,
		SpecialAttack: "Singularity Beam",
		TimeLimitSec:  20,
		QuestionCount: 16,
		XPReward:      650,
	},
}

func ListRealms() []Realm {
	out := make([]Realm, len(realms))
	copy(out, realms)
	return out
}

func ListBosses() []Boss {
	out := make([]Boss, len(bosses))
	copy(out, bosses)
	return out
}

func GetBoss(id string) (*Boss, bool) {
	for i := range bosses {
		if bosses[i].ID == id {
			b := bosses[i]
			return &b, true
		}
	}
	return nil, false
}
