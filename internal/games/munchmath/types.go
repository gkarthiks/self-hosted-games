package munchmath

import "errors"

var (
	ErrWorldNotFound = errors.New("world not found")
	ErrInvalidLevel  = errors.New("level number must be between 1 and 20")
)

type WorldID string

const (
	WorldAddition       WorldID = "meadow-munch"
	WorldSubtraction    WorldID = "cavern-balance"
	WorldMultiplication WorldID = "factory-stacks"
	WorldFractions      WorldID = "crystal-splits"
)

type World struct {
	ID          WorldID `json:"id"`
	Name        string  `json:"name"`
	Subtitle    string  `json:"subtitle"`
	Description string  `json:"description"`
	ThemeColor  string  `json:"themeColor"`
	LevelCount  int     `json:"levelCount"`
	XPPerLevel  int     `json:"xpPerLevel"`
}

type Rect struct {
	X int `json:"x"`
	Y int `json:"y"`
	W int `json:"w"`
	H int `json:"h"`
}

type Point struct {
	X int `json:"x"`
	Y int `json:"y"`
}

type Block struct {
	ID         string  `json:"id"`
	Num        int     `json:"num"`        // numerator (can be negative in Subtraction world)
	Den        int     `json:"den"`        // denominator (1 for whole numbers)
	Label      string  `json:"label"`      // e.g. "2", "-3", "2×4", "1/2"
	Color      string  `json:"color"`      // hex fill color
	WidthUnits float64 `json:"widthUnits"` // proportional visual width
	Spawn      Point   `json:"spawn"`
	InSolution bool    `json:"-"`          // hidden from client; verified in tests
}

type Tray struct {
	Rect        Rect    `json:"rect"`
	TargetNum   int     `json:"targetNum"`
	TargetDen   int     `json:"targetDen"`
	TargetLabel string  `json:"targetLabel"`
	WidthUnits  float64 `json:"widthUnits"`
	MaxSlots    int     `json:"maxSlots"`
}

type Gate struct {
	Rect   Rect  `json:"rect"`
	Hinge  Point `json:"hinge"`
	WireTo Point `json:"wireTo"` // connection point from tray to gate
}

type Portal struct {
	Center Point `json:"center"`
	Radius int   `json:"radius"`
}

type Level struct {
	WorldID      WorldID `json:"worldId"`
	LevelNum     int     `json:"levelNum"`
	Seed         string  `json:"seed"`
	StageWidth   int     `json:"stageWidth"`
	StageHeight  int     `json:"stageHeight"`
	Hint         string  `json:"hint"`
	XPReward     int     `json:"xpReward"`
	Platforms    []Rect  `json:"platforms"`
	Tray         Tray    `json:"tray"`
	Gate         Gate    `json:"gate"`
	MonsterSpawn Point   `json:"monsterSpawn"`
	Portal       Portal  `json:"portal"`
	Blocks       []Block `json:"blocks"`
}

type TrayEval struct {
	Solved       bool   `json:"solved"`
	GateOpen     bool   `json:"gateOpen"`
	CurrentNum   int    `json:"currentNum"`
	CurrentDen   int    `json:"currentDen"`
	CurrentLabel string `json:"currentLabel"`
	Equation     string `json:"equation"`
}
