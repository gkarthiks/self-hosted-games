package munchmath

var worlds = []World{
	{
		ID:          WorldAddition,
		Name:        "Meadow Munch",
		Subtitle:    "Addition",
		Description: "Combine proportional number blocks to match the pressure plate and open the gate.",
		ThemeColor:  "#10b981",
		LevelCount:  10,
		XPPerLevel:  10,
	},
	{
		ID:          WorldSubtraction,
		Name:        "Cavern Balance",
		Subtitle:    "Subtraction & Counter-Weights",
		Description: "Mix heavy positive blocks with anti-gravity negative blocks to hit the exact weight.",
		ThemeColor:  "#38bdf8",
		LevelCount:  10,
		XPPerLevel:  15,
	},
	{
		ID:          WorldMultiplication,
		Name:        "Factory Stacks",
		Subtitle:    "Multiplication",
		Description: "Use grouped factor blocks (like 2×3) and single units to unlock heavy factory gates.",
		ThemeColor:  "#f59e0b",
		LevelCount:  10,
		XPPerLevel:  20,
	},
	{
		ID:          WorldFractions,
		Name:        "Crystal Splits",
		Subtitle:    "Fractions",
		Description: "Piece together fractional blocks (1/2, 1/3, 1/4, 1/6) to fill the crystal tray.",
		ThemeColor:  "#a855f7",
		LevelCount:  10,
		XPPerLevel:  25,
	},
}

func ListWorlds() []World {
	out := make([]World, len(worlds))
	copy(out, worlds)
	return out
}

func GetWorld(id WorldID) (*World, bool) {
	for i := range worlds {
		if worlds[i].ID == id {
			w := worlds[i]
			return &w, true
		}
	}
	return nil, false
}
