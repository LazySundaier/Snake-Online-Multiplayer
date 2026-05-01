# 房主离开房间时销毁房间设计文档

## 问题描述

房主离开房间时，当前房间及其关联表的数据（除了用户表）应该被销毁，并广播通知房间内所有用户，其他用户应收到提示并回到大厅。

## 问题分析

经过代码分析，发现以下根本原因：

1. **`RemovePlayer()` 在房间为空时不销毁房间** (`manager.go:169-176`)
   - 设置 `Status = "finished"` 但不从内存中移除
   - 房间在内存中存在但没有玩家

2. **竞态条件**：如果非房主先断开连接，房间变为 "finished" 但未销毁
   - 当房主稍后断开时，`hub.OnUnregister` 检查 `r.Status` 可能跳过销毁

3. **清理不一致**：`RemovePlayer` 在房间为空时删除房间数据，但 `DestroyRoom` 也尝试删除
   - 可能导致冲突或遗漏清理

## 解决方案

重构 `RemovePlayer()` 使其不在房间为空时销毁房间，而是让 `DestroyRoom()` 统一处理所有清理工作。

## 详细设计

### 1. 修改 `RemovePlayer()` 函数

**文件**: `server/internal/room/manager.go`

```go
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
        return
    }

    // 如果房主离开，转移房主
    if !r.Players[0].IsHost {
        r.Players[0].IsHost = true
        r.db.Exec("UPDATE room_players SET is_host = ? WHERE room_id = ? AND client_id = ?", true, r.ID, r.Players[0].ID)
    }

    r.broadcastRoomState()
}
```

### 2. 修改 `hub.OnUnregister` 处理器

**文件**: `server/cmd/main.go`

```go
hub.OnUnregister = func(client *ws.Client) {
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

    log.Printf("Client disconnected, removing player %s from room %s", playerID, roomID)

    // 检查是否是房主
    isHost := false
    for _, p := range r.Players {
        if (p.ID == playerID || p.DeviceID == playerID) && p.IsHost {
            isHost = true
            break
        }
    }

    if isHost {
        if r.Status == "waiting" || r.Status == "settlement" {
            // 房主离开，销毁房间
            manager.DestroyRoom(roomID)
        } else if r.Status == "playing" {
            // 游戏中，转移房主
            r.RemovePlayer(playerID)
            if !r.TransferHost() {
                // 没有其他玩家，销毁房间
                manager.DestroyRoom(roomID)
            } else {
                r.BroadcastRoomState()
            }
        }
    } else {
        // 非房主离开
        r.RemovePlayer(playerID)
        
        // 检查房间是否为空
        if r.GetPlayerCount() == 0 {
            manager.DestroyRoom(roomID)
        } else {
            r.BroadcastRoomState()
        }
    }
}
```

### 3. 修改 `MsgLeaveRoom` 处理器

**文件**: `server/cmd/main.go`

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
                r.BroadcastRoomState()
            }
        }
    } else {
        r.RemovePlayer(playerID)
        
        // 检查房间是否为空
        if r.GetPlayerCount() == 0 {
            manager.DestroyRoom(roomID)
        } else {
            r.BroadcastRoomState()
        }
    }

    // 清除客户端状态
    client.SetRoomID("")
    client.SetPlayerID("")
    manager.OnRoomChanged()
```

### 4. 客户端处理（已实现）

客户端已经正确处理 `{"status":"destroyed"}` 消息，在 `useWebSocket.ts:97-102`：

```typescript
if (roomData.status === 'destroyed') {
    setRoomState(null)
    useGameStore.getState().resetGame()
    setPage('lobby')
    return
}
```

## 数据流

```
房主断开连接
    ↓
hub.OnUnregister 触发
    ↓
检查是否是房主
    ↓
是房主且状态为 waiting/settlement
    ↓
调用 manager.DestroyRoom(roomID)
    ↓
清除用户room_id → 删除room_players → 删除rooms → 从内存移除
    ↓
调用 room.notifyAllReturnToLobby()
    ↓
广播 {"status":"destroyed"} 到房间内所有客户端
    ↓
客户端收到消息 → 清除房间状态 → 返回大厅
```

## 测试场景

1. **房主在等待状态离开**
   - 房主断开连接
   - 房间被销毁
   - 其他用户收到通知并返回大厅

2. **房主在结算状态离开**
   - 房主断开连接
   - 房间被销毁
   - 其他用户收到通知并返回大厅

3. **房主在游戏中离开**
   - 房主断开连接
   - 房主转移给其他玩家
   - 游戏继续进行

4. **非房主离开后房间为空**
   - 非房主断开连接
   - 房间变为空
   - 房间被销毁

## 修改摘要

| 组件 | 修改 | 目的 |
|------|------|------|
| `RemovePlayer()` | 房间为空时不销毁，只设置状态 | 让调用方决定清理 |
| `hub.OnUnregister` | 房间为空时调用 `DestroyRoom()` | 统一清理 |
| `MsgLeaveRoom` | 移除后检查房间是否为空，为空则销毁 | 统一清理 |
| 客户端 | 无需修改 | 已处理销毁状态 |
