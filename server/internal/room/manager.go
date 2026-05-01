package room

import (
	"errors"
	"math/rand"
	"strconv"
	"sync"

	"snake-server/internal/ws"
)

type Manager struct {
	rooms map[string]*Room
	hub   *ws.Hub
	mu    sync.RWMutex
}

func NewManager(hub *ws.Hub) *Manager {
	return &Manager{
		rooms: make(map[string]*Room),
		hub:   hub,
	}
}

func (m *Manager) GetOrCreateRoom(roomID string) *Room {
	m.mu.Lock()
	defer m.mu.Unlock()

	if room, exists := m.rooms[roomID]; exists {
		return room
	}

	room := NewRoom(roomID, m.hub)
	m.rooms[roomID] = room
	return room
}

func (m *Manager) GetRoom(roomID string) (*Room, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	room, exists := m.rooms[roomID]
	if !exists {
		return nil, errors.New("room not found")
	}

	return room, nil
}

func (m *Manager) GenerateRoomID() string {
	for {
		id := strconv.Itoa(1000 + rand.Intn(9000))
		m.mu.RLock()
		_, exists := m.rooms[id]
		m.mu.RUnlock()

		if !exists {
			return id
		}
	}
}

func (m *Manager) GetRoomList() []map[string]interface{} {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var list []map[string]interface{}

	for _, room := range m.rooms {
		if room.Status == "waiting" {
			list = append(list, map[string]interface{}{
				"id":         room.ID,
				"players":    len(room.Players),
				"maxPlayers": room.Settings.MaxPlayers,
				"mode":       room.Settings.Mode,
				"host":       room.Players[0].Name,
			})
		}
	}

	return list
}

func (m *Manager) RemoveRoom(roomID string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	delete(m.rooms, roomID)
}