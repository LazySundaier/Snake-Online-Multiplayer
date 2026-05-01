package game

import (
	"log"
	"math/rand"
	"sync"
	"time"
)

type Game struct {
	settings  GameSettings
	snakes    []*Snake
	food      []Food
	obstacles []Obstacle
	status    string
	startTime time.Time
	teamScore int
	mode      ModeHandler
	mu        sync.RWMutex

	OnStateChange func(state GameState)
	OnGameOver    func(rankings []PlayerRank)
}

func NewGame(settings GameSettings) *Game {
	g := &Game{
		settings:  settings,
		status:    "waiting",
		obstacles: []Obstacle{},
		food:      []Food{},
	}

	switch settings.Mode {
	case ModeSurvival:
		g.mode = &SurvivalMode{}
	case ModeCoop:
		g.mode = &CoopMode{
			duration: settings.Duration,
		}
	case ModeBattle:
		g.mode = &BattleMode{}
	}

	return g
}

func (g *Game) AddPlayer(id, name, color string) {
	g.mu.Lock()
	defer g.mu.Unlock()

	startPos := g.getRandomStartPosition()
	log.Printf("Adding player %s at position (%d,%d)", id, startPos.X, startPos.Y)
	snake := NewSnake(id, name, color, startPos)
	g.snakes = append(g.snakes, snake)
}

func (g *Game) RemovePlayer(id string) {
	g.mu.Lock()
	defer g.mu.Unlock()

	for i, s := range g.snakes {
		if s.ID == id {
			g.snakes = append(g.snakes[:i], g.snakes[i+1:]...)
			break
		}
	}
}

func (g *Game) Start() {
	g.mu.Lock()
	defer g.mu.Unlock()

	g.status = "playing"
	g.startTime = time.Now()

	g.spawnFood()
	g.spawnFood()
	g.spawnFood()

	if coop, ok := g.mode.(*CoopMode); ok {
		coop.startTime = time.Now()
	}
}

func (g *Game) HandleInput(playerID string, dir Direction) {
	g.mu.Lock()
	defer g.mu.Unlock()

	for i, s := range g.snakes {
		if s.ID == playerID && s.Alive {
			g.snakes[i].SetDirection(dir)
			break
		}
	}
}

func (g *Game) Update() {
	g.mu.Lock()
	defer g.mu.Unlock()

	if g.status != "playing" {
		return
	}

	log.Printf("Game Update: %d snakes alive", len(g.getAliveSnakes()))

	for i := range g.snakes {
		if g.snakes[i].Alive && g.snakes[i].InputReceived {
			log.Printf("Snake %s moving from (%d,%d) direction (%d,%d)", 
				g.snakes[i].ID, g.snakes[i].Head().X, g.snakes[i].Head().Y,
				g.snakes[i].Direction.X, g.snakes[i].Direction.Y)
			g.snakes[i].Move()
			log.Printf("Snake %s moved to (%d,%d)", g.snakes[i].ID, g.snakes[i].Head().X, g.snakes[i].Head().Y)
		}
	}

	aliveSnakes := g.getAliveSnakes()
	for i, snake := range g.snakes {
		if !snake.Alive {
			continue
		}

		result := CheckCollision(snake, aliveSnakes, g.food, g.obstacles, g.settings.MapSize)
		log.Printf("Snake %s collision result: %s", snake.ID, result.Type)

		switch result.Type {
		case CollisionWall, CollisionSelf, CollisionObstacle:
			log.Printf("Snake %s died from collision: %s", snake.ID, result.Type)
			g.mode.OnPlayerDied(g, snake.ID, "")
			g.notifyPlayerDied(snake.ID, "")

		case CollisionOther:
			log.Printf("Snake %s died from collision with %s", snake.ID, result.Target.ID)
			g.mode.OnPlayerDied(g, snake.ID, result.Target.ID)
			g.notifyPlayerDied(snake.ID, result.Target.ID)
			// Increment killer's kills
			for j, s := range g.snakes {
				if s.ID == result.Target.ID {
					g.snakes[j].Kills++
					break
				}
			}

		case CollisionHead:
			log.Printf("Head collision between %s and %s", snake.ID, result.Target.ID)
			g.mode.OnPlayerDied(g, snake.ID, result.Target.ID)
			g.mode.OnPlayerDied(g, result.Target.ID, snake.ID)
			g.notifyPlayerDied(snake.ID, result.Target.ID)
			g.notifyPlayerDied(result.Target.ID, snake.ID)
			// Both get a kill
			for j, s := range g.snakes {
				if s.ID == snake.ID || s.ID == result.Target.ID {
					g.snakes[j].Kills++
				}
			}

		case CollisionFood:
			food := g.food[result.FoodIndex]
			g.mode.OnFoodEaten(g, snake.ID, food.Type)
			g.food = append(g.food[:result.FoodIndex], g.food[result.FoodIndex+1:]...)
			g.snakes[i].Grow()
			g.spawnFood()

		case CollisionNone:
			g.snakes[i].Shrink()
		}
	}

	ended, reason := g.mode.CheckGameEnd(g)
	log.Printf("Game end check: ended=%v, reason=%s", ended, reason)
	if ended {
		g.status = "finished"
		rankings := g.mode.CalculateRankings(g)
		if g.OnGameOver != nil {
			g.OnGameOver(rankings)
		}
	}

	if g.OnStateChange != nil {
		g.OnStateChange(g.GetState())
	}
}

func (g *Game) GetState() GameState {
	return GameState{
		Snakes:    g.snakesToSlice(),
		Food:      g.food,
		Obstacles: g.obstacles,
		Status:    g.status,
		StartTime: g.startTime,
		Scores:    map[string]int{"team": g.teamScore},
	}
}

func (g *Game) getAliveSnakes() []*Snake {
	var alive []*Snake
	for _, s := range g.snakes {
		if s.Alive {
			alive = append(alive, s)
		}
	}
	return alive
}

func (g *Game) snakesToSlice() []Snake {
	result := make([]Snake, len(g.snakes))
	for i, s := range g.snakes {
		result[i] = *s
	}
	return result
}

func (g *Game) getRandomStartPosition() Position {
	margin := 3
	
	for attempts := 0; attempts < 100; attempts++ {
		pos := Position{
			X: margin + rand.Intn(g.settings.MapSize-2*margin),
			Y: margin + rand.Intn(g.settings.MapSize-2*margin),
		}
		
		// 检查是否与其他蛇重叠
		occupied := false
		for _, s := range g.snakes {
			if s.Contains(pos, false) {
				occupied = true
				break
			}
		}
		
		if !occupied {
			return pos
		}
	}
	
	// 如果找不到空位，返回一个默认位置
	return Position{X: margin, Y: margin}
}

func (g *Game) spawnFood() {
	types := []FoodType{FoodNormal, FoodNormal, FoodNormal, FoodSpeed, FoodSlow}
	foodType := types[rand.Intn(len(types))]

	for attempts := 0; attempts < 100; attempts++ {
		pos := Position{
			X: rand.Intn(g.settings.MapSize),
			Y: rand.Intn(g.settings.MapSize),
		}

		occupied := false
		for _, s := range g.snakes {
			if s.Contains(pos, false) {
				occupied = true
				break
			}
		}

		for _, f := range g.food {
			if f.X == pos.X && f.Y == pos.Y {
				occupied = true
				break
			}
		}

		if !occupied {
			g.food = append(g.food, Food{
				X:         pos.X,
				Y:         pos.Y,
				Type:      foodType,
				SpawnTime: time.Now().UnixMilli(),
			})
			return
		}
	}
}

func (g *Game) notifyPlayerDied(playerID, killerID string) {
}
