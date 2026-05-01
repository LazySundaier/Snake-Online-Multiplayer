package game

import "time"

type Direction struct {
	X int `json:"x"`
	Y int `json:"y"`
}

type Position struct {
	X int `json:"x"`
	Y int `json:"y"`
}

type Snake struct {
	ID            string     `json:"id"`
	Name          string     `json:"name"`
	Color         string     `json:"color"`
	Body          []Position `json:"body"`
	Direction     Direction  `json:"direction"`
	Score         int        `json:"score"`
	Alive         bool       `json:"alive"`
	Speed         int        `json:"speed"`
	InputReceived bool       `json:"inputReceived"`
	Kills         int        `json:"kills"`
}

type FoodType string

const (
	FoodNormal FoodType = "normal"
	FoodSpeed  FoodType = "speed"
	FoodSlow   FoodType = "slow"
)

type Food struct {
	X         int      `json:"x"`
	Y         int      `json:"y"`
	Type      FoodType `json:"type"`
	SpawnTime int64    `json:"spawnTime"`
}

type Obstacle struct {
	X int `json:"x"`
	Y int `json:"y"`
}

type GameMode string

const (
	ModeSurvival GameMode = "survival"
	ModeCoop     GameMode = "coop"
	ModeBattle   GameMode = "battle"
)

type GameSettings struct {
	Mode       GameMode `json:"mode"`
	MaxPlayers int      `json:"maxPlayers"`
	MapSize    int      `json:"mapSize"`
	Speed      string   `json:"speed"`    // slow, medium, fast
	Duration   int      `json:"duration"` // 分钟，仅合作模式
}

type GameState struct {
	Snakes    []Snake        `json:"snakes"`
	Food      []Food         `json:"food"`
	Obstacles []Obstacle     `json:"obstacles"`
	Status    string         `json:"status"` // waiting, playing, finished
	StartTime time.Time      `json:"startTime"`
	TimeLeft  int            `json:"timeLeft"` // 秒
	Scores    map[string]int `json:"scores"`   // 合作模式团队分数
}

type PlayerRank struct {
	PlayerID string `json:"playerId"`
	Name     string `json:"name"`
	Score    int    `json:"score"`
	Alive    bool   `json:"alive"`
	Kills    int    `json:"kills"`
	Rank     int    `json:"rank"`
}
