package room

type Player struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Color  string `json:"color"`
	IsHost bool   `json:"isHost"`
}

var playerColors = []string{
	"#00ff88", "#ff0088", "#0088ff", "#ff8800",
	"#88ff00", "#ff00ff", "#00ffff", "#ffff00",
	"#ff4444", "#44ff44", "#4444ff", "#ff44ff",
	"#44ffff", "#ff8844", "#44ff88", "#8844ff",
}

func NewPlayer(id, name string, isHost bool, colorIndex int) *Player {
	return &Player{
		ID:     id,
		Name:   name,
		Color:  playerColors[colorIndex%len(playerColors)],
		IsHost: isHost,
	}
}