package starsprout

var activities = []Activity{
	// Pre-K
	{
		ID: "prek-abc-sounds", Grade: GradePreK, Kind: KindPhonics,
		Title: "Sunny Letter Sounds", Subtitle: "Tap & hear A, B, C, D",
		Emoji: "🌱", Color: "#10b981", FlowerEmoji: "🌼",
		Steps: []Step{
			{Title: "Letter A", Visual: "🍎", Text: "A says /a/ like Apple!", Speak: "A says ah, like apple.", Choices: []string{"A", "B", "C"}, Answer: "A", Hint: "Tap the letter A!"},
			{Title: "Letter B", Visual: "🐻", Text: "B says /b/ like Bear!", Speak: "B says buh, like bear.", Choices: []string{"B", "D", "A"}, Answer: "B", Hint: "Tap the letter B!"},
			{Title: "Letter C", Visual: "🐱", Text: "C says /k/ like Cat!", Speak: "C says kuh, like cat.", Choices: []string{"C", "S", "B"}, Answer: "C", Hint: "Tap the letter C!"},
			{Title: "Letter S", Visual: "☀️", Text: "S says /s/ like Sun!", Speak: "S says sss, like sun.", Choices: []string{"S", "M", "A"}, Answer: "S", Hint: "Tap the letter S!"},
		},
	},
	{
		ID: "prek-story-pip", Grade: GradePreK, Kind: KindStory,
		Title: "Pip's Little Leaf", Subtitle: "Gentle picture read-along",
		Emoji: "📖", Color: "#f59e0b", FlowerEmoji: "🌻",
		Steps: []Step{
			{Title: "Page 1", Visual: "🐞🍃", Text: "Pip the red bug found a soft green leaf.", Speak: "Pip the red bug found a soft green leaf."},
			{Title: "Page 2", Visual: "💧🍃", Text: "One tiny drop rolled down the leaf. Plip!", Speak: "One tiny drop rolled down the leaf. Plip!"},
			{Title: "Page 3", Visual: "🐞😴", Text: "Pip smiled and took a cozy nap under the leaf.", Speak: "Pip smiled and took a cozy nap under the leaf."},
			{Title: "Check In", Visual: "🐞", Text: "What color was Pip the bug?", Speak: "What color was Pip the bug?", Choices: []string{"Red", "Blue", "Purple"}, Answer: "Red"},
		},
	},
	{
		ID: "prek-math-dots", Grade: GradePreK, Kind: KindMath,
		Title: "Firefly Counting", Subtitle: "Count gently up to 5",
		Emoji: "✨", Color: "#06b6d4", FlowerEmoji: "🌷",
		Steps: []Step{
			{Title: "Count 1", Visual: "✨ ✨", Text: "How many fireflies glow in the jar?", Speak: "How many fireflies glow in the jar?", Choices: []string{"2", "4", "1"}, Answer: "2"},
			{Title: "Count 2", Visual: "🌸 🌸 🌸 🌸", Text: "Count the soft petals!", Speak: "Count the soft petals.", Choices: []string{"3", "4", "5"}, Answer: "4"},
			{Title: "Count 3", Visual: "🍓 🍓 🍓 🍓 🍓", Text: "Count the sweet berries!", Speak: "Count the sweet berries.", Choices: []string{"5", "2", "3"}, Answer: "5"},
		},
	},

	// Kindergarten
	{
		ID: "k-cvc-blend", Grade: GradeK, Kind: KindPhonics,
		Title: "Sound Blend Pond", Subtitle: "Short vowel CVC words",
		Emoji: "🐸", Color: "#10b981", FlowerEmoji: "🪷",
		Steps: []Step{
			{Title: "Blend 1", Visual: "c · a · t 🐱", Text: "Blend the sounds together: /c/ /a/ /t/", Speak: "c, a, t. Which word is that?", Choices: []string{"cat", "cut", "cot"}, Answer: "cat"},
			{Title: "Blend 2", Visual: "d · o · g 🐶", Text: "Blend: /d/ /o/ /g/", Speak: "d, o, g. Which word is that?", Choices: []string{"dog", "dig", "dug"}, Answer: "dog"},
			{Title: "Blend 3", Visual: "s · u · n ☀️", Text: "Blend: /s/ /u/ /n/", Speak: "s, u, n. Which word is that?", Choices: []string{"sun", "sin", "sad"}, Answer: "sun"},
			{Title: "Blend 4", Visual: "h · e · n 🐔", Text: "Blend: /h/ /e/ /n/", Speak: "h, e, n. Which word is that?", Choices: []string{"hen", "hat", "hop"}, Answer: "hen"},
		},
	},
	{
		ID: "k-story-duck", Grade: GradeK, Kind: KindStory,
		Title: "The Warm Hat", Subtitle: "Short read-along story",
		Emoji: "📖", Color: "#f59e0b", FlowerEmoji: "🌼",
		Steps: []Step{
			{Title: "Page 1", Visual: "🦆🧣", Text: "Sam the duck felt a cool wind on the pond.", Speak: "Sam the duck felt a cool wind on the pond."},
			{Title: "Page 2", Visual: "🐑🧶", Text: "Meg the sheep gave him a soft red hat.", Speak: "Meg the sheep gave him a soft red hat."},
			{Title: "Page 3", Visual: "🦆❤️", Text: "Sam was warm and said, 'Thank you, Meg!'", Speak: "Sam was warm and said, Thank you, Meg!"},
			{Title: "Check In", Visual: "🧶", Text: "Who gave Sam the warm red hat?", Speak: "Who gave Sam the warm red hat?", Choices: []string{"Meg the sheep", "Tim the cat", "Ben the frog"}, Answer: "Meg the sheep"},
		},
	},
	{
		ID: "k-math-bonds", Grade: GradeK, Kind: KindMath,
		Title: "Ten-Frame Friends", Subtitle: "Friendly ways to make 10",
		Emoji: "🔢", Color: "#06b6d4", FlowerEmoji: "🌺",
		Steps: []Step{
			{Title: "Make 10", Visual: "●●●●● ●●○○○", Text: "7 dots are lit. How many more make 10?", Speak: "Seven dots are lit. How many more make ten?", Choices: []string{"3", "2", "4"}, Answer: "3"},
			{Title: "Make 10", Visual: "●●●●● ○○○○○", Text: "5 dots are lit. How many more make 10?", Speak: "Five dots are lit. How many more make ten?", Choices: []string{"5", "4", "6"}, Answer: "5"},
			{Title: "Make 10", Visual: "●●●●● ●●●●○", Text: "9 dots are lit. How many more make 10?", Speak: "Nine dots are lit. How many more make ten?", Choices: []string{"1", "2", "3"}, Answer: "1"},
		},
	},

	// Grade 1
	{
		ID: "1-digraphs", Grade: Grade1, Kind: KindPhonics,
		Title: "Digraph Lanterns", Subtitle: "sh, ch, th, wh team sounds",
		Emoji: "🏮", Color: "#10b981", FlowerEmoji: "🌹",
		Steps: []Step{
			{Title: "Team sh", Visual: "🐚", Text: "Which team starts the word __ell?", Speak: "Which sound team starts the word shell?", Choices: []string{"sh", "ch", "th"}, Answer: "sh"},
			{Title: "Team ch", Visual: "🧀", Text: "Which team starts the word __eese?", Speak: "Which sound team starts the word cheese?", Choices: []string{"ch", "wh", "sh"}, Answer: "ch"},
			{Title: "Team th", Visual: "👍", Text: "Which team starts the word __umb?", Speak: "Which sound team starts the word thumb?", Choices: []string{"th", "sh", "ch"}, Answer: "th"},
		},
	},
	{
		ID: "1-story-kite", Grade: Grade1, Kind: KindStory,
		Title: "Milo's Paper Kite", Subtitle: "Kindness & teamwork story",
		Emoji: "📖", Color: "#f59e0b", FlowerEmoji: "🌻",
		Steps: []Step{
			{Title: "Page 1", Visual: "🪁", Text: "Milo folded a bright blue kite from thick paper and string.", Speak: "Milo folded a bright blue kite from thick paper and string."},
			{Title: "Page 2", Visual: "🌳", Text: "The breeze lifted it up, then snagged the tail on a low branch.", Speak: "The breeze lifted it up, then snagged the tail on a low branch."},
			{Title: "Page 3", Visual: "👧🤝👦", Text: "His sister Nora gently lifted him up so he could untie the string, and they flew it together!", Speak: "His sister Nora gently lifted him up so he could untie the string, and they flew it together!"},
			{Title: "Check In", Visual: "🪁", Text: "Where did Milo's kite get stuck?", Speak: "Where did Milo's kite get stuck?", Choices: []string{"A low branch", "A puddle", "The roof"}, Answer: "A low branch"},
		},
	},
	{
		ID: "1-math-doubles", Grade: Grade1, Kind: KindMath,
		Title: "Garden Doubles", Subtitle: "Doubles & near-doubles to 20",
		Emoji: "🦋", Color: "#06b6d4", FlowerEmoji: "🌷",
		Steps: []Step{
			{Title: "Double 6", Visual: "🦋×6  +  🦋×6", Text: "6 + 6 = ?", Speak: "What is six plus six?", Choices: []string{"12", "11", "14"}, Answer: "12"},
			{Title: "Near Double", Visual: "7 + 8", Text: "Hint: 7 + 7 is 14, add 1 more!", Speak: "What is seven plus eight?", Choices: []string{"15", "13", "16"}, Answer: "15"},
			{Title: "Make 20", Visual: "13 + ?", Text: "What goes with 13 to make 20?", Speak: "What goes with thirteen to make twenty?", Choices: []string{"7", "6", "8"}, Answer: "7"},
		},
	},

	// Grade 2
	{
		ID: "2-vowel-teams", Grade: Grade2, Kind: KindPhonics,
		Title: "Vowel Team Bridge", Subtitle: "ea, oa, ai & silent-e",
		Emoji: "🌈", Color: "#10b981", FlowerEmoji: "💐",
		Steps: []Step{
			{Title: "Team oa", Visual: "⛵", Text: "Spell the long-o word: b__t", Speak: "Which vowel team completes boat?", Choices: []string{"oa", "ea", "ai"}, Answer: "oa"},
			{Title: "Team ai", Visual: "🌧️", Text: "Spell the long-a word: r__n", Speak: "Which vowel team completes rain?", Choices: []string{"ai", "oa", "oo"}, Answer: "ai"},
			{Title: "Silent e", Visual: "cape vs cap", Text: "Adding silent 'e' to 'hop' makes…", Speak: "Adding silent e to hop makes which word?", Choices: []string{"hope", "hopped", "hoop"}, Answer: "hope"},
		},
	},
	{
		ID: "2-story-lantern", Grade: Grade2, Kind: KindStory,
		Title: "The Lost Firefly", Subtitle: "Sequencing & empathy",
		Emoji: "📖", Color: "#f59e0b", FlowerEmoji: "🌼",
		Steps: []Step{
			{Title: "Page 1", Visual: "🌃✨", Text: "Luma the firefly fluttered too far from the meadow during a summer shower.", Speak: "Luma the firefly fluttered too far from the meadow during a summer shower."},
			{Title: "Page 2", Visual: "🐢", Text: "A quiet turtle offered her shell as an umbrella until the rain cleared.", Speak: "A quiet turtle offered her shell as an umbrella until the rain cleared."},
			{Title: "Page 3", Visual: "✨🏠", Text: "When the stars came out, Luma blinked three times to guide her friends back to the meadow.", Speak: "When the stars came out, Luma blinked three times to guide her friends back to the meadow."},
			{Title: "Check In", Visual: "🐢", Text: "How did the turtle help Luma?", Speak: "How did the turtle help Luma?", Choices: []string{"Offered shelter from rain", "Gave her berries", "Drew a map"}, Answer: "Offered shelter from rain"},
		},
	},
	{
		ID: "2-math-place", Grade: Grade2, Kind: KindMath,
		Title: "Place Value Seeds", Subtitle: "Hundreds, tens & ones",
		Emoji: "🌾", Color: "#06b6d4", FlowerEmoji: "🌻",
		Steps: []Step{
			{Title: "Build It", Visual: "2 hundreds · 4 tens · 7 ones", Text: "What number is built?", Speak: "What number is two hundreds, four tens, and seven ones?", Choices: []string{"247", "274", "427"}, Answer: "247"},
			{Title: "Add Tens", Visual: "56 + 30", Text: "Add 3 tens to 56!", Speak: "What is fifty six plus thirty?", Choices: []string{"86", "59", "76"}, Answer: "86"},
			{Title: "Equal Groups", Visual: "🧺3  🧺3  🧺3  🧺3", Text: "4 baskets of 3 apples = ?", Speak: "Four baskets of three apples equals how many?", Choices: []string{"12", "7", "15"}, Answer: "12"},
		},
	},

	// Grade 3
	{
		ID: "3-prefix-garden", Grade: Grade3, Kind: KindPhonics,
		Title: "Prefix Greenhouse", Subtitle: "un-, re-, pre-, dis-",
		Emoji: "🪴", Color: "#10b981", FlowerEmoji: "🌺",
		Steps: []Step{
			{Title: "re-", Visual: "build → rebuild", Text: "What does 'rebuild' mean?", Speak: "What does rebuild mean?", Choices: []string{"Build again", "Stop building", "Build softly"}, Answer: "Build again"},
			{Title: "dis-", Visual: "agree → disagree", Text: "What does 'disagree' mean?", Speak: "What does disagree mean?", Choices: []string{"Not agree", "Agree twice", "Agree early"}, Answer: "Not agree"},
			{Title: "pre-", Visual: "view → preview", Text: "What does 'preview' mean?", Speak: "What does preview mean?", Choices: []string{"See before", "See after", "Hide away"}, Answer: "See before"},
		},
	},
	{
		ID: "3-story-clock", Grade: Grade3, Kind: KindStory,
		Title: "The Rooftop Telescope", Subtitle: "Main idea & inference",
		Emoji: "📖", Color: "#f59e0b", FlowerEmoji: "🌸",
		Steps: []Step{
			{Title: "Page 1", Visual: "🔭", Text: "Maya saved her allowance for months to fix the dusty brass telescope in her grandma's attic.", Speak: "Maya saved her allowance for months to fix the dusty brass telescope in her grandma's attic."},
			{Title: "Page 2", Visual: "🌙", Text: "On a crisp autumn night, she carried it to the rooftop and slowly turned the focus dial until Saturn's rings appeared.", Speak: "On a crisp autumn night, she carried it to the rooftop and slowly turned the focus dial until Saturn's rings appeared."},
			{Title: "Page 3", Visual: "👵👧", Text: "Grandma gasped softly: 'I saw those exact rings when I was nine.'", Speak: "Grandma gasped softly: I saw those exact rings when I was nine."},
			{Title: "Check In", Visual: "🪐", Text: "What best describes Maya in this story?", Speak: "What best describes Maya in this story?", Choices: []string{"Patient and curious", "Impatient and careless", "Forgetful"}, Answer: "Patient and curious"},
		},
	},
	{
		ID: "3-math-frac", Grade: Grade3, Kind: KindMath,
		Title: "Fraction Garden Beds", Subtitle: "Visual fractions & arrays",
		Emoji: "🥕", Color: "#06b6d4", FlowerEmoji: "🌷",
		Steps: []Step{
			{Title: "Unit Share", Visual: "🟩 🟩 ⬜ ⬜", Text: "What fraction of the garden is planted?", Speak: "Two out of four beds are planted. What fraction is that?", Choices: []string{"1/2", "1/4", "3/4"}, Answer: "1/2"},
			{Title: "Array", Visual: "6 rows × 7 tulips", Text: "6 × 7 = ?", Speak: "What is six times seven?", Choices: []string{"42", "36", "48"}, Answer: "42"},
			{Title: "Share Equally", Visual: "24 seeds ÷ 4 pots", Text: "How many seeds in each pot?", Speak: "Twenty four seeds divided among four pots.", Choices: []string{"6", "5", "8"}, Answer: "6"},
		},
	},

	// Grade 4
	{
		ID: "4-figurative", Grade: Grade4, Kind: KindPhonics,
		Title: "Lantern Language", Subtitle: "Similes, metaphors & idioms",
		Emoji: "✨", Color: "#10b981", FlowerEmoji: "🌹",
		Steps: []Step{
			{Title: "Simile", Visual: "🌙", Text: "'The lake shone like silver.' This is a…", Speak: "The lake shone like silver. What figurative language is that?", Choices: []string{"Simile", "Metaphor", "Fact"}, Answer: "Simile"},
			{Title: "Metaphor", Visual: "🌨️", Text: "'Snow was a quiet blanket.' This is a…", Speak: "Snow was a quiet blanket. What figurative language is that?", Choices: []string{"Metaphor", "Simile", "Pronoun"}, Answer: "Metaphor"},
			{Title: "Idiom", Visual: "🌧️", Text: "'Under the weather' means…", Speak: "What does under the weather mean?", Choices: []string{"Feeling sick", "Holding an umbrella", "Playing outside"}, Answer: "Feeling sick"},
		},
	},
	{
		ID: "4-story-bridge", Grade: Grade4, Kind: KindStory,
		Title: "The Cedar Bridge", Subtitle: "Cause & effect reading",
		Emoji: "📖", Color: "#f59e0b", FlowerEmoji: "🌻",
		Steps: []Step{
			{Title: "Page 1", Visual: "🌊🌉", Text: "After spring snowmelt swelled the creek, the old stepping stones vanished under rushing water.", Speak: "After spring snowmelt swelled the creek, the old stepping stones vanished under rushing water."},
			{Title: "Page 2", Visual: "🪵", Text: "Instead of complaining, the neighborhood kids sketched a sturdy cedar arch and asked the local carpenter to check their angles.", Speak: "Instead of complaining, the neighborhood kids sketched a sturdy cedar arch and asked the local carpenter to check their angles."},
			{Title: "Check In", Visual: "🌉", Text: "Why did the kids build a cedar bridge?", Speak: "Why did the kids build a cedar bridge?", Choices: []string{"Snowmelt covered the stepping stones", "They lost their bikes", "Winter started early"}, Answer: "Snowmelt covered the stepping stones"},
		},
	},
	{
		ID: "4-math-dec", Grade: Grade4, Kind: KindMath,
		Title: "Dewdrop Decimals", Subtitle: "Tenths, factors & perimeter",
		Emoji: "💧", Color: "#06b6d4", FlowerEmoji: "🪻",
		Steps: []Step{
			{Title: "Decimal Sum", Visual: "1.4 + 0.8", Text: "1.4 + 0.8 = ?", Speak: "One point four plus zero point eight.", Choices: []string{"2.2", "1.12", "2.4"}, Answer: "2.2"},
			{Title: "Prime Check", Visual: "11, 12, 15", Text: "Which of these is a PRIME number?", Speak: "Which number is prime: eleven, twelve, or fifteen?", Choices: []string{"11", "12", "15"}, Answer: "11"},
			{Title: "Perimeter", Visual: "Rectangle 8m × 5m", Text: "Distance all the way around?", Speak: "Perimeter of an eight by five rectangle.", Choices: []string{"26m", "40m", "13m"}, Answer: "26m"},
		},
	},

	// Grade 5
	{
		ID: "5-roots", Grade: Grade5, Kind: KindPhonics,
		Title: "Greek & Latin Roots", Subtitle: "Unlock big words effortlessly",
		Emoji: "🌿", Color: "#10b981", FlowerEmoji: "🌸",
		Steps: []Step{
			{Title: "Root: bio", Visual: "biology · biography", Text: "The root 'bio' means…", Speak: "What does the root bio mean?", Choices: []string{"Life", "Stone", "Sound"}, Answer: "Life"},
			{Title: "Root: geo", Visual: "geology · geography", Text: "The root 'geo' means…", Speak: "What does the root geo mean?", Choices: []string{"Earth", "Star", "Speed"}, Answer: "Earth"},
			{Title: "Root: graph", Visual: "autograph · telegraph", Text: "The root 'graph' means…", Speak: "What does the root graph mean?", Choices: []string{"Write / draw", "Hear", "Carry"}, Answer: "Write / draw"},
		},
	},
	{
		ID: "5-story-tide", Grade: Grade5, Kind: KindStory,
		Title: "Charting the Tide Pool", Subtitle: "Theme & evidence reading",
		Emoji: "📖", Color: "#f59e0b", FlowerEmoji: "🪷",
		Steps: []Step{
			{Title: "Page 1", Visual: "🦀🌊", Text: "Every Saturday, Leo sketched the tide pool at low tide, carefully recording water temperature and where each sea star rested.", Speak: "Every Saturday, Leo sketched the tide pool at low tide, carefully recording water temperature and where each sea star rested."},
			{Title: "Page 2", Visual: "📓", Text: "When a coastal biologist visited the school, she noticed Leo's notebook showed the pool stayed cooler beneath the kelp—and invited him to help with the summer survey.", Speak: "When a coastal biologist visited the school, she noticed Leo's notebook showed the pool stayed cooler beneath the kelp—and invited him to help with the summer survey."},
			{Title: "Check In", Visual: "📓", Text: "What theme fits this story best?", Speak: "What theme fits this story best?", Choices: []string{"Careful observation opens doors", "Luck solves everything", "Nature never changes"}, Answer: "Careful observation opens doors"},
		},
	},
	{
		ID: "5-math-ops", Grade: Grade5, Kind: KindMath,
		Title: "Starlight Fractions & Ops", Subtitle: "Order of ops, volume & fractions",
		Emoji: "🌟", Color: "#06b6d4", FlowerEmoji: "🌼",
		Steps: []Step{
			{Title: "Order of Ops", Visual: "(3 + 5) × 4 − 2", Text: "Evaluate step by step!", Speak: "Parentheses first: three plus five, times four, minus two.", Choices: []string{"30", "21", "28"}, Answer: "30"},
			{Title: "Unlike Fractions", Visual: "1/2 + 1/4", Text: "Combine using fourths!", Speak: "What is one half plus one fourth?", Choices: []string{"3/4", "2/6", "1/6"}, Answer: "3/4"},
			{Title: "Volume", Visual: "Box: 4 × 3 × 2", Text: "Volume in cubic units?", Speak: "Volume of a four by three by two box.", Choices: []string{"24", "9", "14"}, Answer: "24"},
		},
	},
}

func ListSummaries(grade Grade) []ActivitySummary {
	out := make([]ActivitySummary, 0)
	for _, a := range activities {
		if grade != "" && a.Grade != grade {
			continue
		}
		out = append(out, ActivitySummary{
			ID: a.ID, Grade: a.Grade, Kind: a.Kind,
			Title: a.Title, Subtitle: a.Subtitle,
			Emoji: a.Emoji, Color: a.Color, FlowerEmoji: a.FlowerEmoji,
			StepCount: len(a.Steps),
		})
	}
	return out
}

func GetActivity(id string) (Activity, bool) {
	for _, a := range activities {
		if a.ID == id {
			return a, true
		}
	}
	return Activity{}, false
}
