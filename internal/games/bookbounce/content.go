package bookbounce

import (
	"fmt"
	"math/rand"
	"strconv"
	"time"
)

var books = []Book{
	{
		ID: "prek-boing-bear", Grade: GradePreK, Title: "Boing the Bear", Genre: "Picture Comic", CoverBg: "#0ea5e9", Emoji: "🐻",
		Panels: []BookPanel{
			{SceneEmoji: "🐻🎈", BgColor: "#1e3a5f", Caption: "Boing the bear found a big red balloon!", Speech: "Boing! Up it goes!"},
			{SceneEmoji: "🐻☁️", BgColor: "#312e81", Caption: "Boing bounced up to a fluffy white cloud.", Speech: "Hello, sky!"},
			{SceneEmoji: "🐻🛏️", BgColor: "#1e293b", Caption: "Then Boing bounced home for a happy snack.", Speech: "Yum, honey!"},
		},
		Quiz: []QuizQ{
			{Prompt: "What color was the balloon?", Choices: []string{"Red", "Green", "Black"}, Answer: "Red"},
			{Prompt: "Who is the main character?", Choices: []string{"Boing the bear", "Pip the fish", "Zip the cat"}, Answer: "Boing the bear"},
		},
	},
	{
		ID: "k-cat-hat-race", Grade: GradeK, Title: "The Runaway Hat", Genre: "Early Comic", CoverBg: "#10b981", Emoji: "🎩",
		Panels: []BookPanel{
			{SceneEmoji: "🌬️🎩", BgColor: "#064e3b", Caption: "A big gust blew Gus's blue hat down the hill.", Speech: "Come back, hat!"},
			{SceneEmoji: "🐸🎩", BgColor: "#065f46", Caption: "A silly frog caught it like a lily pad!", Speech: "Ribbit! Nice roof!"},
			{SceneEmoji: "👦🤝🐸", BgColor: "#047857", Caption: "Gus traded a leaf crown for his hat, and both laughed.", Speech: "Deal!"},
		},
		Quiz: []QuizQ{
			{Prompt: "What animal caught Gus's hat?", Choices: []string{"A frog", "A duck", "A bear"}, Answer: "A frog"},
			{Prompt: "What did Gus give the frog?", Choices: []string{"A leaf crown", "A shoe", "A kite"}, Answer: "A leaf crown"},
		},
	},
	{
		ID: "1-pizza-express", Grade: Grade1, Title: "Moon Pizza Express", Genre: "Silly Sci-Fi", CoverBg: "#f59e0b", Emoji: "🍕",
		Panels: []BookPanel{
			{SceneEmoji: "🚀🍕", BgColor: "#451a03", Caption: "Captain Zuzu fired up her rocket oven to deliver cheese pizza to the Moon.", Speech: "Hot pizza coming through!"},
			{SceneEmoji: "👽✨", BgColor: "#3b0764", Caption: "Three tiny aliens counted their moon coins: 5 + 5 = 10!", Speech: "Extra pepperoni, please!"},
			{SceneEmoji: "🌕🎉", BgColor: "#1e1b4b", Caption: "Everyone shared a slice while watching shooting stars.", Speech: "Best Friday ever!"},
		},
		Quiz: []QuizQ{
			{Prompt: "Where did Captain Zuzu deliver pizza?", Choices: []string{"The Moon", "The Desert", "The Ocean"}, Answer: "The Moon"},
			{Prompt: "How many moon coins did the aliens count?", Choices: []string{"10", "7", "12"}, Answer: "10"},
		},
	},
	{
		ID: "2-sock-detective", Grade: Grade2, Title: "Detective Odd Sock", Genre: "Mystery Comic", CoverBg: "#ec4899", Emoji: "🧦",
		Panels: []BookPanel{
			{SceneEmoji: "🔍🧦", BgColor: "#500724", Caption: "Every Tuesday, one striped sock vanished from the laundry basket.", Speech: "This calls for clues!"},
			{SceneEmoji: "🐶🧦", BgColor: "#4a044e", Caption: "Detective Mia spotted a trail of biscuit crumbs leading under the sofa.", Speech: "Aha! Paw prints!"},
			{SceneEmoji: "🐶💤", BgColor: "#1e293b", Caption: "Baxter the puppy had built a cozy fort out of all six missing socks!", Speech: "Case closed, buddy."},
		},
		Quiz: []QuizQ{
			{Prompt: "What clue led Mia to the sofa?", Choices: []string{"Biscuit crumbs", "Muddy boots", "Blue paint"}, Answer: "Biscuit crumbs"},
			{Prompt: "Why did Baxter take the socks?", Choices: []string{"To build a cozy fort", "To wash them", "To mail them"}, Answer: "To build a cozy fort"},
		},
	},
	{
		ID: "3-clockwork-owl", Grade: Grade3, Title: "The Clockwork Owl", Genre: "Adventure", CoverBg: "#8b5cf6", Emoji: "🦉",
		Panels: []BookPanel{
			{SceneEmoji: "🦉⚙️", BgColor: "#2e1065", Caption: "Behind the school library shelf, Ravi discovered a brass owl that ticked like a watch.", Speech: "Who wound me up?"},
			{SceneEmoji: "🗺️🗝️", BgColor: "#172554", Caption: "The owl unfolded a riddle map: 'Cross the hall of 7×6 steps to find the golden bookmark.'", Speech: "42 steps east!"},
			{SceneEmoji: "📖✨", BgColor: "#0f172a", Caption: "At step 42, a hidden reading nook glowed with lantern light and hundreds of comic books.", Speech: "Best secret club!"},
		},
		Quiz: []QuizQ{
			{Prompt: "How many steps did 7×6 tell Ravi to walk?", Choices: []string{"42", "36", "49"}, Answer: "42"},
			{Prompt: "What did Ravi discover at the end?", Choices: []string{"A hidden reading nook", "A cafeteria", "A gym"}, Answer: "A hidden reading nook"},
		},
	},
	{
		ID: "4-cloud-bakery", Grade: Grade4, Title: "Skybridge Bakery", Genre: "Fantasy Comic", CoverBg: "#06b6d4", Emoji: "🥐",
		Panels: []BookPanel{
			{SceneEmoji: "☁️🥐", BgColor: "#083344", Caption: "High above the fog, Tessa baked storm-puff croissants that floated if you added too much yeast.", Speech: "Grab the nets!"},
			{SceneEmoji: "⚡🍰", BgColor: "#1e1b4b", Caption: "When a wind gust scattered 24 trays evenly across 6 floating decks, Tessa stayed calm.", Speech: "4 trays per deck—steady!"},
			{SceneEmoji: "🌅☕", BgColor: "#451a03", Caption: "By sunrise, every sky-pilot in the fleet enjoyed a warm breakfast above the clouds.", Speech: "Order up!"},
		},
		Quiz: []QuizQ{
			{Prompt: "Why did Tessa's croissants float?", Choices: []string{"Too much yeast", "Frozen butter", "Too much salt"}, Answer: "Too much yeast"},
			{Prompt: "24 trays split across 6 decks equals?", Choices: []string{"4 per deck", "6 per deck", "3 per deck"}, Answer: "4 per deck"},
		},
	},
	{
		ID: "5-code-lighthouse", Grade: Grade5, Title: "Cipher of Bay 9", Genre: "Sci-Fi Mystery", CoverBg: "#6366f1", Emoji: "🗼",
		Panels: []BookPanel{
			{SceneEmoji: "🗼📡", BgColor: "#1e1b4b", Caption: "Every night at 9:15 PM, the abandoned lighthouse blinked primes: 2, 3, 5, 7, 11…", Speech: "That's no glitch!"},
			{SceneEmoji: "💻📓", BgColor: "#0f172a", Caption: "Elena and Kai mapped the pauses into letters: 'M-E-E-T  A-T  D-O-C-K'.", Speech: "It's an invitation!"},
			{SceneEmoji: "🔭🌌", BgColor: "#172554", Caption: "At the dock waited the town's retired astronomy club setting up a comet watch party for everyone.", Speech: "Next prime is 13!"},
		},
		Quiz: []QuizQ{
			{Prompt: "What pattern did the lighthouse blink?", Choices: []string{"Prime numbers", "Even numbers", "Squares"}, Answer: "Prime numbers"},
			{Prompt: "What is the next prime after 11?", Choices: []string{"13", "12", "15"}, Answer: "13"},
			{Prompt: "What was actually waiting at the dock?", Choices: []string{"A comet watch party", "A pirate ship", "A storm"}, Answer: "A comet watch party"},
		},
	},
}

func ValidGrade(g Grade) bool {
	for _, x := range AllGrades {
		if x == g {
			return true
		}
	}
	return false
}

func ListBooks(grade Grade) []BookSummary {
	out := []BookSummary{}
	for _, b := range books {
		if grade != "" && b.Grade != grade {
			continue
		}
		out = append(out, BookSummary{
			ID: b.ID, Grade: b.Grade, Title: b.Title, Genre: b.Genre,
			CoverBg: b.CoverBg, Emoji: b.Emoji, PanelCount: len(b.Panels),
		})
	}
	return out
}

func GetBook(id string) (Book, bool) {
	for _, b := range books {
		if b.ID == id {
			return b, true
		}
	}
	return Book{}, false
}

func BuildHopperRun(grade Grade, subject Subject) ([]HopperRound, error) {
	if !ValidGrade(grade) {
		return nil, fmt.Errorf("invalid grade")
	}
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	rounds := make([]HopperRound, 0, 10)
	for i := 0; i < 10; i++ {
		if subject == SubjectEnglish {
			rounds = append(rounds, genHopperEnglish(rng, grade, i))
		} else {
			rounds = append(rounds, genHopperMath(rng, grade, i))
		}
	}
	return rounds, nil
}

func genHopperMath(rng *rand.Rand, grade Grade, i int) HopperRound {
	var prompt string
	var ans int
	switch grade {
	case GradePreK:
		ans = rng.Intn(5) + 1
		prompt = "Catch " + strconv.Itoa(ans) + "!"
	case GradeK:
		a, b := rng.Intn(5)+1, rng.Intn(4)+1
		ans = a + b
		prompt = fmt.Sprintf("%d + %d", a, b)
	case Grade1:
		a, b := rng.Intn(10)+2, rng.Intn(8)+2
		ans = a + b
		prompt = fmt.Sprintf("%d + %d", a, b)
	case Grade2:
		if i%2 == 0 {
			a, b := rng.Intn(25)+15, rng.Intn(20)+5
			ans = a + b
			prompt = fmt.Sprintf("%d + %d", a, b)
		} else {
			a, b := rng.Intn(30)+30, rng.Intn(20)+5
			ans = a - b
			prompt = fmt.Sprintf("%d − %d", a, b)
		}
	case Grade3:
		a, b := rng.Intn(8)+2, rng.Intn(9)+2
		ans = a * b
		prompt = fmt.Sprintf("%d × %d", a, b)
	case Grade4:
		b := rng.Intn(8) + 2
		ans = rng.Intn(11) + 3
		prompt = fmt.Sprintf("%d ÷ %d", b*ans, b)
	default:
		a, b, c := rng.Intn(6)+2, rng.Intn(6)+2, rng.Intn(9)+1
		ans = a*b + c
		prompt = fmt.Sprintf("%d × %d + %d", a, b, c)
	}
	seen := map[int]bool{ans: true}
	lanes := []string{strconv.Itoa(ans)}
	for len(lanes) < 3 {
		cand := ans + rng.Intn(5) - 2
		if cand < 0 {
			cand = ans + rng.Intn(4) + 1
		}
		if !seen[cand] {
			seen[cand] = true
			lanes = append(lanes, strconv.Itoa(cand))
		}
	}
	rng.Shuffle(len(lanes), func(x, y int) { lanes[x], lanes[y] = lanes[y], lanes[x] })
	return HopperRound{Prompt: prompt, Answer: strconv.Itoa(ans), Lanes: lanes}
}

var hopperEng = map[Grade][]HopperRound{
	GradePreK: {{Prompt: "Starts with B?", Answer: "Ball", Lanes: []string{"Ball", "Cat", "Sun"}}, {Prompt: "Starts with C?", Answer: "Cat", Lanes: []string{"Cat", "Dog", "Hat"}}, {Prompt: "Starts with D?", Answer: "Dog", Lanes: []string{"Dog", "Pig", "Fox"}}, {Prompt: "Starts with S?", Answer: "Sun", Lanes: []string{"Sun", "Bug", "Map"}}},
	GradeK:    {{Prompt: "Rhymes with CAT", Answer: "Hat", Lanes: []string{"Hat", "Dog", "Cup"}}, {Prompt: "Rhymes with BUG", Answer: "Rug", Lanes: []string{"Rug", "Pen", "Fin"}}, {Prompt: "Rhymes with SUN", Answer: "Fun", Lanes: []string{"Fun", "Top", "Bag"}}, {Prompt: "Rhymes with MOP", Answer: "Hop", Lanes: []string{"Hop", "Bed", "Pig"}}},
	Grade1:    {{Prompt: "Opposite of UP", Answer: "Down", Lanes: []string{"Down", "Left", "Fast"}}, {Prompt: "Opposite of HOT", Answer: "Cold", Lanes: []string{"Cold", "Bright", "Big"}}, {Prompt: "Plural of DOG", Answer: "Dogs", Lanes: []string{"Dogs", "Doges", "Dogz"}}, {Prompt: "Right spelling?", Answer: "Friend", Lanes: []string{"Friend", "Freind", "Frend"}}},
	Grade2:    {{Prompt: "Synonym: HAPPY", Answer: "Joyful", Lanes: []string{"Joyful", "Sleepy", "Angry"}}, {Prompt: "Antonym: FULL", Answer: "Empty", Lanes: []string{"Empty", "Heavy", "Bright"}}, {Prompt: "Plural: BABY", Answer: "Babies", Lanes: []string{"Babies", "Babys", "Babes"}}, {Prompt: "Past of PLAY", Answer: "Played", Lanes: []string{"Played", "Plaid", "Playd"}}},
	Grade3:    {{Prompt: "Prefix 'not'", Answer: "un-", Lanes: []string{"un-", "re-", "pre-"}}, {Prompt: "Synonym: HUGE", Answer: "Giant", Lanes: []string{"Giant", "Tiny", "Soft"}}, {Prompt: "Plural: MOUSE", Answer: "Mice", Lanes: []string{"Mice", "Mouses", "Meese"}}, {Prompt: "Adverb?", Answer: "Softly", Lanes: []string{"Softly", "Chair", "Green"}}},
	Grade4:    {{Prompt: "Meaning: pre-", Answer: "Before", Lanes: []string{"Before", "After", "Again"}}, {Prompt: "Like the wind", Answer: "Simile", Lanes: []string{"Simile", "Noun", "Verb"}}, {Prompt: "___ house (they)", Answer: "Their", Lanes: []string{"Their", "There", "They're"}}, {Prompt: "Antonym: BRAVE", Answer: "Timid", Lanes: []string{"Timid", "Bold", "Strong"}}},
	Grade5:    {{Prompt: "Root: aqua", Answer: "Water", Lanes: []string{"Water", "Air", "Rock"}}, {Prompt: "Root: tele", Answer: "Far", Lanes: []string{"Far", "Near", "Loud"}}, {Prompt: "Time is a thief", Answer: "Metaphor", Lanes: []string{"Metaphor", "Simile", "Noun"}}, {Prompt: "Antonym: SCARCE", Answer: "Abundant", Lanes: []string{"Abundant", "Rare", "Small"}}},
}

func genHopperEnglish(rng *rand.Rand, grade Grade, i int) HopperRound {
	src := hopperEng[grade]
	base := src[(i+rng.Intn(len(src)))%len(src)]
	lanes := make([]string, len(base.Lanes))
	copy(lanes, base.Lanes)
	rng.Shuffle(len(lanes), func(x, y int) { lanes[x], lanes[y] = lanes[y], lanes[x] })
	return HopperRound{Prompt: base.Prompt, Answer: base.Answer, Lanes: lanes}
}
