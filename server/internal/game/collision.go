package game

type CollisionType string

const (
	CollisionNone     CollisionType = "none"
	CollisionWall     CollisionType = "wall"
	CollisionSelf     CollisionType = "self"
	CollisionOther    CollisionType = "other"
	CollisionHead     CollisionType = "head"
	CollisionFood     CollisionType = "food"
	CollisionObstacle CollisionType = "obstacle"
)

type CollisionResult struct {
	Type      CollisionType
	Target    *Snake
	FoodIndex int
}

func CheckCollision(snake *Snake, snakes []*Snake, food []Food, obstacles []Obstacle, mapSize int) CollisionResult {
	head := snake.Head()

	if head.X < 0 || head.X >= mapSize || head.Y < 0 || head.Y >= mapSize {
		return CollisionResult{Type: CollisionWall}
	}

	if snake.Contains(head, true) {
		return CollisionResult{Type: CollisionSelf}
	}

	for _, other := range snakes {
		if other.ID == snake.ID || !other.Alive {
			continue
		}

		if head == other.Head() {
			return CollisionResult{Type: CollisionHead, Target: other}
		}

		if other.Contains(head, false) {
			return CollisionResult{Type: CollisionOther, Target: other}
		}
	}

	for _, obs := range obstacles {
		if head.X == obs.X && head.Y == obs.Y {
			return CollisionResult{Type: CollisionObstacle}
		}
	}

	for i, f := range food {
		if head.X == f.X && head.Y == f.Y {
			return CollisionResult{Type: CollisionFood, FoodIndex: i}
		}
	}

	return CollisionResult{Type: CollisionNone}
}
