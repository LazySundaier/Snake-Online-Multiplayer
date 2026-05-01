package game

import "fmt"

func NewSnake(id, name, color string, startPos Position) *Snake {
	return &Snake{
		ID:    id,
		Name:  name,
		Color: color,
		Body: []Position{
			startPos,
			{X: startPos.X - 1, Y: startPos.Y},
			{X: startPos.X - 2, Y: startPos.Y},
		},
		Direction:     Direction{X: 0, Y: 0},
		Score:         0,
		Alive:         true,
		Speed:         150, // ms
		InputReceived: false,
	}
}

func (s *Snake) SetDirection(d Direction) error {
	// 防止 180 度反转
	if s.Direction.X == -d.X && s.Direction.Y == -d.Y {
		return fmt.Errorf("cannot reverse direction")
	}
	s.Direction = d
	s.InputReceived = true
	return nil
}

func (s *Snake) Head() Position {
	return s.Body[0]
}

func (s *Snake) Move() {
	head := s.Head()
	newHead := Position{
		X: head.X + s.Direction.X,
		Y: head.Y + s.Direction.Y,
	}

	// 在头部添加新位置
	s.Body = append([]Position{newHead}, s.Body...)
}

func (s *Snake) Grow() {
	// 不移除尾部，实现增长
}

func (s *Snake) Shrink() {
	if len(s.Body) > 1 {
		s.Body = s.Body[:len(s.Body)-1]
	}
}

func (s *Snake) Contains(pos Position, skipHead bool) bool {
	start := 0
	if skipHead {
		start = 1
	}
	for _, seg := range s.Body[start:] {
		if seg.X == pos.X && seg.Y == pos.Y {
			return true
		}
	}
	return false
}

func (s *Snake) Kill() {
	s.Alive = false
}

func (s *Snake) AddScore(points int) {
	s.Score += points
}
