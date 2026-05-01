# Settlement Flow & Room Persistence Design

## Overview

This design adds:
1. Settlement window after game over with rankings display
2. Ready-up mechanism before starting next game
3. Room state persistence in database
4. Room restoration on page refresh/reconnect
5. Room destruction when host leaves

## Requirements

- Settlement window shows ranking, score, kill count
- All players must confirm before host can start next game
- Block start if any player not ready
- Room state persisted in database (including users in room)
- Frontend checks if user is in a room on entry, restores if so
- Room destroyed when host leaves (along with associated data, except user table)
- Room resets to "waiting" after settlement

---

## 1. Database Schema Changes

### 1.1 `rooms` table - Add `host_device_id`

```sql
ALTER TABLE rooms ADD COLUMN host_device_id TEXT;
```

Purpose: Track which user is the host, so we can destroy room when host leaves.

### 1.2 `room_players` table - Add `is_ready`

```sql
ALTER TABLE room_players ADD COLUMN is_ready BOOLEAN DEFAULT FALSE;
```

Purpose: Track which players have confirmed after settlement.

### 1.3 `users` table - Add `room_id`

```sql
ALTER TABLE users ADD COLUMN room_id TEXT;
```

Purpose: Track which room user is in, for room restoration on page load.

### 1.4 Remove `clearRoomsOnStartup()`

Rooms and players persist across server restarts. On server start, restore rooms to memory from database.

---

## 2. Room State Machine & Lifecycle

### 2.1 State Transitions

```
┌─────────┐    start_game    ┌──────────┐   game_over   ┌────────────┐
│ waiting │ ───────────────→ │ playing  │ ────────────→ │ settlement │
└─────────┘                  └──────────┘               └────────────┘
     ↑                                                        │
     │              all_confirmed (reset ready flags)         │
     └───────────────────────────────────────────────────────┘
```

### 2.2 Status Values

- `"waiting"` - Room is accepting players, host can start game
- `"playing"` - Game is in progress
- `"settlement"` - Game over, showing results, waiting for all players to confirm

### 2.3 Transition Rules

| From | To | Trigger | Conditions |
|------|-----|---------|------------|
| waiting | playing | Host clicks "Start Game" | >= 2 players, all in room |
| playing | settlement | Game ends (all dead or mode condition) | Automatic |
| settlement | waiting | All players confirm | All `is_ready = true` |

### 2.4 Host Leave Behavior

When host leaves (disconnects or clicks leave):

| Status | Behavior |
|--------|----------|
| waiting | Destroy room, notify all clients |
| settlement | Destroy room, notify all clients |
| playing | Transfer host to next player |

---

## 3. Settlement Flow

### 3.1 Backend Flow

1. Game ends → `mode.CheckGameEnd()` returns true
2. Set `game.status = "finished"`
3. Calculate rankings via `mode.CalculateRankings()`
4. Set `room.Status = "settlement"`
5. Update database: `UPDATE rooms SET status = 'settlement' WHERE id = ?`
6. Send `game_over` message with rankings data
7. Broadcast `room_state` with status `"settlement"`

### 3.2 Frontend Flow

1. Receive `game_over` message → Store rankings in `gameStore`
2. Receive `room_state` with `status === "settlement"` → Show settlement overlay
3. Settlement overlay shows:
   - Title: "游戏结束"
   - Rankings table: rank, name, score, kills, alive status
   - "确认" button
4. Player clicks "确认":
   - Send `player_confirm` message to backend
   - Backend sets `is_ready = true` for this player
   - Broadcast updated `room_state` (with ready status)
5. All players confirmed:
   - Backend transitions room to `"waiting"` status
   - Reset all `is_ready` to false
   - Clear game state
   - Broadcast `room_state` with status `"waiting"`
6. Frontend receives `room_state` with `"waiting"` → Navigate to room page

---

## 4. Room Restoration Flow

### 4.1 On WebSocket Connect

1. Frontend sends `device_id` message (existing)
2. Backend checks `users.room_id` for this device
3. If `room_id` exists and room is valid:
   - Send `room_state` message to restore user to room
   - If `room.status === "settlement"`:
     - Also send `game_over` with rankings data
     - Show settlement overlay
   - If `room.status === "playing"`:
     - Send current `game_state`
     - User enters as spectator

### 4.2 Database Updates

| Event | SQL |
|-------|-----|
| User joins room | `UPDATE users SET room_id = ? WHERE device_id = ?` |
| User leaves room | `UPDATE users SET room_id = NULL WHERE device_id = ?` |
| Room destroyed | `UPDATE users SET room_id = NULL WHERE room_id = ?` |

### 4.3 Edge Cases

| Scenario | Handling |
|----------|----------|
| User refreshes during waiting | Restore to room page, show players |
| User refreshes during playing | Restore to game page, enter as spectator |
| User refreshes during settlement | Restore to game page, show settlement overlay |
| Room was destroyed while away | Clear `room_id`, stay on lobby |
| Server restarted | Restore rooms from database, restore users |

---

## 5. WebSocket Messages

### 5.1 New Messages

| Direction | Type | Data | Purpose |
|-----------|------|------|---------|
| Client → Server | `player_confirm` | `{ roomId }` | Player confirms settlement |

### 5.2 Modified Messages

| Type | Changes |
|------|---------|
| `room_state` | Include `isReady` per player in players array |
| `game_over` | Already sends rankings, no change needed |

---

## 6. Frontend Components

### 6.1 SettlementOverlay (new)

- Renders on top of GameCanvas when `roomState.status === "settlement"`
- Shows rankings table and confirm button
- Highlights current player's row
- Shows "等待其他玩家确认..." when not all ready

### 6.2 Room.tsx (modified)

- Show ready status for each player (green checkmark)
- Disable "Start Game" button if any player not ready
- Show "等待玩家确认" message when not all ready

### 6.3 gameStore.ts (modified)

- Add `rankings: PlayerRank[]` field
- Add `isSettling: boolean` field

### 6.4 appStore.ts (no changes)

- `roomState.status` already tracks settlement state

---

## 7. Backend Changes

### 7.1 Room Manager (manager.go)

- Add `Settlement()` method to transition to settlement state
- Add `ConfirmReady(playerID)` method to mark player as ready
- Add `CheckAllReady()` method to check if all players confirmed
- Add `ResetToWaiting()` method to transition back to waiting
- Modify `DestroyRoom()` to clear user room_id references
- Modify `HandlePlayerLeave()` to handle host leaving

### 7.2 Game (game.go)

- No changes needed, game over handling already exists

### 7.3 Main Handler (main.go)

- Add handler for `player_confirm` message
- Modify `device_id` handler to check for room restoration

---

## 8. Implementation Order

1. Database schema changes (ALTER TABLE statements)
2. Backend room state machine (settlement status, ready tracking)
3. Backend settlement flow (game_over → settlement → waiting)
4. Backend room restoration (device_id → check room_id → restore)
5. Backend host leave handling (destroy room or transfer host)
6. Frontend settlement overlay component
7. Frontend room page ready status display
8. Frontend room restoration on page load
9. Testing and edge cases
