# Settlement Flow & Room Persistence Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add settlement window after game over, ready-up mechanism, and room persistence in database.

**Architecture:** Add `settlement` status to room state machine, persist room/player state in SQLite, restore rooms on reconnect, destroy rooms when host leaves.

**Tech Stack:** Go (backend), React + TypeScript (frontend), SQLite (database), WebSocket (communication)

---

## File Structure

### Backend (Go)
- `server/internal/room/manager.go` - Room state machine, settlement, ready tracking, restoration
- `server/internal/game/types.go` - Add `Kills` field to Snake struct
- `server/internal/game/game.go` - Track kills in collision handling
- `server/internal/game/modes.go` - Include kills in rankings
- `server/internal/ws/message.go` - Add `MsgPlayerConfirm` message type
- `server/cmd/main.go` - Handle `player_confirm` message, room restoration on device_id

### Frontend (TypeScript/React)
- `client/src/components/Game/SettlementOverlay.tsx` - New settlement overlay component
- `client/src/components/Game/GameCanvas.tsx` - Render settlement overlay
- `client/src/components/Room/Room.tsx` - Show ready status, disable start if not ready
- `client/src/components/Room/PlayerList.tsx` - Show ready indicator per player
- `client/src/store/gameStore.ts` - Add rankings and isSettling fields
- `client/src/store/appStore.ts` - No changes needed
- `client/src/hooks/useWebSocket.ts` - Handle game_over message
- `client/src/types/index.ts` - Add isReady to Player type

---

### Task 1: Database Schema Changes

**Files:**
- Modify: `server/internal/room/manager.go:316-375`

- [ ] **Step 1: Add host_device_id column to rooms table**

In `manager.go`, modify the `createRoomsTable` SQL to include `host_device_id`:

```go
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
```

- [ ] **Step 2: Add is_ready column to room_players table**

Modify the `createPlayersTable` SQL to include `is_ready`:

```go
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
```

- [ ] **Step 3: Add room_id column to users table**

In `server/internal/user/user.go`, modify the `createUsersTable` SQL:

```go
createUsersTable := `
CREATE TABLE IF NOT EXISTS users (
    device_id TEXT PRIMARY KEY,
    username TEXT NOT NULL,
    room_id TEXT
);
`
```

- [ ] **Step 4: Remove clearRoomsOnStartup()**

In `manager.go`, delete the `clearRoomsOnStartup()` method and its call in `NewManager()`.

- [ ] **Step 5: Add database migration for existing databases**

Add migration code in `NewManager()` to add columns if they don't exist:

```go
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
```

- [ ] **Step 6: Verify build**

Run: `cd server && go build ./...`
Expected: Build succeeds

---

### Task 2: Add Kills Tracking to Game

**Files:**
- Modify: `server/internal/game/types.go:15-24`
- Modify: `server/internal/game/game.go:126-140`
- Modify: `server/internal/game/modes.go:58-81`

- [ ] **Step 1: Add Kills field to Snake struct**

In `types.go`, add `Kills` field to Snake:

```go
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
```

- [ ] **Step 2: Track kills in collision handling**

In `game.go`, update collision handling to increment kills:

```go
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
```

- [ ] **Step 3: Include kills in rankings**

In `modes.go`, update `CalculateRankings` for SurvivalMode:

```go
func (m *SurvivalMode) CalculateRankings(game *Game) []PlayerRank {
    rankings := make([]PlayerRank, len(game.snakes))
    for i, s := range game.snakes {
        rankings[i] = PlayerRank{
            PlayerID: s.ID,
            Name:     s.Name,
            Score:    s.Score,
            Alive:    s.Alive,
            Kills:    s.Kills,
        }
    }
    // ... rest of sorting logic
```

- [ ] **Step 4: Add Kills to PlayerRank type**

In `types.go`, add Kills field to PlayerRank:

```go
type PlayerRank struct {
    PlayerID string `json:"playerId"`
    Name     string `json:"name"`
    Score    int    `json:"score"`
    Alive    bool   `json:"alive"`
    Kills    int    `json:"kills"`
    Rank     int    `json:"rank"`
}
```

- [ ] **Step 5: Verify build**

Run: `cd server && go build ./...`
Expected: Build succeeds

---

### Task 3: Add Settlement State Machine to Room

**Files:**
- Modify: `server/internal/room/manager.go:44-55`
- Modify: `server/internal/room/manager.go:193-238`
- Modify: `server/internal/room/manager.go:256-263`

- [ ] **Step 1: Update Room struct comment**

In `manager.go`, update the Status comment:

```go
type Room struct {
    ID        string
    Settings  game.GameSettings
    Players   []*Player
    Game      *game.Game
    Status    string // waiting, playing, settlement
    CreatedAt time.Time
    Rankings  []game.PlayerRank // Store rankings for settlement

    hub *ws.Hub
    db  *sql.DB
    mu  sync.RWMutex
}
```

- [ ] **Step 2: Modify OnGameOver callback to transition to settlement**

In `StartGame()`, update the OnGameOver callback:

```go
r.Game.OnGameOver = func(rankings []game.PlayerRank) {
    r.Status = "settlement"
    r.Rankings = rankings
    r.db.Exec("UPDATE rooms SET status = ? WHERE id = ?", "settlement", r.ID)
    r.broadcastGameOver(rankings)
    r.broadcastRoomState()
}
```

- [ ] **Step 3: Add Settlement method**

Add method to Room:

```go
func (r *Room) Settlement() {
    r.mu.Lock()
    defer r.mu.Unlock()

    r.Status = "settlement"
    r.db.Exec("UPDATE rooms SET status = ? WHERE id = ?", "settlement", r.ID)
}
```

- [ ] **Step 4: Add ConfirmReady method**

Add method to Room:

```go
func (r *Room) ConfirmReady(playerID string) error {
    r.mu.Lock()
    defer r.mu.Unlock()

    if r.Status != "settlement" {
        return errors.New("room is not in settlement state")
    }

    // Update is_ready in database
    _, err := r.db.Exec(
        "UPDATE room_players SET is_ready = TRUE WHERE room_id = ? AND (client_id = ? OR device_id = ?)",
        r.ID, playerID, playerID,
    )
    if err != nil {
        return err
    }

    // Update in-memory player
    for _, p := range r.Players {
        if p.ID == playerID || p.DeviceID == playerID {
            p.IsReady = true
            break
        }
    }

    // Check if all ready
    if r.CheckAllReady() {
        r.ResetToWaiting()
    } else {
        r.broadcastRoomState()
    }

    return nil
}
```

- [ ] **Step 5: Add CheckAllReady method**

Add method to Room:

```go
func (r *Room) CheckAllReady() bool {
    for _, p := range r.Players {
        if !p.IsReady {
            return false
        }
    }
    return len(r.Players) > 0
}
```

- [ ] **Step 6: Add ResetToWaiting method**

Add method to Room:

```go
func (r *Room) ResetToWaiting() {
    r.Status = "waiting"
    r.Game = nil
    r.Rankings = nil

    // Reset all is_ready to false
    r.db.Exec("UPDATE room_players SET is_ready = FALSE WHERE room_id = ?", r.ID)
    r.db.Exec("UPDATE rooms SET status = 'waiting' WHERE id = ?", r.ID)

    for _, p := range r.Players {
        p.IsReady = false
    }

    r.broadcastRoomState()
}
```

- [ ] **Step 7: Add IsReady field to Player struct**

In `manager.go`, update Player struct:

```go
type Player struct {
    ID       string `json:"id"`
    DeviceID string `json:"deviceId"`
    Name     string `json:"name"`
    Color    string `json:"color"`
    IsHost   bool   `json:"isHost"`
    IsReady  bool   `json:"isReady"`
}
```

- [ ] **Step 8: Verify build**

Run: `cd server && go build ./...`
Expected: Build succeeds

---

### Task 4: Add Room Destruction and Host Transfer

**Files:**
- Modify: `server/internal/room/manager.go:86-170`

- [ ] **Step 1: Add DestroyRoom method**

Add method to Manager:

```go
func (m *Manager) DestroyRoom(roomID string) {
    m.mu.Lock()
    defer m.mu.Unlock()

    room, exists := m.rooms[roomID]
    if !exists {
        return
    }

    // Clear room_id for all users in this room
    m.db.Exec("UPDATE users SET room_id = NULL WHERE room_id = ?", roomID)

    // Delete room players
    m.db.Exec("DELETE FROM room_players WHERE room_id = ?", roomID)

    // Delete room
    m.db.Exec("DELETE FROM rooms WHERE id = ?", roomID)

    // Notify all clients in room
    room.notifyAllReturnToLobby()

    // Remove from memory
    delete(m.rooms, roomID)

    log.Printf("Room %s destroyed", roomID)
}
```

- [ ] **Step 2: Add notifyAllReturnToLobby method**

Add method to Room:

```go
func (r *Room) notifyAllReturnToLobby() {
    msg := ws.Message{
        Type: ws.MsgRoomState,
        Data: json.RawMessage(`{"status":"destroyed"}`),
    }
    r.hub.BroadcastToRoom(r.ID, msg)
}
```

- [ ] **Step 3: Add TransferHost method**

Add method to Room:

```go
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
```

- [ ] **Step 4: Modify HandlePlayerLeave for host leave behavior**

Update the leave room handling in `main.go`:

```go
case ws.MsgLeaveRoom:
    roomID := client.GetRoomID()
    if roomID == "" {
        return
    }

    r, err := manager.GetRoom(roomID)
    if err != nil {
        return
    }

    playerID := client.GetPlayerID()
    if playerID == "" {
        playerID = client.DeviceID
    }

    // Check if player is host
    isHost := false
    for _, p := range r.Players {
        if (p.ID == playerID || p.DeviceID == playerID) && p.IsHost {
            isHost = true
            break
        }
    }

    if isHost {
        if r.Status == "waiting" || r.Status == "settlement" {
            // Destroy room
            manager.DestroyRoom(roomID)
        } else if r.Status == "playing" {
            // Transfer host
            r.RemovePlayer(playerID)
            if !r.TransferHost() {
                manager.DestroyRoom(roomID)
            } else {
                r.broadcastRoomState()
            }
        }
    } else {
        r.RemovePlayer(playerID)
        r.broadcastRoomState()
    }

    client.SetRoomID("")
    client.SetPlayerID("")
```

- [ ] **Step 5: Verify build**

Run: `cd server && go build ./...`
Expected: Build succeeds

---

### Task 5: Add Room Restoration on Reconnect

**Files:**
- Modify: `server/cmd/main.go:126-133`
- Modify: `server/internal/room/manager.go` (add RestoreRoom method)

- [ ] **Step 1: Add RestoreRoom method to Manager**

Add method to Manager:

```go
func (m *Manager) RestoreRoom(deviceID string) *Room {
    m.mu.RLock()
    defer m.mu.RUnlock()

    // Check if user has a room_id
    var roomID string
    err := m.db.QueryRow("SELECT room_id FROM users WHERE device_id = ?", deviceID).Scan(&roomID)
    if err != nil || roomID == "" {
        return nil
    }

    // Check if room exists in memory
    room, exists := m.rooms[roomID]
    if !exists {
        // Try to restore from database
        room = m.restoreRoomFromDB(roomID)
        if room == nil {
            // Room was destroyed, clear user's room_id
            m.db.Exec("UPDATE users SET room_id = NULL WHERE device_id = ?", deviceID)
            return nil
        }
    }

    return room
}
```

- [ ] **Step 2: Add restoreRoomFromDB method**

Add method to Manager:

```go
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

    // Restore players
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
```

- [ ] **Step 3: Modify device_id handler to check for room restoration**

In `main.go`, update the device_id handler:

```go
case "device_id":
    var data struct {
        DeviceID string `json:"deviceId"`
    }
    if err := json.Unmarshal(msg.Data, &data); err == nil {
        client.DeviceID = data.DeviceID
        log.Printf("Client device ID set: %s", data.DeviceID)

        // Check for room restoration
        room := manager.RestoreRoom(data.DeviceID)
        if room != nil {
            // Find player in room
            var playerID string
            for _, p := range room.Players {
                if p.DeviceID == data.DeviceID {
                    playerID = p.ID
                    break
                }
            }

            if playerID != "" {
                client.SetRoomID(room.ID)
                client.SetPlayerID(playerID)

                // Send room state
                room.broadcastRoomState()

                // If in settlement, also send game_over
                if room.Status == "settlement" && room.Rankings != nil {
                    room.broadcastGameOver(room.Rankings)
                }

                // If playing, send current game state
                if room.Status == "playing" && room.Game != nil {
                    room.broadcastGameState(room.Game.GetState())
                }
            }
        }
    }
```

- [ ] **Step 4: Update AddPlayer to set user room_id**

In `manager.go`, update AddPlayer to track room_id in users table:

```go
func (r *Room) AddPlayer(player *Player) error {
    // ... existing validation ...

    // Add to database
    _, err := r.db.Exec(
        "INSERT INTO room_players (room_id, client_id, device_id, username, color, is_host, joined_at) VALUES (?, ?, ?, ?, ?, ?, ?)",
        r.ID, player.ID, player.DeviceID, player.Name, player.Color, player.IsHost, time.Now(),
    )
    if err != nil {
        return err
    }

    // Update user's room_id
    r.db.Exec("UPDATE users SET room_id = ? WHERE device_id = ?", r.ID, player.DeviceID)

    r.Players = append(r.Players, player)
    r.broadcastRoomState()

    return nil
}
```

- [ ] **Step 5: Update RemovePlayer to clear user room_id**

In `manager.go`, update RemovePlayer:

```go
func (r *Room) RemovePlayer(playerID string) {
    r.mu.Lock()
    defer r.mu.Unlock()

    for i, p := range r.Players {
        if p.ID == playerID || p.DeviceID == playerID {
            // Clear user's room_id
            r.db.Exec("UPDATE users SET room_id = NULL WHERE device_id = ?", p.DeviceID)

            // Remove from database
            r.db.Exec("DELETE FROM room_players WHERE room_id = ? AND (client_id = ? OR device_id = ?)",
                r.ID, playerID, playerID)

            r.Players = append(r.Players[:i], r.Players[i+1:]...)
            break
        }
    }
}
```

- [ ] **Step 6: Verify build**

Run: `cd server && go build ./...`
Expected: Build succeeds

---

### Task 6: Add player_confirm Message Handler

**Files:**
- Modify: `server/internal/ws/message.go:7-22`
- Modify: `server/cmd/main.go:122-302`

- [ ] **Step 1: Add MsgPlayerConfirm constant**

In `message.go`, add the new message type:

```go
const (
    // Client -> Server
    MsgJoinRoom       MessageType = "join_room"
    MsgLeaveRoom      MessageType = "leave_room"
    MsgUpdateSettings MessageType = "update_settings"
    MsgStartGame      MessageType = "start_game"
    MsgPlayerInput    MessageType = "player_input"
    MsgChatMessage    MessageType = "chat_message"
    MsgPlayerConfirm  MessageType = "player_confirm"

    // Server -> Client
    MsgRoomState  MessageType = "room_state"
    MsgGameState  MessageType = "game_state"
    MsgPlayerDied MessageType = "player_died"
    MsgGameOver   MessageType = "game_over"
    MsgError      MessageType = "error"
)
```

- [ ] **Step 2: Add player_confirm handler in main.go**

In `handleMessage()`, add the handler:

```go
case ws.MsgPlayerConfirm:
    var data struct {
        RoomID string `json:"roomId"`
    }
    if err := json.Unmarshal(msg.Data, &data); err != nil {
        sendError(client, 400, "invalid message format")
        return
    }

    roomID := client.GetRoomID()
    if roomID == "" {
        roomID = data.RoomID
    }

    playerID := client.GetPlayerID()
    if playerID == "" {
        playerID = client.DeviceID
    }

    r, err := manager.GetRoom(roomID)
    if err != nil {
        sendError(client, 404, "room not found")
        return
    }

    if err := r.ConfirmReady(playerID); err != nil {
        sendError(client, 400, err.Error())
        return
    }
```

- [ ] **Step 3: Verify build**

Run: `cd server && go build ./...`
Expected: Build succeeds

---

### Task 7: Frontend - Update Types and Stores

**Files:**
- Modify: `client/src/types/index.ts`
- Modify: `client/src/store/gameStore.ts`

- [ ] **Step 1: Add isReady to Player type**

In `types/index.ts`, update the Player interface:

```typescript
export interface Player {
  id: string
  deviceId: string
  name: string
  color: string
  isHost: boolean
  isReady: boolean
}
```

- [ ] **Step 2: Add kills to Snake type**

In `game/types.ts`, update the Snake interface:

```typescript
export interface Snake {
  id: string
  name: string
  color: string
  body: Position[]
  direction: Direction
  score: number
  alive: boolean
  speed: number
  inputReceived: boolean
  kills: number
}
```

- [ ] **Step 3: Add PlayerRank type**

In `game/types.ts`, add PlayerRank interface:

```typescript
export interface PlayerRank {
  playerId: string
  name: string
  score: number
  alive: boolean
  kills: number
  rank: number
}
```

- [ ] **Step 4: Update gameStore with rankings**

In `store/gameStore.ts`:

```typescript
import { create } from 'zustand'
import type { GameState, PlayerRank } from '../game/types'

interface GameStore {
  gameState: GameState | null
  myPlayerId: string | null
  isSpectating: boolean
  rankings: PlayerRank[]
  isSettling: boolean
  
  setGameState: (state: GameState) => void
  setMyPlayerId: (id: string) => void
  setIsSpectating: (spectating: boolean) => void
  setRankings: (rankings: PlayerRank[]) => void
  setIsSettling: (settling: boolean) => void
  resetGame: () => void
}

export const useGameStore = create<GameStore>((set) => ({
  gameState: null,
  myPlayerId: null,
  isSpectating: false,
  rankings: [],
  isSettling: false,
  
  setGameState: (state) => set({ gameState: state }),
  setMyPlayerId: (id) => set({ myPlayerId: id }),
  setIsSpectating: (spectating) => set({ isSpectating: spectating }),
  setRankings: (rankings) => set({ rankings }),
  setIsSettling: (settling) => set({ isSettling: settling }),
  resetGame: () => set({ gameState: null, rankings: [], isSettling: false, isSpectating: false }),
}))
```

- [ ] **Step 5: Verify TypeScript compilation**

Run: `cd client && npx tsc --noEmit`
Expected: No errors

---

### Task 8: Frontend - Handle game_over Message

**Files:**
- Modify: `client/src/hooks/useWebSocket.ts:87-119`

- [ ] **Step 1: Update handleMessage for game_over**

In `useWebSocket.ts`, update the game_over case:

```typescript
case 'game_over':
    console.log('Game over:', message.data)
    const rankings = message.data as unknown as PlayerRank[]
    useGameStore.getState().setRankings(rankings)
    useGameStore.getState().setIsSettling(true)
    break
```

- [ ] **Step 2: Add import for PlayerRank**

At the top of `useWebSocket.ts`:

```typescript
import type { GameState, PlayerRank } from '../game/types'
```

- [ ] **Step 3: Handle room_state with settlement status**

Update the room_state case to handle settlement:

```typescript
case 'room_state':
    console.log('Setting room state:', message.data)
    const roomData = message.data as unknown as RoomState
    setRoomState(roomData)
    
    if (roomData.status === 'settlement') {
        // Already in settlement, overlay will show
    } else if (roomData.status === 'waiting') {
        // Reset game state and go to room page
        useGameStore.getState().resetGame()
        setPage('room')
    } else if (roomData.status === 'playing') {
        setPage('game')
    }
    break
```

- [ ] **Step 4: Handle room_state with destroyed status**

Add handling for destroyed rooms:

```typescript
case 'room_state':
    console.log('Setting room state:', message.data)
    const roomData = message.data as unknown as RoomState
    
    if (roomData.status === 'destroyed') {
        setRoomState(null)
        useGameStore.getState().resetGame()
        setPage('lobby')
        return
    }
    
    setRoomState(roomData)
    // ... rest of status handling
```

- [ ] **Step 5: Verify TypeScript compilation**

Run: `cd client && npx tsc --noEmit`
Expected: No errors

---

### Task 9: Frontend - Create SettlementOverlay Component

**Files:**
- Create: `client/src/components/Game/SettlementOverlay.tsx`

- [ ] **Step 1: Create SettlementOverlay component**

```typescript
import { useGameStore } from '../../store/gameStore'
import { useAppStore } from '../../store/appStore'
import { useWebSocket } from '../../hooks/useWebSocket'
import { Button } from '../Common/Button'

export function SettlementOverlay() {
  const { rankings, myPlayerId } = useGameStore()
  const { roomState } = useAppStore()
  const { send } = useWebSocket()
  
  if (!roomState || roomState.status !== 'settlement') {
    return null
  }
  
  const myPlayer = roomState.players.find(p => p.id === myPlayerId || p.deviceId === myPlayerId)
  const isConfirmed = myPlayer?.isReady ?? false
  const allConfirmed = roomState.players.every(p => p.isReady)
  
  const handleConfirm = () => {
    send('player_confirm', { roomId: roomState.id })
  }
  
  return (
    <div className="absolute inset-0 bg-black/80 flex items-center justify-center z-50">
      <div className="bg-[#1a1a2e] border-2 border-[#00ff88] rounded-lg p-8 max-w-md w-full">
        <h2 className="text-2xl text-[#00ff88] font-mono text-center mb-6">
          游戏结束
        </h2>
        
        <div className="space-y-2 mb-6">
          {rankings.map((rank, index) => (
            <div
              key={rank.playerId}
              className={`flex items-center justify-between p-3 rounded ${
                rank.playerId === myPlayerId
                  ? 'bg-[#00ff88]/20 border border-[#00ff88]'
                  : 'bg-[#0a0a0a]'
              }`}
            >
              <div className="flex items-center gap-3">
                <span className="text-[#00ff88] font-mono w-6">
                  #{rank.rank}
                </span>
                <span className="text-white">
                  {rank.name}
                  {rank.playerId === myPlayerId && ' (你)'}
                </span>
              </div>
              
              <div className="flex items-center gap-4 text-sm">
                <span className="text-[#00ff88]">{rank.score}分</span>
                <span className="text-[#ff0088]">{rank.kills}杀</span>
                {!rank.alive && (
                  <span className="text-red-500">已阵亡</span>
                )}
              </div>
            </div>
          ))}
        </div>
        
        {!isConfirmed ? (
          <Button
            onClick={handleConfirm}
            className="w-full"
            size="lg"
          >
            确认
          </Button>
        ) : (
          <div className="text-center text-[#00ff88] font-mono">
            {allConfirmed ? '所有人已确认，等待房主开始...' : '等待其他玩家确认...'}
          </div>
        )}
      </div>
    </div>
  )
}
```

- [ ] **Step 2: Verify TypeScript compilation**

Run: `cd client && npx tsc --noEmit`
Expected: No errors

---

### Task 10: Frontend - Update GameCanvas to Show Settlement

**Files:**
- Modify: `client/src/components/Game/GameCanvas.tsx`

- [ ] **Step 1: Import SettlementOverlay**

In `GameCanvas.tsx`:

```typescript
import { useRef, useEffect } from 'react'
import { useGameStore } from '../../store/gameStore'
import { useGame } from '../../hooks/useGame'
import { GameRenderer } from '../../game/renderer'
import { CONFIG, THEMES } from '../../game/constants'
import { SettlementOverlay } from './SettlementOverlay'
```

- [ ] **Step 2: Render SettlementOverlay**

Update the return statement:

```typescript
return (
    <div className="relative">
      <canvas
        ref={canvasRef}
        className="border-2 border-[#00ff88] shadow-[0_0_10px_#00ff88,0_0_20px_#00ff88,inset_0_0_10px_rgba(0,255,136,0.1)]"
      />
      <SettlementOverlay />
    </div>
)
```

- [ ] **Step 3: Verify TypeScript compilation**

Run: `cd client && npx tsc --noEmit`
Expected: No errors

---

### Task 11: Frontend - Update Room Page for Ready Status

**Files:**
- Modify: `client/src/components/Room/PlayerList.tsx`
- Modify: `client/src/components/Room/Room.tsx`

- [ ] **Step 1: Update PlayerList to show ready status**

In `PlayerList.tsx`:

```typescript
interface PlayerListProps {
  players: Player[]
}

export function PlayerList({ players }: PlayerListProps) {
  return (
    <div className="space-y-2">
      {players.map((player) => (
        <div
          key={player.id}
          className="flex items-center justify-between p-3 bg-[#0a0a0a] rounded"
        >
          <div className="flex items-center gap-3">
            <div
              className="w-4 h-4 rounded-full"
              style={{ backgroundColor: player.color }}
            />
            <span className="text-white">{player.name}</span>
            {player.isHost && (
              <span className="text-xs bg-[#00ff88] text-black px-2 py-0.5 rounded">
                房主
              </span>
            )}
          </div>
          
          {player.isReady && (
            <span className="text-[#00ff88]">✓ 已准备</span>
          )}
        </div>
      ))}
    </div>
  )
}
```

- [ ] **Step 2: Update Room to check ready status before starting**

In `Room.tsx`, update the start game handler:

```typescript
const canStart = roomState.players.length >= 2 && 
                 roomState.players.every(p => p.isReady)

const handleStartGame = () => {
  if (!canStart) {
    // Show error message
    return
  }
  send('start_game', { roomId: roomState.id })
}

// In the JSX:
<Button
  onClick={handleStartGame}
  disabled={!canStart}
  className="w-full"
>
  {roomState.players.some(p => !p.isReady) 
    ? '等待所有玩家准备' 
    : '开始游戏'}
</Button>
```

- [ ] **Step 3: Verify TypeScript compilation**

Run: `cd client && npx tsc --noEmit`
Expected: No errors

---

### Task 12: Update Start Game Validation

**Files:**
- Modify: `server/internal/room/manager.go:193-238`

- [ ] **Step 1: Add ready check to StartGame**

In `StartGame()`, add validation:

```go
func (r *Room) StartGame(playerID string) error {
    r.mu.Lock()
    defer r.mu.Unlock()

    // Check if player is host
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

    // Check if all players are ready (only if coming from settlement)
    // Actually, we reset to waiting after all confirm, so this check is not needed
    // The room will be in "waiting" status when host clicks start

    // ... rest of StartGame logic
```

- [ ] **Step 2: Verify build**

Run: `cd server && go build ./...`
Expected: Build succeeds

---

### Task 13: Integration Testing

- [ ] **Step 1: Test settlement flow**

1. Start server: `cd server && go run cmd/main.go`
2. Open two browser tabs to `http://localhost:5173`
3. Join both to same room
4. Start game
5. Have one player die (run into wall)
6. Verify settlement overlay appears
7. Click confirm on both players
8. Verify return to room page

- [ ] **Step 2: Test room persistence**

1. Join a room
2. Refresh the page
3. Verify you're restored to the room

- [ ] **Step 3: Test host leave**

1. Host joins room with another player
2. Host leaves during waiting
3. Verify room is destroyed and other player returns to lobby

- [ ] **Step 4: Test host leave during playing**

1. Host joins room with another player
2. Start game
3. Host disconnects
4. Verify host is transferred and game continues

- [ ] **Step 5: Verify all builds pass**

```bash
cd server && go build ./...
cd client && npx tsc --noEmit
```

---

## Summary

This plan implements:
1. Settlement window with rankings after game over
2. Ready-up mechanism (all must confirm before host can start)
3. Room persistence in database
4. Room restoration on reconnect
5. Room destruction when host leaves (during waiting/settlement)
6. Host transfer when host leaves during playing

Total: 13 tasks, ~50 steps
