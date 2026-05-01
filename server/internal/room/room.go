package room

import (
	"encoding/json"
	"errors"
	"sync"
	"time"

	"snake-server/internal/game"
	"snake-server/internal/ws"
)

type Room struct {
	ID        string
	Settings  game.GameSettings
	Players   []*Player
	Game      *game.Game
	Status    string // waiting, playing, finished
	CreatedAt time.Time

	hub *ws.Hub
	mu  sync.RWMutex
}

func NewRoom(id string, hub *ws.Hub) *Room {
	return &Room{
		ID: id,
		Settings: game.GameSettings{
			Mode:       game.ModeSurvival,
			MaxPlayers: 8,
			MapSize:    20,
			Speed:      "medium",
			Duration:   5,
		},
		Status:    "waiting",
		CreatedAt: time.Now(),
		hub:       hub,
	}
}

func (r *Room) AddPlayer(player *Player) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if len(r.Players) >= r.Settings.MaxPlayers {
		return errors.New("room is full")
	}

	if r.Status != "waiting" {
		return errors.New("game already started")
	}

	r.Players = append(r.Players, player)
	r.broadcastRoomState()
	return nil
}

func (r *Room) RemovePlayer(playerID string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	for i, p := range r.Players {
		if p.ID == playerID {
			r.Players = append(r.Players[:i], r.Players[i+1:]...)
			break
		}
	}

	// 如果房间为空，可以删除
	if len(r.Players) == 0 {
		return
	}

	// 如果房主离开，转移房主
	if r.Players[0].IsHost == false {
		r.Players[0].IsHost = true
	}

	r.broadcastRoomState()
}

func (r *Room) UpdateSettings(settings game.GameSettings, playerID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	// 只有房主可以更新设置
	for _, p := range r.Players {
		if p.ID == playerID && p.IsHost {
			r.Settings = settings
			r.broadcastRoomState()
			return nil
		}
	}

	return errors.New("only host can update settings")
}

func (r *Room) StartGame(playerID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	// 只有房主可以开始游戏
	isHost := false
	for _, p := range r.Players {
		if p.ID == playerID && p.IsHost {
			isHost = true
			break
		}
	}

	if !isHost {
		return errors.New("only host can start game")
	}

	if len(r.Players) < 2 {
		return errors.New("need at least 2 players")
	}

	r.Game = game.NewGame(r.Settings)

	for _, p := range r.Players {
		r.Game.AddPlayer(p.ID, p.Name, p.Color)
	}

	r.Game.OnStateChange = func(state game.GameState) {
		r.broadcastGameState(state)
	}

	r.Game.OnGameOver = func(rankings []game.PlayerRank) {
		r.Status = "finished"
		r.broadcastGameOver(rankings)
	}

	r.Game.Start()
	r.Status = "playing"

	return nil
}

func (r *Room) HandleInput(playerID string, dir game.Direction) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if r.Game != nil && r.Status == "playing" {
		r.Game.HandleInput(playerID, dir)
	}
}

func (r *Room) broadcastRoomState() {
	data, _ := json.Marshal(r.GetState())
	msg := ws.Message{
		Type: ws.MsgRoomState,
		Data: data,
	}
	r.hub.BroadcastToRoom(r.ID, msg)
}

func (r *Room) broadcastGameState(state game.GameState) {
	data, _ := json.Marshal(state)
	msg := ws.Message{
		Type: ws.MsgGameState,
		Data: data,
	}
	r.hub.BroadcastToRoom(r.ID, msg)
}

func (r *Room) broadcastGameOver(rankings []game.PlayerRank) {
	data, _ := json.Marshal(rankings)
	msg := ws.Message{
		Type: ws.MsgGameOver,
		Data: data,
	}
	r.hub.BroadcastToRoom(r.ID, msg)
}

func (r *Room) GetState() map[string]interface{} {
	return map[string]interface{}{
		"id":       r.ID,
		"settings": r.Settings,
		"players":  r.Players,
		"status":   r.Status,
	}
}