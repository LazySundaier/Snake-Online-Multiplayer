package game

import (
	"sort"
	"time"
)

type Game struct {
	snakes    []Snake
	teamScore int
	settings  GameSettings
	startTime time.Time
}

func NewGame(settings GameSettings) *Game {
	return &Game{
		snakes:    make([]Snake, 0),
		teamScore: 0,
		settings:  settings,
		startTime: time.Now(),
	}
}

func (g *Game) AddSnake(s Snake) {
	g.snakes = append(g.snakes, s)
}

func (g *Game) GetSnakes() []Snake {
	return g.snakes
}

func (g *Game) GetTeamScore() int {
	return g.teamScore
}

func (g *Game) GetSettings() GameSettings {
	return g.settings
}

type ModeHandler interface {
	OnPlayerDied(game *Game, playerID string, killerID string)
	OnFoodEaten(game *Game, playerID string, foodType FoodType)
	CheckGameEnd(game *Game) (bool, string)
	CalculateRankings(game *Game) []PlayerRank
}

type SurvivalMode struct{}

func (m *SurvivalMode) OnPlayerDied(game *Game, playerID string, killerID string) {
	for i, s := range game.snakes {
		if s.ID == playerID {
			game.snakes[i].Kill()
			break
		}
	}
}

func (m *SurvivalMode) OnFoodEaten(game *Game, playerID string, foodType FoodType) {
	for i, s := range game.snakes {
		if s.ID == playerID {
			score := 10
			if foodType == FoodSpeed {
				score = 20
			} else if foodType == FoodSlow {
				score = 15
			}
			game.snakes[i].AddScore(score)
			break
		}
	}
}

func (m *SurvivalMode) CheckGameEnd(game *Game) (bool, string) {
	aliveCount := 0
	var lastAlive string

	for _, s := range game.snakes {
		if s.Alive {
			aliveCount++
			lastAlive = s.ID
		}
	}

	if aliveCount <= 1 {
		return true, lastAlive
	}
	return false, ""
}

func (m *SurvivalMode) CalculateRankings(game *Game) []PlayerRank {
	rankings := make([]PlayerRank, len(game.snakes))
	for i, s := range game.snakes {
		rankings[i] = PlayerRank{
			PlayerID: s.ID,
			Name:     s.Name,
			Score:    s.Score,
			Alive:    s.Alive,
		}
	}

	sort.Slice(rankings, func(i, j int) bool {
		if rankings[i].Alive != rankings[j].Alive {
			return rankings[i].Alive
		}
		return rankings[i].Score > rankings[j].Score
	})

	for i := range rankings {
		rankings[i].Rank = i + 1
	}

	return rankings
}

type CoopMode struct {
	teamScore int
	startTime time.Time
	duration  int
}

func NewCoopMode(duration int) *CoopMode {
	return &CoopMode{
		teamScore: 0,
		startTime: time.Now(),
		duration:  duration,
	}
}

func (m *CoopMode) OnPlayerDied(game *Game, playerID string, killerID string) {
	for i, s := range game.snakes {
		if s.ID == playerID {
			penalty := s.Score * 30 / 100
			game.teamScore -= penalty
			game.snakes[i].Kill()
			break
		}
	}
}

func (m *CoopMode) OnFoodEaten(game *Game, playerID string, foodType FoodType) {
	score := 10
	if foodType == FoodSpeed {
		score = 20
	} else if foodType == FoodSlow {
		score = 15
	}
	game.teamScore += score

	for i, s := range game.snakes {
		if s.ID == playerID {
			game.snakes[i].AddScore(score)
			break
		}
	}
}

func (m *CoopMode) CheckGameEnd(game *Game) (bool, string) {
	allDead := true
	for _, s := range game.snakes {
		if s.Alive {
			allDead = false
			break
		}
	}

	if allDead {
		return true, "all_dead"
	}

	elapsed := time.Since(m.startTime).Seconds()
	if elapsed >= float64(m.duration*60) {
		return true, "time_up"
	}

	return false, ""
}

func (m *CoopMode) CalculateRankings(game *Game) []PlayerRank {
	rankings := make([]PlayerRank, len(game.snakes))
	for i, s := range game.snakes {
		rankings[i] = PlayerRank{
			PlayerID: s.ID,
			Name:     s.Name,
			Score:    game.teamScore,
			Alive:    s.Alive,
			Rank:     1,
		}
	}
	return rankings
}

type BattleMode struct{}

func (m *BattleMode) OnPlayerDied(game *Game, playerID string, killerID string) {
	if killerID != "" {
		for i, s := range game.snakes {
			if s.ID == killerID {
				game.snakes[i].AddScore(50)
				break
			}
		}
	}

	for i, s := range game.snakes {
		if s.ID == playerID {
			game.snakes[i].Kill()
			break
		}
	}
}

func (m *BattleMode) OnFoodEaten(game *Game, playerID string, foodType FoodType) {
	for i, s := range game.snakes {
		if s.ID == playerID {
			score := 10
			if foodType == FoodSpeed {
				score = 20
			} else if foodType == FoodSlow {
				score = 15
			}
			game.snakes[i].AddScore(score)
			break
		}
	}
}

func (m *BattleMode) CheckGameEnd(game *Game) (bool, string) {
	aliveCount := 0
	var lastAlive string

	for _, s := range game.snakes {
		if s.Alive {
			aliveCount++
			lastAlive = s.ID
		}
	}

	if aliveCount <= 1 {
		return true, lastAlive
	}
	return false, ""
}

func (m *BattleMode) CalculateRankings(game *Game) []PlayerRank {
	survival := &SurvivalMode{}
	return survival.CalculateRankings(game)
}
