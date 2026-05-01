package room

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"math/rand"
	"strconv"
	"strings"
	"sync"
	"time"

	"snake-server/internal/game"
	"snake-server/internal/ws"

	_ "github.com/mattn/go-sqlite3"
)

type Player struct {
	ID       string `json:"id"`
	DeviceID string `json:"deviceId"`
	Name     string `json:"name"`
	Color    string `json:"color"`
	IsHost   bool   `json:"isHost"`
	IsReady  bool   `json:"isReady"`
}

var playerColors = []string{
	"#00ff88", "#ff0088", "#0088ff", "#ff8800",
	"#88ff00", "#ff00ff", "#00ffff", "#ffff00",
	"#ff4444", "#44ff44", "#4444ff", "#ff44ff",
	"#44ffff", "#ff8844", "#44ff88", "#8844ff",
}

func NewPlayer(clientID, deviceID, name string, isHost bool, colorIndex int) *Player {
	return &Player{
		ID:       clientID,
		DeviceID: deviceID,
		Name:     name,
		Color:    playerColors[colorIndex%len(playerColors)],
		IsHost:   isHost,
		IsReady:  isHost, // 房主自动设置为已准备
	}
}

type Room struct {
	ID        string
	Settings  game.GameSettings
	Players   []*Player
	Game      *game.Game
	Status    string // waiting, playing, settlement
	CreatedAt time.Time
	Rankings  []game.PlayerRank

	hub *ws.Hub
	db  *sql.DB
	mu  sync.RWMutex
}

func NewRoom(id string, hub *ws.Hub, db *sql.DB) *Room {
	settings := game.GameSettings{
		Mode:       game.ModeSurvival,
		MaxPlayers: 8,
		MapSize:    20,
		Speed:      "medium",
		Duration:   5,
	}

	// 保存房间到数据库
	settingsJSON, _ := json.Marshal(settings)
	_, err := db.Exec(
		"INSERT OR REPLACE INTO rooms (id, status, settings, max_players, created_at) VALUES (?, ?, ?, ?, ?)",
		id, "waiting", string(settingsJSON), settings.MaxPlayers, time.Now(),
	)
	if err != nil {
		log.Printf("Error saving room to database: %v", err)
	}

	return &Room{
		ID:        id,
		Settings:  settings,
		Status:    "waiting",
		CreatedAt: time.Now(),
		hub:       hub,
		db:        db,
	}
}

func (r *Room) AddPlayer(player *Player) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	log.Printf("AddPlayer called for room %s, current players: %d", r.ID, len(r.Players))

	if len(r.Players) >= r.Settings.MaxPlayers {
		return errors.New("room is full")
	}

	if r.Status != "waiting" {
		return errors.New("game already started")
	}

	// 检查同名玩家
	for _, p := range r.Players {
		if p.Name == player.Name {
			return errors.New("房间中已有同名玩家")
		}
	}

	// 房主自动设置为已准备
	if player.IsHost {
		player.IsReady = true
	}

	r.Players = append(r.Players, player)
	log.Printf("Player added to room %s, now %d players", r.ID, len(r.Players))

	// 保存玩家到数据库
	_, err := r.db.Exec(
		"INSERT INTO room_players (room_id, client_id, device_id, username, color, is_host, is_ready, joined_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
		r.ID, player.ID, player.DeviceID, player.Name, player.Color, player.IsHost, player.IsReady, time.Now(),
	)
	if err != nil {
		log.Printf("Error saving player to database: %v", err)
	}

	r.db.Exec("UPDATE users SET room_id = ? WHERE device_id = ?", r.ID, player.DeviceID)

	r.broadcastRoomState()
	return nil
}

func (r *Room) RemovePlayer(playerID string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	log.Printf("RemovePlayer called with playerID: %s", playerID)
	log.Printf("Current players: %d", len(r.Players))

	found := false
	var removedDeviceID string
	for i, p := range r.Players {
		log.Printf("Checking player %d: ID=%s, DeviceID=%s", i, p.ID, p.DeviceID)
		if p.ID == playerID || p.DeviceID == playerID {
			removedDeviceID = p.DeviceID
			r.Players = append(r.Players[:i], r.Players[i+1:]...)
			found = true
			log.Printf("Player removed, now %d players", len(r.Players))
			break
		}
	}

	if !found {
		log.Printf("Player %s not found in room", playerID)
		return
	}

	// 从数据库删除玩家
	_, err := r.db.Exec("DELETE FROM room_players WHERE room_id = ? AND (client_id = ? OR device_id = ?)", r.ID, playerID, playerID)
	if err != nil {
		log.Printf("Error removing player from database: %v", err)
	}

	if removedDeviceID != "" {
		r.db.Exec("UPDATE users SET room_id = NULL WHERE device_id = ?", removedDeviceID)
	}

	// 如果房间为空，标记为finished但不销毁（由调用方决定）
	if len(r.Players) == 0 {
		r.Status = "finished"
		r.db.Exec("UPDATE rooms SET status = ? WHERE id = ?", "finished", r.ID)
		log.Printf("RemovePlayer: room %s is empty, status set to finished", r.ID)
		return
	}

	// 如果房主离开，转移房主
	if !r.Players[0].IsHost {
		r.Players[0].IsHost = true
		r.db.Exec("UPDATE room_players SET is_host = ? WHERE room_id = ? AND client_id = ?", true, r.ID, r.Players[0].ID)
		log.Printf("RemovePlayer: host transferred to player %s", r.Players[0].ID)
	}

	log.Printf("RemovePlayer: calling broadcastRoomState for room %s with %d players", r.ID, len(r.Players))
	r.broadcastRoomState()
	log.Printf("RemovePlayer: broadcastRoomState completed for room %s", r.ID)
}

func (r *Room) GetPlayerCount() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.Players)
}

func (r *Room) UpdateSettings(settings game.GameSettings, playerID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	// 只有房主可以更新设置
	for _, p := range r.Players {
		if p.ID == playerID && p.IsHost {
			r.Settings = settings
			settingsJSON, _ := json.Marshal(settings)
			r.db.Exec("UPDATE rooms SET settings = ?, max_players = ? WHERE id = ?", string(settingsJSON), settings.MaxPlayers, r.ID)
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
		r.Status = "settlement"
		r.Rankings = rankings
		r.db.Exec("UPDATE rooms SET status = ? WHERE id = ?", "settlement", r.ID)
		r.broadcastGameOver(rankings)
		r.broadcastRoomState()
	}

	r.Game.Start()
	r.Status = "playing"
	r.db.Exec("UPDATE rooms SET status = ? WHERE id = ?", "playing", r.ID)
	r.broadcastRoomState()

	// 启动游戏循环
	go r.gameLoop()

	return nil
}

func (r *Room) gameLoop() {
	ticker := time.NewTicker(150 * time.Millisecond)
	defer ticker.Stop()

	for range ticker.C {
		r.mu.Lock()
		if r.Game == nil || r.Status != "playing" {
			r.mu.Unlock()
			return
		}
		log.Printf("Game loop tick for room %s, status: %s", r.ID, r.Status)
		r.Game.Update()
		r.mu.Unlock()
	}
}

func (r *Room) HandleInput(playerID string, dir game.Direction) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if r.Game != nil && r.Status == "playing" {
		r.Game.HandleInput(playerID, dir)
	}
}

func (r *Room) Settlement() {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.Status = "settlement"
	r.db.Exec("UPDATE rooms SET status = ? WHERE id = ?", "settlement", r.ID)
}

func (r *Room) ConfirmReady(playerID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.Status != "settlement" && r.Status != "waiting" {
		return errors.New("room is not in settlement or waiting state")
	}

	playerExists := false
	for _, p := range r.Players {
		if p.ID == playerID || p.DeviceID == playerID {
			playerExists = true
			break
		}
	}
	if !playerExists {
		return errors.New("player not found in room")
	}

	_, err := r.db.Exec(
		"UPDATE room_players SET is_ready = TRUE WHERE room_id = ? AND (client_id = ? OR device_id = ?)",
		r.ID, playerID, playerID,
	)
	if err != nil {
		return err
	}

	for _, p := range r.Players {
		if p.ID == playerID || p.DeviceID == playerID {
			p.IsReady = true
			break
		}
	}

	if r.Status == "settlement" && r.CheckAllReady() {
		r.resetToWaiting()
	} else {
		r.broadcastRoomState()
	}

	return nil
}

func (r *Room) CheckAllReady() bool {
	for _, p := range r.Players {
		if !p.IsReady {
			return false
		}
	}
	return len(r.Players) > 0
}

func (r *Room) resetToWaiting() {
	r.Status = "waiting"
	r.Game = nil
	r.Rankings = nil

	r.db.Exec("UPDATE room_players SET is_ready = FALSE WHERE room_id = ?", r.ID)
	r.db.Exec("UPDATE rooms SET status = 'waiting' WHERE id = ?", r.ID)

	for _, p := range r.Players {
		p.IsReady = false
	}

	r.broadcastRoomState()
}

func (r *Room) broadcastRoomState() {
	state := r.GetState()
	data, _ := json.Marshal(state)
	msg := ws.Message{
		Type: ws.MsgRoomState,
		Data: data,
	}
	log.Printf("Broadcasting room state to room %s: %d players", r.ID, len(r.Players))
	r.hub.BroadcastToRoom(r.ID, msg)
}

func (r *Room) broadcastGameState(state game.GameState) {
	data, _ := json.Marshal(state)
	msg := ws.Message{
		Type: ws.MsgGameState,
		Data: data,
	}
	log.Printf("Broadcasting game state to room %s: %d snakes, status: %s", r.ID, len(state.Snakes), state.Status)
	r.hub.BroadcastToRoom(r.ID, msg)
}

func (r *Room) BroadcastGameState(state game.GameState) {
	r.broadcastGameState(state)
}

func (r *Room) broadcastGameOver(rankings []game.PlayerRank) {
	data, _ := json.Marshal(rankings)
	msg := ws.Message{
		Type: ws.MsgGameOver,
		Data: data,
	}
	r.hub.BroadcastToRoom(r.ID, msg)
}

func (r *Room) BroadcastGameOver(rankings []game.PlayerRank) {
	r.broadcastGameOver(rankings)
}

func (r *Room) GetState() map[string]interface{} {
	return map[string]interface{}{
		"id":       r.ID,
		"settings": r.Settings,
		"players":  r.Players,
		"status":   r.Status,
	}
}

func (r *Room) notifyAllReturnToLobby() {
	log.Printf("notifyAllReturnToLobby called for room %s", r.ID)
	msg := ws.Message{
		Type: ws.MsgRoomState,
		Data: json.RawMessage(`{"status":"destroyed"}`),
	}
	log.Printf("notifyAllReturnToLobby: broadcasting destroyed message to room %s", r.ID)
	r.hub.BroadcastToRoom(r.ID, msg)
	log.Printf("notifyAllReturnToLobby: completed for room %s", r.ID)
}

func (r *Room) TransferHost() bool {
	for _, p := range r.Players {
		if !p.IsHost {
			p.IsHost = true
			r.db.Exec("UPDATE room_players SET is_host = TRUE WHERE room_id = ? AND client_id = ?", r.ID, p.ID)
			r.db.Exec("UPDATE rooms SET host_device_id = ? WHERE id = ?", p.DeviceID, r.ID)
			log.Printf("Host transferred to %s in room %s", p.ID, r.ID)
			return true
		}
	}
	return false
}

func (r *Room) BroadcastRoomState() {
	r.broadcastRoomState()
}

type Manager struct {
	rooms map[string]*Room
	hub   *ws.Hub
	db    *sql.DB
	mu    sync.RWMutex
}

func NewManager(hub *ws.Hub, dbPath string) (*Manager, error) {
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, err
	}

	// 创建房间表
	createRoomsTable := `
	CREATE TABLE IF NOT EXISTS rooms (
		id TEXT PRIMARY KEY,
		status TEXT NOT NULL DEFAULT 'waiting',
		settings TEXT,
		max_players INTEGER DEFAULT 8,
		host_device_id TEXT,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);
	`
	if _, err := db.Exec(createRoomsTable); err != nil {
		return nil, err
	}

	// 创建房间玩家表
	createPlayersTable := `
	CREATE TABLE IF NOT EXISTS room_players (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		room_id TEXT NOT NULL,
		client_id TEXT NOT NULL,
		device_id TEXT,
		username TEXT NOT NULL,
		color TEXT,
		is_host BOOLEAN DEFAULT FALSE,
		is_ready BOOLEAN DEFAULT FALSE,
		joined_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (room_id) REFERENCES rooms(id),
		UNIQUE(room_id, client_id)
	);
	`
	if _, err := db.Exec(createPlayersTable); err != nil {
		return nil, err
	}

	log.Printf("Room database initialized at %s", dbPath)

	m := &Manager{
		rooms: make(map[string]*Room),
		hub:   hub,
		db:    db,
	}

	// Migration: add host_device_id if not exists
	_, err = db.Exec("ALTER TABLE rooms ADD COLUMN host_device_id TEXT")
	if err != nil && !strings.Contains(err.Error(), "duplicate column") {
		log.Printf("Migration note: %v", err)
	}

	// Migration: add is_ready if not exists
	_, err = db.Exec("ALTER TABLE room_players ADD COLUMN is_ready BOOLEAN DEFAULT FALSE")
	if err != nil && !strings.Contains(err.Error(), "duplicate column") {
		log.Printf("Migration note: %v", err)
	}

	return m, nil
}

func (m *Manager) GetOrCreateRoom(roomID string) *Room {
	m.mu.Lock()

	if room, exists := m.rooms[roomID]; exists {
		m.mu.Unlock()
		return room
	}

	room := NewRoom(roomID, m.hub, m.db)
	m.rooms[roomID] = room
	m.mu.Unlock()

	log.Printf("Room %s created", roomID)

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
		if room.Status == "waiting" && len(room.Players) > 0 {
			list = append(list, map[string]interface{}{
				"id":         room.ID,
				"players":    len(room.Players),
				"maxPlayers": room.Settings.MaxPlayers,
				"mode":       string(room.Settings.Mode),
				"host":       room.Players[0].Name,
			})
		}
	}

	return list
}

func (m *Manager) DestroyRoom(roomID string) {
	log.Printf("DestroyRoom called for room %s", roomID)
	m.mu.Lock()

	room, exists := m.rooms[roomID]
	if !exists {
		log.Printf("DestroyRoom: room %s not found in memory", roomID)
		m.mu.Unlock()
		return
	}

	log.Printf("DestroyRoom: room %s found, players: %d, status: %s", roomID, len(room.Players), room.Status)

	// Clear room_id for all users in this room
	m.db.Exec("UPDATE users SET room_id = NULL WHERE room_id = ?", roomID)

	// Delete room players
	m.db.Exec("DELETE FROM room_players WHERE room_id = ?", roomID)

	// Delete room
	m.db.Exec("DELETE FROM rooms WHERE id = ?", roomID)

	// Remove from memory
	delete(m.rooms, roomID)

	m.mu.Unlock()

	log.Printf("DestroyRoom: calling notifyAllReturnToLobby for room %s", roomID)
	// Notify all clients in room
	room.notifyAllReturnToLobby()

	log.Printf("Room %s destroyed", roomID)
}

func (m *Manager) RemoveRoom(roomID string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	// 从数据库删除房间玩家
	m.db.Exec("DELETE FROM room_players WHERE room_id = ?", roomID)
	// 从数据库删除房间
	m.db.Exec("DELETE FROM rooms WHERE id = ?", roomID)
	// 从内存删除
	delete(m.rooms, roomID)
}

func (m *Manager) broadcastRoomList() {
	roomList := m.GetRoomList()
	data, _ := json.Marshal(roomList)
	msg := ws.Message{
		Type: "room_list",
		Data: data,
	}

	log.Printf("Broadcasting room list update: %d rooms", len(roomList))

	// 广播给所有连接的客户端
	m.hub.BroadcastToAll(msg)
}

// OnRoomChanged 在房间状态变化时调用
func (m *Manager) OnRoomChanged() {
	m.broadcastRoomList()
}

func (m *Manager) RestoreRoom(deviceID string) *Room {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var roomID string
	err := m.db.QueryRow("SELECT room_id FROM users WHERE device_id = ?", deviceID).Scan(&roomID)
	if err != nil || roomID == "" {
		return nil
	}

	room, exists := m.rooms[roomID]
	if !exists {
		room = m.restoreRoomFromDB(roomID)
		if room == nil {
			m.db.Exec("UPDATE users SET room_id = NULL WHERE device_id = ?", deviceID)
			return nil
		}
	}

	return room
}

func (m *Manager) restoreRoomFromDB(roomID string) *Room {
	var status string
	var settingsJSON string
	var hostDeviceID string

	err := m.db.QueryRow(
		"SELECT status, settings, host_device_id FROM rooms WHERE id = ?", roomID,
	).Scan(&status, &settingsJSON, &hostDeviceID)
	if err != nil {
		return nil
	}

	var settings game.GameSettings
	json.Unmarshal([]byte(settingsJSON), &settings)

	room := &Room{
		ID:       roomID,
		Settings: settings,
		Status:   status,
		hub:      m.hub,
		db:       m.db,
	}

	rows, err := m.db.Query(
		"SELECT client_id, device_id, username, color, is_host, is_ready FROM room_players WHERE room_id = ?", roomID,
	)
	if err != nil {
		return nil
	}
	defer rows.Close()

	for rows.Next() {
		var p Player
		rows.Scan(&p.ID, &p.DeviceID, &p.Name, &p.Color, &p.IsHost, &p.IsReady)
		room.Players = append(room.Players, &p)
	}

	m.rooms[roomID] = room
	log.Printf("Room %s restored from database", roomID)

	return room
}

func (m *Manager) Close() error {
	return m.db.Close()
}
