# 房主离开房间时销毁房间实现计划

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 修复房主离开房间时房间未正确销毁、其他用户未收到通知的问题

**Architecture:** 重构 `RemovePlayer()` 函数，使其不在房间为空时销毁房间，而是让调用方（`hub.OnUnregister` 和 `MsgLeaveRoom` 处理器）统一处理房间销毁逻辑

**Tech Stack:** Go, SQLite, WebSocket (gorilla/websocket)

---

## 文件结构

| 文件 | 修改类型 | 说明 |
|------|----------|------|
| `server/internal/room/manager.go` | 修改 | 重构 `RemovePlayer()` 函数 |
| `server/cmd/main.go` | 修改 | 更新 `hub.OnUnregister` 和 `MsgLeaveRoom` 处理器 |

---

## Task 1: 修改 `RemovePlayer()` 函数

**Files:**
- Modify: `server/internal/room/manager.go:134-185`

- [ ] **Step 1: 读取当前 `RemovePlayer()` 函数实现**

```bash
Read server/internal/room/manager.go lines 134-185
```

- [ ] **Step 2: 修改 `RemovePlayer()` 函数，移除房间销毁逻辑**

将 `RemovePlayer()` 函数中的房间销毁逻辑移除，只保留玩家移除和房主转移逻辑：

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

- [ ] **Step 3: 验证修改**

运行以下命令检查代码语法：

```bash
cd /Users/sunxiaoran/Desktop/opencode-work/贪吃蛇/server && go build ./...
```

Expected: 编译成功，无错误

- [ ] **Step 4: Commit**

```bash
cd /Users/sunxiaoran/Desktop/opencode-work/贪吃蛇
git add server/internal/room/manager.go
git commit -m "refactor: remove room destruction from RemovePlayer()"
```

---

## Task 2: 修改 `hub.OnUnregister` 处理器

**Files:**
- Modify: `server/cmd/main.go:44-86`

- [ ] **Step 1: 读取当前 `hub.OnUnregister` 处理器实现**

```bash
Read server/cmd/main.go lines 44-86
```

- [ ] **Step 2: 修改 `hub.OnUnregister` 处理器，添加房间为空时的销毁逻辑**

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

- [ ] **Step 3: 验证修改**

运行以下命令检查代码语法：

```bash
cd /Users/sunxiaoran/Desktop/opencode-work/贪吃蛇/server && go build ./...
```

Expected: 编译成功，无错误

- [ ] **Step 4: Commit**

```bash
cd /Users/sunxiaoran/Desktop/opencode-work/贪吃蛇
git add server/cmd/main.go
git commit -m "fix: destroy room when host leaves and room becomes empty"
```

---

## Task 3: 修改 `MsgLeaveRoom` 处理器

**Files:**
- Modify: `server/cmd/main.go:253-298`

- [ ] **Step 1: 读取当前 `MsgLeaveRoom` 处理器实现**

```bash
Read server/cmd/main.go lines 253-298
```

- [ ] **Step 2: 修改 `MsgLeaveRoom` 处理器，添加房间为空时的销毁逻辑**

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

- [ ] **Step 3: 验证修改**

运行以下命令检查代码语法：

```bash
cd /Users/sunxiaoran/Desktop/opencode-work/贪吃蛇/server && go build ./...
```

Expected: 编译成功，无错误

- [ ] **Step 4: Commit**

```bash
cd /Users/sunxiaoran/Desktop/opencode-work/贪吃蛇
git add server/cmd/main.go
git commit -m "fix: destroy room when host leaves via message and room becomes empty"
```

---

## Task 4: 测试验证

**Files:**
- Test: 手动测试

- [ ] **Step 1: 启动服务器**

```bash
cd /Users/sunxiaoran/Desktop/opencode-work/贪吃蛇/server && go run cmd/main.go
```

Expected: 服务器启动，监听端口 8080

- [ ] **Step 2: 测试房主在等待状态离开**

1. 打开两个浏览器窗口
2. 窗口1：创建房间
3. 窗口2：加入房间
4. 窗口1：关闭浏览器（模拟房主离开）
5. 验证：窗口2收到通知并返回大厅

- [ ] **Step 3: 测试房主在结算状态离开**

1. 打开两个浏览器窗口
2. 窗口1：创建房间
3. 窗口2：加入房间
4. 开始游戏并结束
5. 窗口1：关闭浏览器（模拟房主离开）
6. 验证：窗口2收到通知并返回大厅

- [ ] **Step 4: 测试非房主离开后房间为空**

1. 打开两个浏览器窗口
2. 窗口1：创建房间
3. 窗口2：加入房间
4. 窗口2：离开房间
5. 窗口1：离开房间
6. 验证：房间被销毁

- [ ] **Step 5: Commit 最终版本**

```bash
cd /Users/sunxiaoran/Desktop/opencode-work/贪吃蛇
git add -A
git commit -m "feat: complete room destruction when host leaves"
```

---

## 实现摘要

| Task | 修改内容 | 目的 |
|------|----------|------|
| 1 | 修改 `RemovePlayer()` | 移除房间销毁逻辑，只保留玩家移除 |
| 2 | 修改 `hub.OnUnregister` | 添加房间为空时的销毁逻辑 |
| 3 | 修改 `MsgLeaveRoom` | 添加房间为空时的销毁逻辑 |
| 4 | 测试验证 | 确保所有场景正常工作 |
