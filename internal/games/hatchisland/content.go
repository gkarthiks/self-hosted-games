package hatchisland

var pets = []Pet{
	{ID: "spark_fox", Name: "Spark Fox", Emoji: "🦊", Rarity: "Sunny", Cost: 1},
	{ID: "dew_turtle", Name: "Dew Turtle", Emoji: "🐢", Rarity: "Calm", Cost: 2},
	{ID: "puff_owl", Name: "Puff Owl", Emoji: "🦉", Rarity: "Wise", Cost: 2},
	{ID: "mint_bunny", Name: "Mint Bunny", Emoji: "🐰", Rarity: "Swift", Cost: 3},
	{ID: "coral_crab", Name: "Coral Crab", Emoji: "🦀", Rarity: "Jolly", Cost: 3},
	{ID: "cloud_panda", Name: "Cloud Panda", Emoji: "🐼", Rarity: "Rare", Cost: 4},
	{ID: "star_dolphin", Name: "Star Dolphin", Emoji: "🐬", Rarity: "Rare", Cost: 5},
	{ID: "ember_dragon", Name: "Ember Dragon", Emoji: "🐉", Rarity: "Legend", Cost: 7},
}

var cabinItems = []CabinItem{
	{ID: "lamp", Name: "Shell Lamp", Emoji: "🪔", Cost: 1, Slot: "desk"},
	{ID: "plant", Name: "Palm Pot", Emoji: "🪴", Cost: 1, Slot: "floor"},
	{ID: "rug", Name: "Star Rug", Emoji: "🧶", Cost: 2, Slot: "floor"},
	{ID: "books", Name: "Story Shelf", Emoji: "📚", Cost: 2, Slot: "wall"},
	{ID: "globe", Name: "Island Globe", Emoji: "🌍", Cost: 3, Slot: "desk"},
	{ID: "telescope", Name: "Sky Scope", Emoji: "🔭", Cost: 3, Slot: "wall"},
	{ID: "aquarium", Name: "Reef Tank", Emoji: "🐠", Cost: 4, Slot: "wall"},
	{ID: "trophy", Name: "Sun Crown", Emoji: "👑", Cost: 5, Slot: "desk"},
}

var islands = []Island{
	{
		Grade: GradePreK, Name: "Pebble Beach (Pre-K)", Color: "#06b6d4", Emoji: "🏖️",
		Lessons: []Lesson{
			{ID: "prek-1", Grade: GradePreK, NodeIndex: 1, Title: "Letter Shells", Subject: "english", Emoji: "🐚", EggsReward: 2,
				Challenges: []Challenge{
					{Prompt: "Which letter starts Sun?", Speak: "Which letter starts Sun?", Visual: "☀️", Choices: []string{"S", "M", "B"}, Answer: "S"},
					{Prompt: "Which letter starts Fish?", Speak: "Which letter starts Fish?", Visual: "🐟", Choices: []string{"F", "T", "R"}, Answer: "F"},
					{Prompt: "Which letter starts Apple?", Speak: "Which letter starts Apple?", Visual: "🍎", Choices: []string{"A", "P", "L"}, Answer: "A"},
				}},
			{ID: "prek-2", Grade: GradePreK, NodeIndex: 2, Title: "Count the Crabs", Subject: "math", Emoji: "🦀", EggsReward: 2,
				Challenges: []Challenge{
					{Prompt: "How many crabs?", Visual: "🦀 🦀 🦀", Choices: []string{"3", "2", "5"}, Answer: "3"},
					{Prompt: "How many stars?", Visual: "⭐ ⭐ ⭐ ⭐", Choices: []string{"4", "3", "6"}, Answer: "4"},
					{Prompt: "How many shells?", Visual: "🐚 🐚", Choices: []string{"2", "1", "4"}, Answer: "2"},
				}},
			{ID: "prek-3", Grade: GradePreK, NodeIndex: 3, Title: "Animal Sounds", Subject: "english", Emoji: "🐾", EggsReward: 2,
				Challenges: []Challenge{
					{Prompt: "Which rhymes with CAT?", Choices: []string{"Hat", "Dog", "Sun"}, Answer: "Hat"},
					{Prompt: "Lowercase of B?", Choices: []string{"b", "d", "p"}, Answer: "b"},
					{Prompt: "Big or small? 🐘", Choices: []string{"Big", "Small", "Tiny"}, Answer: "Big"},
				}},
		},
	},
	{
		Grade: GradeK, Name: "Coconut Cove (K)", Color: "#10b981", Emoji: "🥥",
		Lessons: []Lesson{
			{ID: "k-1", Grade: GradeK, NodeIndex: 1, Title: "CVC Campfire", Subject: "english", Emoji: "🔥", EggsReward: 2,
				Challenges: []Challenge{
					{Prompt: "Spell the picture", Visual: "🐷", Choices: []string{"PIG", "PEG", "BIG"}, Answer: "PIG"},
					{Prompt: "Spell the picture", Visual: "☀️", Choices: []string{"SUN", "SON", "RUN"}, Answer: "SUN"},
					{Prompt: "Rhymes with LOG?", Choices: []string{"Frog", "Pen", "Cup"}, Answer: "Frog"},
				}},
			{ID: "k-2", Grade: GradeK, NodeIndex: 2, Title: "Coconut Sums", Subject: "math", Emoji: "➕", EggsReward: 2,
				Challenges: []Challenge{
					{Prompt: "4 + 3 = ?", Choices: []string{"7", "6", "8"}, Answer: "7"},
					{Prompt: "9 − 4 = ?", Choices: []string{"5", "4", "6"}, Answer: "5"},
					{Prompt: "5 + 5 = ?", Choices: []string{"10", "9", "11"}, Answer: "10"},
				}},
			{ID: "k-3", Grade: GradeK, NodeIndex: 3, Title: "Story Tide", Subject: "english", Emoji: "📖", EggsReward: 3,
				Challenges: []Challenge{
					{Prompt: "'Mia ran fast to catch the bus.' Who ran?", Choices: []string{"Mia", "The bus", "A dog"}, Answer: "Mia"},
					{Prompt: "Pick the vowel in 'TOP'", Choices: []string{"O", "T", "P"}, Answer: "O"},
					{Prompt: "Opposite of DAY?", Choices: []string{"Night", "Sun", "Sky"}, Answer: "Night"},
				}},
		},
	},
	{
		Grade: Grade1, Name: "Bamboo Lagoon (Gr 1)", Color: "#84cc16", Emoji: "🎋",
		Lessons: []Lesson{
			{ID: "1-1", Grade: Grade1, NodeIndex: 1, Title: "Blend Bridges", Subject: "english", Emoji: "🌉", EggsReward: 2,
				Challenges: []Challenge{
					{Prompt: "__ip (ocean boat)", Visual: "🚢", Choices: []string{"sh", "ch", "th"}, Answer: "sh"},
					{Prompt: "__ain (choo-choo)", Visual: "🚂", Choices: []string{"tr", "pl", "fr"}, Answer: "tr"},
					{Prompt: "Plural of 'box'?", Choices: []string{"boxes", "boxs", "box"}, Answer: "boxes"},
				}},
			{ID: "1-2", Grade: Grade1, NodeIndex: 2, Title: "Lagoon Sums to 20", Subject: "math", Emoji: "🧮", EggsReward: 2,
				Challenges: []Challenge{
					{Prompt: "8 + 7 = ?", Choices: []string{"15", "14", "16"}, Answer: "15"},
					{Prompt: "16 − 9 = ?", Choices: []string{"7", "6", "8"}, Answer: "7"},
					{Prompt: "12 + 6 = ?", Choices: []string{"18", "16", "19"}, Answer: "18"},
				}},
			{ID: "1-3", Grade: Grade1, NodeIndex: 3, Title: "Reading Reef", Subject: "english", Emoji: "🪸", EggsReward: 3,
				Challenges: []Challenge{
					{Prompt: "'Ben planted a seed and watered it every day. Soon a yellow tulip popped up.' Why did it grow?", Choices: []string{"He watered it daily", "It snowed", "A crab ate it"}, Answer: "He watered it daily"},
					{Prompt: "She ___ happy today.", Choices: []string{"is", "are", "am"}, Answer: "is"},
					{Prompt: "Opposite of LOUD?", Choices: []string{"Quiet", "Fast", "Heavy"}, Answer: "Quiet"},
				}},
		},
	},
	{
		Grade: Grade2, Name: "Amber Harbor (Gr 2)", Color: "#f59e0b", Emoji: "⛵",
		Lessons: []Lesson{
			{ID: "2-1", Grade: Grade2, NodeIndex: 1, Title: "Word Docks", Subject: "english", Emoji: "⚓", EggsReward: 2,
				Challenges: []Challenge{
					{Prompt: "Synonym for HAPPY?", Choices: []string{"Glad", "Angry", "Weak"}, Answer: "Glad"},
					{Prompt: "Past tense of JUMP?", Choices: []string{"Jumped", "Jamp", "Jumps"}, Answer: "Jumped"},
					{Prompt: "Contraction for 'can not'?", Choices: []string{"can't", "ca'nt", "cant'"}, Answer: "can't"},
				}},
			{ID: "2-2", Grade: Grade2, NodeIndex: 2, Title: "Harbor Trade Math", Subject: "math", Emoji: "🪙", EggsReward: 3,
				Challenges: []Challenge{
					{Prompt: "46 + 27 = ?", Choices: []string{"73", "63", "83"}, Answer: "73"},
					{Prompt: "80 − 35 = ?", Choices: []string{"45", "55", "35"}, Answer: "45"},
					{Prompt: "3 groups of 5 = ?", Choices: []string{"15", "8", "20"}, Answer: "15"},
				}},
			{ID: "2-3", Grade: Grade2, NodeIndex: 3, Title: "Harbor Mystery", Subject: "english", Emoji: "🧭", EggsReward: 3,
				Challenges: []Challenge{
					{Prompt: "Pick the adjective: 'A shiny golden compass.'", Choices: []string{"shiny", "compass", "A"}, Answer: "shiny"},
					{Prompt: "Plural of BABY?", Choices: []string{"babies", "babys", "babe"}, Answer: "babies"},
					{Prompt: "Antonym of EMPTY?", Choices: []string{"full", "dark", "wide"}, Answer: "full"},
				}},
		},
	},
	{
		Grade: Grade3, Name: "Crystal Falls (Gr 3)", Color: "#3b82f6", Emoji: "💎",
		Lessons: []Lesson{
			{ID: "3-1", Grade: Grade3, NodeIndex: 1, Title: "Prefix Plunge", Subject: "english", Emoji: "🌊", EggsReward: 3,
				Challenges: []Challenge{
					{Prompt: "Meaning of 're-' in replay?", Choices: []string{"Again", "Not", "Before"}, Answer: "Again"},
					{Prompt: "Synonym for ENORMOUS?", Choices: []string{"Huge", "Tiny", "Calm"}, Answer: "Huge"},
					{Prompt: "Plural of CHILD?", Choices: []string{"Children", "Childs", "Childes"}, Answer: "Children"},
				}},
			{ID: "3-2", Grade: Grade3, NodeIndex: 2, Title: "Waterfall Multiply", Subject: "math", Emoji: "✖️", EggsReward: 3,
				Challenges: []Challenge{
					{Prompt: "7 × 8 = ?", Choices: []string{"56", "54", "48"}, Answer: "56"},
					{Prompt: "63 ÷ 9 = ?", Choices: []string{"7", "6", "8"}, Answer: "7"},
					{Prompt: "1/2 is equal to…", Choices: []string{"2/4", "1/3", "3/4"}, Answer: "2/4"},
				}},
			{ID: "3-3", Grade: Grade3, NodeIndex: 3, Title: "Story Gems", Subject: "english", Emoji: "📜", EggsReward: 3,
				Challenges: []Challenge{
					{Prompt: "Part of speech: 'quickly'", Choices: []string{"Adverb", "Noun", "Pronoun"}, Answer: "Adverb"},
					{Prompt: "I ___ a funny book yesterday.", Choices: []string{"read", "red", "reed"}, Answer: "read"},
					{Prompt: "Main idea of a paragraph is…", Choices: []string{"The central point", "The last word", "A rhyme"}, Answer: "The central point"},
				}},
		},
	},
	{
		Grade: Grade4, Name: "Sky Mesa (Gr 4)", Color: "#a855f7", Emoji: "🏔️",
		Lessons: []Lesson{
			{ID: "4-1", Grade: Grade4, NodeIndex: 1, Title: "Figurative Cliffs", Subject: "english", Emoji: "🦅", EggsReward: 3,
				Challenges: []Challenge{
					{Prompt: "'Fast as a cheetah' is a…", Choices: []string{"Simile", "Metaphor", "Idiom"}, Answer: "Simile"},
					{Prompt: "'___ dog is playful.' (belongs to them)", Choices: []string{"Their", "There", "They're"}, Answer: "Their"},
					{Prompt: "Suffix '-less' means…", Choices: []string{"Without", "Full of", "Again"}, Answer: "Without"},
				}},
			{ID: "4-2", Grade: Grade4, NodeIndex: 2, Title: "Decimal Bridges", Subject: "math", Emoji: "📐", EggsReward: 3,
				Challenges: []Challenge{
					{Prompt: "2.3 + 1.8 = ?", Choices: []string{"4.1", "3.11", "4.2"}, Answer: "4.1"},
					{Prompt: "14 × 6 = ?", Choices: []string{"84", "74", "96"}, Answer: "84"},
					{Prompt: "Perimeter of 9 × 4 rectangle?", Choices: []string{"26", "36", "13"}, Answer: "26"},
				}},
			{ID: "4-3", Grade: Grade4, NodeIndex: 3, Title: "Canyon Comprehension", Subject: "english", Emoji: "📚", EggsReward: 4,
				Challenges: []Challenge{
					{Prompt: "'Because the trail was muddy, we wore boots.' What is the cause?", Choices: []string{"Muddy trail", "Wearing boots", "Late lunch"}, Answer: "Muddy trail"},
					{Prompt: "Preposition in 'The bird perched on the branch.'", Choices: []string{"on", "bird", "branch"}, Answer: "on"},
					{Prompt: "Idiom 'break a leg' means…", Choices: []string{"Good luck", "Run fast", "Sit down"}, Answer: "Good luck"},
				}},
		},
	},
	{
		Grade: Grade5, Name: "Dragon Peak (Gr 5)", Color: "#ec4899", Emoji: "🌋",
		Lessons: []Lesson{
			{ID: "5-1", Grade: Grade5, NodeIndex: 1, Title: "Root Summit", Subject: "english", Emoji: "🏺", EggsReward: 4,
				Challenges: []Challenge{
					{Prompt: "Root 'tele' means…", Choices: []string{"Far / distant", "Close", "Heavy"}, Answer: "Far / distant"},
					{Prompt: "Root 'chron' means…", Choices: []string{"Time", "Light", "Sound"}, Answer: "Time"},
					{Prompt: "Antonym of SCARCE?", Choices: []string{"Abundant", "Rare", "Fragile"}, Answer: "Abundant"},
				}},
			{ID: "5-2", Grade: Grade5, NodeIndex: 2, Title: "Peak Algebra & Ops", Subject: "math", Emoji: "⚡", EggsReward: 4,
				Challenges: []Challenge{
					{Prompt: "(4 + 6) × 3 − 5 = ?", Choices: []string{"25", "17", "29"}, Answer: "25"},
					{Prompt: "2/5 + 1/5 = ?", Choices: []string{"3/5", "3/10", "2/10"}, Answer: "3/5"},
					{Prompt: "If 3x = 27, x = ?", Choices: []string{"9", "6", "8"}, Answer: "9"},
				}},
			{ID: "5-3", Grade: Grade5, NodeIndex: 3, Title: "Dragon's Riddle", Subject: "mixed", Emoji: "🐉", EggsReward: 5,
				Challenges: []Challenge{
					{Prompt: "'Her smile was sunshine.' is a…", Choices: []string{"Metaphor", "Simile", "Adjective"}, Answer: "Metaphor"},
					{Prompt: "Volume of 5 × 4 × 3 box?", Choices: []string{"60", "12", "47"}, Answer: "60"},
					{Prompt: "Hard study will ___ your grade.", Choices: []string{"affect", "effect", "defect"}, Answer: "affect"},
				}},
		},
	},
}

func ListIslands() []Island        { return islands }
func ListPets() []Pet              { return pets }
func ListCabinItems() []CabinItem  { return cabinItems }

func GetLesson(id string) (Lesson, bool) {
	for _, isl := range islands {
		for _, l := range isl.Lessons {
			if l.ID == id {
				return l, true
			}
		}
	}
	return Lesson{}, false
}

func GetPet(id string) (Pet, bool) {
	for _, p := range pets {
		if p.ID == id {
			return p, true
		}
	}
	return Pet{}, false
}

func GetCabinItem(id string) (CabinItem, bool) {
	for _, c := range cabinItems {
		if c.ID == id {
			return c, true
		}
	}
	return CabinItem{}, false
}
